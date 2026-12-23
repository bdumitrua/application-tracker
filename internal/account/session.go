package account

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/httpx"
)

const (
	// SessionLife is how long a session lives after its last use.
	SessionLife = 30 * 24 * time.Hour
	// A session is prolonged at most this often, so that reading pages does not write to the database.
	renewAfter = time.Hour
	renewWait  = time.Second
)

// Refusals of the sign-in.
var (
	ErrSignedOut   = &httpx.Error{Status: http.StatusUnauthorized, Message: "Войдите в аккаунт"}
	errCredentials = httpx.Refuse("email", "Неверный email или пароль")
	// ErrTooMany answers any button that was pressed too often.
	ErrTooMany = &httpx.Error{
		Status:  http.StatusTooManyRequests,
		Message: "Слишком много попыток, попробуйте через минуту",
	}
)

// SignIn checks the password and starts a session; the token goes into the cookie.
func (s *Service) SignIn(ctx context.Context, email, password, client string) (string, User, error) {
	email = NormalizeEmail(email)
	key := email + "|" + client
	// The attempt counts before the check, so parallel guesses cannot slip past the limit
	if !s.failures.Take(key) {
		return "", User{}, ErrTooMany
	}
	id, hash, err := s.find(ctx, email)
	if err != nil && !errors.Is(err, ErrUnknown) {
		return "", User{}, err
	}
	known := err == nil
	if !known {
		hash = string(s.decoy)
	}
	leave, ok := s.checks.Enter(ctx, "")
	if !ok {
		return "", User{}, httpx.ErrBusy
	}
	err = bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	leave()
	if err != nil || !known {
		return "", User{}, errCredentials
	}
	s.failures.Clear(key)

	token := rand.Text() + rand.Text()
	now := s.now()
	// The password may have changed during the check, which ended the sessions: then none begins with the old one
	started, err := s.conn.ExecContext(ctx, `INSERT INTO sessions (token_hash, user_id, created_at, last_used_at, expires_at)
		SELECT ?, id, ?, ?, ? FROM users WHERE id = ? AND password_hash = ?`,
		hashToken(token), db.Time(now), db.Time(now), db.Time(now.Add(SessionLife)), id, hash)
	if err != nil {
		return "", User{}, fmt.Errorf("start a session: %w", err)
	}
	if count, err := started.RowsAffected(); err != nil || count == 0 {
		return "", User{}, errCredentials
	}
	return token, User{ID: id, Email: email}, nil
}

// SignOut ends one session.
func (s *Service) SignOut(ctx context.Context, token string) error {
	if _, err := s.conn.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash = ?`, hashToken(token)); err != nil {
		return fmt.Errorf("end a session: %w", err)
	}
	return nil
}

// BySession returns the account of a live session and whether the session was prolonged, so that the cookie has to
// be sent again.
func (s *Service) BySession(ctx context.Context, token string) (user User, renewed bool, err error) {
	var lastUsed string
	now := s.now()
	err = s.conn.QueryRowContext(ctx,
		`SELECT users.id, users.email, sessions.last_used_at
		FROM sessions JOIN users ON users.id = sessions.user_id
		WHERE sessions.token_hash = ? AND sessions.expires_at > ?`,
		hashToken(token), db.Time(now)).Scan(&user.ID, &user.Email, &lastUsed)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, false, ErrSignedOut
	}
	if err != nil {
		return User{}, false, fmt.Errorf("read a session: %w", err)
	}
	used, err := db.ParseTime(lastUsed)
	if err != nil {
		return User{}, false, fmt.Errorf("read a session: %w", err)
	}
	if now.Sub(used) < renewAfter {
		return user, false, nil
	}
	// A long write of another request may hold the database: this one goes on, and the next one prolongs the session
	brief, cancel := context.WithTimeout(ctx, renewWait)
	defer cancel()
	_, err = s.conn.ExecContext(brief, `UPDATE sessions SET last_used_at = ?, expires_at = ? WHERE token_hash = ?`,
		db.Time(now), db.Time(now.Add(SessionLife)), hashToken(token))
	if err != nil {
		slog.WarnContext(ctx, "a session was not prolonged", "error", err)
		return user, false, nil
	}
	return user, true, nil
}

// DropExpired deletes the sessions nobody can use any more.
func (s *Service) DropExpired(ctx context.Context) error {
	if _, err := s.conn.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at <= ?`, db.Time(s.now())); err != nil {
		return fmt.Errorf("drop expired sessions: %w", err)
	}
	return nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
