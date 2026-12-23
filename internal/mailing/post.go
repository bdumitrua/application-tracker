package mailing

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/db"
)

// errStopped ends a send that may not go out any more; attempt.stopped says why.
var errStopped = errors.New("the post may not go out any more")

// post sends the messages of an attempt that are not out yet.
func (s *Service) post(ctx context.Context, a *attempt) error {
	limited, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	peer, _ := parsePeerID(a.chat.PeerID)
	to := Target{PeerID: peer}
	if a.chat.TopicID != nil {
		to.TopicID = *a.chat.TopicID
	}
	messages, done, err := s.messages(a.mailing)
	defer done()
	if err != nil {
		return &TelegramError{Code: codeUnreadable}
	}
	if len(a.posted) > 0 {
		// The text went out before the wait. Its files go now, unless the mailing has other ones already
		if _, now := a.mailing.content(); len(now) == 0 || !slices.Equal(now, a.planned) {
			a.warnings, a.record["files"] = append(a.warnings, "Файлы не отправлены: рассылка изменилась"), "[]"
			return nil
		}
		messages = []Message{{Files: messages[len(messages)-1].Files}}
	}
	return s.telegram.Send(limited, a.userID, to, messages, func(chat Before) error { return s.ready(limited, a, chat) },
		func(ids []int) error {
			err := s.keepPosted(context.WithoutCancel(ctx), a, ids)
			if err != nil {
				slog.ErrorContext(ctx, "a post is out but not stored", "send", a.id, "error", err)
				return &TelegramError{Code: CodeLost}
			}
			return nil
		})
}

// ready looks again whether a post may go out, since an upload takes minutes, and then deletes the previous one: never
// before it is clear that the new one goes.
func (s *Service) ready(ctx context.Context, a *attempt, chat Before) error {
	if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) < postTime {
		return &TelegramError{Code: codeSlow}
	}
	self, err := chat.Self(ctx)
	if err != nil {
		return err
	}
	a.poster = self.ID
	previous := &Chat{}
	if err := db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		now := &attempt{id: a.id, userID: a.userID, isUploaded: true}
		if err := s.readAttempt(ctx, tx, now); err != nil {
			return err
		}
		if now.chat != nil && !now.chat.isSamePlace(a.chat) {
			now.chat = nil
		}
		if a.stopped, err = s.skipReason(ctx, tx, now); err != nil || a.stopped != "" {
			return err
		}
		if now.account.connectedAt != a.account.connectedAt {
			// Perhaps another Telegram user has signed in during the upload
			a.stopped = disconnected
			return nil
		}
		previous = now.chat
		if now.account.telegramID != nil {
			return nil
		}
		if previous.lastMessageBy == nil {
			previous.lastMessageBy = &self.ID
		}
		return s.recognize(ctx, tx, now.account, self)
	}); err != nil {
		return err
	}
	if a.stopped != "" {
		return errStopped
	}
	if len(a.posted) > 0 {
		return nil
	}
	// The first try before a flood wait may have left a warning
	a.warnings = nil
	if !previous.DeletePrevious || len(previous.lastMessageIDs) == 0 {
		return nil
	}
	if previous.lastMessageBy == nil || *previous.lastMessageBy != self.ID {
		a.warnings = []string{"Предыдущий пост не удалён: он из другого аккаунта Telegram"}
		return nil
	}
	if err := chat.Delete(ctx, previous.lastMessageIDs); err != nil {
		if refused(ctx, err).IsRevoked {
			return err
		}
		a.warnings = []string{"Не удалось удалить предыдущий пост"}
	}
	return nil
}

// keepPosted stores the ids of a message at once: whatever happens to the rest of the post, the next one deletes it.
func (s *Service) keepPosted(ctx context.Context, a *attempt, ids []int) error {
	a.posted = append(a.posted, ids...)
	posted, err := encode(a.posted)
	if err != nil {
		return err
	}
	values := map[string]any{"message_ids": posted}
	if a.chat.Username != nil && len(a.posted) > 0 {
		values["link"] = "https://t.me/" + *a.chat.Username + "/" + strconv.Itoa(a.posted[0])
	}
	return db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		// The chat may have been moved to another place while the post was going out
		return errors.Join(db.Update(ctx, tx, "mailing_sends", a.id, values),
			db.Exec(ctx, tx, "keep the ids of a post", `UPDATE mailing_chats SET last_message_ids = ?, last_message_by = ?
				WHERE id = ? AND peer_id = ? AND topic_id IS ?`, posted, a.poster, a.chat.ID, a.chat.PeerID, a.chat.TopicID))
	})
}

func (a *attempt) skip(reason string) { a.record["status"], a.record["reason"] = "skipped", reason }

func (a *attempt) fail(reason string) {
	a.record["status"], a.record["reason"], a.record["is_unreported"] = "failed", reason, true
}

// lose records a post nobody knows the outcome of. It is shown as failed, but is never repeated nor counted as an error.
func (a *attempt) lose(reason string) {
	a.fail(reason)
	a.isUncertain, a.record["is_uncertain"] = true, true
}

// describe completes the record with the warnings. Of a post that did not go out as a whole the text may be out.
func (a *attempt) describe() {
	isBroken := a.record["status"] == "failed" || a.record["status"] == "skipped"
	switch {
	case !isBroken || len(a.posted) == 0:
	case !a.isUncertain:
		a.record["files"] = "[]"
		a.warnings = append(a.warnings, textAlone)
	case a.mailing.SendMode == Separate && len(a.posted) <= len(a.planned):
		a.warnings = append(a.warnings, textAndMaybeFiles)
	}
	a.record["warning"] = nil
	if len(a.warnings) > 0 {
		a.record["warning"] = strings.Join(a.warnings, ". ")
	}
}
