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
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/pressly/goose/v3"
	"modernc.org/sqlite"
)

// FileName is the database file inside the data folder.
const FileName = "tracker.db"

const timeLayout = "2006-01-02T15:04:05Z"

//go:embed migrations/*.sql
var migrations embed.FS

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

// Open opens the database in dir, creating it when it is missing, and applies the migrations it lacks.
func Open(ctx context.Context, dir string) (*sql.DB, error) {
	path, err := filepath.Abs(filepath.Join(dir, FileName))
	if err != nil {
		return nil, fmt.Errorf("resolve the database path: %w", err)
	}
	// Transactions take the write lock at once: a read followed by a write never works on stale rows.
	query := url.Values{
		"_txlock": {"immediate"},
		"_pragma": {"busy_timeout(5000)", "foreign_keys(1)", "journal_mode(WAL)", "synchronous(NORMAL)"},
	}
	dsn := url.URL{Scheme: "file", Path: path, RawQuery: query.Encode()}
	conn, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, fmt.Errorf("open the database: %w", err)
	}
	if err := migrate(ctx, conn); err != nil {
		return nil, errors.Join(err, conn.Close())
	}
	return conn, nil
}

func migrate(ctx context.Context, conn *sql.DB) error {
	files, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return fmt.Errorf("read the migrations: %w", err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, conn, files)
	if err != nil {
		return fmt.Errorf("prepare the migrations: %w", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("migrate the database: %w", err)
	}
	return nil
}

// InTx runs work in one transaction: everything it wrote is kept, or nothing when it fails.
func InTx(ctx context.Context, conn *sql.DB, work func(tx *sql.Tx) error) error {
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

// Fold is the form in which names are compared: two names that differ only in case are the same name.
func Fold(text string) string {
	return strings.ToLower(strings.TrimSpace(text))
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
