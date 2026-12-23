package mailing

import (
	"context"
	"database/sql"
	"fmt"
	"slices"

	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/files"
	"github.com/bdumitrua/application-tracker-go/internal/httpx"
	"github.com/bdumitrua/application-tracker-go/internal/settings"
)

var errArchived = httpx.Refuse("mailing", "Рассылка в архиве")

// loadEditable returns a mailing that may be changed.
func loadEditable(ctx context.Context, conn db.Querier, userID, id int64) (*Mailing, error) {
	found, err := load(ctx, conn, userID, id)
	if err == nil && found.Status == Archived {
		return nil, errArchived
	}
	return found, err
}

// save writes a sent mailing over an existing one, or adds it when id is 0. It returns the files to remove from the disk.
func (s *Service) save(ctx context.Context, tx *sql.Tx, userID, id int64, sent *sentMailing) (saved *Mailing, dropped []string, err error) {
	owner, err := settings.Load(ctx, tx, userID)
	if err != nil {
		return nil, nil, err
	}
	m, before := &Mailing{Status: Active}, Schedule{}
	if id != 0 {
		if m, err = loadEditable(ctx, tx, userID, id); err != nil {
			return nil, nil, err
		}
		before = m.Schedule
	}
	m.Name, m.Format, m.SendMode, m.Text, m.Schedule = sent.Name, sent.Format, sent.SendMode, sent.Text, sent.Schedule
	if s.hasPassed(m.Schedule, before, owner) {
		return nil, nil, httpx.Refuse("schedule", "Это время уже прошло")
	}
	if err := s.write(ctx, tx, userID, m); err != nil {
		return nil, nil, err
	}
	if dropped, err = bindFiles(ctx, tx, userID, m, sent.fileIDs); err != nil {
		return nil, nil, err
	}
	if err := s.replaceChats(ctx, tx, m, sent.chats, before, owner); err != nil {
		return nil, nil, err
	}
	if err := sent.in.Err(); err != nil {
		return nil, nil, err
	}
	if m.Chats, err = chats(ctx, tx, m.ID); err != nil {
		return nil, nil, err
	}
	if err := s.replan(ctx, tx, m, owner, owner.Location()); err != nil {
		return nil, nil, err
	}
	saved, err = load(ctx, tx, userID, m.ID)
	return saved, dropped, err
}

// hasPassed tells whether a schedule that is new or changed has no time left.
func (s *Service) hasPassed(schedule, before Schedule, owner *settings.Settings) bool {
	return schedule.Type == Once && !schedule.equal(before) && schedule.Next(s.now(), owner.Location()) == ""
}

func (s *Service) write(ctx context.Context, tx *sql.Tx, userID int64, m *Mailing) error {
	schedule, err := encode(m.Schedule)
	if err != nil {
		return err
	}
	now := db.Time(s.now())
	values := map[string]any{
		"name": m.Name, "format": string(m.Format), "send_mode": string(m.SendMode), "text": m.Text, "schedule": schedule, "updated_at": now,
	}
	if m.ID != 0 {
		return db.Update(ctx, tx, "mailings", m.ID, values)
	}
	values["user_id"], values["status"], values["created_at"] = userID, string(m.Status), now
	m.ID, err = db.Insert(ctx, tx, "mailings", values)
	return err
}

// bindFiles makes the files the ones of a mailing, in their order, and deletes the others it had.
func bindFiles(ctx context.Context, tx *sql.Tx, userID int64, m *Mailing, fileIDs []int64) ([]string, error) {
	for position, fileID := range fileIDs {
		isFree, err := db.Exists(ctx, tx, `SELECT 1 FROM mailing_files WHERE id = ? AND user_id = ? AND (mailing_id IS NULL OR mailing_id = ?)`,
			fileID, userID, m.ID)
		if err != nil {
			return nil, err
		}
		if !isFree {
			return nil, httpx.Refuse("file_ids", "Файл недоступен для этой рассылки")
		}
		if err := db.Update(ctx, tx, "mailing_files", fileID, map[string]any{"mailing_id": m.ID, "position": position}); err != nil {
			return nil, err
		}
	}
	const others = ` FROM mailing_files WHERE mailing_id = ? AND id NOT IN (SELECT value FROM json_each(?))`
	dropped, err := files.Paths(ctx, tx, `SELECT path`+others, m.ID, db.List(fileIDs))
	if err != nil {
		return nil, err
	}
	return dropped, db.Exec(ctx, tx, "drop the files of a mailing", `DELETE`+others, m.ID, db.List(fileIDs))
}

func (s *Service) replaceChats(ctx context.Context, tx *sql.Tx, m *Mailing, sent []chatInput, before Schedule, owner *settings.Settings) error {
	existing, kept := map[int64]*Chat{}, []int64{}
	for _, chat := range m.Chats {
		existing[chat.ID] = chat
	}
	targets := map[string]bool{}
	for i := range sent {
		target := sent[i].target()
		if targets[target] {
			return httpx.Refuse("chats", "Чат уже есть в рассылке")
		}
		targets[target] = true
		if sent[i].ID != 0 && (existing[sent[i].ID] == nil || slices.Contains(kept, sent[i].ID)) {
			return httpx.Refuse("chats", "Чат не относится к рассылке")
		}
		kept = append(kept, sent[i].ID)
	}
	for id := range existing {
		if slices.Contains(kept, id) {
			continue
		}
		if err := s.dropPending(ctx, tx, `chat_id = ?`, id); err != nil {
			return err
		}
		if err := db.Delete(ctx, tx, "mailing_chats", id); err != nil {
			return err
		}
	}
	for i := range sent {
		if err := s.saveChat(ctx, tx, m, &sent[i], existing[sent[i].ID], before, owner); err != nil {
			return err
		}
	}
	return nil
}

// generalTopic is the topic every forum has; a post to the chat itself goes there.
const generalTopic = 1

func (c *chatInput) target() string {
	topic := int64(generalTopic)
	if c.TopicID != nil {
		topic = *c.TopicID
	}
	return fmt.Sprintf("%d:%d", c.peerID, topic)
}

// saveChat writes a sent chat; old is its state before, nil for a new one.
func (s *Service) saveChat(ctx context.Context, tx *sql.Tx, m *Mailing, sent *chatInput, old *Chat, before Schedule, owner *settings.Settings) error {
	isNew := old == nil
	if isNew {
		old = &Chat{}
	}
	if sent.keepsPause {
		sent.Paused = old.Paused
	}
	previous := Schedule{}
	if old.OwnSchedule != nil {
		previous = *old.OwnSchedule
	}
	if sent.OwnSchedule != nil && s.hasPassed(*sent.OwnSchedule, previous, owner) {
		sent.in.Fail("own_schedule", "Это время уже прошло")
	}
	own, err := encode(sent.OwnSchedule)
	if err != nil {
		return err
	}
	values := map[string]any{
		"mailing_id": m.ID, "peer_id": sent.peerID, "title": sent.Title, "type": string(sent.Type), "username": sent.Username,
		"topic_id": sent.TopicID, "topic_title": sent.TopicTitle, "own_schedule": nil, "delete_previous": sent.DeletePrevious,
		"paused_reason": nil,
	}
	if sent.OwnSchedule != nil {
		values["own_schedule"] = own
	}
	if sent.Paused {
		values["paused_reason"] = pausedByHand
		if old.PausedReason != nil {
			values["paused_reason"] = *old.PausedReason
		}
	}
	if isNew {
		_, err := db.Insert(ctx, tx, "mailing_chats", values)
		return err
	}
	hasMoved := old.PeerID != fmt.Sprint(sent.peerID) || !same(old.TopicID, sent.TopicID)
	planBefore := &Mailing{Schedule: before}
	if hasMoved || !planBefore.scheduleOf(old).equal(m.scheduleOf(&sent.Chat)) {
		values["handled_slot"] = ""
	}
	if hasMoved || (old.Paused && !sent.Paused) {
		values["consecutive_errors"] = 0
	}
	if hasMoved || (sent.Paused && !old.Paused) {
		if err := s.dropPending(ctx, tx, `chat_id = ?`, old.ID); err != nil {
			return err
		}
	}
	if hasMoved {
		values["last_sent_at"], values["last_message_ids"], values["last_message_by"] = nil, "[]", nil
		// A post in the place before does not hold the next slot
		if err := db.Exec(ctx, tx, "forget the sends to another place", `UPDATE mailing_sends SET is_manual = 0 WHERE chat_id = ?`, old.ID); err != nil {
			return err
		}
	}
	return db.Update(ctx, tx, "mailing_chats", old.ID, values)
}

// changeStatus pauses, resumes or archives a mailing. The sends that wait are dropped: they are not sent later.
func (s *Service) changeStatus(ctx context.Context, tx *sql.Tx, userID int64, m *Mailing, status Status) error {
	if m.Status == status {
		return nil
	}
	m.Status = status
	if err := db.Update(ctx, tx, "mailings", m.ID, map[string]any{"status": string(status), "updated_at": db.Time(s.now())}); err != nil {
		return err
	}
	if status != Active {
		if err := s.dropPending(ctx, tx, `mailing_id = ?`, m.ID); err != nil {
			return err
		}
	}
	owner, err := settings.Load(ctx, tx, userID)
	if err != nil {
		return err
	}
	return s.replan(ctx, tx, m, owner, owner.Location())
}

const unavailable = "Пропущено: рассылка или чат недоступны"

// dropPending skips the sends that have not started; one that is going out right now looks again itself before it posts.
// Of a send whose files waited the text is out.
func (s *Service) dropPending(ctx context.Context, tx *sql.Tx, where string, id int64) error {
	return db.Exec(ctx, tx, "skip waiting sends", `UPDATE mailing_sends SET status = 'skipped', reason = ?,
			warning = CASE WHEN message_ids = '[]' THEN warning ELSE concat_ws('. ', warning, ?) END,
			files = CASE WHEN message_ids = '[]' THEN files ELSE '[]' END
		WHERE status = 'pending' AND attempted_at IS NULL AND `+where, unavailable, textAlone, id)
}
