package application

import (
	"database/sql"
	"math"
	"net/http"
	"strings"

	"github.com/bdumitrua/application-tracker-go/internal/account"
	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/fields"
	"github.com/bdumitrua/application-tracker-go/internal/httpx"
	"github.com/bdumitrua/application-tracker-go/internal/search"
)

// Routes mounts the API of applications.
func (s *Service) Routes(handle func(pattern string, handler httpx.Handler)) {
	handle("GET /applications", s.list)
	handle("POST /applications", s.save)
	handle("POST /applications/import/hh", s.importHH)
	handle("GET /applications/{id}", s.show)
	handle("PUT /applications/{id}", s.save)
	handle("DELETE /applications/{id}", s.delete)
	handle("PATCH /applications/{id}/move", s.move)
}

// sorts maps the keys of "sort" to columns; every one gets the direction.
var sorts = map[string][]string{
	"stage":     {"statuses.position", "applications.position"},
	"company":   {"companies.name_key"},
	"job_title": {"fold(job_title)"}, "applied_at": {"applied_at"}, "salary_from": {"salary_from"},
	"created_at": {"applications.created_at"}, "updated_at": {"applications.updated_at"},
}

func (s *Service) list(w http.ResponseWriter, r *http.Request) error {
	ctx, in := r.Context(), httpx.Query(r)
	text := in.Text("q", "Поиск", httpx.MaxLine)
	sort, direction := httpx.Sort(in, "stage", "company", "job_title", "applied_at", "salary_from", "created_at", "updated_at")
	conditions, args := filter(in)
	custom, customArgs, err := fields.Application.Filter(ctx, s.conn, in, "applications")
	if err != nil {
		return err
	}
	if err := in.Err(); err != nil {
		return err
	}
	conditions, args = append(conditions, custom...), append(args, customArgs...)
	var highlights map[int64]search.Highlight
	if text != nil {
		if highlights, err = search.Applications.Find(ctx, s.conn, account.Current(ctx).ID, *text); err != nil {
			return err
		}
		conditions = append(conditions, `applications.id IN (SELECT value FROM json_each(?))`)
		args = append(args, db.Keys(highlights))
	}
	var narrowed strings.Builder
	for _, condition := range conditions {
		narrowed.WriteString(" AND " + condition)
	}
	order := strings.Join(sorts[sort], " "+direction+", ") + " " + direction + ", applications.id"
	found, err := load(ctx, s.conn, narrowed.String(), order, args)
	if err != nil {
		return err
	}
	for _, one := range found {
		one.Highlight = highlights[one.ID]
	}
	return httpx.OK(w, found)
}

// filter reads the filters by the application's own columns.
func filter(in *httpx.Input) (conditions []string, args []any) {
	for _, list := range []struct{ field, label, condition string }{
		{"stage", "Статус", `status_id IN (SELECT value FROM json_each(?))`},
		{"source", "Источник", `source_id IN (SELECT value FROM json_each(?))`},
		{"company", "Компания", `company_id IN (SELECT value FROM json_each(?))`},
		{"resume", "Резюме", `applications.id IN (SELECT application_id FROM application_resumes
			WHERE resume_id IN (SELECT value FROM json_each(?)))`},
	} {
		if ids := in.IDs(list.field, list.label); len(ids) > 0 {
			conditions, args = append(conditions, list.condition), append(args, db.List(ids))
		}
	}
	if formats := httpx.Enums(in, "format", "Формат работы", workFormats); len(formats) > 0 {
		conditions = append(conditions, `work_format IN (`+db.Placeholders(len(formats))+`)`)
		args = append(args, db.Args(formats)...)
	}
	if from := in.AnyDate("applied_from", "Дата отклика"); from != nil {
		conditions, args = append(conditions, `applied_at >= ?`), append(args, *from)
	}
	if to := in.AnyDate("applied_to", "Дата отклика"); to != nil {
		conditions, args = append(conditions, `applied_at <= ?`), append(args, *to)
	}
	// The salary range overlaps the wanted one; a single bound counts as a point
	if low := in.Int("salary_min", "Зарплата от", 0, math.MaxInt64); low != nil {
		conditions, args = append(conditions, `coalesce(salary_to, salary_from) >= ?`), append(args, *low)
	}
	if high := in.Int("salary_max", "Зарплата до", 0, math.MaxInt64); high != nil {
		conditions, args = append(conditions, `coalesce(salary_from, salary_to) <= ?`), append(args, *high)
	}
	return conditions, args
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
	ctx := r.Context()
	var saved *Application
	err = db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		var current *ListItem
		if id != 0 {
			if current, err = item(ctx, tx, id); err != nil {
				return err
			}
		}
		data, err := read(ctx, tx, in)
		if err != nil {
			return err
		}
		if current == nil {
			saved, err = s.create(ctx, tx, data)
		} else {
			saved, err = s.update(ctx, tx, current, data)
		}
		return err
	})
	if err != nil {
		return err
	}
	return httpx.Data(w, httpx.SavedStatus(id), saved)
}

func (s *Service) delete(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.ID(r, "id")
	if err != nil {
		return err
	}
	ctx := r.Context()
	err = db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		current, err := item(ctx, tx, id)
		if err != nil {
			return err
		}
		if err := db.Update(ctx, tx, "applications", id, map[string]any{"deleted_at": db.Time(s.now())}); err != nil {
			return err
		}
		if err := closeGap(ctx, tx, current.StatusID); err != nil {
			return err
		}
		return search.Applications.Sync(ctx, tx, id)
	})
	if err != nil {
		return err
	}
	return httpx.NoContent(w)
}

func (s *Service) move(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.ID(r, "id")
	if err != nil {
		return err
	}
	in, err := httpx.Body(w, r)
	if err != nil {
		return err
	}
	ctx := r.Context()
	var moved *ListItem
	err = db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		current, err := item(ctx, tx, id)
		if err != nil {
			return err
		}
		in.Required("status_id", "Статус")
		stageID, err := account.Reference(ctx, tx, in, "status_id", "Статус", account.Stage)
		if err != nil {
			return err
		}
		in.Required("position", "Позиция")
		position := in.Int("position", "Позиция", 0, math.MaxInt32)
		if err := in.Err(); err != nil {
			return err
		}
		if err := s.setStage(ctx, tx, current, *stageID, int(*position)); err != nil {
			return err
		}
		moved, err = item(ctx, tx, id)
		return err
	})
	if err != nil {
		return err
	}
	return httpx.OK(w, moved)
}

func (s *Service) importHH(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.Body(w, r)
	if err != nil {
		return err
	}
	vacancy, err := readVacancy(in)
	if err != nil {
		return err
	}
	ctx, status := r.Context(), http.StatusOK
	var imported *Application
	err = db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		var isNew bool
		imported, isNew, err = s.importVacancy(ctx, tx, vacancy)
		if isNew {
			status = http.StatusCreated
		}
		return err
	})
	if err != nil {
		return err
	}
	return httpx.Data(w, status, imported)
}
