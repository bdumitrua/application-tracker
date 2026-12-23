// Package mailing posts texts and files to the Telegram chats of an account on a schedule, as its own Telegram user.
package mailing

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/files"
	"github.com/bdumitrua/application-tracker-go/internal/httpx"
	"github.com/bdumitrua/application-tracker-go/internal/settings"
)

// Status is the state of a mailing.
type Status string

// The states of a mailing.
const (
	Active   Status = "active"
	Paused   Status = "paused"
	Finished Status = "finished"
	Archived Status = "archived"
)

// SendMode tells what of a mailing is posted.
type SendMode string

// The send modes: the text, the files, the text as the caption of the files, or the text and then the files.
const (
	OnlyText  SendMode = "text"
	OnlyFiles SendMode = "files"
	Caption   SendMode = "caption"
	Separate  SendMode = "separate"
)

var sendModes = []SendMode{OnlyText, OnlyFiles, Caption, Separate}

func (m SendMode) hasText() bool  { return m != OnlyFiles }
func (m SendMode) hasFiles() bool { return m != OnlyText }

// Why a chat is paused.
const (
	pausedByHand   = "manual"
	pausedByErrors = "errors"
)

// Chat is a chat of a mailing.
type Chat struct {
	ID                int64     `json:"id"`
	PeerID            string    `json:"peer_id"`
	Title             string    `json:"title"`
	Type              ChatType  `json:"type"`
	Username          *string   `json:"username"`
	TopicID           *int64    `json:"topic_id"`
	TopicTitle        *string   `json:"topic_title"`
	OwnSchedule       *Schedule `json:"own_schedule"`
	DeletePrevious    bool      `json:"delete_previous"`
	Paused            bool      `json:"paused"`
	PausedReason      *string   `json:"paused_reason"`
	ConsecutiveErrors int64     `json:"consecutive_errors"`
	LastSentAt        *string   `json:"last_sent_at"`
	NextSendAt        *string   `json:"next_send_at"`

	lastMessageIDs []int
	// lastMessageBy is the Telegram user who posted them, nil when it is not stored.
	lastMessageBy *int64
	planned       Slot
	handled       Slot
}

// isSamePlace tells whether two states of a chat post to the same chat and topic.
func (c *Chat) isSamePlace(other *Chat) bool {
	return c.PeerID == other.PeerID && same(c.TopicID, other.TopicID)
}

// Mailing is a mailing with its files and chats.
type Mailing struct {
	ID         int64        `json:"id"`
	Name       string       `json:"name"`
	Status     Status       `json:"status"`
	Format     Format       `json:"format"`
	SendMode   SendMode     `json:"send_mode"`
	Text       string       `json:"text"`
	Files      []files.File `json:"files"`
	Schedule   Schedule     `json:"schedule"`
	Chats      []*Chat      `json:"chats"`
	NextSendAt *string      `json:"next_send_at"`
	LastSentAt *string      `json:"last_sent_at"`
	CanDelete  bool         `json:"can_delete"`
	CreatedAt  string       `json:"created_at"`
	UpdatedAt  string       `json:"updated_at"`
}

// ListItem is a mailing in the list.
type ListItem struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	Status     Status  `json:"status"`
	ChatsCount int     `json:"chats_count"`
	NextSendAt *string `json:"next_send_at"`
	LastSentAt *string `json:"last_sent_at"`
	CanDelete  bool    `json:"can_delete"`
	CreatedAt  string  `json:"created_at"`
}

// Random returns a random number from 0 up to limit, limit excluded.
type Random func(limit int64) int64

// Service keeps the mailings and sends them.
type Service struct {
	conn  *sql.DB
	now   func() time.Time
	store *files.Store
	// telegram is nil in an instance without the keys of the Telegram API.
	telegram Telegram
	// notifier is nil in an instance without a bot.
	notifier settings.Notifier
	random   Random
	// sending holds the accounts whose posts go out right now: they go one by one.
	sending sync.Map
	// turns hold one connection to Telegram for each account.
	turns sync.Map
	// quiet holds until when no notice goes to an account: the last one did not get through.
	quiet sync.Map
}

// New returns the service; telegram and notifier may be nil.
func New(conn *sql.DB, now func() time.Time, store *files.Store, telegram Telegram, notifier settings.Notifier, random Random) *Service {
	return &Service{conn: conn, now: now, store: store, telegram: telegram, notifier: notifier, random: random}
}

const nextSendAt = `(SELECT min(next_send_at) FROM mailing_chats WHERE mailing_id = mailings.id AND mailings.status = 'active')`

func list(ctx context.Context, conn db.Querier, userID int64) ([]ListItem, error) {
	found := []ListItem{}
	err := db.Each(ctx, conn, `SELECT id, name, status, (SELECT count(*) FROM mailing_chats WHERE mailing_id = mailings.id), `+nextSendAt+`,
			last_sent_at, NOT EXISTS (SELECT 1 FROM mailing_sends WHERE mailing_id = mailings.id), created_at
		FROM mailings WHERE user_id = ? ORDER BY created_at DESC, id DESC`, []any{userID}, func(rows *sql.Rows) error {
		var one ListItem
		err := rows.Scan(&one.ID, &one.Name, &one.Status, &one.ChatsCount, &one.NextSendAt, &one.LastSentAt, &one.CanDelete, &one.CreatedAt)
		found = append(found, one)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("list mailings: %w", err)
	}
	return found, nil
}

// load returns a mailing of an account.
func load(ctx context.Context, conn db.Querier, userID, id int64) (*Mailing, error) {
	var found *Mailing
	err := db.Each(ctx, conn, `SELECT id, name, status, format, send_mode, text, schedule, `+nextSendAt+`, last_sent_at,
			NOT EXISTS (SELECT 1 FROM mailing_sends WHERE mailing_id = mailings.id), created_at, updated_at
		FROM mailings WHERE id = ? AND user_id = ?`, []any{id, userID}, func(rows *sql.Rows) error {
		found = &Mailing{Files: []files.File{}, Chats: []*Chat{}}
		var schedule []byte
		if err := rows.Scan(&found.ID, &found.Name, &found.Status, &found.Format, &found.SendMode, &found.Text, &schedule,
			&found.NextSendAt, &found.LastSentAt, &found.CanDelete, &found.CreatedAt, &found.UpdatedAt); err != nil {
			return err
		}
		return json.Unmarshal(schedule, &found.Schedule)
	})
	if err != nil {
		return nil, fmt.Errorf("read a mailing: %w", err)
	}
	if found == nil {
		return nil, httpx.ErrNotFound
	}
	err = db.Each(ctx, conn, `SELECT id, name, size, path FROM mailing_files WHERE mailing_id = ? ORDER BY position, id`, []any{id},
		func(rows *sql.Rows) error {
			var one files.File
			err := rows.Scan(&one.ID, &one.Name, &one.Size, &one.Path)
			found.Files = append(found.Files, one)
			return err
		})
	if err != nil {
		return nil, fmt.Errorf("read the files of a mailing: %w", err)
	}
	found.Chats, err = chats(ctx, conn, id)
	return found, err
}

func chats(ctx context.Context, conn db.Querier, mailingID int64) ([]*Chat, error) {
	found := []*Chat{}
	err := db.Each(ctx, conn, `SELECT id, peer_id, title, type, username, topic_id, topic_title, own_schedule, delete_previous,
			paused_reason, consecutive_errors, last_sent_at, last_message_ids, last_message_by, planned_slot, next_send_at, handled_slot
		FROM mailing_chats WHERE mailing_id = ? ORDER BY id`, []any{mailingID}, func(rows *sql.Rows) error {
		one := &Chat{}
		var peerID int64
		var own, messages []byte
		if err := rows.Scan(&one.ID, &peerID, &one.Title, &one.Type, &one.Username, &one.TopicID, &one.TopicTitle, &own,
			&one.DeletePrevious, &one.PausedReason, &one.ConsecutiveErrors, &one.LastSentAt, &messages, &one.lastMessageBy,
			&one.planned, &one.NextSendAt, &one.handled); err != nil {
			return err
		}
		one.PeerID, one.Paused = strconv.FormatInt(peerID, 10), one.PausedReason != nil
		if own != nil {
			if err := json.Unmarshal(own, &one.OwnSchedule); err != nil {
				return err
			}
		}
		found = append(found, one)
		return json.Unmarshal(messages, &one.lastMessageIDs)
	})
	if err != nil {
		return nil, fmt.Errorf("read the chats of a mailing: %w", err)
	}
	return found, nil
}

// encode writes a value into a JSON column.
func encode(value any) (string, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return "", fmt.Errorf("encode a value: %w", err)
	}
	return string(encoded), nil
}
