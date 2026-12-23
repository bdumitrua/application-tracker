// Package files keeps uploaded files on disk under random names; what they are called is in the database.
package files

import (
	"cmp"
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/httpx"
)

// Dir is the folder of uploaded files inside the data folder.
const Dir = "files"

// MaxSize is the largest file one may upload.
const MaxSize = 20 << 20

// maxParts is how many fields of a form may come before the file.
const maxParts = 10

var (
	errTooLarge = httpx.Refuse("file", "Файл больше 20 МБ.")
	errMissing  = httpx.Refuse("file", "Поле «Файл» обязательно.")
)

// File is an uploaded file as the interface sees it. Path is its name on disk.
type File struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Size int64  `json:"size"`
	Path string `json:"-"`
}

// Store is the folder of uploaded files.
type Store struct{ root *os.Root }

// OpenStore opens the folder of files inside the data folder, creating it when it is missing.
func OpenStore(dataDir string) (*Store, error) {
	dir := filepath.Join(dataDir, Dir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create the folder of files: %w", err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("open the folder of files: %w", err)
	}
	return &Store{root: root}, nil
}

// Receive writes the "file" of a form to disk. Whoever fails to record it removes it again.
func (s *Store) Receive(w http.ResponseWriter, r *http.Request) (*File, error) {
	r.Body = http.MaxBytesReader(w, r.Body, MaxSize+1<<20)
	form, err := r.MultipartReader()
	if err != nil {
		return nil, errMissing
	}
	for range maxParts {
		part, err := form.NextPart()
		if err != nil {
			return nil, cmp.Or(cutOff(err), errMissing)
		}
		if part.FormName() != "file" || part.FileName() == "" {
			continue
		}
		file := &File{Name: shortName(part.FileName()), Path: rand.Text()}
		if file.Size, err = s.write(file.Path, io.LimitReader(part, MaxSize+1)); err != nil {
			s.Remove(file.Path)
			return nil, cmp.Or(cutOff(err), fmt.Errorf("receive a file: %w", err))
		}
		if file.Size > MaxSize {
			s.Remove(file.Path)
			return nil, errTooLarge
		}
		return file, nil
	}
	return nil, errMissing
}

// cutOff explains why a form ended too early, or returns nil after any other failure.
func cutOff(err error) error {
	var limit *http.MaxBytesError
	switch {
	case errors.As(err, &limit):
		return errTooLarge
	case errors.Is(err, os.ErrDeadlineExceeded), errors.Is(err, io.ErrUnexpectedEOF):
		return httpx.Unread(err)
	default:
		return nil
	}
}

// shortName keeps the end of a name that is too long, where its extension is.
func shortName(name string) string {
	name = strings.ToValidUTF8(name, "_")
	for utf8.RuneCountInString(name) > httpx.MaxLine {
		_, size := utf8.DecodeRuneInString(name)
		name = name[size:]
	}
	return name
}

func (s *Store) write(path string, content io.Reader) (int64, error) {
	file, err := s.root.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return 0, err
	}
	size, err := io.Copy(file, content)
	return size, errors.Join(err, file.Close())
}

// Remove deletes files. A file that stays on disk is only a loss of space, so the failure goes to the log.
func (s *Store) Remove(paths ...string) {
	for _, path := range paths {
		if err := s.root.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			slog.Error("remove an uploaded file", "path", path, "error", err)
		}
	}
}

// Paths returns the names on disk a query finds, for a removal after the rows are gone.
func Paths(ctx context.Context, conn db.Querier, query string, args ...any) ([]string, error) {
	var paths []string
	err := db.Each(ctx, conn, query, args, func(rows *sql.Rows) error {
		var path string
		err := rows.Scan(&path)
		paths = append(paths, path)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("list uploaded files: %w", err)
	}
	return paths, nil
}

// Find returns the file a query finds by its id, name and path.
func Find(ctx context.Context, conn db.Querier, query string, args ...any) (*File, error) {
	file := &File{}
	err := conn.QueryRowContext(ctx, query, args...).Scan(&file.ID, &file.Name, &file.Path)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, httpx.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find an uploaded file: %w", err)
	}
	return file, nil
}

// Open opens a file for reading.
func (s *Store) Open(path string) (*os.File, error) { return s.root.Open(path) }

// Serve sends a file under its own name: opened in the browser when that is safe and "download" is not asked for.
func (s *Store) Serve(w http.ResponseWriter, r *http.Request, file *File) error {
	content, err := s.Open(file.Path)
	if err != nil {
		return fmt.Errorf("open an uploaded file: %w", err)
	}
	defer func() { _ = content.Close() }()
	info, err := content.Stat()
	if err != nil {
		return fmt.Errorf("read an uploaded file: %w", err)
	}
	head := make([]byte, 512)
	length, err := io.ReadFull(content, head)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return fmt.Errorf("read an uploaded file: %w", err)
	}
	disposition, contentType := "attachment", "application/octet-stream"
	if shown := inlineType(file.Name, head[:length]); shown != "" && !httpx.Query(r).Has("download") {
		disposition, contentType = "inline", shown
	}
	header := w.Header()
	header.Set("Content-Type", contentType)
	header.Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": file.Name}))
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Cache-Control", "private, no-cache")
	http.ServeContent(w, r, "", info.ModTime(), content)
	return nil
}

var (
	// inlineTypes cannot run a script on this site.
	inlineTypes = []string{
		"image/png", "image/jpeg", "image/gif", "image/webp", "image/avif", "application/pdf",
		"audio/mpeg", "audio/ogg", "audio/wav", "video/mp4", "video/webm",
	}
	// inlineExtensions name the types that the content does not always tell.
	inlineExtensions = map[string]string{
		".avif": "image/avif", ".mp3": "audio/mpeg", ".ogg": "audio/ogg", ".wav": "audio/wav", ".mp4": "video/mp4",
		".webm": "video/webm",
	}
	markupExtensions = []string{".html", ".htm", ".xhtml", ".svg", ".xml"}
)

// inlineType is the type a file opens in the browser with, or "" when it may only be downloaded.
func inlineType(name string, head []byte) string {
	extension := strings.ToLower(filepath.Ext(name))
	kind, _, _ := strings.Cut(http.DetectContentType(head), ";")
	switch {
	case slices.Contains(markupExtensions, extension) || kind == "text/html" || kind == "text/xml":
		return ""
	case slices.Contains(inlineTypes, kind):
		return kind
	case kind == "text/plain":
		return "text/plain; charset=utf-8"
	default:
		return inlineExtensions[extension]
	}
}
