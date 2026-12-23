// Package comment keeps the timelines of applications and companies.
package comment

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/account"
	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/httpx"
	"github.com/bdumitrua/application-tracker-go/internal/search"
)

// Comment is an entry of a timeline: a text of the user ("comment") or a change of the stage ("status_change").
type Comment struct {
	ID        int64           `json:"id"`
	Type      string          `json:"type"`
	Body      *string         `json:"body"`
	Meta      json.RawMessage `json:"meta"`
	CreatedAt string          `json:"created_at"`
	UpdatedAt string          `json:"updated_at"`
}

// Owner is a kind of records with a timeline.
type Owner struct {
	table, column string
	index         *search.Kind
}

// The records that have comments.
var (
	OfApplication = Owner{"applications", "application_id", search.Applications}
	OfCompany     = Owner{"companies", "company_id", search.Companies}
)

// Service keeps the comments.
type Service struct {
	conn *sql.DB
	now  func() time.Time
}

// New returns the service.
func New(conn *sql.DB, now func() time.Time) *Service { return &Service{conn: conn, now: now} }

// Routes mounts the API of comments.
func (s *Service) Routes(handle func(pattern string, handler httpx.Handler)) {
	handle("POST /applications/{id}/comments", s.add(OfApplication))
	handle("POST /companies/{id}/comments", s.add(OfCompany))
	handle("PUT /comments/{id}", s.update)
	handle("DELETE /comments/{id}", s.delete)
}

// List returns the timeline of a record, newest first.
func (o Owner) List(ctx context.Context, conn db.Querier, id int64) ([]Comment, error) {
	comments := []Comment{}
	query := `SELECT id, type, body, meta, created_at, updated_at FROM comments WHERE ` + o.column + ` = ? ORDER BY id DESC`
	err := db.Each(ctx, conn, query, []any{id}, func(rows *sql.Rows) error {
		var one Comment
		err := rows.Scan(&one.ID, &one.Type, &one.Body, (*[]byte)(&one.Meta), &one.CreatedAt, &one.UpdatedAt)
		comments = append(comments, one)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("list comments: %w", err)
	}
	return comments, nil
}

// StageChanged adds the entry about an application moved from one stage to another.
func StageChanged(ctx context.Context, tx *sql.Tx, now time.Time, applicationID, from, to int64) error {
	meta := struct {
		From     int64   `json:"from_status_id"`
		To       int64   `json:"to_status_id"`
		FromName *string `json:"from_name"`
		ToName   *string `json:"to_name"`
	}{From: from, To: to}
	err := tx.QueryRowContext(ctx, `SELECT (SELECT name FROM statuses WHERE id = ?), (SELECT name FROM statuses WHERE id = ?)`,
		from, to).Scan(&meta.FromName, &meta.ToName)
	if err != nil {
		return fmt.Errorf("read the names of stages: %w", err)
	}
	encoded, err := json.Marshal(meta)
	if err != nil {
		return fmt.Errorf("encode a stage change: %w", err)
	}
	_, err = db.Insert(ctx, tx, "comments", map[string]any{
		"user_id": account.Current(ctx).ID, "application_id": applicationID, "type": "status_change",
		"meta": string(encoded), "created_at": db.Time(now), "updated_at": db.Time(now),
	})
	return err
}

func readBody(w http.ResponseWriter, r *http.Request) (string, error) {
	in, err := httpx.Body(w, r)
	if err != nil {
		return "", err
	}
	in.Required("body", "Текст")
	text := in.Text("body", "Текст", httpx.MaxText)
	if err := in.Err(); err != nil {
		return "", err
	}
	return *text, nil
}

func (s *Service) add(owner Owner) httpx.Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		ownerID, err := httpx.ID(r, "id")
		if err != nil {
			return err
		}
		body, err := readBody(w, r)
		if err != nil {
			return err
		}
		ctx, userID, now := r.Context(), account.Current(r.Context()).ID, db.Time(s.now())
		added := Comment{Type: "comment", Body: &body, CreatedAt: now, UpdatedAt: now}
		err = db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
			live := `SELECT 1 FROM ` + owner.table + ` WHERE id = ? AND user_id = ? AND deleted_at IS NULL`
			if err := httpx.Found(db.Exists(ctx, tx, live, ownerID, userID)); err != nil {
				return err
			}
			added.ID, err = db.Insert(ctx, tx, "comments", map[string]any{
				"user_id": userID, owner.column: ownerID, "type": added.Type, "body": body, "created_at": now, "updated_at": now,
			})
			if err != nil {
				return err
			}
			return owner.index.Sync(ctx, tx, ownerID)
		})
		if err != nil {
			return err
		}
		return httpx.Created(w, added)
	}
}

// change runs work over a comment the user wrote and may change, then updates the index of its record.
func (s *Service) change(r *http.Request, work func(ctx context.Context, tx *sql.Tx, comment *Comment) error) error {
	id, err := httpx.ID(r, "id")
	if err != nil {
		return err
	}
	ctx := r.Context()
	return db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		one := &Comment{ID: id}
		var applicationID, companyID *int64
		err := tx.QueryRowContext(ctx, `SELECT type, body, created_at, application_id, company_id FROM comments
			WHERE id = ? AND user_id = ?
			AND (application_id IN (SELECT id FROM applications WHERE deleted_at IS NULL)
				OR company_id IN (SELECT id FROM companies WHERE deleted_at IS NULL))`, id, account.Current(ctx).ID).
			Scan(&one.Type, &one.Body, &one.CreatedAt, &applicationID, &companyID)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return httpx.ErrNotFound
		case err != nil:
			return fmt.Errorf("find a comment: %w", err)
		case one.Type != "comment":
			return httpx.Refuse("comment", "Системную запись нельзя изменить или удалить")
		}
		if err := work(ctx, tx, one); err != nil {
			return err
		}
		if applicationID != nil {
			return search.Applications.Sync(ctx, tx, *applicationID)
		}
		return search.Companies.Sync(ctx, tx, *companyID)
	})
}

func (s *Service) update(w http.ResponseWriter, r *http.Request) error {
	body, err := readBody(w, r)
	if err != nil {
		return err
	}
	var changed *Comment
	err = s.change(r, func(ctx context.Context, tx *sql.Tx, one *Comment) error {
		one.Body, one.UpdatedAt = &body, db.Time(s.now())
		changed = one
		return db.Update(ctx, tx, "comments", one.ID, map[string]any{"body": body, "updated_at": one.UpdatedAt})
	})
	if err != nil {
		return err
	}
	return httpx.OK(w, changed)
}

func (s *Service) delete(w http.ResponseWriter, r *http.Request) error {
	err := s.change(r, func(ctx context.Context, tx *sql.Tx, one *Comment) error {
		return db.Delete(ctx, tx, "comments", one.ID)
	})
	if err != nil {
		return err
	}
	return httpx.NoContent(w)
}
