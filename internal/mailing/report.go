package mailing

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"
	"unicode/utf16"

	"github.com/bdumitrua/application-tracker-go/internal/db"
)

const (
	failuresHeader = "Рассылки: ошибки отправки"
	// noticeLength is the longest message of a bot, in UTF-16 units.
	noticeLength = 4096
)

type failure struct {
	id          int64
	batch, line string
}

// notice is a message about failures; sends are the rows of the log it tells about.
type notice struct {
	text  string
	sends []int64
}

// report tells about the failures of each batch that has nothing left to send. They are marked first, so a repeated run
// does not say it again; what surely did not arrive is marked back and told later.
func (s *Service) report(ctx context.Context, userID int64) error {
	if until, isQuiet := s.quiet.Load(userID); isQuiet {
		if moment, _ := until.(time.Time); s.now().Before(moment) {
			return nil
		}
		s.quiet.Delete(userID)
	}
	if err := s.reportEnd(ctx, userID); err != nil {
		return err
	}
	var found []failure
	if err := db.InTx(ctx, s.conn, func(tx *sql.Tx) (err error) {
		if found, err = failures(ctx, tx, userID); err != nil {
			return err
		}
		return markReported(ctx, tx, found)
	}); err != nil {
		return fmt.Errorf("collect failures: %w", err)
	}
	var lost []int64
	for _, one := range notices(found) {
		isLost, err := s.notify(ctx, userID, one.text)
		if err != nil {
			return err
		}
		if isLost {
			lost = append(lost, one.sends...)
		}
	}
	if len(lost) == 0 {
		return nil
	}
	ctx, oldest := context.WithoutCancel(ctx), db.Time(s.now().Add(-noticeLife))
	return db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		var failed []error
		for _, id := range lost {
			failed = append(failed, db.Exec(ctx, tx, "keep a notice", `UPDATE mailing_sends SET is_unreported = 1 WHERE id = ? AND attempted_at > ?`, id, oldest))
		}
		return errors.Join(failed...)
	})
}

func failures(ctx context.Context, tx *sql.Tx, userID int64) (found []failure, err error) {
	err = db.Each(ctx, tx, `SELECT id, batch_id, chat_title, topic_title, reason, is_auto_paused FROM mailing_sends
		WHERE user_id = ? AND is_unreported = 1 AND batch_id NOT IN (SELECT batch_id FROM mailing_sends WHERE user_id = ? AND status = 'pending')
		ORDER BY id`, []any{userID, userID}, func(rows *sql.Rows) error {
		var one failure
		var title, reason string
		var topic *string
		var isPaused bool
		err := rows.Scan(&one.id, &one.batch, &title, &topic, &reason, &isPaused)
		if topic != nil {
			title += " / " + *topic
		}
		one.line = title + ": " + reason
		if isPaused {
			one.line += " (Пауза после ошибок)"
		}
		found = append(found, one)
		return err
	})
	return found, err
}

func markReported(ctx context.Context, tx *sql.Tx, found []failure) error {
	for _, one := range found {
		if err := db.Exec(ctx, tx, "mark a reported failure", `UPDATE mailing_sends SET is_unreported = 0 WHERE id = ?`, one.id); err != nil {
			return err
		}
	}
	return nil
}

// notices joins the failures of each batch into messages that a bot may send.
func notices(found []failure) []notice {
	var joined []notice
	found = slices.Clone(found)
	for len(found) > 0 {
		batch, now := found[0].batch, notice{text: failuresHeader}
		found = slices.DeleteFunc(found, func(one failure) bool {
			if one.batch != batch {
				return false
			}
			if longer := now.text + "\n" + one.line; len(now.sends) > 0 && len(utf16.Encode([]rune(longer))) > noticeLength {
				joined, now = append(joined, now), notice{text: failuresHeader}
			}
			now.text, now.sends = now.text+"\n"+one.line, append(now.sends, one.id)
			return true
		})
		joined = append(joined, now)
	}
	return joined
}
