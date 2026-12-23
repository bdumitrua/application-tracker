package db_test

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/db"
)

func open(t *testing.T, dir string) *sql.DB {
	t.Helper()
	conn, err := db.Open(context.Background(), dir)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func addUser(t *testing.T, conn db.Querier, email string) {
	t.Helper()
	_, err := conn.ExecContext(context.Background(),
		`INSERT INTO users (email, password_hash, created_at, updated_at) VALUES (?, 'x', '', '')`, email)
	if err != nil {
		t.Fatalf("add a user: %v", err)
	}
}

func countUsers(t *testing.T, conn db.Querier) int {
	t.Helper()
	var count int
	if err := conn.QueryRowContext(context.Background(), `SELECT count(*) FROM users`).Scan(&count); err != nil {
		t.Fatalf("count users: %v", err)
	}
	return count
}

func TestOpenKeepsDataOnTheSecondStart(t *testing.T) {
	// A folder name with characters that mean something in a URI
	dir := filepath.Join(t.TempDir(), "my data #1 100%")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	first, err := db.Open(context.Background(), dir)
	if err != nil {
		t.Fatalf("first open: %v", err)
	}
	addUser(t, first, "a@example.com")
	if err := first.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	if got := countUsers(t, open(t, dir)); got != 1 {
		t.Fatalf("users after the second start = %d, want 1", got)
	}
}

func TestOpenEnforcesForeignKeys(t *testing.T) {
	conn := open(t, t.TempDir())
	_, err := conn.ExecContext(context.Background(),
		`INSERT INTO sources (user_id, name, name_key) VALUES (99, 'hh.ru', 'hh.ru')`)
	if err == nil {
		t.Fatal("a source of a missing account was saved")
	}
}

func TestInTxKeepsNothingAfterAnError(t *testing.T) {
	conn := open(t, t.TempDir())
	failure := errors.New("stop")
	err := db.InTx(context.Background(), conn, func(tx *sql.Tx) error {
		addUser(t, tx, "a@example.com")
		return failure
	})
	if !errors.Is(err, failure) {
		t.Fatalf("error = %v, want %v", err, failure)
	}
	if got := countUsers(t, conn); got != 0 {
		t.Fatalf("users after a failed transaction = %d, want 0", got)
	}
}

func TestFoldSortsCyrillicIgnoringCase(t *testing.T) {
	conn := open(t, t.TempDir())
	rows, err := conn.QueryContext(context.Background(),
		`SELECT value FROM json_each('["яндекс","Авито","авиасейлс"]') ORDER BY fold(value)`)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer func() { _ = rows.Close() }()
	var got []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan: %v", err)
		}
		got = append(got, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows: %v", err)
	}
	if want := []string{"авиасейлс", "Авито", "яндекс"}; !slices.Equal(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
}

func TestTimeIsUTCAndReadsBack(t *testing.T) {
	moment := time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("+4", 4*60*60))
	text := db.Time(moment)
	if text != "2026-01-01T23:04:05Z" {
		t.Fatalf("text = %q", text)
	}
	parsed, err := db.ParseTime(text)
	if err != nil || !parsed.Equal(moment) {
		t.Fatalf("parsed = %v, %v, want %v", parsed, err, moment)
	}
}
