package resume

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"

	"github.com/bdumitrua/application-tracker-go/internal/account"
	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/dictionary"
	"github.com/bdumitrua/application-tracker-go/internal/files"
	"github.com/bdumitrua/application-tracker-go/internal/httpx"
)

// Routes mounts the API of resumes; they are listed and reordered with the other dictionaries.
func (s *Service) Routes(handle func(pattern string, handler httpx.Handler)) {
	handle("POST /resumes", s.create)
	handle("DELETE /resumes/{id}", s.delete)
	handle("PUT /resumes/{id}/archive", s.archive)
	handle("GET /resumes/{id}/versions", s.versions)
	handle("POST /resumes/{id}/versions", s.saveVersion)
	handle("POST /resumes/{id}/files", s.upload)
	handle("GET /resume-files/{id}", s.file)
}

func (s *Service) create(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.Body(w, r)
	if err != nil {
		return err
	}
	name := in.Line("name", "Название")
	if err := in.Err(); err != nil {
		return err
	}
	ctx := r.Context()
	var created *Resume
	err = db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		if err := dictionary.CheckName(ctx, tx, "resumes", name, 0); err != nil {
			return err
		}
		id, err := dictionary.Save(ctx, tx, "resumes", 0, map[string]any{"name": name, "name_key": db.Fold(name)})
		if err != nil {
			return err
		}
		if err := s.addVersion(ctx, tx, id, 1, &Version{Name: name}); err != nil {
			return err
		}
		created, err = find(ctx, tx, id)
		return err
	})
	if err != nil {
		return err
	}
	return httpx.Created(w, created)
}

func (s *Service) versions(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.ID(r, "id")
	if err != nil {
		return err
	}
	if _, err := find(r.Context(), s.conn, id); err != nil {
		return err
	}
	all, err := versionsOf(r.Context(), s.conn, id)
	if err != nil {
		return err
	}
	return httpx.OK(w, all)
}

func (s *Service) saveVersion(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.ID(r, "id")
	if err != nil {
		return err
	}
	in, err := httpx.Body(w, r)
	if err != nil {
		return err
	}
	ctx, status := r.Context(), http.StatusOK
	var current *Version
	err = db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		if _, err := find(ctx, tx, id); err != nil {
			return err
		}
		content, err := read(ctx, tx, in, id)
		if err != nil {
			return err
		}
		var isNew bool
		if current, isNew, err = s.change(ctx, tx, id, content); isNew {
			status = http.StatusCreated
		}
		return err
	})
	if err != nil {
		return err
	}
	return httpx.Data(w, status, current)
}

func read(ctx context.Context, tx *sql.Tx, in *httpx.Input, resumeID int64) (*Version, error) {
	content := &Version{
		Name: in.Line("name", "Название"), URL: in.URL("url", "Ссылка"), Text: in.Text("text", "Текст", httpx.MaxText),
		Note: in.Text("note", "Что изменилось", httpx.MaxLine),
	}
	fileIDs := in.IDs("file_ids", "Файлы")
	if len(fileIDs) > maxFiles {
		in.Failf("file_ids", "Можно прикрепить не больше %d файлов.", maxFiles)
	}
	for i, fileID := range fileIDs {
		found, err := db.Exists(ctx, tx, `SELECT 1 FROM resume_files WHERE id = ? AND resume_id = ?`, fileID, resumeID)
		if err != nil {
			return nil, err
		}
		if !found {
			in.Fail(fmt.Sprintf("file_ids.%d", i), "Выбранное значение поля «Файлы» не существует.")
		}
		content.Files = append(content.Files, files.File{ID: fileID})
	}
	if err := in.Err(); err != nil {
		return nil, err
	}
	return content, dictionary.CheckName(ctx, tx, "resumes", content.Name, resumeID)
}

func (s *Service) archive(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.ID(r, "id")
	if err != nil {
		return err
	}
	in, err := httpx.Body(w, r)
	if err != nil {
		return err
	}
	in.Required("archived", "В архиве")
	archived := in.Bool("archived", "В архиве")
	if err := in.Err(); err != nil {
		return err
	}
	ctx := r.Context()
	var changed *Resume
	err = db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		if _, err := find(ctx, tx, id); err != nil {
			return err
		}
		var archivedAt *string
		if archived {
			now := db.Time(s.now())
			archivedAt = &now
		}
		if err := db.Update(ctx, tx, "resumes", id, map[string]any{"archived_at": archivedAt}); err != nil {
			return err
		}
		changed, err = find(ctx, tx, id)
		return err
	})
	if err != nil {
		return err
	}
	return httpx.OK(w, changed)
}

func (s *Service) delete(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.ID(r, "id")
	if err != nil {
		return err
	}
	ctx := r.Context()
	var paths []string
	err = db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		found, err := find(ctx, tx, id)
		if err != nil {
			return err
		}
		if !found.CanDelete {
			return httpx.Refuse("resume", "Резюме выбрано в откликах — его можно только отправить в архив")
		}
		if paths, err = files.Paths(ctx, tx, `SELECT path FROM resume_files WHERE resume_id = ?`, id); err != nil {
			return err
		}
		return db.Delete(ctx, tx, "resumes", id)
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
		// It may have been deleted during a slow upload
		if _, err := find(ctx, tx, id); err != nil {
			return err
		}
		file.ID, err = db.Insert(ctx, tx, "resume_files", map[string]any{
			"user_id": account.Current(ctx).ID, "resume_id": id, "name": file.Name, "path": file.Path, "size": file.Size,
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

func (s *Service) file(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.ID(r, "id")
	if err != nil {
		return err
	}
	file, err := files.Find(r.Context(), s.conn, `SELECT id, name, path FROM resume_files WHERE id = ? AND user_id = ?`,
		id, account.Current(r.Context()).ID)
	if err != nil {
		return err
	}
	return s.store.Serve(w, r, file)
}
