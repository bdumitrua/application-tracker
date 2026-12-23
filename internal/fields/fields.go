// Package fields reads, keeps and filters by the values of custom fields.
package fields

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/bdumitrua/application-tracker-go/internal/account"
	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/httpx"
	"github.com/bdumitrua/application-tracker-go/internal/link"
)

// Values are the attached fields of a record by field id, each in JSON; an attached field may be empty (null).
type Values map[int64]json.RawMessage

// ByRecord holds the values of several records.
type ByRecord map[int64]Values

// Of returns the values of a record, never nil: the interface expects an object.
func (b ByRecord) Of(id int64) Values {
	if values := b[id]; values != nil {
		return values
	}
	return Values{}
}

// Scope is a kind of records with custom fields.
type Scope struct{ name, table, owner string }

// The records that have custom fields.
var (
	Application = Scope{"application", "application_field_values", "application_id"}
	Company     = Scope{"company", "company_field_values", "company_id"}
	Action      = Scope{"action", "action_field_values", "action_id"}
)

const unknownField = "Передано неизвестное поле"

type field struct {
	name, kind  string
	options     []int64
	actionTypes []string
}

func (s Scope) fields(ctx context.Context, conn db.Querier) (map[int64]field, error) {
	found := map[int64]field{}
	err := db.Each(ctx, conn, `SELECT id, name, type, action_types,
		(SELECT json_group_array(id) FROM custom_field_options WHERE custom_field_id = custom_fields.id)
		FROM custom_fields WHERE user_id = ? AND scope = ?`, []any{account.Current(ctx).ID, s.name}, func(rows *sql.Rows) error {
		var id int64
		var one field
		var actionTypes, options []byte
		if err := rows.Scan(&id, &one.name, &one.kind, &actionTypes, &options); err != nil {
			return err
		}
		if err := json.Unmarshal(actionTypes, &one.actionTypes); err != nil {
			return err
		}
		err := json.Unmarshal(options, &one.options)
		found[id] = one
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("list the custom fields of a scope: %w", err)
	}
	return found, nil
}

// Read reads "field_values": every key is a field of the account, every value fits its type.
func (s Scope) Read(ctx context.Context, conn db.Querier, in *httpx.Input) (Values, error) {
	known, err := s.fields(ctx, conn)
	if err != nil {
		return nil, err
	}
	values, sent := Values{}, in.Object("field_values", "Поля")
	for _, key := range sent.Keys() {
		id, err := strconv.ParseInt(key, 10, 64)
		one, ok := known[id]
		if err != nil || !ok {
			in.Fail("field_values", unknownField)
			continue
		}
		encoded, err := json.Marshal(one.read(sent, key))
		if err != nil {
			return nil, fmt.Errorf("encode a field value: %w", err)
		}
		values[id] = encoded
	}
	return values, nil
}

// read returns the value in the form it is stored in, or nil for an empty one.
func (f field) read(in *httpx.Input, key string) any {
	if in.Value(key) == nil {
		return nil
	}
	switch f.kind {
	case "string":
		return in.Text(key, f.name, httpx.MaxLine)
	case "text":
		return in.Text(key, f.name, httpx.MaxText)
	case "url":
		if in.Text(key, f.name, httpx.MaxLine) == nil {
			return nil
		}
		if address := in.URL(key, f.name); address != nil {
			return link.Clean(*address)
		}
		return nil
	case "date":
		return in.AnyDate(key, f.name)
	case "checkbox":
		return in.Bool(key, f.name)
	case "number":
		return readNumber(in, key, f.name)
	case "multiselect":
		ids := in.IDs(key, f.name)
		if slices.ContainsFunc(ids, func(id int64) bool { return !slices.Contains(f.options, id) }) {
			in.Failf(key, "Выбранное значение поля «%s» не существует.", f.name)
		}
		if len(ids) == 0 {
			return nil
		}
		return ids
	default:
		id := in.Int(key, f.name, 0, math.MaxInt64)
		if id != nil && !slices.Contains(f.options, *id) {
			in.Failf(key, "Выбранное значение поля «%s» не существует.", f.name)
		}
		return id
	}
}

func readNumber(in *httpx.Input, key, label string) any {
	value := in.Value(key)
	if whole, ok := httpx.Whole(value); ok {
		return whole
	}
	number, err := strconv.ParseFloat(fmt.Sprint(value), 64)
	if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
		in.Failf(key, "Поле «%s» должно быть числом.", label)
		return nil
	}
	return number
}

// Save makes values the only ones of a record.
func (s Scope) Save(ctx context.Context, tx *sql.Tx, ownerID int64, values Values) error {
	table, owner := s.table, s.owner
	drop := `DELETE FROM ` + table + ` WHERE ` + owner + ` = ?`
	if err := db.Exec(ctx, tx, "clear field values", drop, ownerID); err != nil {
		return err
	}
	add := `INSERT INTO ` + table + ` (` + owner + `, custom_field_id, value) VALUES (?, ?, ?)`
	for id, value := range values {
		if err := db.Exec(ctx, tx, "save a field value", add, ownerID, id, string(value)); err != nil {
			return err
		}
	}
	return nil
}

// Load returns the values of records.
func (s Scope) Load(ctx context.Context, conn db.Querier, ownerIDs []int64) (ByRecord, error) {
	loaded := ByRecord{}
	query := `SELECT ` + s.owner + `, custom_field_id, value FROM ` + s.table + `
		WHERE ` + s.owner + ` IN (SELECT value FROM json_each(?))`
	err := db.Each(ctx, conn, query, []any{db.List(ownerIDs)}, func(rows *sql.Rows) error {
		var ownerID, id int64
		var value []byte
		if err := rows.Scan(&ownerID, &id, &value); err != nil {
			return err
		}
		if loaded[ownerID] == nil {
			loaded[ownerID] = Values{}
		}
		loaded[ownerID][id] = value
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("load field values: %w", err)
	}
	return loaded, nil
}

// OfType drops the values of fields limited to other action types.
func (s Scope) OfType(ctx context.Context, conn db.Querier, values Values, actionType string) (Values, error) {
	known, err := s.fields(ctx, conn)
	if err != nil {
		return nil, err
	}
	kept := Values{}
	for id, value := range values {
		if types := known[id].actionTypes; len(types) == 0 || slices.Contains(types, actionType) {
			kept[id] = value
		}
	}
	return kept, nil
}

// Filter reads "cf[<field>][]" and returns the conditions on the records of table: any of the options for a choice, 1 or
// 0 for a checkbox. Fields of other types do not filter.
func (s Scope) Filter(ctx context.Context, conn db.Querier, in *httpx.Input, table string) ([]string, []any, error) {
	if !in.Has("cf") {
		return nil, nil, nil
	}
	known, err := s.fields(ctx, conn)
	if err != nil {
		return nil, nil, err
	}
	var conditions []string
	var args []any
	sent := in.Object("cf", "Фильтр")
	for _, key := range sent.Keys() {
		id, err := strconv.ParseInt(key, 10, 64)
		one, ok := known[id]
		if err != nil || !ok {
			in.Fail("cf", unknownField)
			continue
		}
		wanted := []string{}
		for _, item := range sent.List(key, one.name, httpx.MaxLine) {
			number, ok := httpx.Whole(item)
			if !ok || number < 0 {
				sent.Failf(key, "Поле «%s» должно быть целым числом.", one.name)
				continue
			}
			wanted = append(wanted, strconv.FormatInt(number, 10))
		}
		has := table + `.id IN (SELECT ` + s.owner + ` FROM ` + s.table + ` AS filled WHERE custom_field_id = ? AND `
		switch one.kind {
		case "checkbox":
			checked := slices.Contains(wanted, "1")
			if checked == slices.Contains(wanted, "0") {
				continue
			}
			condition := has + `filled.value = 'true')`
			if !checked {
				// Unchecked is also a record without the field
				condition = `NOT ` + condition
			}
			conditions, args = append(conditions, condition), append(args, id)
		case "radio", "select", "multiselect":
			conditions = append(conditions, has+`EXISTS (SELECT 1 FROM json_each(filled.value) AS choice
				WHERE choice.value IN (SELECT value FROM json_each(?))))`)
			args = append(args, id, "["+strings.Join(wanted, ",")+"]")
		}
	}
	return conditions, args, nil
}
