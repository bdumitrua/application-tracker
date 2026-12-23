package settings

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/account"
	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/dictionary"
	"github.com/bdumitrua/application-tracker-go/internal/httpx"
	"github.com/bdumitrua/application-tracker-go/internal/limit"
)

// The limits of the reminders of one action.
const (
	MaxReminders = 5
	MaxOffset    = 43200
)

const testMessage = "Тестовое сообщение: уведомления о задачах приходят сюда."

var chatID = regexp.MustCompile(`^-?\d{1,20}$`)

// ErrUnanswered is in the error of a notifier when the whole message went out and only the answer is missing: sent again,
// it would most likely come twice. With any other error the message did not arrive.
var ErrUnanswered = errors.New("no answer")

// Notifier sends a text to a chat of Telegram.
type Notifier interface {
	Send(ctx context.Context, chatID, text string) error
}

// Change is work that follows a change of the settings, in its transaction.
type Change func(ctx context.Context, tx *sql.Tx, userID int64, before, after *Settings) error

// Service serves the settings.
type Service struct {
	conn *db.DB
	// notifier is nil in an instance without a bot.
	notifier Notifier
	changes  []Change
	tests    *limit.Counter
}

// New returns the service; notifier is nil without a bot.
func New(conn *db.DB, now func() time.Time, notifier Notifier, changes ...Change) *Service {
	return &Service{
		conn: conn, notifier: notifier, changes: changes,
		tests: limit.NewCounter(now, limit.TestMessagesPerMinute, time.Minute),
	}
}

// Routes mounts the API of settings.
func (s *Service) Routes(handle func(pattern string, handler httpx.Handler)) {
	handle("GET /settings", s.show)
	handle("PUT /settings", s.update)
	handle("POST /notifications/test", s.test)
}

func (s *Service) load(ctx context.Context, conn db.Querier) (*Settings, error) {
	loaded, err := Load(ctx, conn, account.Current(ctx).ID)
	if err != nil {
		return nil, err
	}
	loaded.TelegramConfigured = s.notifier != nil && loaded.TelegramChatID != nil
	return loaded, nil
}

func (s *Service) show(w http.ResponseWriter, r *http.Request) error {
	loaded, err := s.load(r.Context(), s.conn)
	if err != nil {
		return err
	}
	return httpx.OK(w, loaded)
}

func (s *Service) update(w http.ResponseWriter, r *http.Request) error {
	in, err := httpx.Body(w, r)
	if err != nil {
		return err
	}
	ctx, userID := r.Context(), account.Current(r.Context()).ID
	var after *Settings
	err = db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		before, err := s.load(ctx, tx)
		if err != nil {
			return err
		}
		if after, err = s.load(ctx, tx); err != nil {
			return err
		}
		after.read(in)
		if err := in.Err(); err != nil {
			return err
		}
		if err := after.save(ctx, tx, userID); err != nil {
			return err
		}
		for _, follow := range s.changes {
			if err := follow(ctx, tx, userID, before, after); err != nil {
				return err
			}
		}
		after, err = s.load(ctx, tx)
		return err
	})
	if err != nil {
		return err
	}
	return httpx.OK(w, after)
}

// read replaces the settings that were sent.
func (s *Settings) read(in *httpx.Input) {
	if in.Has("timezone") {
		s.Timezone = in.Text("timezone", "Часовой пояс", httpx.MaxLine)
		if s.Timezone != nil {
			if _, err := time.LoadLocation(*s.Timezone); err != nil || *s.Timezone == "Local" {
				in.Fail("timezone", "Неизвестный часовой пояс.")
			}
		}
	}
	if in.Has("telegram_chat_id") {
		s.TelegramChatID = nil
		if value := in.Value("telegram_chat_id"); value != nil {
			text := fmt.Sprint(value)
			if !chatID.MatchString(text) {
				in.Fail("telegram_chat_id", "Chat ID состоит из цифр")
			}
			s.TelegramChatID = &text
		}
	}
	if in.Has("all_day_reminder_time") && in.Required("all_day_reminder_time", "Время напоминаний на весь день") {
		if clock := in.Clock("all_day_reminder_time", "Время напоминаний на весь день"); clock != nil {
			s.AllDayReminderTime = *clock
		}
	}
	s.readReminders(in)
	s.readMailing(in)
}

func (s *Settings) readMailing(in *httpx.Input) {
	for _, number := range []struct {
		key, label string
		low, high  int64
		target     *int64
	}{
		{"mailing_jitter_minutes", "Случайный сдвиг", 0, 120, &s.MailingJitter},
		{"mailing_pause_min_seconds", "Минимальная пауза", 5, 3600, &s.MailingPauseMin},
		{"mailing_pause_max_seconds", "Максимальная пауза", 5, 3600, &s.MailingPauseMax},
		{"mailing_daily_limit", "Лимит в сутки", 1, 500, &s.MailingDailyLimit},
		{"mailing_error_threshold", "Ошибок подряд", 1, 20, &s.MailingErrorsToStop},
	} {
		if in.Has(number.key) && in.Required(number.key, number.label) {
			if value := in.Int(number.key, number.label, number.low, number.high); value != nil {
				*number.target = *value
			}
		}
	}
	if s.MailingPauseMin > s.MailingPauseMax {
		field := "mailing_pause_min_seconds"
		if in.Has("mailing_pause_max_seconds") {
			field = "mailing_pause_max_seconds"
		}
		in.Fail(field, "Максимальная пауза не может быть меньше минимальной")
	}
}

// readReminders replaces the default reminders of the action types that were sent; the others stay.
func (s *Settings) readReminders(in *httpx.Input) {
	sent := in.Object("default_reminders", "Напоминания по умолчанию")
	for _, actionType := range sent.Keys() {
		if !slices.Contains(dictionary.ActionTypes, actionType) {
			in.Fail("default_reminders", "Недопустимое значение поля «Напоминания по умолчанию».")
			continue
		}
		offsets := []int64{}
		for i, item := range sent.List(actionType, "Напоминания по умолчанию", MaxReminders) {
			offset, ok := httpx.Whole(item)
			if !ok || offset < 0 || offset > MaxOffset {
				sent.Failf(fmt.Sprintf("%s.%d", actionType, i), "Поле «Напоминание» должно быть от 0 до %d.", MaxOffset)
				continue
			}
			if !slices.Contains(offsets, offset) {
				offsets = append(offsets, offset)
			}
		}
		s.DefaultReminders[actionType] = offsets
	}
}

func (s *Service) test(w http.ResponseWriter, r *http.Request) error {
	loaded, err := s.load(r.Context(), s.conn)
	if err != nil {
		return err
	}
	if s.notifier == nil {
		return httpx.Refuse("telegram", "Telegram не настроен: на сервере не задан токен бота.")
	}
	if loaded.TelegramChatID == nil {
		return httpx.Refuse("telegram", "Сначала сохраните Chat ID.")
	}
	// The bot is one for all accounts, and an account may name a chat that is not its own
	if !s.tests.Take(strconv.FormatInt(account.Current(r.Context()).ID, 10)) {
		return account.ErrTooMany
	}
	if err := s.notifier.Send(r.Context(), *loaded.TelegramChatID, testMessage); err != nil {
		slog.WarnContext(r.Context(), "test notification failed", "error", err)
		return httpx.Refuse("telegram", "Telegram не ответил, попробуйте позже.")
	}
	return httpx.NoContent(w)
}
