// Package account holds the people who use an instance: their passwords, sessions and what a new one starts with.
package account

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/limit"
)

const (
	minPassword = 8  // characters
	maxPassword = 72 // bytes, what bcrypt reads
	maxEmail    = 254
	maxFailures = 5 // sign-ins of an email from one client within a minute (AUTH-3)
)

// Refusal is a reason a command was not carried out, in the words shown to the person.
type Refusal string

func (r Refusal) Error() string { return string(r) }

// What the account commands refuse.
const (
	ErrUnknown      Refusal = "Пользователь не найден"
	ErrEmailTaken   Refusal = "Такой email уже занят"
	ErrEmailInvalid Refusal = "Неверный email"
	ErrTooShort     Refusal = "Пароль должен быть не короче 8 символов"
	ErrTooLong      Refusal = "Пароль слишком длинный: не больше 72 байт"
)

// User is an account as the API shows it.
type User struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
}

// Service keeps accounts and their sessions.
type Service struct {
	conn *sql.DB
	now  func() time.Time
	cost int
	// failures counts the failed sign-ins of an email and a client, signIns every one of a client.
	failures, signIns *limit.Counter
	// checks lets a few passwords be checked at once.
	checks *limit.Gate
	// decoy is compared with when the email is unknown, so both answers take the same time.
	decoy []byte
}

// New returns the service; cost is the bcrypt cost of new passwords.
func New(conn *sql.DB, now func() time.Time, cost int) (*Service, error) {
	decoy, err := bcrypt.GenerateFromPassword([]byte("no such account"), cost)
	if err != nil {
		return nil, fmt.Errorf("prepare the password check: %w", err)
	}
	return &Service{
		conn: conn, now: now, cost: cost, decoy: decoy,
		failures: limit.NewCounter(now, maxFailures, time.Minute),
		signIns:  limit.NewCounter(now, limit.SignInsPerMinute, time.Minute),
		checks:   limit.NewGate(limit.PasswordsAtOnce, limit.Patience),
	}, nil
}

// Create adds an account with the default stages and sources; settings read as their defaults until changed.
func (s *Service) Create(ctx context.Context, email, password string) (User, error) {
	email, err := s.freeEmail(ctx, email)
	if err != nil {
		return User{}, err
	}
	hash, err := s.hash(password)
	if err != nil {
		return User{}, err
	}
	user := User{Email: email}
	err = db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		now := db.Time(s.now())
		err := tx.QueryRowContext(ctx, `INSERT INTO users (email, password_hash, created_at, updated_at) VALUES (?, ?, ?, ?)
			ON CONFLICT (email) DO NOTHING RETURNING id`, email, hash, now, now).Scan(&user.ID)
		if errors.Is(err, sql.ErrNoRows) {
			// Another command took it while the password was being hashed
			return ErrEmailTaken
		}
		if err != nil {
			return fmt.Errorf("add an account: %w", err)
		}
		return addDefaults(ctx, tx, user.ID)
	})
	return user, err
}

// SetPassword replaces the password and ends every session of the account.
func (s *Service) SetPassword(ctx context.Context, email, password string) error {
	id, _, err := s.find(ctx, NormalizeEmail(email))
	if err != nil {
		return err
	}
	hash, err := s.hash(password)
	if err != nil {
		return err
	}
	return db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx,
			`UPDATE users SET password_hash = ?, updated_at = ? WHERE id = ?`, hash, db.Time(s.now()), id)
		if err != nil {
			return fmt.Errorf("save a password: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ?`, id); err != nil {
			return fmt.Errorf("end sessions: %w", err)
		}
		return nil
	})
}

// SetEmail changes the email of an account.
func (s *Service) SetEmail(ctx context.Context, email, newEmail string) error {
	id, _, err := s.find(ctx, NormalizeEmail(email))
	if err != nil {
		return err
	}
	newEmail, err = s.freeEmail(ctx, newEmail)
	if err != nil {
		return err
	}
	_, err = s.conn.ExecContext(ctx,
		`UPDATE users SET email = ?, updated_at = ? WHERE id = ?`, newEmail, db.Time(s.now()), id)
	if err != nil {
		return fmt.Errorf("save an email: %w", err)
	}
	return nil
}

// List returns every account in the order of creation.
func (s *Service) List(ctx context.Context) ([]User, error) {
	rows, err := s.conn.QueryContext(ctx, `SELECT id, email FROM users ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list accounts: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var users []User
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Email); err != nil {
			return nil, fmt.Errorf("list accounts: %w", err)
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

// ByEmail finds an account.
func (s *Service) ByEmail(ctx context.Context, email string) (User, error) {
	email = NormalizeEmail(email)
	id, _, err := s.find(ctx, email)
	return User{ID: id, Email: email}, err
}

// NormalizeEmail is the form in which emails are stored and compared.
func NormalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

func (s *Service) find(ctx context.Context, email string) (id int64, hash string, err error) {
	err = s.conn.QueryRowContext(ctx, `SELECT id, password_hash FROM users WHERE email = ?`, email).Scan(&id, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", ErrUnknown
	}
	if err != nil {
		return 0, "", fmt.Errorf("find an account: %w", err)
	}
	return id, hash, nil
}

func (s *Service) freeEmail(ctx context.Context, email string) (string, error) {
	email = NormalizeEmail(email)
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || len(email) > maxEmail {
		return "", ErrEmailInvalid
	}
	if _, _, err := s.find(ctx, email); err == nil {
		return "", ErrEmailTaken
	} else if !errors.Is(err, ErrUnknown) {
		return "", err
	}
	return email, nil
}

func (s *Service) hash(password string) (string, error) {
	if utf8.RuneCountInString(password) < minPassword {
		return "", ErrTooShort
	}
	if len(password) > maxPassword {
		return "", ErrTooLong
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), s.cost)
	if err != nil {
		return "", fmt.Errorf("hash a password: %w", err)
	}
	return string(hash), nil
}
