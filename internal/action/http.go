package action

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/account"
	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/files"
	"github.com/bdumitrua/application-tracker-go/internal/httpx"
	"github.com/bdumitrua/application-tracker-go/internal/settings"
)

const (
	maxFiles        = 5
	maxCalendarDays = 62
)

// Routes mounts the API of actions.
func (s *Service) Routes(handle func(pattern string, handler httpx.Handler)) {
	handle("GET /actions", s.list)
	handle("GET /actions/calendar", s.calendar)
	handle("POST /actions", s.save)
	handle("GET /actions/{id}", s.show)
	handle("PUT /actions/{id}", s.save)
	handle("DELETE /actions/{id}", s.delete)
	handle("PATCH /actions/{id}/progress", s.changeProgress)
	handle("POST /actions/{id}/files", s.upload)
	handle("GET /action-files/{id}", s.file)
	handle("DELETE /action-files/{id}", s.deleteFile)
}

func (s *Service) list(w http.ResponseWriter, r *http.Request) error {
	in := httpx.Query(r)
	condition, args := filter(in)
	if err := in.Err(); err != nil {
		return err
	}
	found, err := load(r.Context(), s.conn, account.Current(r.Context()).ID, condition, args)
	if err != nil {
		return err
	}
	return httpx.OK(w, found)
}

func (s *Service) calendar(w http.ResponseWriter, r *http.Request) error {
	in := httpx.Query(r)
	in.Required("from", "Начало периода")
	in.Required("to", "Конец периода")
	from, to := in.Date("from", "Начало периода"), in.Date("to", "Конец периода")
	if err := in.Err(); err != nil {
		return err
	}
	start, _ := time.Parse(time.DateOnly, *from)
	end, _ := time.Parse(time.DateOnly, *to)
	if end.Before(start) {
		return httpx.Refuse("to", "Конец периода раньше начала.")
	}
	if end.After(start.AddDate(0, 0, maxCalendarDays-1)) {
		return httpx.Refuse("to", fmt.Sprintf("Период — не больше %d дней.", maxCalendarDays))
	}
	ctx, userID := r.Context(), account.Current(r.Context()).ID
	owner, err := settings.Load(ctx, s.conn, userID)
	if err != nil {
		return err
	}
	actions, err := load(ctx, s.conn, userID, `date BETWEEN ? AND ?`, []any{*from, *to})
	if err != nil {
		return err
	}
	// A reopened instance already has the next one, which stands for the rest of the series
	repeating, err := load(ctx, s.conn, userID, open+` AND recurrence IS NOT NULL AND is_next_created = 0 AND date <= ?`, []any{*to})
	if err != nil {
		return err
	}
	projected := []Projected{}
	for _, one := range repeating {
		rule := *one.Recurrence
		rule.MonthDay = one.monthDay
		date, _ := time.Parse(time.DateOnly, *one.Date)
		for _, next := range rule.occurrences(date, owner.Today(s.now()), start, end) {
			ghost := Projected{
				ActionID: one.ID, Date: next.Format(time.DateOnly), Time: one.Time, DurationMinutes: one.DurationMinutes,
				Type: one.Type, Title: one.Title,
			}
			if one.Company != nil {
				ghost.CompanyID = &one.Company.ID
			}
			projected = append(projected, ghost)
		}
	}
	slices.SortStableFunc(projected, func(a, b Projected) int {
		return cmp.Or(cmp.Compare(a.Date, b.Date), cmp.Compare(clockOf(a), clockOf(b)), cmp.Compare(a.ActionID, b.ActionID))
	})
	return httpx.OK(w, map[string]any{"actions": actions, "projected": projected})
}

// clockOf puts all-day instances first.
func clockOf(one Projected) string {
	if one.Time == nil {
		return ""
	}
	return *one.Time
}

func (s *Service) show(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.ID(r, "id")
	if err != nil {
		return err
	}
	found, err := find(r.Context(), s.conn, id)
	if err != nil {
		return err
	}
	return httpx.OK(w, found)
}

func (s *Service) save(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.OptionalID(r)
	if err != nil {
		return err
	}
	in, err := httpx.Body(w, r)
	if err != nil {
		return err
	}
	ctx, savedID := r.Context(), id
	var saved *Action
	err = db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		var current *Action
		if id != 0 {
			if current, err = find(ctx, tx, id); err != nil {
				return err
			}
		}
		data, err := read(ctx, tx, in, current)
		if err != nil {
			return err
		}
		if current == nil {
			savedID, err = s.add(ctx, tx, data)
		} else {
			err = s.update(ctx, tx, id, data)
		}
		if err != nil {
			return err
		}
		saved, err = find(ctx, tx, savedID)
		return err
	})
	if err != nil {
		return err
	}
	return httpx.Data(w, httpx.SavedStatus(id), saved)
}

// add creates an action, which may be done already.
func (s *Service) add(ctx context.Context, tx *sql.Tx, data *input) (int64, error) {
	if data.progress != nil {
		data.columns["progress"] = *data.progress
		if *data.progress == "done" {
			data.columns["completed_at"] = db.Time(s.now())
		}
	}
	return s.create(ctx, tx, data)
}

// update writes the fields first: the next instance of a series that is closed here copies the new ones.
func (s *Service) update(ctx context.Context, tx *sql.Tx, id int64, data *input) error {
	data.columns["updated_at"] = db.Time(s.now())
	if err := db.Update(ctx, tx, "actions", id, data.columns); err != nil {
		return err
	}
	if err := s.saveRelations(ctx, tx, id, data); err != nil || data.progress == nil {
		return err
	}
	changed, err := find(ctx, tx, id)
	if err != nil {
		return err
	}
	_, err = s.setProgress(ctx, tx, changed, *data.progress)
	return err
}

func (s *Service) changeProgress(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.ID(r, "id")
	if err != nil {
		return err
	}
	in, err := httpx.Body(w, r)
	if err != nil {
		return err
	}
	ctx := r.Context()
	answer := struct {
		Action *Action `json:"action"`
		Next   *Action `json:"next"`
	}{}
	err = db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		current, err := find(ctx, tx, id)
		if err != nil {
			return err
		}
		in.Required("progress", "Состояние")
		progress := httpx.Enum(in, "progress", "Состояние", progresses)
		if err := in.Err(); err != nil {
			return err
		}
		nextID, err := s.setProgress(ctx, tx, current, *progress)
		if err != nil {
			return err
		}
		if nextID != 0 {
			if answer.Next, err = find(ctx, tx, nextID); err != nil {
				return err
			}
		}
		answer.Action, err = find(ctx, tx, id)
		return err
	})
	if err != nil {
		return err
	}
	return httpx.OK(w, answer)
}

// delete removes this instance only; the series ends with it.
func (s *Service) delete(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.ID(r, "id")
	if err != nil {
		return err
	}
	ctx := r.Context()
	var paths []string
	err = db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		if _, err := find(ctx, tx, id); err != nil {
			return err
		}
		if paths, err = files.Paths(ctx, tx, `SELECT path FROM action_files WHERE action_id = ?`, id); err != nil {
			return err
		}
		return db.Delete(ctx, tx, "actions", id)
	})
	if err != nil {
		return err
	}
	s.store.Remove(paths...)
	return httpx.NoContent(w)
}

func (s *Service) upload(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.ID(r, "id")
	if err != nil {
		return err
	}
	ctx := r.Context()
	if _, err := find(ctx, s.conn, id); err != nil {
		return err
	}
	file, err := s.store.Receive(w, r)
	if err != nil {
		return err
	}
	err = db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		current, err := find(ctx, tx, id)
		if err != nil {
			return err
		}
		if len(current.Files) >= maxFiles {
			return httpx.Refuse("file", fmt.Sprintf("Можно прикрепить не больше %d файлов.", maxFiles))
		}
		file.ID, err = db.Insert(ctx, tx, "action_files", map[string]any{
			"user_id": account.Current(ctx).ID, "action_id": id, "name": file.Name, "path": file.Path, "size": file.Size,
			"created_at": db.Time(s.now()),
		})
		return err
	})
	if err != nil {
		s.store.Remove(file.Path)
		return err
	}
	return httpx.Created(w, file)
}

func (s *Service) findFile(r *http.Request) (*files.File, error) {
	id, err := httpx.ID(r, "id")
	if err != nil {
		return nil, err
	}
	return files.Find(r.Context(), s.conn, `SELECT action_files.id, name, path FROM action_files
		JOIN actions ON actions.id = action_id WHERE action_files.id = ? AND actions.user_id = ? AND `+visible,
		id, account.Current(r.Context()).ID)
}

func (s *Service) file(w http.ResponseWriter, r *http.Request) error {
	file, err := s.findFile(r)
	if err != nil {
		return err
	}
	return s.store.Serve(w, r, file)
}

func (s *Service) deleteFile(w http.ResponseWriter, r *http.Request) error {
	file, err := s.findFile(r)
	if err != nil {
		return err
	}
	if err := db.Delete(r.Context(), s.conn, "action_files", file.ID); err != nil {
		return err
	}
	s.store.Remove(file.Path)
	return httpx.NoContent(w)
}
