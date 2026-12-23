package action

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http/httptrace"
	"sync/atomic"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/settings"
)

const (
	// sendWindow is how late a reminder may still be sent; an older one is dropped.
	sendWindow   = 10 * time.Minute
	sendAttempts = 3
	momentLayout = "2006-01-02 15:04"
)

const minutesPerDay = 24 * 60

// watch follows the request of a notifier. After a failure isUnanswered tells that the whole message went out and only the
// answer is missing: sent again, it would most likely come twice.
func watch(ctx context.Context) (watched context.Context, isUnanswered func() bool) {
	var written, answered atomic.Bool
	return httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{
		WroteRequest:         func(info httptrace.WroteRequestInfo) { written.Store(info.Err == nil) },
		GotFirstResponseByte: func() { answered.Store(true) },
	}), func() bool { return written.Load() && !answered.Load() }
}

// Reminder is either so many minutes before the action or at an exact wall-clock time.
type Reminder struct {
	ID            int64   `json:"id"`
	OffsetMinutes *int64  `json:"offset_minutes"`
	At            *string `json:"at"`
	SentAt        *string `json:"sent_at"`
}

// schedule turns the wall clock of an account into moments.
type schedule struct {
	zone *time.Location
	// allDayTime is when an action without a time counts from.
	allDayTime string
}

func scheduleOf(s *settings.Settings) schedule { return schedule{s.Location(), s.AllDayReminderTime} }

// fireAt is the moment of a reminder, or nil while an offset has no date to count from. Whole days of an offset are
// calendar days, so "a day before" keeps the wall-clock time when the clocks change.
func (s schedule) fireAt(date, clock *string, reminder *Reminder) *string {
	var moment time.Time
	if reminder.At != nil {
		moment = settings.Moment(*reminder.At, s.zone)
	} else {
		if date == nil {
			return nil
		}
		if clock == nil {
			clock = &s.allDayTime
		}
		day, _ := time.Parse(time.DateOnly, *date)
		offset := int(*reminder.OffsetMinutes)
		day = day.AddDate(0, 0, -(offset / minutesPerDay))
		moment = settings.Moment(day.Format(time.DateOnly)+" "+*clock, s.zone).Add(-time.Duration(offset%minutesPerDay) * time.Minute)
	}
	text := db.Time(moment)
	return &text
}

// syncReminders replaces the reminders of an action. One with the id, definition and moment it had keeps its state; any
// other waits again, or is dropped at once when its moment has passed.
func (s *Service) syncReminders(ctx context.Context, tx *sql.Tx, actionID int64, date, clock *string, wanted []Reminder, plan schedule) error {
	now, kept := db.Time(s.now()), []int64{}
	for i := range wanted {
		one := &wanted[i]
		fireAt := plan.fireAt(date, clock, one)
		unchanged, err := db.Exists(ctx, tx, `SELECT 1 FROM action_reminders WHERE id = ? AND action_id = ?
			AND offset_minutes IS ? AND fire_at_local IS ? AND fire_at IS ?`, one.ID, actionID, one.OffsetMinutes, one.At, fireAt)
		if err != nil {
			return err
		}
		if unchanged {
			kept = append(kept, one.ID)
			continue
		}
		var skippedAt *string
		if fireAt != nil && *fireAt <= now {
			skippedAt = &now
		}
		id, err := db.Insert(ctx, tx, "action_reminders", map[string]any{
			"action_id": actionID, "offset_minutes": one.OffsetMinutes, "fire_at_local": one.At, "fire_at": fireAt,
			"skipped_at": skippedAt,
		})
		if err != nil {
			return err
		}
		kept = append(kept, id)
	}
	return db.Exec(ctx, tx, "drop old reminders", `DELETE FROM action_reminders WHERE action_id = ?
		AND id NOT IN (SELECT value FROM json_each(?))`, actionID, db.List(kept))
}

const pending = `sent_at IS NULL AND skipped_at IS NULL AND failed_at IS NULL`

// SettingsChanged moves the waiting reminders together with the wall clock of the account, those of closed actions too:
// a closed action may be opened again.
func (s *Service) SettingsChanged(ctx context.Context, tx *sql.Tx, userID int64, before, after *settings.Settings) error {
	if before.Location().String() == after.Location().String() && before.AllDayReminderTime == after.AllDayReminderTime {
		return nil
	}
	plan, now, moved := scheduleOf(after), db.Time(s.now()), map[int64]*string{}
	err := db.Each(ctx, tx, `SELECT action_reminders.id, offset_minutes, fire_at_local, date, time
		FROM action_reminders JOIN actions ON actions.id = action_id
		WHERE user_id = ? AND `+pending+` AND `+visible, []any{userID}, func(rows *sql.Rows) error {
		var one Reminder
		var date, clock *string
		err := rows.Scan(&one.ID, &one.OffsetMinutes, &one.At, &date, &clock)
		moved[one.ID] = plan.fireAt(date, clock, &one)
		return err
	})
	if err != nil {
		return fmt.Errorf("list waiting reminders: %w", err)
	}
	for id, fireAt := range moved {
		var skippedAt *string
		if fireAt != nil && *fireAt <= now {
			skippedAt = &now
		}
		if err := db.Update(ctx, tx, "action_reminders", id, map[string]any{"fire_at": fireAt, "skipped_at": skippedAt}); err != nil {
			return err
		}
	}
	return nil
}

// SendDue sends the reminders whose moment has come, those of closed and hidden actions and the missed ones left out.
// It runs every minute; a failed one is tried again by the next runs.
func (s *Service) SendDue(ctx context.Context) error {
	now := s.now()
	if err := db.Exec(ctx, s.conn, "drop pointless reminders", `UPDATE action_reminders SET skipped_at = ?1
		WHERE `+pending+` AND fire_at <= ?1 AND (fire_at < ?2
			OR action_id NOT IN (SELECT id FROM actions WHERE `+open+` AND `+visible+`))`,
		db.Time(now), db.Time(now.Add(-sendWindow))); err != nil {
		return err
	}
	due, err := db.IDs(ctx, s.conn, `SELECT id FROM action_reminders WHERE `+pending+` AND fire_at <= ? ORDER BY fire_at, id`, db.Time(now))
	if err != nil {
		return err
	}
	var failures []error
	for _, id := range due {
		if err := s.send(ctx, id); err != nil {
			failures = append(failures, fmt.Errorf("reminder %d: %w", id, err))
		}
	}
	return errors.Join(failures...)
}

// send sends one reminder. The attempt is written before the message goes out: an instance that dies in between tries at
// most sendAttempts times.
func (s *Service) send(ctx context.Context, id int64) error {
	var actionID, userID, attempts int64
	var offset *int64
	err := s.conn.QueryRowContext(ctx, `SELECT actions.id, user_id, offset_minutes, attempts FROM action_reminders
		JOIN actions ON actions.id = action_id WHERE action_reminders.id = ?`, id).Scan(&actionID, &userID, &offset, &attempts)
	if errors.Is(err, sql.ErrNoRows) {
		// Deleted while the reminders before it were going out
		return nil
	}
	if err != nil {
		return fmt.Errorf("read a reminder: %w", err)
	}
	owner, err := settings.Load(ctx, s.conn, userID)
	if err != nil {
		return err
	}
	now := db.Time(s.now())
	if s.notifier == nil || owner.TelegramChatID == nil {
		return db.Update(ctx, s.conn, "action_reminders", id, map[string]any{"skipped_at": now})
	}
	// It may have been closed while the reminders before it were going out
	found, err := load(ctx, s.conn, userID, `actions.id = ? AND `+open, []any{actionID})
	if err != nil || len(found) == 0 {
		return err
	}
	attempts++
	if err := db.Update(ctx, s.conn, "action_reminders", id, map[string]any{"attempts": attempts}); err != nil {
		return err
	}
	text := message(found[0], offset, owner.Today(s.now()), s.publicURL)
	watched, isUnanswered := watch(ctx)
	err = s.notifier.Send(watched, *owner.TelegramChatID, text)
	if err != nil && isUnanswered() {
		slog.WarnContext(ctx, "no answer about a reminder, it counts as sent", "reminder", id, "error", err)
	} else if err != nil {
		slog.WarnContext(ctx, "reminder not sent", "reminder", id, "attempt", attempts, "error", err)
		if attempts < sendAttempts {
			return nil
		}
		slog.ErrorContext(ctx, "reminder failed", "reminder", id)
		return db.Update(ctx, s.conn, "action_reminders", id, map[string]any{"failed_at": now})
	}
	// The message is out: this is written even when the server stops now, or it would go out again
	return db.Update(context.WithoutCancel(ctx), s.conn, "action_reminders", id, map[string]any{"sent_at": now})
}
