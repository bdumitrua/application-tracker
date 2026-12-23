// Package search is the full-text index of applications and companies. It is written in the same transaction as the
// records, so it never shows what they no longer have.
package search

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"golang.org/x/text/unicode/norm"

	"github.com/bdumitrua/application-tracker-go/internal/db"
)

// Highlight holds the fragments with a match by field, the most telling fields first: the interface shows only some.
type Highlight []fieldMatch

type fieldMatch struct {
	field     string
	fragments []string
}

// MarshalJSON writes an object with the fields in their order.
func (h Highlight) MarshalJSON() ([]byte, error) {
	if h == nil {
		return []byte("null"), nil
	}
	var object bytes.Buffer
	object.WriteByte('{')
	for i, match := range h {
		fragments, err := json.Marshal(match.fragments)
		if err != nil {
			return nil, err
		}
		if i > 0 {
			object.WriteByte(',')
		}
		fmt.Fprintf(&object, "%q:%s", match.field, fragments)
	}
	object.WriteByte('}')
	return object.Bytes(), nil
}

// field is a part of a record that is highlighted: whole when fragments is 0, otherwise by so many fragments.
type field struct {
	name      string
	fragments int
}

// Kind is a searched kind of records.
type Kind struct {
	records, index string
	highlighted    []field
	// documents selects (record id, field, order inside the record, text) of the records in "picked".
	documents string
}

// customFields are the lines "Field: value" of a kind of records.
func customFields(table, owner string) string {
	return `SELECT ` + owner + `, 'custom_fields', custom_fields.position, custom_fields.name || ': ' || CASE custom_fields.type
			WHEN 'checkbox' THEN CASE filled.value WHEN 'true' THEN 'Да' WHEN 'false' THEN 'Нет' END
			WHEN 'radio' THEN ` + optionLabels + ` WHEN 'select' THEN ` + optionLabels + ` WHEN 'multiselect' THEN ` + optionLabels + `
			ELSE json_extract(filled.value, '$') END
		FROM ` + table + ` AS filled JOIN custom_fields ON custom_fields.id = custom_field_id
		JOIN picked ON picked.id = ` + owner
}

const optionLabels = `(SELECT group_concat(label, ', ' ORDER BY position, id) FROM custom_field_options
	WHERE id IN (SELECT value FROM json_each(filled.value)))`

// Applications are found by their own texts and by the names of what they point to.
var Applications = &Kind{
	records: "applications", index: "application_search",
	highlighted: []field{
		{"company", 0},
		{"job_title", 0},
		{"description", 2},
		{"notes", 2},
		{"comments", 2},
		{"custom_fields", 2},
	},
	documents: `SELECT id, 'job_title', 0, job_title FROM picked
		UNION ALL SELECT id, 'vacancy_url', 0, vacancy_url FROM picked
		UNION ALL SELECT id, 'description', 0, description FROM picked
		UNION ALL SELECT id, 'notes', 0, notes FROM picked
		UNION ALL SELECT picked.id, 'company', 0, companies.name FROM picked JOIN companies ON companies.id = company_id
		UNION ALL SELECT picked.id, 'source', 0, sources.name FROM picked JOIN sources ON sources.id = source_id
		UNION ALL SELECT picked.id, 'resumes', resumes.position, resumes.name FROM picked
			JOIN application_resumes ON application_id = picked.id JOIN resumes ON resumes.id = resume_id
		UNION ALL SELECT picked.id, 'comments', -comments.id, body FROM picked JOIN comments ON application_id = picked.id
		UNION ALL ` + customFields("application_field_values", "application_id"),
}

// Companies are found by their own texts, contacts included.
var Companies = &Kind{
	records: "companies", index: "company_search",
	highlighted: []field{
		{"name", 0},
		{"website", 0},
		{"country", 0},
		{"city", 0},
		{"contacts", 2},
		{"about", 2},
		{"notes", 2},
		{"comments", 2},
		{"custom_fields", 2},
	},
	documents: `SELECT id, 'name', 0, name FROM picked
		UNION ALL SELECT id, 'website', 0, website FROM picked
		UNION ALL SELECT id, 'country', 0, country FROM picked
		UNION ALL SELECT id, 'city', 0, city FROM picked
		UNION ALL SELECT id, 'about', 0, about FROM picked
		UNION ALL SELECT id, 'notes', 0, notes FROM picked
		UNION ALL SELECT picked.id, 'contacts', company_contacts.position, company_contacts.name || ' ' || coalesce(value, '')
			FROM picked JOIN company_contacts ON company_id = picked.id
		UNION ALL SELECT picked.id, 'comments', -comments.id, body FROM picked JOIN comments ON company_id = picked.id
		UNION ALL ` + customFields("company_field_values", "company_id"),
}

// texts returns the texts of the live records among ids by record and field.
func (k *Kind) texts(ctx context.Context, conn db.Querier, ids []int64) (map[int64]map[string][]string, error) {
	query := `WITH picked AS (SELECT * FROM ` + k.records + `
			WHERE deleted_at IS NULL AND id IN (SELECT value FROM json_each(?))),
		documents (record, field, place, text) AS (` + k.documents + `)
		SELECT record, field, text FROM documents WHERE text IS NOT NULL ORDER BY record, place`
	found := map[int64]map[string][]string{}
	err := db.Each(ctx, conn, query, []any{db.List(ids)}, func(rows *sql.Rows) error {
		var id int64
		var name, text string
		if err := rows.Scan(&id, &name, &text); err != nil {
			return err
		}
		if found[id] == nil {
			found[id] = map[string][]string{}
		}
		// Records written before the input was brought to this form may still have a letter as a letter and a mark
		found[id][name] = append(found[id][name], norm.NFC.String(text))
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read the texts of %s: %w", k.records, err)
	}
	return found, nil
}

// Sync brings the index of the records up to date; a deleted or missing one leaves it.
func (k *Kind) Sync(ctx context.Context, conn db.Querier, ids ...int64) error {
	if len(ids) == 0 {
		return nil
	}
	drop := `DELETE FROM ` + k.index + ` WHERE rowid IN (SELECT value FROM json_each(?))`
	if _, err := conn.ExecContext(ctx, drop, db.List(ids)); err != nil {
		return fmt.Errorf("clear the index of %s: %w", k.records, err)
	}
	documents, err := k.texts(ctx, conn, ids)
	if err != nil {
		return err
	}
	stems := stemmer{}
	add := `INSERT INTO ` + k.index + ` (rowid, words, stems) VALUES (?, ?, ?)`
	for id, fields := range documents {
		var words, forms strings.Builder
		for _, texts := range fields {
			for _, text := range texts {
				for _, one := range tokens(text) {
					words.WriteString(one.word + " ")
					forms.WriteString(stems.stem(one.word) + " ")
				}
			}
		}
		if _, err := conn.ExecContext(ctx, add, id, words.String(), forms.String()); err != nil {
			return fmt.Errorf("index %s: %w", k.records, err)
		}
	}
	return nil
}

// SyncWhere syncs the records a query of ids finds, such as the applications with a renamed source.
func (k *Kind) SyncWhere(ctx context.Context, conn db.Querier, query string, args ...any) error {
	ids, err := db.IDs(ctx, conn, query, args...)
	if err != nil {
		return err
	}
	return k.Sync(ctx, conn, ids...)
}

// Find returns the records of an account that have every word of text, with the fragments that matched. A text without
// letters and digits finds nothing.
func (k *Kind) Find(ctx context.Context, conn db.Querier, userID int64, text string) (map[int64]Highlight, error) {
	stems, found := stemmer{}, map[int64]Highlight{}
	wanted := stems.query(text)
	if wanted == nil {
		return found, nil
	}
	ids, err := db.IDs(ctx, conn, `SELECT id FROM `+k.records+` WHERE user_id = ? AND deleted_at IS NULL
		AND id IN (SELECT rowid FROM `+k.index+` WHERE `+k.index+` MATCH ?)`, userID, wanted.match())
	if err != nil {
		return nil, fmt.Errorf("search %s: %w", k.records, err)
	}
	documents, err := k.texts(ctx, conn, ids)
	if err != nil {
		return nil, err
	}
	for id, texts := range documents {
		found[id] = Highlight{}
		for _, one := range k.highlighted {
			if fragments := stems.highlight(wanted, texts[one.name], one.fragments); len(fragments) > 0 {
				found[id] = append(found[id], fieldMatch{one.name, fragments})
			}
		}
	}
	return found, nil
}

// Rebuild writes the index of every record anew and returns how many records each kind has.
func Rebuild(ctx context.Context, conn *sql.DB) (applications, companies int, err error) {
	err = db.InTx(ctx, conn, func(tx *sql.Tx) error {
		for kind, count := range map[*Kind]*int{Applications: &applications, Companies: &companies} {
			drop := `DELETE FROM ` + kind.index
			if err := db.Exec(ctx, tx, "clear the index of "+kind.records, drop); err != nil {
				return err
			}
			ids, err := db.IDs(ctx, tx, `SELECT id FROM `+kind.records+` WHERE deleted_at IS NULL ORDER BY id`)
			if err != nil {
				return err
			}
			if err := kind.Sync(ctx, tx, ids...); err != nil {
				return err
			}
			*count = len(ids)
		}
		return nil
	})
	return applications, companies, err
}
