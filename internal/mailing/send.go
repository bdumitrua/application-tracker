package mailing

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/account"
	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/httpx"
	"github.com/bdumitrua/application-tracker-go/internal/settings"
)

const (
	// sendWindow is how late a send may still start; an older one is skipped.
	sendWindow = 10 * time.Minute
	// sendTimeout bounds one send with the upload of its files. It is shorter than sendWindow: a slow send of one account
	// does not make the others too late.
	sendTimeout = 5 * time.Minute
	// shortWait is the longest flood wait after which a send is tried again.
	shortWait = time.Minute

	serverWasDown = "Пропущено: сервер был недоступен"
	limitReached  = "Пропущено: дневной лимит"
	cutOff        = "Сервер остановился во время отправки, пост мог выйти: проверьте чат"
)

// fileRef is a file of a sent post, as the log keeps it.
type fileRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// content is what a mailing posts now: the text with its markup and the files, by the send mode.
func (m *Mailing) content() (text string, sent []fileRef) {
	if m.SendMode.hasText() {
		text = m.Text
	}
	sent = []fileRef{}
	if m.SendMode.hasFiles() {
		for _, file := range m.Files {
			sent = append(sent, fileRef{file.ID, file.Name})
		}
	}
	return text, sent
}

// messages opens what a mailing posts; done closes the files.
func (s *Service) messages(m *Mailing) (found []Message, done func(), err error) {
	var opened []Attachment
	var closers []func() error
	done = func() {
		for _, closeFile := range closers {
			_ = closeFile()
		}
	}
	preview, err := Parse(m.Format, m.Text)
	if err != nil {
		return nil, done, err
	}
	if m.SendMode.hasFiles() {
		for _, file := range m.Files {
			content, err := s.store.Open(file.Path)
			if err != nil {
				return nil, done, fmt.Errorf("open a file of a mailing: %w", err)
			}
			closers = append(closers, content.Close)
			opened = append(opened, Attachment{Name: file.Name, Size: file.Size, Content: content})
		}
	}
	text := Message{Text: preview.Text, Entities: preview.Entities}
	switch m.SendMode {
	case OnlyFiles:
		return []Message{{Files: opened}}, done, nil
	case Caption:
		text.Files = opened
		return []Message{text}, done, nil
	case Separate:
		return []Message{text, {Files: opened}}, done, nil
	default:
		return []Message{text}, done, nil
	}
}

// enqueue plans one send for each chat, in a random order with random pauses. Chats of a schedule that are too late are
// logged as skipped.
func (s *Service) enqueue(ctx context.Context, tx *sql.Tx, userID int64, m *Mailing, chats []*Chat, owner *settings.Settings, isPlanned bool) error {
	text, sent := m.content()
	attached, err := encode(sent)
	if err != nil {
		return err
	}
	chats = slices.Clone(chats)
	for i := len(chats) - 1; i > 0; i-- {
		j := s.random(int64(i + 1))
		chats[i], chats[j] = chats[j], chats[i]
	}
	now, batch, runAt := s.now(), rand.Text(), s.now()
	for _, chat := range chats {
		values := map[string]any{
			"user_id": userID, "mailing_id": m.ID, "chat_id": chat.ID, "batch_id": batch, "chat_title": chat.Title, "topic_title": chat.TopicTitle,
			"planned_at": db.Time(now), "run_at": db.Time(runAt), "status": "pending", "format": string(m.Format), "text": text, "files": attached,
		}
		isLate := false
		if isPlanned {
			values["planned_at"] = db.Time(chat.planned.In(owner.Location()))
			isLate = *chat.NextSendAt < db.Time(now.Add(-sendWindow))
		}
		if isLate {
			values["status"], values["reason"] = "skipped", serverWasDown
		} else {
			runAt = runAt.Add(s.pauseOf(owner))
		}
		if _, err := db.Insert(ctx, tx, "mailing_sends", values); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) pauseOf(owner *settings.Settings) time.Duration {
	return time.Duration(owner.MailingPauseMin+s.random(owner.MailingPauseMax-owner.MailingPauseMin+1)) * time.Second
}

func (s *Service) sendNow(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.ID(r, "id")
	if err != nil {
		return err
	}
	ctx, userID, queued := r.Context(), account.Current(r.Context()).ID, 0
	err = db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		m, err := load(ctx, tx, userID, id)
		if err != nil {
			return err
		}
		known, err := s.connection(ctx, tx, userID)
		if err != nil {
			return err
		}
		if !known.isConnected {
			return errDisconnected
		}
		if m.Status == Archived {
			return errArchived
		}
		// A chat whose send still waits does not get a second one: a repeated request changes nothing
		waiting, err := db.IDs(ctx, tx, `SELECT chat_id FROM mailing_sends WHERE mailing_id = ? AND status = 'pending' AND chat_id IS NOT NULL`, id)
		if err != nil {
			return err
		}
		var chats []*Chat
		for _, chat := range m.Chats {
			if chat.Paused || m.Status == Paused {
				continue
			}
			queued++
			if !slices.Contains(waiting, chat.ID) {
				chats = append(chats, chat)
			}
		}
		if queued == 0 {
			return httpx.Refuse("chats", "Нет активных чатов")
		}
		owner, err := settings.Load(ctx, tx, userID)
		if err != nil {
			return err
		}
		return s.enqueue(ctx, tx, userID, m, chats, owner, false)
	})
	if err != nil {
		return err
	}
	return httpx.Data(w, http.StatusAccepted, map[string]int{"queued": queued})
}

func (s *Service) sendSelf(w http.ResponseWriter, r *http.Request) error {
	m, err := s.own(r)
	if err != nil {
		return err
	}
	ctx, userID := r.Context(), account.Current(r.Context()).ID
	known, err := s.connection(ctx, s.conn, userID)
	if err != nil {
		return err
	}
	if !known.isConnected {
		return errDisconnected
	}
	messages, done, err := s.messages(m)
	defer done()
	if err != nil {
		return err
	}
	limited, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	post := func() error {
		return s.telegram.Send(limited, userID, Target{IsSelf: true}, messages, func([]int) error { return nil })
	}
	if err := s.ask(ctx, known, post, (*TelegramError).Reason); err != nil {
		return err
	}
	return httpx.NoContent(w)
}

// Begin plans the sends whose time has come and starts to send the ones that wait. It runs every few seconds and does
// not wait for the posts: a slow one must not make the others late. The posts of one account go one by one.
func (s *Service) Begin(ctx context.Context, working *sync.WaitGroup, failed func(err error)) error {
	planning := s.dispatch(ctx)
	accounts, err := db.IDs(ctx, s.conn, `SELECT user_id FROM mailing_sends WHERE status = 'pending'
		UNION SELECT user_id FROM mailing_sends WHERE is_unreported = 1`)
	for _, userID := range accounts {
		working.Go(func() {
			if err := s.sendWaiting(ctx, userID); err != nil {
				failed(err)
			}
		})
	}
	return errors.Join(planning, err)
}

// SendDue does what Begin does and waits until the posts are out.
func (s *Service) SendDue(ctx context.Context) error {
	var working sync.WaitGroup
	var lock sync.Mutex
	var failures []error
	err := s.Begin(ctx, &working, func(err error) {
		lock.Lock()
		defer lock.Unlock()
		failures = append(failures, err)
	})
	working.Wait()
	return errors.Join(append(failures, err)...)
}

func (s *Service) sendWaiting(ctx context.Context, userID int64) error {
	if _, isBusy := s.sending.LoadOrStore(userID, true); isBusy {
		return nil
	}
	defer s.sending.Delete(userID)
	// Only this function attempts sends, so an attempt without a result was cut off by a stop of the server. It may have
	// been posted, and a second post in a public channel is worse than a missed one.
	if err := db.Exec(ctx, s.conn, "close the sends that were cut off", `UPDATE mailing_sends SET status = 'failed', reason = ?, is_unreported = 1
		WHERE user_id = ? AND status = 'pending' AND attempted_at IS NOT NULL`, cutOff, userID); err != nil {
		return err
	}
	for ctx.Err() == nil {
		// The next chat of a batch waits until the one before it is done
		due, err := db.IDs(ctx, s.conn, `SELECT id FROM mailing_sends AS send WHERE user_id = ? AND status = 'pending' AND run_at <= ?
			AND NOT EXISTS (SELECT 1 FROM mailing_sends AS earlier WHERE earlier.batch_id = send.batch_id AND earlier.status = 'pending'
				AND earlier.id < send.id)
			ORDER BY run_at, id LIMIT 1`, userID, db.Time(s.now()))
		if err != nil {
			return err
		}
		if len(due) == 0 {
			return s.report(ctx, userID)
		}
		if err := s.sendOne(ctx, userID, due[0]); err != nil {
			return err
		}
	}
	return nil
}

// attempt is a send that is going out.
type attempt struct {
	id, userID int64
	batch      string
	isRetry    bool
	runAt      string
	posted     []int
	planned    []fileRef
	chat       *Chat
	mailing    *Mailing
	owner      *settings.Settings
	account    *connection
	// record is what the row of the log gets.
	record map[string]any
}

func (s *Service) sendOne(ctx context.Context, userID, id int64) error {
	a := &attempt{id: id, userID: userID, record: map[string]any{}}
	isGoing := false
	if err := db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		if err := s.readAttempt(ctx, tx, a); err != nil {
			return err
		}
		reason, err := s.skipReason(ctx, tx, a)
		if err != nil {
			return err
		}
		if reason != "" {
			a.skip(reason)
			return s.finish(ctx, tx, a, false)
		}
		isGoing = true
		return s.claim(ctx, tx, a)
	}); err != nil || !isGoing {
		return err
	}
	result := s.post(ctx, a)
	if stopped := ctx.Err(); result != nil && stopped != nil {
		// Nobody knows whether the post is out: the next start of the server closes it
		return fmt.Errorf("send a post: %w", stopped)
	}
	// The post is out: its record is written even when the server stops now
	ctx = context.WithoutCancel(ctx)
	if result != nil {
		if err := s.explain(ctx, a, refused(ctx, result)); err != nil {
			return err
		}
	} else {
		a.succeed(db.Time(s.now()))
	}
	return db.InTx(ctx, s.conn, func(tx *sql.Tx) error { return s.finish(ctx, tx, a, true) })
}

func (s *Service) readAttempt(ctx context.Context, tx *sql.Tx, a *attempt) error {
	var mailingID int64
	var chatID *int64
	var posted, planned []byte
	if err := tx.QueryRowContext(ctx, `SELECT mailing_id, chat_id, batch_id, is_retry, run_at, message_ids, files FROM mailing_sends WHERE id = ?`, a.id).
		Scan(&mailingID, &chatID, &a.batch, &a.isRetry, &a.runAt, &posted, &planned); err != nil {
		return fmt.Errorf("read a send: %w", err)
	}
	err := errors.Join(json.Unmarshal(posted, &a.posted), json.Unmarshal(planned, &a.planned))
	if err != nil {
		return fmt.Errorf("read a send: %w", err)
	}
	if a.mailing, err = load(ctx, tx, a.userID, mailingID); err != nil {
		return err
	}
	for _, chat := range a.mailing.Chats {
		if chatID != nil && chat.ID == *chatID {
			a.chat = chat
		}
	}
	if a.owner, err = settings.Load(ctx, tx, a.userID); err != nil {
		return err
	}
	a.account, err = s.connection(ctx, tx, a.userID)
	return err
}

// skipReason tells why a send does not go out, or "" when it does.
func (s *Service) skipReason(ctx context.Context, tx *sql.Tx, a *attempt) (string, error) {
	now := s.now()
	switch {
	case a.chat == nil || a.chat.Paused || a.mailing.Status == Paused || a.mailing.Status == Archived:
		return unavailable, nil
	case a.runAt < db.Time(now.Add(-sendWindow)):
		return serverWasDown, nil
	case !a.account.isConnected:
		return disconnected, nil
	case a.account.waitUntil != nil && *a.account.waitUntil > db.Time(now) && a.account.waitMinutes != nil:
		return waitReason(*a.account.waitMinutes), nil
	}
	year, month, day := now.In(a.owner.Location()).Date()
	midnight := time.Date(year, month, day, 0, 0, 0, 0, a.owner.Location())
	var sentToday int64
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM mailing_sends WHERE user_id = ? AND status = 'sent' AND sent_at >= ?`,
		a.userID, db.Time(midnight)).Scan(&sentToday); err != nil {
		return "", fmt.Errorf("count the sends of today: %w", err)
	}
	if sentToday >= a.owner.MailingDailyLimit {
		return limitReached, nil
	}
	return "", nil
}

func waitReason(minutes int) string {
	return fmt.Sprintf("Пропущено: Telegram ограничил отправку на %d мин", minutes)
}

// claim marks the attempt before anything is posted and keeps what goes out: the mailing as it is now.
func (s *Service) claim(ctx context.Context, tx *sql.Tx, a *attempt) error {
	values := map[string]any{"attempted_at": db.Time(s.now())}
	if len(a.posted) == 0 {
		text, sent := a.mailing.content()
		attached, err := encode(sent)
		if err != nil {
			return err
		}
		a.planned = sent
		values["format"], values["text"], values["files"] = string(a.mailing.Format), text, attached
	}
	return db.Update(ctx, tx, "mailing_sends", a.id, values)
}

// post sends the messages of an attempt that are not out yet, after the previous post of the chat is deleted.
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
		return &TelegramError{Code: "FILE_UNREADABLE"}
	}
	if len(a.posted) > 0 {
		// The text went out before the wait. Its files go now, unless the mailing has other ones already
		if _, now := a.mailing.content(); len(now) == 0 || !slices.Equal(now, a.planned) {
			a.record["warning"], a.record["files"] = "Файлы не отправлены: рассылка изменилась", "[]"
			return nil
		}
		messages = []Message{{Files: messages[len(messages)-1].Files}}
	} else if a.chat.DeletePrevious && len(a.chat.lastMessageIDs) > 0 {
		if err := s.telegram.Delete(limited, a.userID, peer, a.chat.lastMessageIDs); err != nil {
			if refused(ctx, err).IsRevoked {
				return err
			}
			a.record["warning"] = "Не удалось удалить предыдущий пост"
		} else {
			// The first try before a flood wait may have failed to delete it
			a.record["warning"] = nil
		}
	}
	return s.telegram.Send(limited, a.userID, to, messages, func(ids []int) error {
		a.posted = append(a.posted, ids...)
		posted, err := encode(a.posted)
		if err != nil {
			return err
		}
		return db.Update(context.WithoutCancel(ctx), s.conn, "mailing_sends", a.id, map[string]any{"message_ids": posted})
	})
}

func (a *attempt) skip(reason string) { a.record["status"], a.record["reason"] = "skipped", reason }

func (a *attempt) succeed(now string) {
	a.record["status"], a.record["sent_at"] = "sent", now
	if a.chat.Username != nil && len(a.posted) > 0 {
		a.record["link"] = "https://t.me/" + *a.chat.Username + "/" + strconv.Itoa(a.posted[0])
	}
}

// explain turns a refusal of Telegram into the record of an attempt. After a short wait the send is tried once more; a
// long one holds all sends of the account.
func (s *Service) explain(ctx context.Context, a *attempt, refusal *TelegramError) error {
	if refusal.isFlood() && refusal.Wait <= shortWait && !a.isRetry {
		a.record["attempted_at"], a.record["is_retry"], a.record["run_at"] = nil, true, db.Time(s.now().Add(refusal.Wait))
		return nil
	}
	if len(a.posted) > 0 {
		a.record["files"] = "[]"
	}
	switch {
	case refusal.IsRevoked:
		a.skip(disconnected)
		return s.revoke(ctx, a.account)
	case refusal.isFlood() && refusal.Wait > shortWait:
		a.skip(waitReason(refusal.waitMinutes()))
		return db.Exec(ctx, s.conn, "keep the wait of Telegram", `UPDATE telegram_accounts SET wait_until = ?, wait_minutes = ? WHERE user_id = ?`,
			db.Time(s.now().Add(refusal.Wait)), refusal.waitMinutes(), a.userID)
	case refusal.Code == "FILE_UNREADABLE":
		a.record["reason"] = "Не удалось прочитать файлы рассылки"
	default:
		a.record["reason"] = refusal.Reason()
	}
	a.record["status"], a.record["is_unreported"] = "failed", true
	return nil
}

// finish writes the record of a send and what follows from it for its chat, its batch and its mailing.
func (s *Service) finish(ctx context.Context, tx *sql.Tx, a *attempt, wasTried bool) error {
	// The chat may have been edited or removed while the post was going out
	fresh, err := load(ctx, tx, a.userID, a.mailing.ID)
	if err != nil {
		return err
	}
	status, _ := a.record["status"].(string)
	index := slices.IndexFunc(fresh.Chats, func(chat *Chat) bool { return a.chat != nil && chat.ID == a.chat.ID && chat.isSamePlace(a.chat) })
	if index >= 0 && (status == "sent" || status == "failed") {
		if err := s.finishChat(ctx, tx, a, fresh.Chats[index], status); err != nil {
			return err
		}
	}
	if err := db.Update(ctx, tx, "mailing_sends", a.id, a.record); err != nil {
		return err
	}
	if status == "sent" {
		if err := db.Update(ctx, tx, "mailings", fresh.ID, map[string]any{"last_sent_at": a.record["sent_at"]}); err != nil {
			return err
		}
	}
	if status != "" && wasTried {
		// The pause counts from the end of this post, however long it took
		next := db.Time(s.now().Add(s.pauseOf(a.owner)))
		if err := db.Exec(ctx, tx, "move the next send", `UPDATE mailing_sends SET run_at = max(run_at, ?) WHERE id =
			(SELECT min(id) FROM mailing_sends WHERE batch_id = ? AND status = 'pending')`, next, a.batch); err != nil {
			return err
		}
	}
	return s.refreshStatus(ctx, tx, fresh, a.owner)
}

func (s *Service) finishChat(ctx context.Context, tx *sql.Tx, a *attempt, chat *Chat, status string) error {
	if status == "sent" {
		posted, err := encode(a.posted)
		if err != nil {
			return err
		}
		chat.ConsecutiveErrors = 0
		return db.Update(ctx, tx, "mailing_chats", chat.ID, map[string]any{
			"last_sent_at": a.record["sent_at"], "last_message_ids": posted, "consecutive_errors": 0,
		})
	}
	chat.ConsecutiveErrors++
	values := map[string]any{"consecutive_errors": chat.ConsecutiveErrors}
	if chat.ConsecutiveErrors >= a.owner.MailingErrorsToStop && !chat.Paused {
		chat.Paused, chat.planned, chat.NextSendAt = true, "", nil
		values["paused_reason"], values["planned_slot"], values["next_send_at"] = pausedByErrors, "", nil
		a.record["is_auto_paused"] = true
		if err := db.Exec(ctx, tx, "skip waiting sends", `UPDATE mailing_sends SET status = 'skipped', reason = ?
			WHERE status = 'pending' AND chat_id = ? AND id <> ?`, unavailable, chat.ID, a.id); err != nil {
			return err
		}
	}
	return db.Update(ctx, tx, "mailing_chats", chat.ID, values)
}

// report sends one message about the failures of each batch that has nothing left to send. They are marked first, so a
// repeated run does not say it again.
func (s *Service) report(ctx context.Context, userID int64) error {
	type failure struct{ batch, line string }
	var found []failure
	err := db.InTx(ctx, s.conn, func(tx *sql.Tx) error {
		const finished = ` FROM mailing_sends WHERE user_id = ? AND is_unreported = 1 AND batch_id NOT IN
			(SELECT batch_id FROM mailing_sends WHERE user_id = ? AND status = 'pending')`
		if err := db.Each(ctx, tx, `SELECT batch_id, chat_title, topic_title, reason, is_auto_paused`+finished+` ORDER BY id`, []any{userID, userID},
			func(rows *sql.Rows) error {
				var one failure
				var title, reason string
				var topic *string
				var isPaused bool
				err := rows.Scan(&one.batch, &title, &topic, &reason, &isPaused)
				if topic != nil {
					title += " / " + *topic
				}
				one.line = title + ": " + reason
				if isPaused {
					one.line += " (Пауза после ошибок)"
				}
				found = append(found, one)
				return err
			}); err != nil {
			return err
		}
		if len(found) == 0 {
			return nil
		}
		return db.Exec(ctx, tx, "mark reported failures", `UPDATE mailing_sends SET is_unreported = 0 WHERE id IN (SELECT id`+finished+`)`, userID, userID)
	})
	if err != nil {
		return fmt.Errorf("collect failures: %w", err)
	}
	for len(found) > 0 {
		batch, lines := found[0].batch, []string{"Рассылки: ошибки отправки"}
		found = slices.DeleteFunc(found, func(one failure) bool {
			if one.batch == batch {
				lines = append(lines, one.line)
			}
			return one.batch == batch
		})
		if err := s.notify(ctx, userID, strings.Join(lines, "\n")); err != nil {
			return err
		}
	}
	return nil
}
