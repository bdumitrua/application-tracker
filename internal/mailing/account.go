package mailing

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net"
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
	// turnTimeout is how long a request of the interface waits for another one to Telegram.
	turnTimeout = 3 * time.Second
	// noticePause is how soon a notice that did not get through is sent again, noticeLife for how long.
	noticePause = 10 * time.Minute
	noticeLife  = 24 * time.Hour
)

var (
	errDisconnected = httpx.Refuse("telegram", disconnected)
	errBusy         = &httpx.Error{Status: http.StatusServiceUnavailable, Message: "Telegram занят отправкой поста, попробуйте чуть позже"}
)

// takeTurn takes the connection of an account to Telegram: two at a time with one session may cost the session. It waits
// for a request that runs no longer than limit; done gives the turn back.
func (s *Service) takeTurn(ctx context.Context, userID int64, limit time.Duration) (done func(), isFree bool) {
	found, _ := s.turns.LoadOrStore(userID, make(chan struct{}, 1))
	turn, _ := found.(chan struct{})
	done = func() { <-turn }
	select {
	case turn <- struct{}{}:
		return done, true
	default:
	}
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	select {
	case turn <- struct{}{}:
		return done, true
	case <-ctx.Done():
		return nil, false
	}
}

// connection is what is known about the Telegram user of an account.
type connection struct {
	userID      int64
	isConnected bool
	// telegramID is nil for an account that was connected before the id was stored, until Telegram is asked.
	telegramID     *int64
	name, username *string
	connectedAt    string
	checkedAt      string
	waitUntil      *string
	waitMinutes    *int
}

func (s *Service) connection(ctx context.Context, conn db.Querier, userID int64) (*connection, error) {
	found := &connection{userID: userID}
	var isAlive bool
	err := conn.QueryRowContext(ctx, `SELECT telegram_id, name, username, connected_at, checked_at, revoked_at IS NULL, wait_until, wait_minutes
		FROM telegram_accounts WHERE user_id = ?`, userID).
		Scan(&found.telegramID, &found.name, &found.username, &found.connectedAt, &found.checkedAt, &isAlive, &found.waitUntil, &found.waitMinutes)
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
	return db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		before, err := s.connection(ctx, tx, userID)
		if err != nil {
			return err
		}
		// Only a username tells that the user of an account without an id is still the same
		if before.telegramID == nil && before.username != nil && profile.Username != nil && db.Fold(*before.username) == db.Fold(*profile.Username) {
			err = signPosts(ctx, tx, userID, profile.ID)
		} else {
			err = forgetUnsignedPosts(ctx, tx, userID)
		}
		if err != nil {
			return err
		}
		return db.Exec(ctx, tx, "save the Telegram account", `INSERT INTO telegram_accounts (user_id, telegram_id, name, username, connected_at, checked_at)
			VALUES (?1, ?2, ?3, ?4, ?5, ?5) ON CONFLICT (user_id) DO UPDATE SET telegram_id = excluded.telegram_id, name = excluded.name,
			username = excluded.username, connected_at = excluded.connected_at, checked_at = excluded.checked_at, revoked_at = NULL,
			is_unreported = 0, wait_until = NULL, wait_minutes = NULL`, userID, profile.ID, profile.Name, profile.Username, now)
	})
}

// Disconnect forgets the Telegram user of an account.
func (s *Service) Disconnect(ctx context.Context, userID int64) error {
	return db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		return errors.Join(forgetUnsignedPosts(ctx, tx, userID),
			db.Exec(ctx, tx, "forget the Telegram account", `DELETE FROM telegram_accounts WHERE user_id = ?`, userID))
	})
}

const unsignedPosts = ` WHERE last_message_by IS NULL AND last_message_ids <> '[]'
	AND mailing_id IN (SELECT id FROM mailings WHERE user_id = ?)`

// signPosts names the Telegram user whose posts the chats of an account remember, where that is not stored yet.
func signPosts(ctx context.Context, tx *sql.Tx, userID, telegramID int64) error {
	return db.Exec(ctx, tx, "sign the previous posts", `UPDATE mailing_chats SET last_message_by = ?`+unsignedPosts, telegramID, userID)
}

// forgetUnsignedPosts drops the previous posts of nobody knows which Telegram user: another one has other messages, even
// private ones, under the same ids.
func forgetUnsignedPosts(ctx context.Context, tx *sql.Tx, userID int64) error {
	return db.Exec(ctx, tx, "forget the previous posts", `UPDATE mailing_chats SET last_message_ids = '[]'`+unsignedPosts, userID)
}

// recognize keeps what Telegram tells about the user of a session. A login made meanwhile stays.
func (s *Service) recognize(ctx context.Context, tx *sql.Tx, known *connection, profile *Profile) error {
	if known.telegramID == nil {
		if err := signPosts(ctx, tx, known.userID, profile.ID); err != nil {
			return err
		}
	}
	return db.Exec(ctx, tx, "save the Telegram account", `UPDATE telegram_accounts SET telegram_id = ?, name = ?, username = ?, checked_at = ?
		WHERE user_id = ? AND connected_at = ?`, profile.ID, profile.Name, profile.Username, db.Time(s.now()), known.userID, known.connectedAt)
}

// revoke records that Telegram ended the session and says so once. A login made meanwhile stays.
func (s *Service) revoke(ctx context.Context, over *connection) error {
	if err := db.Exec(ctx, s.conn, "record the end of a Telegram session", `UPDATE telegram_accounts SET revoked_at = ?, is_unreported = 1
		WHERE user_id = ? AND connected_at = ? AND revoked_at IS NULL`, db.Time(s.now()), over.userID, over.connectedAt); err != nil {
		return err
	}
	return s.reportEnd(ctx, over.userID)
}

// reportEnd tells the owner that the session is over, unless that is done. It is marked first, as in report.
func (s *Service) reportEnd(ctx context.Context, userID int64) error {
	result, err := s.conn.ExecContext(ctx, `UPDATE telegram_accounts SET is_unreported = 0 WHERE user_id = ? AND is_unreported = 1`, userID)
	if err != nil {
		return fmt.Errorf("mark a reported session: %w", err)
	}
	if changed, err := result.RowsAffected(); err != nil || changed == 0 {
		return err
	}
	isLost, err := s.notify(ctx, userID, "Рассылки остановлены: аккаунт Telegram отключён")
	if err != nil || !isLost {
		return err
	}
	return db.Exec(context.WithoutCancel(ctx), s.conn, "keep a notice", `UPDATE telegram_accounts SET is_unreported = 1
		WHERE user_id = ? AND revoked_at > ?`, userID, db.Time(s.now().Add(-noticeLife)))
}

// notify writes to the owner through the bot, when there is one. isLost tells that the message surely did not arrive; the
// next ones then wait for a while. One that may have arrived is not lost: it is not worth a repeat.
func (s *Service) notify(ctx context.Context, userID int64, text string) (isLost bool, err error) {
	owner, err := settings.Load(ctx, s.conn, userID)
	if err != nil || s.notifier == nil || owner.TelegramChatID == nil {
		return false, err
	}
	failure := s.notifier.Send(ctx, *owner.TelegramChatID, text)
	if failure == nil {
		return false, nil
	}
	slog.WarnContext(ctx, "mailing notification not sent", "error", failure)
	var network net.Error
	if errors.Is(failure, context.DeadlineExceeded) || (errors.As(failure, &network) && network.Timeout()) {
		return false, nil
	}
	s.quiet.Store(userID, s.now().Add(noticePause))
	return true, nil
}

func (s *Service) showAccount(w http.ResponseWriter, r *http.Request) error {
	ctx, userID := r.Context(), account.Current(r.Context()).ID
	found, err := s.connection(ctx, s.conn, userID)
	if err != nil {
		return err
	}
	if found.isConnected && (found.checkedAt < db.Time(s.now().Add(-checkPeriod)) || found.telegramID == nil) {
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

// check asks Telegram whether the session is alive. While Telegram is out of reach or a post goes out the last answer holds.
func (s *Service) check(ctx context.Context, known *connection) error {
	done, isFree := s.takeTurn(ctx, known.userID, 0)
	if !isFree {
		return nil
	}
	defer done()
	limited, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	profile, err := s.telegram.Profile(limited, known.userID)
	if err != nil {
		if refused(ctx, err).IsRevoked {
			return s.revoke(ctx, known)
		}
		return nil
	}
	return db.InTx(ctx, s.conn, func(tx *sql.Tx) error { return s.recognize(ctx, tx, known, profile) })
}

// ask runs a request of the signed-in account to Telegram and turns a refusal into an answer. It does not wait for a post
// that goes out: an upload takes minutes.
func (s *Service) ask(ctx context.Context, known *connection, request func() error, explain func(refusal *TelegramError) string) error {
	done, isFree := s.takeTurn(ctx, known.userID, turnTimeout)
	if !isFree {
		return errBusy
	}
	defer done()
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
