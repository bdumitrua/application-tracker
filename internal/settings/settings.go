// Package settings keeps the settings of an account.
package settings

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	// The binary runs where the system has no time zones
	_ "time/tzdata"

	"github.com/bdumitrua/application-tracker-go/internal/db"
)

// Settings are the settings of an account; a key without a row has its default.
type Settings struct {
	// Timezone is set by the browser at the first visit; until then it is UTC.
	Timezone            *string            `json:"timezone"`
	AllDayReminderTime  string             `json:"all_day_reminder_time"`
	DefaultReminders    map[string][]int64 `json:"default_reminders"`
	TelegramConfigured  bool               `json:"telegram_configured"`
	TelegramChatID      *string            `json:"telegram_chat_id"`
	MailingJitter       int64              `json:"mailing_jitter_minutes"`
	MailingPauseMin     int64              `json:"mailing_pause_min_seconds"`
	MailingPauseMax     int64              `json:"mailing_pause_max_seconds"`
	MailingDailyLimit   int64              `json:"mailing_daily_limit"`
	MailingErrorsToStop int64              `json:"mailing_error_threshold"`
}

func defaults() *Settings {
	return &Settings{
		AllDayReminderTime: "10:00",
		DefaultReminders: map[string][]int64{
			"interview": {1440, 60}, "test_task": {1440}, "reach_out": {}, "follow_up": {}, "other": {},
		},
		MailingJitter: 15, MailingPauseMin: 30, MailingPauseMax: 120, MailingDailyLimit: 20, MailingErrorsToStop: 3,
	}
}

// stored maps the keys of the table to the settings.
func (s *Settings) stored() map[string]any {
	return map[string]any{
		"timezone": &s.Timezone, "all_day_reminder_time": &s.AllDayReminderTime, "default_reminders": &s.DefaultReminders,
		"mailing_jitter_minutes": &s.MailingJitter, "mailing_pause_min_seconds": &s.MailingPauseMin,
		"mailing_pause_max_seconds": &s.MailingPauseMax, "mailing_daily_limit": &s.MailingDailyLimit,
		"mailing_error_threshold": &s.MailingErrorsToStop,
	}
}

// Load returns the settings of an account.
func Load(ctx context.Context, conn db.Querier, userID int64) (*Settings, error) {
	loaded := defaults()
	if err := conn.QueryRowContext(ctx, `SELECT telegram_chat_id FROM users WHERE id = ?`, userID).
		Scan(&loaded.TelegramChatID); err != nil {
		return nil, fmt.Errorf("read the chat of an account: %w", err)
	}
	targets := loaded.stored()
	err := db.Each(ctx, conn, `SELECT key, value FROM settings WHERE user_id = ?`, []any{userID}, func(rows *sql.Rows) error {
		var key string
		var value []byte
		if err := rows.Scan(&key, &value); err != nil {
			return err
		}
		if target := targets[key]; target != nil {
			return json.Unmarshal(value, target)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read settings: %w", err)
	}
	return loaded, nil
}

func (s *Settings) save(ctx context.Context, tx *sql.Tx, userID int64) error {
	if err := db.Update(ctx, tx, "users", userID, map[string]any{"telegram_chat_id": s.TelegramChatID}); err != nil {
		return err
	}
	for key, value := range s.stored() {
		encoded, err := json.Marshal(value)
		if err != nil {
			return fmt.Errorf("encode a setting: %w", err)
		}
		if err := db.Exec(ctx, tx, "save a setting", `INSERT INTO settings (user_id, key, value) VALUES (?, ?, ?)
			ON CONFLICT (user_id, key) DO UPDATE SET value = excluded.value`, userID, key, string(encoded)); err != nil {
			return err
		}
	}
	return nil
}

// Location is the time zone of the account.
func (s *Settings) Location() *time.Location {
	if s.Timezone != nil {
		if zone, err := time.LoadLocation(*s.Timezone); err == nil {
			return zone
		}
	}
	return time.UTC
}

// Today is the calendar date of a moment in the time zone of the account, at midnight UTC.
func (s *Settings) Today(now time.Time) time.Time {
	year, month, day := now.In(s.Location()).Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

const momentLayout = "2006-01-02 15:04"

// Moment is when the clocks of a time zone show a wall-clock time "2006-01-02 15:04". A time the clocks skip in spring
// moves forward by the skipped hour, as people expect: 02:30 becomes 03:30.
func Moment(wall string, zone *time.Location) time.Time {
	moment, err := time.ParseInLocation(momentLayout, wall, zone)
	if err != nil || moment.Format(momentLayout) == wall {
		return moment
	}
	_, before := moment.Add(-12 * time.Hour).Zone()
	skipped, _ := time.Parse(momentLayout, wall)
	return skipped.Add(-time.Duration(before) * time.Second).In(zone)
}
