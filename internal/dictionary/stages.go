package dictionary

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"

	"github.com/bdumitrua/application-tracker-go/internal/account"
	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/httpx"
	"github.com/bdumitrua/application-tracker-go/internal/search"
)

var colors = []string{"slate", "blue", "violet", "amber", "emerald", "rose", "cyan", "orange"}

// Stage is a column of the board; the API calls it a status everywhere but in addresses.
type Stage struct {
	ID                int64  `json:"id"`
	Name              string `json:"name"`
	Color             string `json:"color"`
	Position          int    `json:"position"`
	ApplicationsCount int    `json:"applications_count"`
}

// Source is where an application was found.
type Source struct {
	ID                int64  `json:"id"`
	Name              string `json:"name"`
	Position          int    `json:"position"`
	ApplicationsCount int    `json:"applications_count"`
}

const stageQuery = `SELECT id, name, color, position,
	(SELECT count(*) FROM applications WHERE status_id = statuses.id AND deleted_at IS NULL)
	FROM statuses WHERE user_id = ?`

const sourceQuery = `SELECT id, name, position,
	(SELECT count(*) FROM applications WHERE source_id = sources.id AND deleted_at IS NULL)
	FROM sources WHERE user_id = ?`

// withSource finds the applications that are searched by the name of a source.
const withSource = `SELECT id FROM applications WHERE source_id = ?`

func (stage *Stage) columns() []any {
	return []any{&stage.ID, &stage.Name, &stage.Color, &stage.Position, &stage.ApplicationsCount}
}

func (source *Source) columns() []any {
	return []any{&source.ID, &source.Name, &source.Position, &source.ApplicationsCount}
}

func (s *Service) saveStage(w http.ResponseWriter, r *http.Request) error {
	id, err := s.itemID(r, "statuses")
	if err != nil {
		return err
	}
	in, err := httpx.Body(w, r)
	if err != nil {
		return err
	}
	name := in.Line("name", "Название")
	in.Required("color", "Цвет")
	color := httpx.Enum(in, "color", "Цвет", colors)
	if err := in.Err(); err != nil {
		return err
	}
	ctx, userID := r.Context(), account.Current(r.Context()).ID
	var stage Stage
	err = db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		if err := CheckName(ctx, tx, "statuses", name, id); err != nil {
			return err
		}
		saved, err := Save(ctx, tx, "statuses", id, map[string]any{"name": name, "name_key": db.Fold(name), "color": *color})
		if err != nil {
			return err
		}
		return tx.QueryRowContext(ctx, stageQuery+` AND id = ?`, userID, saved).Scan(stage.columns()...)
	})
	if err != nil {
		return err
	}
	return httpx.Data(w, httpx.SavedStatus(id), stage)
}

func (s *Service) deleteStage(w http.ResponseWriter, r *http.Request) error {
	id, err := s.itemID(r, "statuses")
	if err != nil {
		return err
	}
	ctx, userID := r.Context(), account.Current(r.Context()).ID
	err = db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		var all, used int
		err := tx.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM statuses WHERE user_id = ?),
			(SELECT count(*) FROM applications WHERE status_id = ? AND deleted_at IS NULL)`, userID, id).Scan(&all, &used)
		switch {
		case err != nil:
			return fmt.Errorf("count stages: %w", err)
		case all <= 1:
			return httpx.Refuse("status", "Нельзя удалить последний статус")
		case used > 0:
			return httpx.Refuse("status", "Сначала перенесите отклики из этого статуса")
		}
		return db.Delete(ctx, tx, "statuses", id)
	})
	if err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (s *Service) saveSource(w http.ResponseWriter, r *http.Request) error {
	id, err := s.itemID(r, "sources")
	if err != nil {
		return err
	}
	in, err := httpx.Body(w, r)
	if err != nil {
		return err
	}
	name := in.Line("name", "Название")
	if err := in.Err(); err != nil {
		return err
	}
	ctx, userID := r.Context(), account.Current(r.Context()).ID
	var source Source
	err = db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		if err := CheckName(ctx, tx, "sources", name, id); err != nil {
			return err
		}
		keepsName, err := db.Exists(ctx, tx, `SELECT 1 FROM sources WHERE id = ? AND name = ?`, id, name)
		if err != nil {
			return err
		}
		saved, err := Save(ctx, tx, "sources", id, map[string]any{"name": name, "name_key": db.Fold(name)})
		if err != nil {
			return err
		}
		if !keepsName {
			if err := search.Applications.SyncWhere(ctx, tx, withSource, saved); err != nil {
				return err
			}
		}
		return tx.QueryRowContext(ctx, sourceQuery+` AND id = ?`, userID, saved).Scan(source.columns()...)
	})
	if err != nil {
		return err
	}
	return httpx.Data(w, httpx.SavedStatus(id), source)
}

// deleteSource leaves its applications without a source.
func (s *Service) deleteSource(w http.ResponseWriter, r *http.Request) error {
	id, err := s.itemID(r, "sources")
	if err != nil {
		return err
	}
	ctx := r.Context()
	err = db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		used, err := db.IDs(ctx, tx, withSource, id)
		if err != nil {
			return err
		}
		if err := db.Delete(ctx, tx, "sources", id); err != nil {
			return err
		}
		return search.Applications.Sync(ctx, tx, used...)
	})
	if err != nil {
		return err
	}
	return httpx.NoContent(w)
}

// Save updates row id of the account, or adds a row at the end of the list when id is 0, and returns its id.
func Save(ctx context.Context, tx *sql.Tx, table string, id int64, values map[string]any) (int64, error) {
	userID := account.Current(ctx).ID
	if id == 0 {
		position, err := nextPosition(ctx, tx, table)
		if err != nil {
			return 0, err
		}
		values["user_id"], values["position"] = userID, position
		return db.Insert(ctx, tx, table, values)
	}
	// It may have been deleted since the request came
	if err := owns(ctx, tx, table, id); err != nil {
		return 0, err
	}
	return id, db.Update(ctx, tx, table, id, values)
}

// SourceNamed returns the source of the account with this name, adding it when there is none.
func SourceNamed(ctx context.Context, tx *sql.Tx, name string) (int64, error) {
	ids, err := db.IDs(ctx, tx, `SELECT id FROM sources WHERE user_id = ? AND name_key = ?`, account.Current(ctx).ID, db.Fold(name))
	if err != nil {
		return 0, err
	}
	if len(ids) > 0 {
		return ids[0], nil
	}
	return Save(ctx, tx, "sources", 0, map[string]any{"name": name, "name_key": db.Fold(name)})
}
