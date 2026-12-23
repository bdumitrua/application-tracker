package mailing

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"strings"
	"time"
)

// ChatType is the kind of a chat that takes posts.
type ChatType string

// The types of chats.
const (
	Channel ChatType = "channel"
	Group   ChatType = "group"
	Forum   ChatType = "forum"
)

var chatTypes = []ChatType{Channel, Group, Forum}

// Profile is the Telegram user an account posts as.
type Profile struct{ Name, Username *string }

// Dialog is a chat the Telegram user may post to. PeerID is numbered as in the Bot API.
type Dialog struct {
	PeerID   string   `json:"peer_id"`
	Title    string   `json:"title"`
	Type     ChatType `json:"type"`
	Username *string  `json:"username"`
}

// Topic is an open topic of a forum.
type Topic struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

// Target is where a post goes: a chat, a topic of a forum when TopicID is set, or the saved messages of the user.
type Target struct {
	PeerID  int64
	TopicID int64
	IsSelf  bool
}

// Attachment is a file of a message.
type Attachment struct {
	Name    string
	Size    int64
	Content io.ReadSeeker
}

// Message is a text, or files with an optional caption; several files are one album.
type Message struct {
	Text     string
	Entities []Entity
	Files    []Attachment
}

// Telegram acts as the Telegram users of the accounts. What Telegram refuses is a *TelegramError.
type Telegram interface {
	Profile(ctx context.Context, userID int64) (*Profile, error)
	Dialogs(ctx context.Context, userID int64) ([]Dialog, error)
	Topics(ctx context.Context, userID, peerID int64) ([]Topic, error)
	// Send uploads the files of all messages, then posts the messages one after another. After each it calls posted with
	// the ids Telegram gave.
	Send(ctx context.Context, userID int64, to Target, messages []Message, posted func(ids []int) error) error
	Delete(ctx context.Context, userID, peerID int64, messageIDs []int) error
}

// CodeUnavailable stands for a Telegram that could not be reached or did not answer in time.
const CodeUnavailable = "UNAVAILABLE"

// TelegramError is a refusal of Telegram: its code without the number, such as SLOWMODE_WAIT, and the wait it asked for.
type TelegramError struct {
	Code string
	Wait time.Duration
	// IsRevoked tells that the session is over.
	IsRevoked bool
}

func (e *TelegramError) Error() string { return "telegram: " + e.Code }

func (e *TelegramError) isFlood() bool {
	return e.Code == "FLOOD_WAIT" || e.Code == "FLOOD_PREMIUM_WAIT"
}

func (e *TelegramError) waitMinutes() int { return int(math.Ceil(e.Wait.Minutes())) }

// Reason explains the refusal to the user.
func (e *TelegramError) Reason() string {
	switch e.Code {
	case "CHAT_WRITE_FORBIDDEN":
		return "Нет прав на отправку"
	case "CHAT_ADMIN_REQUIRED":
		return "Нужны права администратора"
	case "USER_BANNED_IN_CHANNEL", "CHANNEL_PRIVATE":
		return "Нет доступа к чату"
	case "PEER_ID_INVALID", "CHANNEL_INVALID":
		return "Чат не найден"
	case "TOPIC_CLOSED", "TOPIC_DELETED":
		return "Тема закрыта или удалена"
	case CodeUnavailable:
		return "Telegram недоступен"
	}
	if strings.HasPrefix(e.Code, "SLOWMODE_WAIT") {
		return "В чате медленный режим"
	}
	if e.isFlood() {
		return fmt.Sprintf("Telegram ограничил отправку на %d мин", e.waitMinutes())
	}
	return "Ошибка Telegram: " + e.Code
}

// refused reads an error of the client; one that Telegram did not send counts as a Telegram out of reach.
func refused(ctx context.Context, err error) *TelegramError {
	var refusal *TelegramError
	if errors.As(err, &refusal) {
		return refusal
	}
	slog.WarnContext(ctx, "telegram is out of reach", "error", err)
	return &TelegramError{Code: CodeUnavailable}
}
