package db

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// openAt creates a database in dir that has the migrations up to version only, as an older release left it.
func openAt(t *testing.T, dir string, version int64) *sql.DB {
	t.Helper()
	conn, err := sql.Open("sqlite", filepath.Join(dir, FileName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	provider, err := migrations(conn)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.UpTo(context.Background(), version); err != nil {
		t.Fatal(err)
	}
	return conn
}

func run(t *testing.T, conn Querier, query string, args ...any) {
	t.Helper()
	if _, err := conn.ExecContext(context.Background(), query, args...); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

func TestACT_5_TheUpgradeFreesTheSeriesThatEnded(t *testing.T) {
	dir := t.TempDir()
	old := openAt(t, dir, 3)
	run(t, old, `INSERT INTO users (email, password_hash, created_at, updated_at) VALUES ('a@example.com', 'x', '', '')`)
	add := func(title, date, recurrence string, isNextCreated int) {
		t.Helper()
		run(t, old, `INSERT INTO actions (user_id, type, title, progress, date, recurrence, is_next_created, created_at, updated_at)
			VALUES (1, 'other', ?, 'done', ?, nullif(?, ''), ?, '', '')`, title, date, recurrence, isNextCreated)
	}
	add("went on", "2026-01-05", `{"frequency":"weekly","interval":1,"weekdays":[1],"ends":"never","occurrence":1}`, 1)
	add("went on and is over", "2026-01-12", `{"frequency":"weekly","interval":1,"weekdays":[1],"ends":"count","count":2,"occurrence":2}`, 1)
	add("over by its date", "2026-01-05", `{"frequency":"weekly","interval":1,"weekdays":[1],"ends":"until","until":"2026-01-05","occurrence":1}`, 1)
	add("prolonged later", "2026-01-05", `{"frequency":"monthly","interval":1,"ends":"until","until":"2026-09-01","occurrence":1}`, 1)
	add("over between two dates", "2026-01-05", `{"frequency":"weekly","interval":1,"weekdays":[1],"ends":"until","until":"2026-01-08","occurrence":1}`, 1)
	add("another series", "2026-01-06", `{"frequency":"weekly","interval":1,"weekdays":[2],"ends":"never","occurrence":2}`, 0)
	add("went on, the next one repeats otherwise", "2026-02-02", `{"frequency":"daily","interval":1,"weekdays":[],"ends":"never","occurrence":1}`, 1)
	add("went on, its end was moved later", "2026-01-05", `{"frequency":"daily","interval":7,"ends":"until","until":"2026-02-01","occurrence":1}`, 1)
	add("the next one with another end", "2026-01-12", `{"frequency":"daily","interval":7,"ends":"until","until":"2026-06-01","occurrence":2}`, 0)
	add("open", "2026-01-05", `{"frequency":"daily","interval":1,"ends":"never","occurrence":1}`, 0)
	add("no series", "2026-01-05", "", 0)
	run(t, old, `INSERT INTO statuses (user_id, name, name_key, color) VALUES (1, 'Новые', 'новые', 'blue')`)
	run(t, old, `INSERT INTO companies (user_id, name, name_key, created_at, updated_at) VALUES (1, 'Альфа', 'альфа', '', '')`)
	run(t, old, `INSERT INTO applications (user_id, company_id, job_title, status_id, created_at, updated_at) VALUES (1, 1, 'Go', 1, '', '')`)
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}

	conn, err := Open(context.Background(), dir)
	if err != nil {
		t.Fatalf("open the older database: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	kept := []string{}
	err = Each(context.Background(), conn, `SELECT title FROM actions WHERE is_next_created = 1 ORDER BY id`, nil, func(rows *sql.Rows) error {
		var title string
		err := rows.Scan(&title)
		kept = append(kept, title)
		return err
	})
	if got := strings.Join(kept, "; "); err != nil || got != "went on; went on, the next one repeats otherwise; went on, its end was moved later" {
		t.Fatalf("actions with a next instance = %q, %v, want those that have it", got, err)
	}
	var actions, applications int
	if err := conn.QueryRowContext(context.Background(), `SELECT (SELECT count(*) FROM actions), (SELECT count(*) FROM applications)`).
		Scan(&actions, &applications); err != nil || actions != 11 || applications != 1 {
		t.Fatalf("%d actions and %d applications after the upgrade, %v, want 11 and 1", actions, applications, err)
	}
}

func TestINST_7_ADatabaseOfANewerVersionIsRefused(t *testing.T) {
	dir := t.TempDir()
	conn, err := Open(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	run(t, conn, `INSERT INTO goose_db_version (version_id, is_applied) VALUES (9999, 1)`)
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	if conn, err = Open(context.Background(), dir); err == nil {
		_ = conn.Close()
		t.Fatal("an older program opened the data of a newer one")
	}
	if !strings.Contains(err.Error(), "более новой версией") {
		t.Fatalf("error = %v, want it to tell about the newer version", err)
	}
}

func TestINST_7_TwoProcessesMayStartOnOneFolder(t *testing.T) {
	for range 5 {
		dir := t.TempDir()
		var starts sync.WaitGroup
		for range 3 {
			starts.Go(func() {
				conn, err := Open(context.Background(), dir)
				if err != nil {
					t.Errorf("open: %v", err)
					return
				}
				_ = conn.Close()
			})
		}
		starts.Wait()
	}
}

func TestTheDatabaseIsWrittenToTheDiskAndReadOnlyByItsOwner(t *testing.T) {
	dir := t.TempDir()
	conn, err := Open(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	var synchronous int
	if err := conn.QueryRowContext(context.Background(), `PRAGMA synchronous`).Scan(&synchronous); err != nil || synchronous != 2 {
		t.Fatalf("synchronous = %d, %v, want 2 (FULL): a power cut must not lose what was sent", synchronous, err)
	}
	for _, name := range []string{FileName, FileName + "-wal"} {
		info, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Errorf("%s has mode %o, want 600", name, info.Mode().Perm())
		}
	}
}
