package mailing

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"net/http"

	"github.com/bdumitrua/application-tracker-go/internal/account"
	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/files"
	"github.com/bdumitrua/application-tracker-go/internal/httpx"
)

// Routes mounts the API of mailings.
func (s *Service) Routes(handle func(pattern string, handler httpx.Handler)) {
	handle("GET /mailings", s.list)
	handle("POST /mailings", s.saveSent)
	handle("GET /mailings/{id}", s.show)
	handle("PUT /mailings/{id}", s.saveSent)
	handle("DELETE /mailings/{id}", s.delete)
	handle("PUT /mailings/{id}/pause", s.pause)
	handle("PUT /mailings/{id}/archive", s.archive)
	handle("POST /mailings/{id}/send-now", s.sendNow)
	handle("POST /mailings/{id}/send-self", s.sendSelf)
	handle("GET /mailings/{id}/sends", s.log)
	handle("POST /mailings/preview", s.preview)
	handle("POST /mailing-files", s.upload)
	handle("GET /mailing-files/{id}", s.file)
	handle("GET /telegram/account", s.showAccount)
	handle("GET /telegram/dialogs", s.dialogs)
	handle("GET /telegram/dialogs/{peer_id}/topics", s.topics)
}

func (s *Service) list(w http.ResponseWriter, r *http.Request) error {
	found, err := list(r.Context(), s.conn, account.Current(r.Context()).ID)
	if err != nil {
		return err
	}
	return httpx.OK(w, found)
}

// own returns the mailing in the address.
func (s *Service) own(r *http.Request) (*Mailing, error) {
	id, err := httpx.ID(r, "id")
	if err != nil {
		return nil, err
	}
	return load(r.Context(), s.conn, account.Current(r.Context()).ID, id)
}

func (s *Service) show(w http.ResponseWriter, r *http.Request) error {
	found, err := s.own(r)
	if err != nil {
		return err
	}
	return httpx.OK(w, found)
}

func (s *Service) saveSent(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.OptionalID(r)
	if err != nil {
		return err
	}
	in, err := httpx.Body(w, r)
	if err != nil {
		return err
	}
	ctx, userID := r.Context(), account.Current(r.Context()).ID
	if id != 0 {
		if _, err := loadEditable(ctx, s.conn, userID, id); err != nil {
			return err
		}
	}
	// Before the transaction: a long text must not hold the database
	sent, err := readMailing(in)
	if err != nil {
		return err
	}
	var saved *Mailing
	var dropped []string
	err = db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		saved, dropped, err = s.save(ctx, tx, userID, id, sent)
		return err
	})
	if err != nil {
		return err
	}
	s.store.Remove(dropped...)
	return httpx.Data(w, httpx.SavedStatus(id), saved)
}

func (s *Service) delete(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.ID(r, "id")
	if err != nil {
		return err
	}
	ctx := r.Context()
	var paths []string
	err = db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		found, err := load(ctx, tx, account.Current(ctx).ID, id)
		if err != nil {
			return err
		}
		if !found.CanDelete {
			return httpx.Refuse("mailing", "В журнале рассылки есть записи, её можно только отправить в архив")
		}
		for _, file := range found.Files {
			paths = append(paths, file.Path)
		}
		return db.Delete(ctx, tx, "mailings", id)
	})
	if err != nil {
		return err
	}
	s.store.Remove(paths...)
	return httpx.NoContent(w)
}

func (s *Service) pause(w http.ResponseWriter, r *http.Request) error {
	return s.toggle(w, r, "paused", "Пауза", func(m *Mailing, isPaused bool) (Status, error) {
		switch {
		case m.Status == Archived:
			return "", errArchived
		case m.Status == Finished:
			return "", httpx.Refuse("mailing", "Рассылка завершена")
		case isPaused:
			return Paused, nil
		default:
			return Active, nil
		}
	})
}

func (s *Service) archive(w http.ResponseWriter, r *http.Request) error {
	return s.toggle(w, r, "archived", "В архиве", func(m *Mailing, isArchived bool) (Status, error) {
		switch {
		case isArchived:
			return Archived, nil
		case m.Status == Archived:
			return Paused, nil
		default:
			return m.Status, nil
		}
	})
}

// toggle changes the status of a mailing by one sent flag.
func (s *Service) toggle(w http.ResponseWriter, r *http.Request, field, label string, choose func(m *Mailing, isOn bool) (Status, error)) error {
	id, err := httpx.ID(r, "id")
	if err != nil {
		return err
	}
	in, err := httpx.Body(w, r)
	if err != nil {
		return err
	}
	in.Required(field, label)
	isOn := in.Bool(field, label)
	if err := in.Err(); err != nil {
		return err
	}
	ctx, userID := r.Context(), account.Current(r.Context()).ID
	var changed *Mailing
	err = db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		found, err := load(ctx, tx, userID, id)
		if err != nil {
			return err
		}
		status, err := choose(found, isOn)
		if err != nil {
			return err
		}
		if err := s.changeStatus(ctx, tx, userID, found, status); err != nil {
			return err
		}
		changed, err = load(ctx, tx, userID, id)
		return err
	})
	if err != nil {
		return err
	}
	return httpx.OK(w, changed)
}

func (s *Service) preview(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.Body(w, r)
	if err != nil {
		return err
	}
	in.Required("format", "Формат")
	format, text := httpx.Enum(in, "format", "Формат", formats), in.Text("text", "Текст", httpx.MaxText)
	if err := in.Err(); err != nil {
		return err
	}
	source := ""
	if text != nil {
		source = *text
	}
	parsed, err := Parse(*format, source)
	if err != nil {
		return err
	}
	return httpx.OK(w, parsed)
}

func (s *Service) upload(w http.ResponseWriter, r *http.Request) error {
	file, err := s.store.Receive(w, r)
	if err != nil {
		return err
	}
	ctx := r.Context()
	file.ID, err = db.Insert(ctx, s.conn, "mailing_files", map[string]any{
		"user_id": account.Current(ctx).ID, "name": file.Name, "path": file.Path, "size": file.Size, "created_at": db.Time(s.now()),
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
	file, err := files.Find(r.Context(), s.conn, `SELECT id, name, path FROM mailing_files WHERE id = ? AND user_id = ?`,
		id, account.Current(r.Context()).ID)
	if err != nil {
		return err
	}
	return s.store.Serve(w, r, file)
}

// Send is a row of the log.
type Send struct {
	ID         int64    `json:"id"`
	ChatID     *int64   `json:"chat_id"`
	ChatTitle  string   `json:"chat_title"`
	TopicTitle *string  `json:"topic_title"`
	PlannedAt  string   `json:"planned_at"`
	SentAt     *string  `json:"sent_at"`
	Status     string   `json:"status"`
	Reason     *string  `json:"reason"`
	Warning    *string  `json:"warning"`
	Link       *string  `json:"link"`
	Format     Format   `json:"format"`
	Text       string   `json:"text"`
	FileNames  []string `json:"file_names"`
}

const logPage = 50

func (s *Service) log(w http.ResponseWriter, r *http.Request) error {
	found, err := s.own(r)
	if err != nil {
		return err
	}
	in, page := httpx.Query(r), int64(1)
	if sent := in.Int("page", "Страница", 1, math.MaxInt32); sent != nil {
		page = *sent
	}
	if err := in.Err(); err != nil {
		return err
	}
	ctx := r.Context()
	var total int64
	if err := s.conn.QueryRowContext(ctx, `SELECT count(*) FROM mailing_sends WHERE mailing_id = ?`, found.ID).Scan(&total); err != nil {
		return fmt.Errorf("count the sends of a mailing: %w", err)
	}
	sends, err := logOf(ctx, s.conn, found.ID, page)
	if err != nil {
		return err
	}
	return httpx.Page(w, sends, httpx.Meta{
		CurrentPage: page, LastPage: max(1, (total+logPage-1)/logPage), PerPage: logPage, Total: total,
	})
}

func logOf(ctx context.Context, conn db.Querier, mailingID, page int64) ([]Send, error) {
	sends := []Send{}
	err := db.Each(ctx, conn, `SELECT id, chat_id, chat_title, topic_title, planned_at, sent_at, status, reason, warning, link, format, text,
			(SELECT json_group_array(value ->> 'name') FROM json_each(files))
		FROM mailing_sends WHERE mailing_id = ? ORDER BY planned_at DESC, id DESC LIMIT ? OFFSET ?`,
		[]any{mailingID, logPage, (page - 1) * logPage}, func(rows *sql.Rows) error {
			var one Send
			var names []byte
			if err := rows.Scan(&one.ID, &one.ChatID, &one.ChatTitle, &one.TopicTitle, &one.PlannedAt, &one.SentAt, &one.Status,
				&one.Reason, &one.Warning, &one.Link, &one.Format, &one.Text, &names); err != nil {
				return err
			}
			err := json.Unmarshal(names, &one.FileNames)
			sends = append(sends, one)
			return err
		})
	if err != nil {
		return nil, fmt.Errorf("read the log of a mailing: %w", err)
	}
	return sends, nil
}
