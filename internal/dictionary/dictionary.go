// Package dictionary holds the lists an account sets up for itself: stages, sources and custom fields.
package dictionary

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	"github.com/bdumitrua/application-tracker-go/internal/account"
	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/httpx"
)

// Service keeps the dictionaries.
type Service struct {
	conn *sql.DB
	// resumes lists the resumes of the signed-in account, which the interface gets with the dictionaries.
	resumes func(ctx context.Context) (any, error)
}

// New returns the service.
func New(conn *sql.DB, resumes func(ctx context.Context) (any, error)) *Service {
	return &Service{conn: conn, resumes: resumes}
}

// Routes mounts the API of the dictionaries.
func (s *Service) Routes(handle func(pattern string, handler httpx.Handler)) {
	handle("POST /stages", s.saveStage)
	handle("PUT /stages/{id}", s.saveStage)
	handle("DELETE /stages/{id}", s.deleteStage)
	handle("PUT /stages/reorder", s.reorder("statuses"))
	handle("POST /sources", s.saveSource)
	handle("PUT /sources/{id}", s.saveSource)
	handle("DELETE /sources/{id}", s.deleteSource)
	handle("PUT /sources/reorder", s.reorder("sources"))
	handle("POST /custom-fields", s.saveField)
	handle("PUT /custom-fields/{id}", s.saveField)
	handle("DELETE /custom-fields/{id}", s.deleteField)
	handle("PUT /custom-fields/reorder", s.reorder("custom_fields"))
	handle("PUT /resumes/reorder", s.reorder("resumes"))
	handle("GET /dictionaries", s.all)
}

func (s *Service) all(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	args := []any{account.Current(ctx).ID}
	stages, sources := []Stage{}, []Source{}
	err := db.Each(ctx, s.conn, stageQuery+` ORDER BY position, id`, args, func(rows *sql.Rows) error {
		var stage Stage
		err := rows.Scan(stage.columns()...)
		stages = append(stages, stage)
		return err
	})
	if err != nil {
		return fmt.Errorf("list stages: %w", err)
	}
	err = db.Each(ctx, s.conn, sourceQuery+` ORDER BY position, id`, args, func(rows *sql.Rows) error {
		var source Source
		err := rows.Scan(source.columns()...)
		sources = append(sources, source)
		return err
	})
	if err != nil {
		return fmt.Errorf("list sources: %w", err)
	}
	fields, err := s.fields(ctx, s.conn)
	if err != nil {
		return err
	}
	resumes, err := s.resumes(ctx)
	if err != nil {
		return err
	}
	return httpx.OK(w, map[string]any{
		"statuses": stages, "sources": sources, "resumes": resumes, "custom_fields": fields,
	})
}

// reorder writes positions 0..n-1 to the listed rows of table and leaves the others as they are.
func (s *Service) reorder(table string) httpx.Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		in, err := httpx.Body(w, r)
		if err != nil {
			return err
		}
		in.Required("ids", "Список")
		ids := in.IDs("ids", "Список")
		if err := in.Err(); err != nil {
			return err
		}
		ctx := r.Context()
		err = db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
			for position, id := range ids {
				err := s.owns(ctx, tx, table, id)
				if errors.Is(err, httpx.ErrNotFound) {
					// Deleted in another tab, or not this account's
					continue
				}
				if err != nil {
					return err
				}
				if err := db.Update(ctx, tx, table, id, map[string]any{"position": position}); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			return err
		}
		return httpx.NoContent(w)
	}
}

// itemID reads the id of an update, or 0 for a new row, and checks that the row belongs to the account.
func (s *Service) itemID(r *http.Request, table string) (int64, error) {
	if r.PathValue("id") == "" {
		return 0, nil
	}
	id, err := httpx.ID(r, "id")
	if err != nil {
		return 0, err
	}
	return id, s.owns(r.Context(), s.conn, table, id)
}

func (s *Service) owns(ctx context.Context, conn db.Querier, table string, id int64) error {
	var found int
	err := conn.QueryRowContext(ctx, `SELECT count(*) FROM `+table+` WHERE id = ? AND user_id = ?`,
		id, account.Current(ctx).ID).Scan(&found)
	if err != nil {
		return fmt.Errorf("look up a row of %s: %w", table, err)
	}
	if found == 0 {
		return httpx.ErrNotFound
	}
	return nil
}

// CheckName refuses a name another row of the account has, whatever its case.
func CheckName(ctx context.Context, tx *sql.Tx, table, name string, id int64) error {
	var taken int
	err := tx.QueryRowContext(ctx, `SELECT count(*) FROM `+table+` WHERE user_id = ? AND name_key = ? AND id <> ?`,
		account.Current(ctx).ID, db.Fold(name), id).Scan(&taken)
	if err != nil {
		return fmt.Errorf("look up a name in %s: %w", table, err)
	}
	if taken > 0 {
		return httpx.Refuse("name", "Такое значение поля «Название» уже существует.")
	}
	return nil
}

// nextPosition is the end of the account's list.
func nextPosition(ctx context.Context, tx *sql.Tx, table string) (int, error) {
	var position int
	err := tx.QueryRowContext(ctx, `SELECT coalesce(max(position) + 1, 0) FROM `+table+` WHERE user_id = ?`,
		account.Current(ctx).ID).Scan(&position)
	if err != nil {
		return 0, fmt.Errorf("find the end of %s: %w", table, err)
	}
	return position, nil
}
