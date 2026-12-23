package mailing

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/settings"
)

const secondsPerMinute = 60

// next is the slot of a chat that comes after a moment and after the last one that was handled.
func (m *Mailing) next(chat *Chat, after time.Time, zone *time.Location) Slot {
	if chat.handled != "" {
		if handled := chat.handled.In(zone); handled.After(after) {
			after = handled
		}
	}
	return m.scheduleOf(chat).Next(after, zone)
}

func (m *Mailing) scheduleOf(chat *Chat) Schedule {
	if chat.OwnSchedule != nil {
		return *chat.OwnSchedule
	}
	return m.Schedule
}

// plan gives a chat its next slot. The chats of a mailing with the same slot share the random delay, so they become due
// together.
func (s *Service) plan(m *Mailing, chat *Chat, owner *settings.Settings) {
	slot := m.next(chat, s.now(), owner.Location())
	chat.planned, chat.NextSendAt = slot, nil
	if slot == "" {
		return
	}
	for _, other := range m.Chats {
		if other != chat && !other.Paused && other.planned == slot && other.NextSendAt != nil {
			chat.NextSendAt = other.NextSendAt
			return
		}
	}
	delay := time.Duration(s.random(owner.MailingJitter*secondsPerMinute+1)) * time.Second
	moment := db.Time(slot.In(owner.Location()).Add(delay))
	chat.NextSendAt = &moment
}

// isStillPlanned tells whether the plan of a chat, made in the time zone was, holds. An edit or new settings keep a slot
// whose time has come and whose delay still runs: planning again from now would drop it without a trace.
func (s *Service) isStillPlanned(m *Mailing, chat *Chat, slot Slot, sendAt *string, owner *settings.Settings, was *time.Location) bool {
	if slot == "" || sendAt == nil || chat.handled >= slot {
		return false
	}
	zone := owner.Location()
	planned := slot.In(zone)
	if m.scheduleOf(chat).Next(planned.Add(-time.Second), zone) != slot {
		return false
	}
	if !slot.In(was).After(s.now()) {
		return true
	}
	moment, err := db.ParseTime(*sendAt)
	latest := planned.Add(time.Duration(owner.MailingJitter) * time.Minute)
	return err == nil && !moment.Before(planned) && !moment.After(latest)
}

// replan brings the planned times of all chats in line with the schedules, the pauses and the settings, and saves them
// together with the status. The time zone was is the one they were planned in.
func (s *Service) replan(ctx context.Context, tx *sql.Tx, m *Mailing, owner *settings.Settings, was *time.Location) error {
	type plan struct {
		slot   Slot
		sendAt *string
	}
	before := map[*Chat]plan{}
	for _, chat := range m.Chats {
		before[chat] = plan{chat.planned, chat.NextSendAt}
		chat.planned, chat.NextSendAt = "", nil
	}
	if m.Status == Active || m.Status == Finished {
		var others []*Chat
		for _, chat := range m.Chats {
			old := before[chat]
			switch {
			case chat.Paused:
			case s.isStillPlanned(m, chat, old.slot, old.sendAt, owner, was):
				chat.planned, chat.NextSendAt = old.slot, old.sendAt
			default:
				others = append(others, chat)
			}
		}
		// After the plans that hold, so a chat of the same time joins their delay
		for _, chat := range others {
			s.plan(m, chat, owner)
		}
	}
	for _, chat := range m.Chats {
		if err := savePlan(ctx, tx, chat); err != nil {
			return err
		}
	}
	return s.refreshStatus(ctx, tx, m, owner)
}

func savePlan(ctx context.Context, tx *sql.Tx, chat *Chat) error {
	return db.Update(ctx, tx, "mailing_chats", chat.ID, map[string]any{
		"planned_slot": string(chat.planned), "next_send_at": chat.NextSendAt, "handled_slot": string(chat.handled),
	})
}

// refreshStatus finishes a mailing that has no sends left in any chat, and brings it back when it got some.
func (s *Service) refreshStatus(ctx context.Context, tx *sql.Tx, m *Mailing, owner *settings.Settings) error {
	if len(m.Chats) == 0 || (m.Status != Active && m.Status != Finished) {
		return nil
	}
	status := Finished
	for _, chat := range m.Chats {
		if chat.NextSendAt != nil || (chat.Paused && m.next(chat, s.now(), owner.Location()) != "") {
			status = Active
		}
	}
	if status == Finished && m.Status == Active {
		isWaiting, err := db.Exists(ctx, tx, `SELECT 1 FROM mailing_sends WHERE mailing_id = ? AND status = 'pending'`, m.ID)
		if err != nil {
			return err
		}
		if isWaiting {
			status = Active
		}
	}
	if status == m.Status {
		return nil
	}
	m.Status = status
	return db.Update(ctx, tx, "mailings", m.ID, map[string]any{"status": status})
}

// SettingsChanged moves the planned times together with the wall clock of the account.
func (s *Service) SettingsChanged(ctx context.Context, tx *sql.Tx, userID int64, before, after *settings.Settings) error {
	if before.Location().String() == after.Location().String() {
		return nil
	}
	ids, err := db.IDs(ctx, tx, `SELECT id FROM mailings WHERE user_id = ? AND status IN ('active', 'finished') ORDER BY id`, userID)
	if err != nil {
		return err
	}
	for _, id := range ids {
		m, err := load(ctx, tx, userID, id)
		if err != nil {
			return err
		}
		if err := s.replan(ctx, tx, m, after, before.Location()); err != nil {
			return err
		}
	}
	return nil
}

// dispatch turns the planned times that have come into sends, one batch for each mailing.
func (s *Service) dispatch(ctx context.Context) error {
	type due struct{ mailingID, userID int64 }
	var found []due
	err := db.Each(ctx, s.conn, `SELECT DISTINCT mailings.id, user_id FROM mailings JOIN mailing_chats ON mailing_id = mailings.id
		WHERE status = 'active' AND paused_reason IS NULL AND next_send_at <= ? ORDER BY mailings.id`, []any{db.Time(s.now())},
		func(rows *sql.Rows) error {
			var one due
			err := rows.Scan(&one.mailingID, &one.userID)
			found = append(found, one)
			return err
		})
	if err != nil {
		return err
	}
	var failures []error
	for _, one := range found {
		failures = append(failures, db.InTx(ctx, s.conn, func(tx *sql.Tx) error { return s.dispatchOne(ctx, tx, one.userID, one.mailingID) }))
	}
	return errors.Join(failures...)
}

func (s *Service) dispatchOne(ctx context.Context, tx *sql.Tx, userID, mailingID int64) error {
	m, err := load(ctx, tx, userID, mailingID)
	if err != nil {
		return err
	}
	owner, err := settings.Load(ctx, tx, userID)
	if err != nil {
		return err
	}
	now := db.Time(s.now())
	var chats []*Chat
	for _, chat := range m.Chats {
		// Read again inside the transaction: another tick may have been here first
		if m.Status == Active && !chat.Paused && chat.NextSendAt != nil && *chat.NextSendAt <= now {
			chats = append(chats, chat)
		}
	}
	if len(chats) == 0 {
		return nil
	}
	if err := s.enqueue(ctx, tx, userID, m, chats, owner, true); err != nil {
		return err
	}
	for _, chat := range chats {
		chat.handled = chat.planned
		s.plan(m, chat, owner)
		if err := savePlan(ctx, tx, chat); err != nil {
			return err
		}
	}
	return s.refreshStatus(ctx, tx, m, owner)
}
