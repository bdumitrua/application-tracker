package dictionary

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"

	"github.com/bdumitrua/application-tracker-go/internal/account"
	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/httpx"
	"github.com/bdumitrua/application-tracker-go/internal/search"
)

// ActionTypes lists the kinds of actions.
var ActionTypes = []string{"interview", "test_task", "reach_out", "follow_up", "other"}

var (
	fieldTypes  = []string{"string", "text", "number", "date", "url", "checkbox", "radio", "select", "multiselect"}
	choiceTypes = []string{"radio", "select", "multiselect"}
	fieldScopes = []string{"application", "company", "action"}
)

const maxOptions = 200

// Field is a custom field of applications, companies or actions.
type Field struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"`
	Scope       string    `json:"scope"`
	IsDefault   bool      `json:"is_default"`
	Position    int       `json:"position"`
	ValuesCount int       `json:"values_count"`
	Options     []*Option `json:"options"`
	ActionTypes []string  `json:"action_types"`
}

// Option is one of the choices of a field.
type Option struct {
	ID         int64  `json:"id"`
	Label      string `json:"label"`
	Position   int    `json:"position"`
	UsageCount int    `json:"usage_count"`
}

// readsAs tells whether the values of two states of a field read the same, so that the index of the records stays as it is.
func (f *Field) readsAs(other *Field) bool {
	return f.Name == other.Name && slices.EqualFunc(f.Options, other.Options, func(a, b *Option) bool {
		return a.ID == b.ID && a.Label == b.Label
	})
}

// scopeTables tells where the values of a scope are and which of their owners the user still sees.
var scopeTables = map[string]struct{ values, owner, visible, records string }{
	"application": {
		"application_field_values", "application_id",
		`SELECT id FROM applications WHERE deleted_at IS NULL`, "откликах",
	},
	"company": {
		"company_field_values", "company_id",
		`SELECT id FROM companies WHERE deleted_at IS NULL`, "компаниях",
	},
	"action": {
		"action_field_values", "action_id",
		`SELECT id FROM actions
			WHERE coalesce(application_id NOT IN (SELECT id FROM applications WHERE deleted_at IS NOT NULL), 1)
			AND coalesce(company_id NOT IN (SELECT id FROM companies WHERE deleted_at IS NOT NULL), 1)`, "задачах",
	},
}

func (s *Service) fields(ctx context.Context, conn db.Querier) ([]*Field, error) {
	userID := account.Current(ctx).ID
	fields, byID := []*Field{}, map[int64]*Field{}
	err := db.Each(ctx, conn, `SELECT id, name, type, scope, is_default, action_types, position FROM custom_fields
		WHERE user_id = ? ORDER BY position, id`, []any{userID}, func(rows *sql.Rows) error {
		field := &Field{Options: []*Option{}}
		var actionTypes string
		if err := rows.Scan(&field.ID, &field.Name, &field.Type, &field.Scope, &field.IsDefault, &actionTypes,
			&field.Position); err != nil {
			return err
		}
		fields, byID[field.ID] = append(fields, field), field
		return json.Unmarshal([]byte(actionTypes), &field.ActionTypes)
	})
	if err != nil {
		return nil, fmt.Errorf("list custom fields: %w", err)
	}
	options := map[int64]*Option{}
	err = db.Each(ctx, conn, `SELECT custom_field_options.id, custom_field_id, label, custom_field_options.position
		FROM custom_field_options JOIN custom_fields ON custom_fields.id = custom_field_id
		WHERE user_id = ? ORDER BY custom_field_options.position, custom_field_options.id`, []any{userID},
		func(rows *sql.Rows) error {
			option, fieldID := &Option{}, int64(0)
			if err := rows.Scan(&option.ID, &fieldID, &option.Label, &option.Position); err != nil {
				return err
			}
			// A field saved since the first query is not in the list yet
			if field := byID[fieldID]; field != nil {
				options[option.ID] = option
				field.Options = append(field.Options, option)
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("list field options: %w", err)
	}
	return fields, countValues(ctx, conn, byID, options)
}

// countValues fills how many visible records have a value of each field and each option.
func countValues(ctx context.Context, conn db.Querier, fields map[int64]*Field, options map[int64]*Option) error {
	for scope, table := range scopeTables {
		filled := ` FROM ` + table.values + ` AS filled JOIN custom_fields ON custom_fields.id = custom_field_id`
		visible := ` WHERE user_id = ? AND scope = ? AND filled.value <> 'null' AND ` + table.owner + ` IN (` + table.visible + `)`
		args := []any{account.Current(ctx).ID, scope}
		err := db.Each(ctx, conn, `SELECT custom_field_id, count(*)`+filled+visible+` GROUP BY custom_field_id`, args,
			func(rows *sql.Rows) error {
				var id int64
				var count int
				err := rows.Scan(&id, &count)
				if field := fields[id]; err == nil && field != nil {
					field.ValuesCount = count
				}
				return err
			})
		if err != nil {
			return fmt.Errorf("count field values: %w", err)
		}
		// A single choice is one number, a multiple one a list: json_each walks both
		err = db.Each(ctx, conn, `SELECT choice.value, count(*)`+filled+`, json_each(filled.value) AS choice`+visible+
			` AND custom_fields.type IN ('radio', 'select', 'multiselect') GROUP BY choice.value`, args,
			func(rows *sql.Rows) error {
				var id int64
				var count int
				err := rows.Scan(&id, &count)
				if option := options[id]; err == nil && option != nil {
					option.UsageCount = count
				}
				return err
			})
		if err != nil {
			return fmt.Errorf("count option use: %w", err)
		}
	}
	return nil
}

func (s *Service) field(ctx context.Context, conn db.Querier, id int64) (*Field, error) {
	fields, err := s.fields(ctx, conn)
	if err != nil {
		return nil, err
	}
	for _, field := range fields {
		if field.ID == id {
			return field, nil
		}
	}
	return nil, httpx.ErrNotFound
}

func (s *Service) saveField(w http.ResponseWriter, r *http.Request) error {
	id, err := s.itemID(r, "custom_fields")
	if err != nil {
		return err
	}
	in, err := httpx.Body(w, r)
	if err != nil {
		return err
	}
	ctx := r.Context()
	var field *Field
	err = db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		current := &Field{}
		if id != 0 {
			if current, err = s.field(ctx, tx, id); err != nil {
				return err
			}
		}
		wanted := readField(in, current)
		if err := in.Err(); err != nil {
			return err
		}
		if err := CheckName(ctx, tx, "custom_fields", wanted.Name, id); err != nil {
			return err
		}
		if id != 0 && current.Type != wanted.Type && current.ValuesCount > 0 {
			return httpx.Refuse("type", fmt.Sprintf("Тип поля нельзя изменить: оно заполнено в %d %s",
				current.ValuesCount, scopeTables[current.Scope].records))
		}
		actionTypes, err := json.Marshal(wanted.ActionTypes)
		if err != nil {
			return fmt.Errorf("encode action types: %w", err)
		}
		saved, err := Save(ctx, tx, "custom_fields", id, map[string]any{
			"name": wanted.Name, "name_key": db.Fold(wanted.Name), "type": wanted.Type, "scope": wanted.Scope,
			"is_default": wanted.IsDefault, "action_types": string(actionTypes),
		})
		if err != nil {
			return err
		}
		change := func() error { return syncOptions(ctx, tx, saved, current, wanted) }
		if current.readsAs(wanted) {
			err = change()
		} else {
			err = reindexed(ctx, tx, saved, change)
		}
		if err != nil {
			return err
		}
		field, err = s.field(ctx, tx, saved)
		return err
	})
	if err != nil {
		return err
	}
	return httpx.Data(w, httpx.SavedStatus(id), field)
}

// readField reads what the user wants the field to be. The scope is fixed at creation: the values it already has would
// be left without an owner.
func readField(in *httpx.Input, current *Field) *Field {
	field := &Field{
		Name: in.Line("name", "Название"), IsDefault: in.Bool("is_default", "По умолчанию"),
		Scope: current.Scope, ActionTypes: []string{},
	}
	in.Required("type", "Тип")
	if found := httpx.Enum(in, "type", "Тип", fieldTypes); found != nil {
		field.Type = *found
	}
	if current.ID == 0 {
		in.Required("scope", "Раздел")
		if found := httpx.Enum(in, "scope", "Раздел", fieldScopes); found != nil {
			field.Scope = *found
		}
	}
	rows := in.Objects("options", "Варианты", maxOptions)
	if len(rows) > 0 && field.Type != "" && !slices.Contains(choiceTypes, field.Type) {
		in.Fail("options", "Поле «Варианты» здесь не допускается.")
	}
	for position, row := range rows {
		option := &Option{Label: row.Line("label", "Название варианта"), Position: position}
		if row.Value("id") != nil {
			id, ok := httpx.Whole(row.Value("id"))
			known := slices.ContainsFunc(current.Options, func(o *Option) bool { return o.ID == id })
			repeated := slices.ContainsFunc(field.Options, func(o *Option) bool { return o.ID == id })
			if !ok || !known || repeated {
				row.Fail("id", "Выбранное значение поля «Вариант» не существует.")
			}
			option.ID = id
		}
		field.Options = append(field.Options, option)
	}
	for i, item := range in.List("action_types", "Типы задач", len(ActionTypes)) {
		name, ok := item.(string)
		if !ok || !slices.Contains(ActionTypes, name) || slices.Contains(field.ActionTypes, name) {
			in.Fail(fmt.Sprintf("action_types.%d", i), "Недопустимое значение поля «Типы задач».")
			continue
		}
		field.ActionTypes = append(field.ActionTypes, name)
	}
	if field.Scope != "action" {
		field.ActionTypes = []string{}
	}
	return field
}

// syncOptions writes the options in the order sent; one that is not sent any more leaves the values that chose it.
func syncOptions(ctx context.Context, tx *sql.Tx, fieldID int64, current, wanted *Field) error {
	kept := map[int64]bool{}
	for _, option := range wanted.Options {
		values := map[string]any{"label": option.Label, "position": option.Position}
		if option.ID != 0 {
			kept[option.ID] = true
			if err := db.Update(ctx, tx, "custom_field_options", option.ID, values); err != nil {
				return err
			}
			continue
		}
		values["custom_field_id"] = fieldID
		if _, err := db.Insert(ctx, tx, "custom_field_options", values); err != nil {
			return err
		}
	}
	var gone []int64
	for _, option := range current.Options {
		if !kept[option.ID] {
			gone = append(gone, option.ID)
		}
	}
	if len(gone) == 0 {
		return nil
	}
	list, table := db.Placeholders(len(gone)), scopeTables[wanted.Scope].values
	for _, query := range []string{
		`UPDATE ` + table + ` SET value = 'null'
			WHERE custom_field_id = ? AND json_type(value) = 'integer' AND json_extract(value, '$') IN (` + list + `)`,
		`UPDATE ` + table + ` SET value = coalesce((SELECT nullif(json_group_array(choice.value), '[]')
			FROM json_each(` + table + `.value) AS choice WHERE choice.value NOT IN (` + list + `)), 'null')
			WHERE json_type(value) = 'array' AND custom_field_id = ?`,
		`DELETE FROM custom_field_options WHERE custom_field_id = ? AND id IN (` + list + `)`,
	} {
		args := append([]any{fieldID}, db.Args(gone)...)
		if query[len(query)-1] == '?' {
			args = append(db.Args(gone), fieldID)
		}
		if err := db.Exec(ctx, tx, "remove field options", query, args...); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) deleteField(w http.ResponseWriter, r *http.Request) error {
	id, err := s.itemID(r, "custom_fields")
	if err != nil {
		return err
	}
	ctx := r.Context()
	err = db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		return reindexed(ctx, tx, id, func() error { return db.Delete(ctx, tx, "custom_fields", id) })
	})
	if err != nil {
		return err
	}
	return httpx.NoContent(w)
}

// reindexed runs a change of a field and updates the index of the records that have it: they are searched by its name
// and the labels of its options.
func reindexed(ctx context.Context, tx *sql.Tx, id int64, change func() error) error {
	applications, err := db.IDs(ctx, tx, `SELECT application_id FROM application_field_values WHERE custom_field_id = ?`, id)
	if err != nil {
		return err
	}
	companies, err := db.IDs(ctx, tx, `SELECT company_id FROM company_field_values WHERE custom_field_id = ?`, id)
	if err != nil {
		return err
	}
	if err := change(); err != nil {
		return err
	}
	if err := search.Applications.Sync(ctx, tx, applications...); err != nil {
		return err
	}
	return search.Companies.Sync(ctx, tx, companies...)
}
