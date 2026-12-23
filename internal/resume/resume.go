// Package resume keeps the resumes. Their content is never changed: a save adds a version, so an application shows what
// it was sent with.
package resume

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/account"
	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/files"
	"github.com/bdumitrua/application-tracker-go/internal/httpx"
	"github.com/bdumitrua/application-tracker-go/internal/search"
)

const maxFiles = 5

// Resume is a resume in the dictionaries.
type Resume struct {
	ID                int64   `json:"id"`
	Name              string  `json:"name"`
	Position          int     `json:"position"`
	Archived          bool    `json:"archived"`
	ApplicationsCount int     `json:"applications_count"`
	CanDelete         bool    `json:"can_delete"`
	CurrentVersion    Current `json:"current_version"`
}

// Current is the last version of a resume.
type Current struct {
	ID        int64  `json:"id"`
	Number    int    `json:"number"`
	CreatedAt string `json:"created_at"`
}

// Version is a saved content of a resume.
type Version struct {
	ID        int64        `json:"id"`
	Number    int          `json:"number"`
	Name      string       `json:"name"`
	URL       *string      `json:"url"`
	Text      *string      `json:"text"`
	Note      *string      `json:"note"`
	Files     []files.File `json:"files"`
	CreatedAt string       `json:"created_at"`
}

// Service keeps the resumes.
type Service struct {
	conn  *sql.DB
	now   func() time.Time
	store *files.Store
}

// New returns the service.
func New(conn *sql.DB, now func() time.Time, store *files.Store) *Service {
	return &Service{conn: conn, now: now, store: store}
}

// List returns the resumes of the account in their order.
func (s *Service) List(ctx context.Context) (any, error) { return list(ctx, s.conn) }

func list(ctx context.Context, conn db.Querier) ([]Resume, error) {
	found := []Resume{}
	err := db.Each(ctx, conn, `SELECT resumes.id, resumes.name, position, archived_at IS NOT NULL,
			(SELECT count(*) FROM application_resumes JOIN applications ON applications.id = application_id
				WHERE resume_id = resumes.id AND deleted_at IS NULL),
			-- The link of a deleted application counts: it still holds a version
			NOT EXISTS (SELECT 1 FROM application_resumes WHERE resume_id = resumes.id),
			current.id, current.number, current.created_at
		FROM resumes JOIN resume_versions AS current ON resume_id = resumes.id
			AND number = (SELECT max(number) FROM resume_versions WHERE resume_id = resumes.id)
		WHERE user_id = ? ORDER BY position, resumes.id`, []any{account.Current(ctx).ID}, func(rows *sql.Rows) error {
		var one Resume
		err := rows.Scan(&one.ID, &one.Name, &one.Position, &one.Archived, &one.ApplicationsCount, &one.CanDelete,
			&one.CurrentVersion.ID, &one.CurrentVersion.Number, &one.CurrentVersion.CreatedAt)
		found = append(found, one)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("list resumes: %w", err)
	}
	return found, nil
}

func find(ctx context.Context, conn db.Querier, id int64) (*Resume, error) {
	all, err := list(ctx, conn)
	if err != nil {
		return nil, err
	}
	for i := range all {
		if all[i].ID == id {
			return &all[i], nil
		}
	}
	return nil, httpx.ErrNotFound
}

// versionsOf returns the versions of a resume, newest first.
func versionsOf(ctx context.Context, conn db.Querier, resumeID int64) ([]*Version, error) {
	found, byID := []*Version{}, map[int64]*Version{}
	err := db.Each(ctx, conn, `SELECT id, number, name, url, text, note, created_at FROM resume_versions
		WHERE resume_id = ? ORDER BY number DESC`, []any{resumeID}, func(rows *sql.Rows) error {
		one := &Version{Files: []files.File{}}
		err := rows.Scan(&one.ID, &one.Number, &one.Name, &one.URL, &one.Text, &one.Note, &one.CreatedAt)
		found, byID[one.ID] = append(found, one), one
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("list the versions of a resume: %w", err)
	}
	err = db.Each(ctx, conn, `SELECT resume_version_id, id, name, size FROM resume_version_files
		JOIN resume_files ON resume_files.id = resume_file_id WHERE resume_id = ? ORDER BY id`, []any{resumeID},
		func(rows *sql.Rows) error {
			var versionID int64
			var file files.File
			err := rows.Scan(&versionID, &file.ID, &file.Name, &file.Size)
			if version := byID[versionID]; version != nil {
				version.Files = append(version.Files, file)
			}
			return err
		})
	if err != nil {
		return nil, fmt.Errorf("list the files of a resume: %w", err)
	}
	return found, nil
}

func (s *Service) addVersion(ctx context.Context, tx *sql.Tx, resumeID int64, number int, content *Version) error {
	id, err := db.Insert(ctx, tx, "resume_versions", map[string]any{
		"resume_id": resumeID, "number": number, "name": content.Name, "url": content.URL, "text": content.Text,
		"note": content.Note, "created_at": db.Time(s.now()),
	})
	if err != nil {
		return err
	}
	for _, file := range content.Files {
		if err := db.Exec(ctx, tx, "attach a file to a version",
			`INSERT INTO resume_version_files (resume_version_id, resume_file_id) VALUES (?, ?)`, id, file.ID); err != nil {
			return err
		}
	}
	return nil
}

// change makes content the current version and tells whether that took a new one: an unchanged content does not, and a
// note alone is not a change.
func (s *Service) change(ctx context.Context, tx *sql.Tx, id int64, content *Version) (current *Version, isNew bool, err error) {
	all, err := versionsOf(ctx, tx, id)
	if err != nil {
		return nil, false, err
	}
	previous := all[0]
	if sameContent(previous, content) {
		return previous, false, nil
	}
	if err := s.addVersion(ctx, tx, id, previous.Number+1, content); err != nil {
		return nil, false, err
	}
	if content.Name != previous.Name {
		if err := rename(ctx, tx, id, content.Name); err != nil {
			return nil, false, err
		}
	}
	if all, err = versionsOf(ctx, tx, id); err != nil {
		return nil, false, err
	}
	return all[0], true, nil
}

func sameContent(current, content *Version) bool {
	attached := map[int64]bool{}
	for _, file := range current.Files {
		attached[file.ID] = true
	}
	return current.Name == content.Name && same(current.URL, content.URL) && same(current.Text, content.Text) &&
		len(attached) == len(content.Files) &&
		!slices.ContainsFunc(content.Files, func(file files.File) bool { return !attached[file.ID] })
}

func same(a, b *string) bool {
	return a == b || (a != nil && b != nil && *a == *b)
}

func rename(ctx context.Context, tx *sql.Tx, id int64, name string) error {
	if err := db.Update(ctx, tx, "resumes", id, map[string]any{"name": name, "name_key": db.Fold(name)}); err != nil {
		return err
	}
	return search.Applications.SyncWhere(ctx, tx, `SELECT application_id FROM application_resumes WHERE resume_id = ?`, id)
}
