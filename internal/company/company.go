// Package company keeps the companies an account applies to.
package company

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/account"
	"github.com/bdumitrua/application-tracker-go/internal/comment"
	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/fields"
	"github.com/bdumitrua/application-tracker-go/internal/httpx"
	"github.com/bdumitrua/application-tracker-go/internal/search"
)

// Contact is a person of a company: a name and any way to reach them.
type Contact struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	Value    *string `json:"value"`
	Position int     `json:"position"`
}

// Summary is what every answer about a company holds.
type Summary struct {
	ID                int64         `json:"id"`
	Name              string        `json:"name"`
	Website           *string       `json:"website"`
	Country           *string       `json:"country"`
	City              *string       `json:"city"`
	ApplicationsCount int           `json:"applications_count"`
	FieldValues       fields.Values `json:"field_values"`
	CommentsCount     int           `json:"comments_count"`
	CreatedAt         string        `json:"created_at"`
	UpdatedAt         string        `json:"updated_at"`
}

// ListItem is a row of the table of companies.
type ListItem struct {
	Summary
	Highlight search.Highlight `json:"highlight"`
}

// Company is a whole company.
type Company struct {
	Summary
	About        *string           `json:"about"`
	Notes        *string           `json:"notes"`
	Contacts     []Contact         `json:"contacts"`
	Comments     []comment.Comment `json:"comments"`
	Applications []Application     `json:"applications"`
}

// Application is an application on the page of its company.
type Application struct {
	ID        int64   `json:"id"`
	JobTitle  string  `json:"job_title"`
	StatusID  int64   `json:"status_id"`
	AppliedAt *string `json:"applied_at"`
	UpdatedAt string  `json:"updated_at"`
}

// Data is what the user fills in. A contact with an id is one the company already has.
type Data struct {
	Name, Website, Country, City, About, Notes *string

	Contacts    []Contact
	FieldValues fields.Values
}

// Service keeps the companies.
type Service struct {
	conn *sql.DB
	now  func() time.Time
}

// New returns the service.
func New(conn *sql.DB, now func() time.Time) *Service { return &Service{conn: conn, now: now} }

const summaryColumns = `companies.id, companies.name, website, country, city,
	(SELECT count(*) FROM applications WHERE company_id = companies.id AND deleted_at IS NULL) AS applications_count,
	(SELECT count(*) FROM comments WHERE company_id = companies.id) AS comments_count, created_at, updated_at`

func (c *Summary) columns() []any {
	return []any{
		&c.ID, &c.Name, &c.Website, &c.Country, &c.City, &c.ApplicationsCount, &c.CommentsCount, &c.CreatedAt, &c.UpdatedAt,
	}
}

// Contacts returns the contacts of a company in their order.
func Contacts(ctx context.Context, conn db.Querier, companyID int64) ([]Contact, error) {
	contacts := []Contact{}
	err := db.Each(ctx, conn, `SELECT id, name, value, position FROM company_contacts WHERE company_id = ?
		ORDER BY position, id`, []any{companyID}, func(rows *sql.Rows) error {
		var one Contact
		err := rows.Scan(&one.ID, &one.Name, &one.Value, &one.Position)
		contacts = append(contacts, one)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("list contacts: %w", err)
	}
	return contacts, nil
}

// Employs tells whether every contact belongs to the company.
func Employs(ctx context.Context, conn db.Querier, companyID int64, contactIDs []int64) (bool, error) {
	var known int
	err := conn.QueryRowContext(ctx, `SELECT count(*) FROM company_contacts
		WHERE company_id = ? AND id IN (SELECT value FROM json_each(?))`, companyID, db.List(contactIDs)).Scan(&known)
	if err != nil {
		return false, fmt.Errorf("look up contacts: %w", err)
	}
	return known == len(contactIDs), nil
}

// find returns a live company of the account.
func (s *Service) find(ctx context.Context, conn db.Querier, id int64) (*Company, error) {
	found := &Company{Applications: []Application{}}
	err := conn.QueryRowContext(ctx, `SELECT about, notes, `+summaryColumns+` FROM companies
		WHERE id = ? AND user_id = ? AND deleted_at IS NULL`, id, account.Current(ctx).ID).
		Scan(append([]any{&found.About, &found.Notes}, found.columns()...)...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, httpx.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find a company: %w", err)
	}
	values, err := fields.Company.Load(ctx, conn, []int64{id})
	if err != nil {
		return nil, err
	}
	found.FieldValues = values.Of(id)
	if found.Contacts, err = Contacts(ctx, conn, id); err != nil {
		return nil, err
	}
	if found.Comments, err = comment.OfCompany.List(ctx, conn, id); err != nil {
		return nil, err
	}
	err = db.Each(ctx, conn, `SELECT id, job_title, status_id, applied_at, updated_at FROM applications
		WHERE company_id = ? AND deleted_at IS NULL ORDER BY updated_at DESC, id DESC`, []any{id}, func(rows *sql.Rows) error {
		var one Application
		err := rows.Scan(&one.ID, &one.JobTitle, &one.StatusID, &one.AppliedAt, &one.UpdatedAt)
		found.Applications = append(found.Applications, one)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("list the applications of a company: %w", err)
	}
	return found, nil
}

// Save updates company id of the account, or adds one when id is 0, and returns its id.
func (s *Service) Save(ctx context.Context, tx *sql.Tx, id int64, data Data) (int64, error) {
	userID, now := account.Current(ctx).ID, db.Time(s.now())
	taken, err := db.Exists(ctx, tx, `SELECT 1 FROM companies WHERE user_id = ? AND name_key = ? AND deleted_at IS NULL AND id <> ?`,
		userID, db.Fold(*data.Name), id)
	if err != nil {
		return 0, err
	}
	if taken {
		return 0, httpx.Refuse("name", "Компания с таким названием уже есть")
	}
	keepsName, err := db.Exists(ctx, tx, `SELECT 1 FROM companies WHERE id = ? AND name = ?`, id, *data.Name)
	if err != nil {
		return 0, err
	}
	columns := map[string]any{
		"name": *data.Name, "name_key": db.Fold(*data.Name), "website": data.Website, "country": data.Country,
		"city": data.City, "about": data.About, "notes": data.Notes, "updated_at": now,
	}
	if id == 0 {
		columns["user_id"], columns["created_at"] = userID, now
		id, err = db.Insert(ctx, tx, "companies", columns)
	} else {
		err = db.Update(ctx, tx, "companies", id, columns)
	}
	if err != nil {
		return 0, err
	}
	if err := saveContacts(ctx, tx, id, data.Contacts); err != nil {
		return 0, err
	}
	if err := fields.Company.Save(ctx, tx, id, data.FieldValues); err != nil {
		return 0, err
	}
	if err := search.Companies.Sync(ctx, tx, id); err != nil || keepsName {
		return id, err
	}
	// Applications are found by the name of their company
	return id, search.Applications.SyncWhere(ctx, tx, `SELECT id FROM applications WHERE company_id = ? AND deleted_at IS NULL`, id)
}

// saveContacts writes the contacts in the order given; the ones left out are deleted, applications lose them too.
func saveContacts(ctx context.Context, tx *sql.Tx, companyID int64, contacts []Contact) error {
	current, err := Contacts(ctx, tx, companyID)
	if err != nil {
		return err
	}
	for _, old := range current {
		if !slices.ContainsFunc(contacts, func(one Contact) bool { return one.ID == old.ID }) {
			if err := db.Delete(ctx, tx, "company_contacts", old.ID); err != nil {
				return err
			}
		}
	}
	for position, one := range contacts {
		columns := map[string]any{"company_id": companyID, "name": one.Name, "value": one.Value, "position": position}
		if one.ID != 0 {
			err = db.Update(ctx, tx, "company_contacts", one.ID, columns)
		} else {
			_, err = db.Insert(ctx, tx, "company_contacts", columns)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) remove(ctx context.Context, tx *sql.Tx, id int64) error {
	var used int
	err := tx.QueryRowContext(ctx, `SELECT count(*) FROM applications WHERE company_id = ? AND deleted_at IS NULL`, id).Scan(&used)
	if err != nil {
		return fmt.Errorf("count the applications of a company: %w", err)
	}
	if used > 0 {
		return httpx.Refuse("company", fmt.Sprintf("У компании %d %s — сначала удалите их", used,
			httpx.Plural(used, "отклик", "отклика", "откликов")))
	}
	if err := db.Update(ctx, tx, "companies", id, map[string]any{"deleted_at": db.Time(s.now())}); err != nil {
		return err
	}
	return search.Companies.Sync(ctx, tx, id)
}
