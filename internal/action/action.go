// Package action keeps the dated actions of a job search, their series and reminders.
package action

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/account"
	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/fields"
	"github.com/bdumitrua/application-tracker-go/internal/files"
	"github.com/bdumitrua/application-tracker-go/internal/httpx"
	"github.com/bdumitrua/application-tracker-go/internal/settings"
)

// Application is the application an action belongs to.
type Application struct {
	ID       int64  `json:"id"`
	JobTitle string `json:"job_title"`
}

// Company is the company an action belongs to.
type Company struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// Action is one action, or one instance of a series.
type Action struct {
	ID              int64          `json:"id"`
	Type            string         `json:"type"`
	Title           string         `json:"title"`
	Progress        string         `json:"progress"`
	Date            *string        `json:"date"`
	Time            *string        `json:"time"`
	DurationMinutes *int64         `json:"duration_minutes"`
	Details         map[string]any `json:"details"`
	Notes           *string        `json:"notes"`
	Recurrence      *Rule          `json:"recurrence"`
	Application     *Application   `json:"application"`
	Company         *Company       `json:"company"`
	ContactIDs      []int64        `json:"contact_ids"`
	Reminders       []Reminder     `json:"reminders"`
	FieldValues     fields.Values  `json:"field_values"`
	Files           []files.File   `json:"files"`
	CompletedAt     *string        `json:"completed_at"`
	CreatedAt       string         `json:"created_at"`
	UpdatedAt       string         `json:"updated_at"`

	monthDay      int
	isNextCreated bool
}

// Projected is a date on which a later instance of a series would be.
type Projected struct {
	ActionID        int64   `json:"action_id"`
	CompanyID       *int64  `json:"company_id"`
	Date            string  `json:"date"`
	Time            *string `json:"time"`
	DurationMinutes *int64  `json:"duration_minutes"`
	Type            string  `json:"type"`
	Title           string  `json:"title"`
}

// Service keeps the actions.
type Service struct {
	conn      *sql.DB
	now       func() time.Time
	store     *files.Store
	notifier  settings.Notifier
	publicURL string
}

// New returns the service; notifier is nil without a bot, publicURL is what reminders link to.
func New(conn *sql.DB, now func() time.Time, store *files.Store, notifier settings.Notifier, publicURL string) *Service {
	return &Service{conn: conn, now: now, store: store, notifier: notifier, publicURL: publicURL}
}

const (
	open = `actions.progress IN ('planned', 'in_progress')`
	// visible leaves out the actions of a deleted application or company.
	visible = `NOT EXISTS (SELECT 1 FROM applications WHERE id = actions.application_id AND deleted_at IS NOT NULL)
		AND NOT EXISTS (SELECT 1 FROM companies WHERE id = actions.company_id AND deleted_at IS NOT NULL)`
)

// load returns the visible actions of an account that fit a condition: by date with the undated last, all-day first.
func load(ctx context.Context, conn db.Querier, userID int64, condition string, args []any) ([]*Action, error) {
	found, byID, ids := []*Action{}, map[int64]*Action{}, []int64{}
	query := `SELECT actions.id, type, title, progress, date, time, duration_minutes, details, actions.notes, recurrence,
			application_id, job_title, actions.company_id, companies.name, completed_at, actions.created_at, actions.updated_at,
			is_next_created
		FROM actions LEFT JOIN applications ON applications.id = application_id LEFT JOIN companies ON companies.id = actions.company_id
		WHERE actions.user_id = ? AND ` + visible + ` AND ` + condition + ` ORDER BY date IS NULL, date, time, actions.id`
	err := db.Each(ctx, conn, query, append([]any{userID}, args...), func(rows *sql.Rows) error {
		one := &Action{ContactIDs: []int64{}, Reminders: []Reminder{}, Files: []files.File{}}
		var details, recurrence []byte
		var applicationID, companyID *int64
		var jobTitle, companyName *string
		if err := rows.Scan(&one.ID, &one.Type, &one.Title, &one.Progress, &one.Date, &one.Time, &one.DurationMinutes, &details,
			&one.Notes, &recurrence, &applicationID, &jobTitle, &companyID, &companyName, &one.CompletedAt, &one.CreatedAt,
			&one.UpdatedAt, &one.isNextCreated); err != nil {
			return err
		}
		if applicationID != nil {
			one.Application = &Application{*applicationID, *jobTitle}
		}
		if companyID != nil {
			one.Company = &Company{*companyID, *companyName}
		}
		if recurrence != nil {
			if err := json.Unmarshal(recurrence, &one.Recurrence); err != nil {
				return err
			}
			one.monthDay, one.Recurrence.MonthDay = one.Recurrence.MonthDay, 0
		}
		found, byID[one.ID], ids = append(found, one), one, append(ids, one.ID)
		return json.Unmarshal(details, &one.Details)
	})
	if err != nil {
		return nil, fmt.Errorf("list actions: %w", err)
	}
	return found, attach(ctx, conn, byID, db.List(ids), ids)
}

// attach fills what actions have many of.
func attach(ctx context.Context, conn db.Querier, actions map[int64]*Action, list string, ids []int64) error {
	var id int64
	err := db.Each(ctx, conn, `SELECT action_id, company_contact_id FROM action_contacts
		JOIN company_contacts ON company_contacts.id = company_contact_id
		WHERE action_id IN (SELECT value FROM json_each(?)) ORDER BY position, id`, []any{list}, func(rows *sql.Rows) error {
		var contactID int64
		if err := rows.Scan(&id, &contactID); err != nil {
			return err
		}
		actions[id].ContactIDs = append(actions[id].ContactIDs, contactID)
		return nil
	})
	if err != nil {
		return fmt.Errorf("list the contacts of actions: %w", err)
	}
	err = db.Each(ctx, conn, `SELECT action_id, id, offset_minutes, fire_at_local, sent_at FROM action_reminders
		WHERE action_id IN (SELECT value FROM json_each(?)) ORDER BY id`, []any{list}, func(rows *sql.Rows) error {
		var one Reminder
		if err := rows.Scan(&id, &one.ID, &one.OffsetMinutes, &one.At, &one.SentAt); err != nil {
			return err
		}
		actions[id].Reminders = append(actions[id].Reminders, one)
		return nil
	})
	if err != nil {
		return fmt.Errorf("list the reminders of actions: %w", err)
	}
	err = db.Each(ctx, conn, `SELECT action_id, id, name, size FROM action_files
		WHERE action_id IN (SELECT value FROM json_each(?)) ORDER BY id`, []any{list}, func(rows *sql.Rows) error {
		var one files.File
		if err := rows.Scan(&id, &one.ID, &one.Name, &one.Size); err != nil {
			return err
		}
		actions[id].Files = append(actions[id].Files, one)
		return nil
	})
	if err != nil {
		return fmt.Errorf("list the files of actions: %w", err)
	}
	values, err := fields.Action.Load(ctx, conn, ids)
	for id, one := range actions {
		one.FieldValues = values.Of(id)
	}
	return err
}

func find(ctx context.Context, conn db.Querier, id int64) (*Action, error) {
	found, err := load(ctx, conn, account.Current(ctx).ID, `actions.id = ?`, []any{id})
	if err != nil {
		return nil, err
	}
	if len(found) == 0 {
		return nil, httpx.ErrNotFound
	}
	return found[0], nil
}

// create adds an action with everything it has and returns its id.
func (s *Service) create(ctx context.Context, tx *sql.Tx, data *input) (int64, error) {
	now := db.Time(s.now())
	data.columns["user_id"], data.columns["created_at"], data.columns["updated_at"] = account.Current(ctx).ID, now, now
	id, err := db.Insert(ctx, tx, "actions", data.columns)
	if err != nil {
		return 0, err
	}
	return id, s.saveRelations(ctx, tx, id, data)
}

func (s *Service) saveRelations(ctx context.Context, tx *sql.Tx, id int64, data *input) error {
	if err := db.Exec(ctx, tx, "clear the contacts of an action", `DELETE FROM action_contacts WHERE action_id = ?`, id); err != nil {
		return err
	}
	for _, contactID := range data.contactIDs {
		if err := db.Exec(ctx, tx, "link a contact", `INSERT INTO action_contacts (action_id, company_contact_id) VALUES (?, ?)`,
			id, contactID); err != nil {
			return err
		}
	}
	if err := fields.Action.Save(ctx, tx, id, data.fieldValues); err != nil {
		return err
	}
	owner, err := settings.Load(ctx, tx, account.Current(ctx).ID)
	if err != nil {
		return err
	}
	return s.syncReminders(ctx, tx, id, data.date, data.clock, data.reminders, scheduleOf(owner))
}

// setProgress changes the progress. Closing an instance of a series adds the next one, once: its id is returned, or 0.
func (s *Service) setProgress(ctx context.Context, tx *sql.Tx, current *Action, progress string) (int64, error) {
	if current.Progress == progress {
		return 0, nil
	}
	now := db.Time(s.now())
	columns := map[string]any{"progress": progress, "completed_at": nil, "updated_at": now}
	if progress == "done" {
		columns["completed_at"] = now
	}
	if err := db.Update(ctx, tx, "actions", current.ID, columns); err != nil {
		return 0, err
	}
	closes := progress == "done" || progress == "cancelled"
	if !closes || current.Recurrence == nil || current.Date == nil || current.isNextCreated {
		return 0, nil
	}
	nextID, err := s.createNext(ctx, tx, current)
	if err != nil || nextID == 0 {
		return 0, err
	}
	return nextID, db.Update(ctx, tx, "actions", current.ID, map[string]any{"is_next_created": true})
}

// createNext adds the instance after a closed one and returns its id, or 0 when the series is over. Its notes, outcome, files and exact-time reminders stay with the
// closed one.
func (s *Service) createNext(ctx context.Context, tx *sql.Tx, closed *Action) (int64, error) {
	owner, err := settings.Load(ctx, tx, account.Current(ctx).ID)
	if err != nil {
		return 0, err
	}
	rule := *closed.Recurrence
	rule.MonthDay = closed.monthDay
	from, _ := time.Parse(time.DateOnly, *closed.Date)
	date, more := rule.next(from, owner.Today(s.now()))
	if !more {
		return 0, nil
	}
	rule.Occurrence++
	next := &input{contactIDs: closed.ContactIDs, fieldValues: closed.FieldValues, clock: closed.Time}
	text := date.Format(time.DateOnly)
	next.date = &text
	for _, one := range closed.Reminders {
		if one.OffsetMinutes != nil {
			next.reminders = append(next.reminders, Reminder{OffsetMinutes: one.OffsetMinutes})
		}
	}
	details := map[string]any{}
	for key, value := range closed.Details {
		details[key] = value
		if key == "outcome" || key == "rating" {
			details[key] = nil
		}
	}
	next.columns = map[string]any{
		"type": closed.Type, "title": closed.Title, "date": text, "time": closed.Time, "duration_minutes": closed.DurationMinutes,
		"details": encode(details), "recurrence": encode(rule),
	}
	if closed.Application != nil {
		next.columns["application_id"] = closed.Application.ID
	}
	if closed.Company != nil {
		next.columns["company_id"] = closed.Company.ID
	}
	return s.create(ctx, tx, next)
}

// encode writes a value made of plain fields as JSON; such a value always has one.
func encode(value any) string {
	encoded, err := json.Marshal(value)
	if err != nil {
		panic(fmt.Sprintf("encode %T: %v", value, err))
	}
	return string(encoded)
}
