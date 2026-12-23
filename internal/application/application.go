// Package application keeps the job applications: the board, the table and the page of one.
package application

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/account"
	"github.com/bdumitrua/application-tracker-go/internal/comment"
	"github.com/bdumitrua/application-tracker-go/internal/company"
	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/fields"
	"github.com/bdumitrua/application-tracker-go/internal/httpx"
	"github.com/bdumitrua/application-tracker-go/internal/search"
)

// Employer is the company of an application; only a whole application has its contacts.
type Employer struct {
	ID       int64             `json:"id"`
	Name     string            `json:"name"`
	Website  *string           `json:"website"`
	Country  *string           `json:"country"`
	City     *string           `json:"city"`
	Contacts []company.Contact `json:"contacts,omitzero"`
}

// SentResume is the version of a resume an application was sent with.
type SentResume struct {
	ID               int64  `json:"id"`
	VersionID        int64  `json:"version_id"`
	VersionNumber    int    `json:"version_number"`
	VersionCreatedAt string `json:"version_created_at"`
}

// Summary is what every answer about an application holds.
type Summary struct {
	ID             int64         `json:"id"`
	CompanyID      int64         `json:"company_id"`
	Company        Employer      `json:"company"`
	ContactIDs     []int64       `json:"contact_ids"`
	JobTitle       string        `json:"job_title"`
	VacancyURL     *string       `json:"vacancy_url"`
	StatusID       int64         `json:"status_id"`
	Position       int           `json:"position"`
	SourceID       *int64        `json:"source_id"`
	WorkFormat     *string       `json:"work_format"`
	SalaryFrom     *int64        `json:"salary_from"`
	SalaryTo       *int64        `json:"salary_to"`
	SalaryCurrency *string       `json:"salary_currency"`
	AppliedAt      *string       `json:"applied_at"`
	ResumeIDs      []int64       `json:"resume_ids"`
	Resumes        []SentResume  `json:"resumes"`
	FieldValues    fields.Values `json:"field_values"`
	CommentsCount  int           `json:"comments_count"`
	CreatedAt      string        `json:"created_at"`
	UpdatedAt      string        `json:"updated_at"`
}

// NextAction is the nearest open action of an application that has a date.
type NextAction struct {
	ID   int64   `json:"id"`
	Type string  `json:"type"`
	Date string  `json:"date"`
	Time *string `json:"time"`
}

// ListItem is a card of the board and a row of the table.
type ListItem struct {
	Summary
	Highlight  search.Highlight `json:"highlight"`
	NextAction *NextAction      `json:"next_action"`
}

// Application is a whole application.
type Application struct {
	Summary
	Description *string           `json:"description"`
	Notes       *string           `json:"notes"`
	Comments    []comment.Comment `json:"comments"`
}

// Service keeps the applications.
type Service struct {
	conn      *sql.DB
	now       func() time.Time
	companies *company.Service
}

// New returns the service.
func New(conn *sql.DB, now func() time.Time, companies *company.Service) *Service {
	return &Service{conn: conn, now: now, companies: companies}
}

// load returns the live applications of the account that fit conditions, in the given order.
func load(ctx context.Context, conn db.Querier, conditions, order string, args []any) ([]*ListItem, error) {
	query := `SELECT applications.id, company_id, companies.name, website, country, city, job_title, vacancy_url, status_id,
			applications.position, source_id, work_format, salary_from, salary_to, salary_currency, applied_at,
			(SELECT count(*) FROM comments WHERE application_id = applications.id),
			applications.created_at, applications.updated_at
		FROM applications JOIN companies ON companies.id = company_id JOIN statuses ON statuses.id = status_id
		WHERE applications.user_id = ? AND applications.deleted_at IS NULL ` + conditions + ` ORDER BY ` + order
	found, byID, ids := []*ListItem{}, map[int64]*ListItem{}, []int64{}
	err := db.Each(ctx, conn, query, append([]any{account.Current(ctx).ID}, args...), func(rows *sql.Rows) error {
		one := &ListItem{Summary: Summary{ContactIDs: []int64{}, ResumeIDs: []int64{}, Resumes: []SentResume{}}}
		err := rows.Scan(&one.ID, &one.CompanyID, &one.Company.Name, &one.Company.Website, &one.Company.Country,
			&one.Company.City, &one.JobTitle, &one.VacancyURL, &one.StatusID, &one.Position, &one.SourceID, &one.WorkFormat,
			&one.SalaryFrom, &one.SalaryTo, &one.SalaryCurrency, &one.AppliedAt, &one.CommentsCount, &one.CreatedAt,
			&one.UpdatedAt)
		one.Company.ID = one.CompanyID
		found, byID[one.ID], ids = append(found, one), one, append(ids, one.ID)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("list applications: %w", err)
	}
	return found, attach(ctx, conn, byID, ids)
}

// attach fills what applications have many of.
func attach(ctx context.Context, conn db.Querier, applications map[int64]*ListItem, ids []int64) error {
	args := []any{db.List(ids)}
	err := db.Each(ctx, conn, `SELECT application_id, company_contact_id FROM application_contacts
		JOIN company_contacts ON company_contacts.id = company_contact_id
		WHERE application_id IN (SELECT value FROM json_each(?)) ORDER BY position, id`, args, func(rows *sql.Rows) error {
		var id, contactID int64
		if err := rows.Scan(&id, &contactID); err != nil {
			return err
		}
		applications[id].ContactIDs = append(applications[id].ContactIDs, contactID)
		return nil
	})
	if err != nil {
		return fmt.Errorf("list the contacts of applications: %w", err)
	}
	err = db.Each(ctx, conn, `SELECT application_id, resumes.id, resume_versions.id, number, created_at
		FROM application_resumes JOIN resumes ON resumes.id = application_resumes.resume_id
		JOIN resume_versions ON resume_versions.id = resume_version_id
		WHERE application_id IN (SELECT value FROM json_each(?)) ORDER BY position, resumes.id`, args, func(rows *sql.Rows) error {
		var id int64
		var sent SentResume
		if err := rows.Scan(&id, &sent.ID, &sent.VersionID, &sent.VersionNumber, &sent.VersionCreatedAt); err != nil {
			return err
		}
		one := applications[id]
		one.ResumeIDs, one.Resumes = append(one.ResumeIDs, sent.ID), append(one.Resumes, sent)
		return nil
	})
	if err != nil {
		return fmt.Errorf("list the resumes of applications: %w", err)
	}
	// SQLite puts a missing time first, so an all-day action comes before the others of its day
	err = db.Each(ctx, conn, `SELECT application_id, id, type, date, time FROM (
			SELECT *, row_number() OVER (PARTITION BY application_id ORDER BY date, time, id) AS place FROM actions
			WHERE application_id IN (SELECT value FROM json_each(?))
			AND progress IN ('planned', 'in_progress') AND date IS NOT NULL
		) WHERE place = 1`, args, func(rows *sql.Rows) error {
		var id int64
		next := &NextAction{}
		if err := rows.Scan(&id, &next.ID, &next.Type, &next.Date, &next.Time); err != nil {
			return err
		}
		applications[id].NextAction = next
		return nil
	})
	if err != nil {
		return fmt.Errorf("list the next actions of applications: %w", err)
	}
	values, err := fields.Application.Load(ctx, conn, ids)
	for id, one := range applications {
		one.FieldValues = values.Of(id)
	}
	return err
}

// item returns one live application of the account as the lists show it.
func item(ctx context.Context, conn db.Querier, id int64) (*ListItem, error) {
	found, err := load(ctx, conn, `AND applications.id = ?`, `applications.id`, []any{id})
	if err != nil {
		return nil, err
	}
	if len(found) == 0 {
		return nil, httpx.ErrNotFound
	}
	return found[0], nil
}

// find returns one live application of the account as a whole.
func find(ctx context.Context, conn db.Querier, id int64) (*Application, error) {
	listed, err := item(ctx, conn, id)
	if err != nil {
		return nil, err
	}
	found := &Application{Summary: listed.Summary}
	if err := conn.QueryRowContext(ctx, `SELECT description, notes FROM applications WHERE id = ?`, id).
		Scan(&found.Description, &found.Notes); err != nil {
		return nil, fmt.Errorf("read the texts of an application: %w", err)
	}
	if found.Company.Contacts, err = company.Contacts(ctx, conn, found.CompanyID); err != nil {
		return nil, err
	}
	found.Comments, err = comment.OfApplication.List(ctx, conn, id)
	return found, err
}
