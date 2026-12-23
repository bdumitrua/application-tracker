package mailing

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/account"
	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/httpx"
	"github.com/bdumitrua/application-tracker-go/internal/settings"
)

const (
	disconnected = "Аккаунт Telegram не подключён"
	// checkPeriod is how old the last answer about a session may be before Telegram is asked again.
	checkPeriod  = 10 * time.Minute
	checkTimeout = 5 * time.Second
)

var errDisconnected = httpx.Refuse("telegram", disconnected)

// connection is what is known about the Telegram user of an account.
type connection struct {
	userID         int64
	isConnected    bool
	name, username *string
	connectedAt    string
	checkedAt      string
	waitUntil      *string
	waitMinutes    *int
}

func (s *Service) connection(ctx context.Context, conn db.Querier, userID int64) (*connection, error) {
	found := &connection{userID: userID}
	var isAlive bool
	err := conn.QueryRowContext(ctx, `SELECT name, username, connected_at, checked_at, revoked_at IS NULL, wait_until, wait_minutes
		FROM telegram_accounts WHERE user_id = ?`, userID).
		Scan(&found.name, &found.username, &found.connectedAt, &found.checkedAt, &isAlive, &found.waitUntil, &found.waitMinutes)
	if errors.Is(err, sql.ErrNoRows) {
		return found, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the Telegram account: %w", err)
	}
	found.isConnected = isAlive && s.telegram != nil
	return found, nil
}

// Connect records the Telegram user an account has signed in as.
func (s *Service) Connect(ctx context.Context, userID int64, profile *Profile) error {
	now := db.Time(s.now())
	return db.Exec(ctx, s.conn, "save the Telegram account", `INSERT INTO telegram_accounts (user_id, name, username, connected_at, checked_at)
		VALUES (?1, ?2, ?3, ?4, ?4) ON CONFLICT (user_id) DO UPDATE SET name = excluded.name, username = excluded.username,
		connected_at = excluded.connected_at, checked_at = excluded.checked_at, revoked_at = NULL, wait_until = NULL, wait_minutes = NULL`,
		userID, profile.Name, profile.Username, now)
}

// Disconnect forgets the Telegram user of an account.
func (s *Service) Disconnect(ctx context.Context, userID int64) error {
	return db.Exec(ctx, s.conn, "forget the Telegram account", `DELETE FROM telegram_accounts WHERE user_id = ?`, userID)
}

// revoke records that Telegram ended the session and says so once. A login made meanwhile stays.
func (s *Service) revoke(ctx context.Context, over *connection) error {
	result, err := s.conn.ExecContext(ctx, `UPDATE telegram_accounts SET revoked_at = ?
		WHERE user_id = ? AND connected_at = ? AND revoked_at IS NULL`, db.Time(s.now()), over.userID, over.connectedAt)
	if err != nil {
		return fmt.Errorf("record the end of a Telegram session: %w", err)
	}
	if changed, err := result.RowsAffected(); err != nil || changed == 0 {
		return err
	}
	return s.notify(ctx, over.userID, "Рассылки остановлены: аккаунт Telegram отключён")
}

// notify writes to the owner through the bot, when there is one. A message that does not get through is only logged.
func (s *Service) notify(ctx context.Context, userID int64, text string) error {
	owner, err := settings.Load(ctx, s.conn, userID)
	if err != nil || s.notifier == nil || owner.TelegramChatID == nil {
		return err
	}
	if err := s.notifier.Send(ctx, *owner.TelegramChatID, text); err != nil {
		slog.WarnContext(ctx, "mailing notification not sent", "error", err)
	}
	return nil
}

func (s *Service) showAccount(w http.ResponseWriter, r *http.Request) error {
	ctx, userID := r.Context(), account.Current(r.Context()).ID
	found, err := s.connection(ctx, s.conn, userID)
	if err != nil {
		return err
	}
	if found.isConnected && found.checkedAt < db.Time(s.now().Add(-checkPeriod)) {
		if err := s.check(ctx, found); err != nil {
			return err
		}
		if found, err = s.connection(ctx, s.conn, userID); err != nil {
			return err
		}
	}
	shown := map[string]any{"connected": found.isConnected, "name": nil, "username": nil}
	if found.isConnected {
		shown["name"], shown["username"] = found.name, found.username
	}
	return httpx.OK(w, shown)
}

// check asks Telegram whether the session is alive. While Telegram is out of reach the last answer holds.
func (s *Service) check(ctx context.Context, known *connection) error {
	limited, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	profile, err := s.telegram.Profile(limited, known.userID)
	if err != nil {
		if refused(ctx, err).IsRevoked {
			return s.revoke(ctx, known)
		}
		return nil
	}
	return db.Exec(ctx, s.conn, "save the Telegram account", `UPDATE telegram_accounts SET name = ?, username = ?, checked_at = ?
		WHERE user_id = ? AND connected_at = ?`, profile.Name, profile.Username, db.Time(s.now()), known.userID, known.connectedAt)
}

// ask runs a request of the signed-in account to Telegram and turns a refusal into an answer.
func (s *Service) ask(ctx context.Context, known *connection, request func() error, explain func(refusal *TelegramError) string) error {
	err := request()
	if err == nil {
		return nil
	}
	refusal := refused(ctx, err)
	if refusal.IsRevoked {
		return errors.Join(errDisconnected, s.revoke(ctx, known))
	}
	return &httpx.Error{Status: http.StatusServiceUnavailable, Message: explain(refusal)}
}

func outOfReach(*TelegramError) string { return (&TelegramError{Code: CodeUnavailable}).Reason() }

func (s *Service) dialogs(w http.ResponseWriter, r *http.Request) error {
	ctx, userID := r.Context(), account.Current(r.Context()).ID
	known, err := s.connection(ctx, s.conn, userID)
	if err != nil {
		return err
	}
	if !known.isConnected {
		return errDisconnected
	}
	found := []Dialog{}
	if err := s.ask(ctx, known, func() (err error) { found, err = s.telegram.Dialogs(ctx, userID); return err }, outOfReach); err != nil {
		return err
	}
	return httpx.OK(w, found)
}

// topics lists the topics of a forum. An account without Telegram has no chats, so for it none is found.
func (s *Service) topics(w http.ResponseWriter, r *http.Request) error {
	ctx, userID := r.Context(), account.Current(r.Context()).ID
	known, err := s.connection(ctx, s.conn, userID)
	if err != nil {
		return err
	}
	forumID, isValid := parsePeerID(r.PathValue("peer_id"))
	if !known.isConnected || !isValid {
		return httpx.ErrNotFound
	}
	found := []Topic{}
	if err := s.ask(ctx, known, func() (err error) { found, err = s.telegram.Topics(ctx, userID, forumID); return err }, outOfReach); err != nil {
		return err
	}
	return httpx.OK(w, found)
}
