package account_test

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/bdumitrua/application-tracker-go/internal/account"
	"github.com/bdumitrua/application-tracker-go/internal/db"
)

func open(t *testing.T) (*account.Service, *sql.DB) {
	t.Helper()
	conn, err := db.Open(context.Background(), t.TempDir())
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	accounts, err := account.New(conn, time.Now, bcrypt.MinCost)
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	return accounts, conn
}

func names(t *testing.T, conn *sql.DB, query string, args ...any) []string {
	t.Helper()
	rows, err := conn.QueryContext(context.Background(), query, args...)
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
	return got
}

func TestAUTH_9_ANewAccountGetsTheDefaults(t *testing.T) {
	accounts, conn := open(t)
	user, err := accounts.Create(context.Background(), " You@Example.com ", "12345678")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if user.Email != "you@example.com" {
		t.Fatalf("email = %q", user.Email)
	}
	statuses := names(t, conn, `SELECT name || ' ' || color FROM statuses WHERE user_id = ? ORDER BY position`, user.ID)
	if want := []string{
		"Хочу откликнуться slate", "Откликнулся blue", "Скрининг cyan", "Тестовое violet",
		"Интервью amber", "Оффер emerald", "Отказ rose", "Архив slate",
	}; !slices.Equal(statuses, want) {
		t.Errorf("stages = %v, want %v", statuses, want)
	}
	sources := names(t, conn, `SELECT name FROM sources WHERE user_id = ? ORDER BY position`, user.ID)
	if want := []string{
		"hh.ru", "LinkedIn", "Telegram", "Хабр Карьера", "Сайт компании", "Рекомендация", "Почта",
	}; !slices.Equal(sources, want) {
		t.Errorf("sources = %v, want %v", sources, want)
	}
}

func TestAUTH_9_CreateRefusesAndSavesNothing(t *testing.T) {
	tests := map[string]struct {
		email, password string
		want            error
	}{
		"taken email":        {"TAKEN@example.com", "12345678", account.ErrEmailTaken},
		"not an email":       {"you", "12345678", account.ErrEmailInvalid},
		"email with a name":  {"You <you@example.com>", "12345678", account.ErrEmailInvalid},
		"7 characters":       {"you@example.com", "парольь", account.ErrTooShort},
		"more than 72 bytes": {"you@example.com", strings.Repeat("a", 73), account.ErrTooLong},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			accounts, _ := open(t)
			if _, err := accounts.Create(context.Background(), "taken@example.com", "12345678"); err != nil {
				t.Fatalf("create: %v", err)
			}
			if _, err := accounts.Create(context.Background(), test.email, test.password); !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
			users, err := accounts.List(context.Background())
			if err != nil || len(users) != 1 {
				t.Fatalf("accounts = %v, %v, want only the first", users, err)
			}
		})
	}
}

func TestAUTH_9_SetEmailKeepsTheAccount(t *testing.T) {
	accounts, _ := open(t)
	ctx := context.Background()
	user, err := accounts.Create(ctx, "old@example.com", "12345678")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := accounts.SetEmail(ctx, "Old@example.com", " New@example.com"); err != nil {
		t.Fatalf("set the email: %v", err)
	}
	if found, err := accounts.ByEmail(ctx, "new@example.com"); err != nil || found.ID != user.ID {
		t.Fatalf("found = %+v, %v, want id %d", found, err, user.ID)
	}
	if err := accounts.SetEmail(ctx, "old@example.com", "third@example.com"); !errors.Is(err, account.ErrUnknown) {
		t.Fatalf("error = %v, want %v", err, account.ErrUnknown)
	}
}

func TestAPasswordHashedByLaravelStillWorks(t *testing.T) {
	accounts, conn := open(t)
	ctx := context.Background()
	if _, err := accounts.Create(ctx, "you@example.com", "12345678"); err != nil {
		t.Fatalf("create: %v", err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("old password"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	// The same algorithm under the prefix PHP writes
	php := "$2y$" + strings.TrimPrefix(string(hash), "$2a$")
	if _, err := conn.ExecContext(ctx, `UPDATE users SET password_hash = ?`, php); err != nil {
		t.Fatalf("update: %v", err)
	}
	if _, _, err := accounts.SignIn(ctx, "you@example.com", "old password", "192.0.2.1"); err != nil {
		t.Fatalf("sign in: %v", err)
	}
}

func TestAUTH_16_ASignInDuringAPasswordChangeGetsNoSession(t *testing.T) {
	accounts, conn := open(t)
	ctx := context.Background()
	if _, err := accounts.Create(ctx, "you@example.com", "12345678"); err != nil {
		t.Fatal(err)
	}
	// A slow hash: the password changes while it is being checked
	slow, err := bcrypt.GenerateFromPassword([]byte("old password"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(ctx, `UPDATE users SET password_hash = ?`, string(slow)); err != nil {
		t.Fatal(err)
	}
	signedIn := make(chan string)
	go func() {
		token, _, _ := accounts.SignIn(ctx, "you@example.com", "old password", "192.0.2.1")
		signedIn <- token
	}()
	time.Sleep(20 * time.Millisecond)
	if err := accounts.SetPassword(ctx, "you@example.com", "new password"); err != nil {
		t.Fatal(err)
	}
	if token := <-signedIn; token != "" {
		if _, _, err := accounts.BySession(ctx, token); err == nil {
			t.Fatal("the old password started a session that outlives it")
		}
	}
}
