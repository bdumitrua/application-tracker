// Package db opens the SQLite database of an instance and brings its schema up to date.
package db

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/pressly/goose/v3"
	"golang.org/x/text/unicode/norm"
	"modernc.org/sqlite"
)

// FileName is the database file inside the data folder.
const FileName = "tracker.db"

const timeLayout = "2006-01-02T15:04:05Z"

// errNewer keeps an older program from the tables it does not know.
var errNewer = errors.New("данные созданы более новой версией трекера: обновите программу или восстановите копию этой версии")

// lockWait is how long a write waits for one of another process, a command. The longest are a rebuild of the search index
// and a rename that updates thousands of records.
const lockWait = 30 * time.Second

//go:embed migrations/*.sql
var scripts embed.FS

func init() {
	// SQLite lowercases only ASCII, so Cyrillic names are sorted and compared through this function.
	sqlite.MustRegisterDeterministicScalarFunction("fold", 1,
		func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
			if text, ok := args[0].(string); ok {
				return Fold(text), nil
			}
			return args[0], nil
		})
}

// Querier is what both a database and a transaction can do.
type Querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// DB is the database with a queue for its writes. SQLite leaves it to chance which of the waiting writes is next, so an
// account that writes without a pause could keep the others waiting until they give up.
type DB struct {
	*sql.DB

	writing chan struct{}
}

// queue waits for the turn to write; the turns come in the order they were asked for.
func (d *DB) queue(ctx context.Context) (done func(), err error) {
	select {
	case d.writing <- struct{}{}:
		return func() { <-d.writing }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// ExecContext runs a statement that writes.
func (d *DB) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	done, err := d.queue(ctx)
	if err != nil {
		return nil, err
	}
	defer done()
	return d.DB.ExecContext(ctx, query, args...)
}

// Open opens the database in dir, creating it when it is missing, and applies the migrations it lacks.
func Open(ctx context.Context, dir string) (*DB, error) {
	path, err := filepath.Abs(filepath.Join(dir, FileName))
	if err != nil {
		return nil, fmt.Errorf("resolve the database path: %w", err)
	}
	// SQLite gives its other files the mode of this one, and the folder may be open to other users of the machine
	if file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600); err == nil {
		_ = file.Close()
	} else if !errors.Is(err, fs.ErrExist) {
		return nil, fmt.Errorf("create the database: %w", err)
	}
	// Transactions take the write lock at once: a read followed by a write never works on stale rows. FULL: after a power
	// cut a post that went out must not look as if it did not.
	query := url.Values{
		"_txlock": {"immediate"},
		"_pragma": {
			fmt.Sprintf("busy_timeout(%d)", lockWait.Milliseconds()), "foreign_keys(1)", "journal_mode(WAL)", "synchronous(FULL)",
		},
	}
	dsn := url.URL{Scheme: "file", Path: path, RawQuery: query.Encode()}
	conn, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, fmt.Errorf("open the database: %w", err)
	}
	if err := migrate(ctx, conn, filepath.Dir(path)); err != nil {
		return nil, errors.Join(err, conn.Close())
	}
	return &DB{DB: conn, writing: make(chan struct{}, 1)}, nil
}

// migrate applies the missing migrations. A command may start while the server does, so one process waits for the other.
func migrate(ctx context.Context, conn *sql.DB, dir string) error {
	unlock, err := lock(ctx, dir)
	if err != nil {
		return err
	}
	defer unlock()
	provider, err := migrations(conn)
	if err != nil {
		return err
	}
	current, known, err := provider.GetVersions(ctx)
	if err != nil {
		return fmt.Errorf("read the version of the database: %w", err)
	}
	if current > known {
		return errNewer
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("migrate the database: %w", err)
	}
	return nil
}

func migrations(conn *sql.DB) (*goose.Provider, error) {
	files, err := fs.Sub(scripts, "migrations")
	if err != nil {
		return nil, fmt.Errorf("read the migrations: %w", err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, conn, files)
	if err != nil {
		return nil, fmt.Errorf("prepare the migrations: %w", err)
	}
	return provider, nil
}

// lock holds the data folder for this process. The lock is on the folder itself: closing another handle of the database
// file would drop the locks of SQLite.
func lock(ctx context.Context, dir string) (unlock func(), err error) {
	folder, err := os.Open(dir)
	if err != nil {
		return nil, fmt.Errorf("open the data folder: %w", err)
	}
	for {
		err := syscall.Flock(int(folder.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			// Closing the folder releases the lock
			return func() { _ = folder.Close() }, nil
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EINTR) {
			slog.WarnContext(ctx, "the file system of the data folder has no locks", "error", err)
			return func() { _ = folder.Close() }, nil
		}
		select {
		case <-ctx.Done():
			return nil, errors.Join(ctx.Err(), folder.Close())
		case <-time.After(20 * time.Millisecond):
		}
	}
}

// InTx runs work in one transaction: everything it wrote is kept, or nothing when it fails. The work writes only through
// tx: any other write would wait for this one to end.
func InTx(ctx context.Context, conn *DB, work func(tx *sql.Tx) error) error {
	done, err := conn.queue(ctx)
	if err != nil {
		return fmt.Errorf("begin a transaction: %w", err)
	}
	defer done()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin a transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := work(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit a transaction: %w", err)
	}
	return nil
}

// Fold is the form in which names are compared: two names that look the same or differ only in case are the same name.
func Fold(text string) string {
	return strings.ToLower(norm.NFC.String(strings.TrimSpace(text)))
}

// Time formats a moment the way every timestamp column stores it; the API returns the same text.
func Time(moment time.Time) string {
	return moment.UTC().Format(timeLayout)
}

// ParseTime reads a timestamp column.
func ParseTime(text string) (time.Time, error) {
	return time.Parse(timeLayout, text)
}

// Placeholders returns "?, ?, ?" for count values of an IN list.
func Placeholders(count int) string {
	return strings.TrimSuffix(strings.Repeat("?, ", count), ", ")
}

// Args turns a list of ids into query arguments.
func Args[T any](values []T) []any {
	args := make([]any, len(values))
	for i, value := range values {
		args[i] = value
	}
	return args
}
