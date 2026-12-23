package app_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/app"
	"github.com/bdumitrua/application-tracker-go/internal/apptest"
	"github.com/bdumitrua/application-tracker-go/internal/mailing"
)

// telegramFake records what is posted instead of posting it.
type telegramFake struct {
	// mu guards what is recorded: the accounts post at the same time.
	mu sync.Mutex
	// posts are "account chat/topic: text [files]", one for each message.
	posts   []string
	deleted []string
	// errs are the answers to the next messages, nil for a post that goes through.
	errs                  []error
	deleteErr, profileErr error
	dialogs               []mailing.Dialog
	// self is the Telegram user who is signed in.
	self int64
	// uploading runs while the files go up, before anything is posted; uploadErr is how that ends.
	uploading func()
	uploadErr error
	// during runs while a message is going out.
	during func()
}

func (f *telegramFake) Profile(context.Context, int64) (*mailing.Profile, error) {
	return f.profile(), f.profileErr
}

func (f *telegramFake) profile() *mailing.Profile {
	name := "Анна"
	return &mailing.Profile{ID: f.self, Name: &name}
}

func (f *telegramFake) Dialogs(context.Context, int64) ([]mailing.Dialog, error) {
	return f.dialogs, f.profileErr
}

func (f *telegramFake) Topics(context.Context, int64, int64) ([]mailing.Topic, error) {
	return []mailing.Topic{{ID: 1, Title: "Общее"}, {ID: 55, Title: "Вакансии"}}, nil
}

func (f *telegramFake) Send(ctx context.Context, userID int64, to mailing.Target, messages []mailing.Message,
	ready func(chat mailing.Before) error, posted func(ids []int) error,
) error {
	if f.uploading != nil {
		f.uploading()
	}
	if f.uploadErr != nil {
		return f.uploadErr
	}
	if err := ready(&openChat{f, to.PeerID}); err != nil {
		return err
	}
	for _, message := range messages {
		if f.during != nil {
			f.during()
		}
		if err := f.post(ctx, userID, to, message, posted); err != nil {
			return err
		}
	}
	return nil
}

func (f *telegramFake) post(ctx context.Context, userID int64, to mailing.Target, message mailing.Message, posted func(ids []int) error) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if len(f.errs) > 0 {
		err := f.errs[0]
		f.errs = f.errs[1:]
		if err != nil {
			return err
		}
	}
	line := fmt.Sprintf("%d %d/%d: %s", userID, to.PeerID, to.TopicID, message.Text)
	if to.IsSelf {
		line = "me: " + message.Text
	}
	for _, file := range message.Files {
		content, _ := io.ReadAll(file.Content)
		line += " [" + file.Name + "=" + string(content) + "]"
	}
	f.posts = append(f.posts, line)
	return posted([]int{len(f.posts)})
}

// openChat is a chat before the first message of a post.
type openChat struct {
	*telegramFake
	peerID int64
}

func (c *openChat) Self(context.Context) (*mailing.Profile, error) { return c.profile(), nil }

func (c *openChat) Delete(_ context.Context, ids []int) error {
	c.deleted = append(c.deleted, fmt.Sprint(c.peerID, ids))
	return c.deleteErr
}

func code(name string) error { return &mailing.TelegramError{Code: name} }

func flood(seconds int) error {
	return &mailing.TelegramError{Code: "FLOOD_WAIT", Wait: time.Duration(seconds) * time.Second}
}

// mailer is an account that is connected to Telegram, without a random delay; its chats go in the reversed order with
// the longest pauses, 120 seconds.
type mailer struct {
	*apptest.Env
	*apptest.Client
	telegram *telegramFake
	bot      *bot
}

func newMailer(t *testing.T) *mailer {
	t.Helper()
	m := &mailer{telegram: &telegramFake{self: 7001}, bot: &bot{}}
	m.Env = apptest.New(t, withBot(m.bot), func(config *app.Config) {
		config.Telegram = m.telegram
		config.Random = func(limit int64) int64 {
			if limit <= 2 {
				return 0
			}
			return limit - 1
		}
	})
	m.Client = m.connect(t, owner)
	put(t, m.Client, "/settings", object{"telegram_chat_id": "42"}).Want(t, http.StatusOK)
	return m
}

func (m *mailer) connect(t *testing.T, email string) *apptest.Client {
	t.Helper()
	client := m.SignedIn(t, email)
	put(t, client, "/settings", object{"mailing_jitter_minutes": 0}).Want(t, http.StatusOK)
	m.login(t, client.User.ID, m.telegram.self)
	return client
}

// login signs an account in to Telegram as a Telegram user, as the command does.
func (m *mailer) login(t *testing.T, userID, self int64) {
	t.Helper()
	m.telegram.self = self
	if err := m.App.Mailings.Connect(context.Background(), userID, m.telegram.profile()); err != nil {
		t.Fatal(err)
	}
}

// tick moves the clock and runs the job.
func (m *mailer) tick(t *testing.T, step time.Duration) {
	t.Helper()
	m.Clock.Add(step)
	if err := m.App.SendMailings(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func (m *mailer) sendNow(t *testing.T, id int64, queued int) {
	t.Helper()
	m.Post(t, mailingPath(id, "/send-now"), nil).Want(t, http.StatusAccepted).WantJSON(t, fmt.Sprintf(`{"data":{"queued":%d}}`, queued))
}

func (m *mailer) wantPosts(t *testing.T, posts ...string) {
	t.Helper()
	if !slices.Equal(m.telegram.posts, posts) {
		t.Fatalf("posts = %q, want %q", m.telegram.posts, posts)
	}
}

// wantLog compares the log of a mailing, newest first, as "chat status reason warning".
func (m *mailer) wantLog(t *testing.T, id int64, rows ...string) {
	t.Helper()
	got := []string{}
	for _, row := range m.log(t, id) {
		line := []string{row["chat_title"].(string), row["status"].(string)}
		for _, key := range []string{"reason", "warning"} {
			if row[key] != nil {
				line = append(line, row[key].(string))
			}
		}
		got = append(got, strings.Join(line, " "))
	}
	if !slices.Equal(got, rows) {
		t.Fatalf("log = %q, want %q", got, rows)
	}
}

func (m *mailer) log(t *testing.T, id int64) []object {
	t.Helper()
	var rows []object
	m.Get(t, mailingPath(id, "/sends")).Want(t, http.StatusOK).Into(t, &rows)
	return rows
}

func twoChats(extra object) object {
	return daily(object{"chats": []object{chat("1", extra), chat("2", extra)}})
}

func TestMAIL_1_ARevokedSessionStopsTheMailingsAndIsReportedOnce(t *testing.T) {
	m := newMailer(t)
	id := add(t, m.Client, "/mailings", twoChats(nil))
	m.telegram.errs = []error{&mailing.TelegramError{Code: "SESSION_REVOKED", IsRevoked: true}}
	m.sendNow(t, id, 2)
	m.tick(t, 0)
	m.tick(t, 2*time.Minute)
	m.wantPosts(t)
	m.wantLog(t, id, "Чат 1 skipped Аккаунт Telegram не подключён", "Чат 2 skipped Аккаунт Telegram не подключён")
	want(t, "messages of the bot", m.bot.sent, []string{"42: Рассылки остановлены: аккаунт Telegram отключён"})
	want(t, "the account", show(t, m.Client, "/telegram/account")["connected"], false)
	// A login brings the account back
	m.login(t, m.User.ID, m.telegram.self)
	want(t, "the account after a login", show(t, m.Client, "/telegram/account")["connected"], true)
}

func TestMAIL_1_TheAccountIsCheckedWhenItIsShown(t *testing.T) {
	m := newMailer(t)
	m.Clock.Add(11 * time.Minute)
	want(t, "the name Telegram gave", show(t, m.Client, "/telegram/account")["name"], "Анна")
	m.telegram.profileErr = code(mailing.CodeUnavailable)
	m.Clock.Add(11 * time.Minute)
	want(t, "the account while Telegram is out of reach", show(t, m.Client, "/telegram/account")["connected"], true)
	m.telegram.profileErr = &mailing.TelegramError{Code: "AUTH_KEY_UNREGISTERED", IsRevoked: true}
	m.Get(t, "/telegram/account").WantJSON(t, `{"data":{"connected":false,"name":null,"username":null}}`)
	want(t, "messages of the bot", len(m.bot.sent), 1)
}

func TestMAIL_6_EachModePostsItsMessages(t *testing.T) {
	for mode, posts := range map[string][]string{
		"text": {"1 1/0: Привет!"}, "files": {"1 1/0:  [b.txt=b] [a.txt=a]"}, "caption": {"1 1/0: Привет! [b.txt=b] [a.txt=a]"},
		"separate": {"1 1/0: Привет!", "1 1/0:  [b.txt=b] [a.txt=a]"},
	} {
		t.Run(mode, func(t *testing.T) {
			m := newMailer(t)
			first, second := upload(t, m.Client, "/mailing-files", "a.txt", "a"), upload(t, m.Client, "/mailing-files", "b.txt", "b")
			m.sendNow(t, add(t, m.Client, "/mailings", daily(object{"send_mode": mode, "file_ids": []int64{second, first}})), 1)
			m.tick(t, 0)
			m.wantPosts(t, posts...)
		})
	}
}

func TestMAIL_9_DialogsAndTopics(t *testing.T) {
	m := newMailer(t)
	m.telegram.dialogs = []mailing.Dialog{{PeerID: "-1000000000001", Title: "Форум", Type: mailing.Forum}}
	m.Get(t, "/telegram/dialogs").Want(t, http.StatusOK).
		WantJSON(t, `{"data":[{"peer_id":"-1000000000001","title":"Форум","type":"forum","username":null}]}`)
	m.Get(t, "/telegram/dialogs/-1000000000001/topics").Want(t, http.StatusOK).
		WantJSON(t, `{"data":[{"id":1,"title":"Общее"},{"id":55,"title":"Вакансии"}]}`)
	m.telegram.profileErr = code(mailing.CodeUnavailable)
	m.Get(t, "/telegram/dialogs").Want(t, http.StatusServiceUnavailable).WantJSON(t, `{"message":"Telegram недоступен"}`)
}

func TestMAIL_13_and_14_ChatsOfOneTimeGoOneByOneWithPauses(t *testing.T) {
	m := newMailer(t)
	put(t, m.Client, "/settings", object{"mailing_jitter_minutes": 15}).Want(t, http.StatusOK)
	id := add(t, m.Client, "/mailings", twoChats(nil))
	mailing := show(t, m.Client, mailingPath(id, ""))
	for index := range 2 {
		want(t, "the shared delay", chatOf(mailing, index)["next_send_at"], "2026-01-05T13:15:00Z")
	}
	m.tick(t, 74*time.Minute)
	m.wantPosts(t)
	// The upload of the first post takes 10 minutes: the pause counts from its end
	m.telegram.uploading = func() { m.Clock.Add(10 * time.Minute) }
	m.tick(t, time.Minute)
	m.telegram.uploading = nil
	m.tick(t, 119*time.Second)
	m.wantPosts(t, "1 2/0: Привет!")
	m.tick(t, time.Second)
	m.tick(t, time.Hour)
	m.wantPosts(t, "1 2/0: Привет!", "1 1/0: Привет!")
	want(t, "the planned time in the log", m.log(t, id)[0]["planned_at"], "2026-01-05T13:00:00Z")
	want(t, "the next time", show(t, m.Client, mailingPath(id, ""))["next_send_at"], "2026-01-06T13:15:00Z")
}

func TestMAIL_15_TheDailyLimitCountsAllMailingsOfADay(t *testing.T) {
	m := newMailer(t)
	put(t, m.Client, "/settings", object{"mailing_daily_limit": 1, "timezone": "Asia/Tbilisi"}).Want(t, http.StatusOK)
	first, second := add(t, m.Client, "/mailings", daily(nil)), add(t, m.Client, "/mailings", daily(nil))
	m.sendNow(t, first, 1)
	m.sendNow(t, second, 1)
	m.tick(t, 0)
	m.wantLog(t, second, "Чат 1 skipped Пропущено: дневной лимит")
	// 20:00 UTC is midnight in Tbilisi
	m.Clock.Set(time.Date(2026, 1, 5, 20, 0, 0, 0, time.UTC))
	m.sendNow(t, second, 1)
	m.tick(t, 0)
	want(t, "posts on two days", len(m.telegram.posts), 2)
}

func TestMAIL_16_ALateSendIsSkippedAndTheScheduleGoesOn(t *testing.T) {
	m := newMailer(t)
	id := add(t, m.Client, "/mailings", daily(nil))
	m.tick(t, 71*time.Minute)
	m.wantPosts(t)
	m.wantLog(t, id, "Чат 1 skipped Пропущено: сервер был недоступен")
	want(t, "the next time", show(t, m.Client, mailingPath(id, ""))["next_send_at"], "2026-01-06T13:00:00Z")
	m.sendNow(t, id, 1)
	m.tick(t, 11*time.Minute)
	m.wantPosts(t)
	m.tick(t, 24*time.Hour-22*time.Minute)
	m.wantPosts(t, "1 1/0: Привет!")
}

func TestMAIL_12_ATimezoneFartherWestDoesNotRepeatTheSendOfToday(t *testing.T) {
	m := newMailer(t)
	id := add(t, m.Client, "/mailings", daily(nil))
	m.tick(t, time.Hour)
	m.wantPosts(t, "1 1/0: Привет!")
	// 13:00 comes to New York five hours after the post
	put(t, m.Client, "/settings", object{"timezone": "America/New_York"}).Want(t, http.StatusOK)
	want(t, "the next time", show(t, m.Client, mailingPath(id, ""))["next_send_at"], "2026-01-06T18:00:00Z")
}

func TestMAIL_17_APauseDropsWhatWaitsAndAOneOffMailingFinishes(t *testing.T) {
	m := newMailer(t)
	id := add(t, m.Client, "/mailings", daily(object{"schedule": once("2026-01-05", "13:00")}))
	paused := add(t, m.Client, "/mailings", daily(nil))
	m.sendNow(t, paused, 1)
	for _, value := range []bool{true, false} {
		put(t, m.Client, mailingPath(paused, "/pause"), object{"paused": value}).Want(t, http.StatusOK)
	}
	m.tick(t, time.Minute)
	m.wantPosts(t)
	m.wantLog(t, paused, "Чат 1 skipped Пропущено: рассылка или чат недоступны")
	m.tick(t, 59*time.Minute)
	want(t, "posts at 13:00", len(m.telegram.posts), 2)
	want(t, "the one-off mailing", show(t, m.Client, mailingPath(id, ""))["status"], "finished")
	put(t, m.Client, mailingPath(id, "/pause"), object{"paused": true}).Want(t, http.StatusUnprocessableEntity).
		WantJSON(t, refusal("mailing", "Рассылка завершена"))
	// An edit of the text does not start it again
	body := daily(object{"text": "Новый", "schedule": once("2026-01-05", "13:00"), "chats": []object{chat("1", object{"id": 1})}})
	put(t, m.Client, mailingPath(id, ""), body).Want(t, http.StatusOK)
	want(t, "the mailing after an edit", show(t, m.Client, mailingPath(id, ""))["status"], "finished")
}

func TestMAIL_18_ThePreviousPostIsDeletedFirst(t *testing.T) {
	m := newMailer(t)
	id := add(t, m.Client, "/mailings", daily(object{"chats": []object{
		chat("1", object{"type": "forum", "topic_id": 55, "topic_title": "Вакансии", "delete_previous": true}),
	}}))
	for range 2 {
		m.sendNow(t, id, 1)
		m.tick(t, time.Minute)
	}
	m.telegram.deleteErr = code("MESSAGE_DELETE_FORBIDDEN")
	m.sendNow(t, id, 1)
	m.tick(t, time.Minute)
	want(t, "deleted messages", m.telegram.deleted, []string{"1 [1]", "1 [2]"})
	want(t, "the last post", m.telegram.posts[2], "1 1/55: Привет!")
	m.wantLog(t, id, "Чат 1 sent Не удалось удалить предыдущий пост", "Чат 1 sent", "Чат 1 sent")
}

func TestMAIL_18_ARepeatedSendForgetsTheWarningOfTheFirstTry(t *testing.T) {
	m := newMailer(t)
	id := add(t, m.Client, "/mailings", daily(object{"chats": []object{chat("1", object{"delete_previous": true})}}))
	m.sendNow(t, id, 1)
	m.tick(t, time.Minute)
	m.telegram.deleteErr, m.telegram.errs = flood(20), []error{flood(20)}
	m.sendNow(t, id, 1)
	m.tick(t, time.Minute)
	m.telegram.deleteErr = nil
	m.tick(t, 20*time.Second)
	m.wantLog(t, id, "Чат 1 sent", "Чат 1 sent")
}

func TestMAIL_19_SendNowSkipsPausedChatsAndARepeatChangesNothing(t *testing.T) {
	m := newMailer(t)
	id := add(t, m.Client, "/mailings", daily(object{"chats": []object{chat("1", nil), chat("2", object{"paused": true})}}))
	m.sendNow(t, id, 1)
	m.sendNow(t, id, 1)
	m.tick(t, 0)
	m.tick(t, 0)
	m.wantPosts(t, "1 1/0: Привет!")
	want(t, "the schedule", show(t, m.Client, mailingPath(id, ""))["next_send_at"], "2026-01-05T13:00:00Z")
	put(t, m.Client, mailingPath(id, "/pause"), object{"paused": true}).Want(t, http.StatusOK)
	m.Post(t, mailingPath(id, "/send-now"), nil).Want(t, http.StatusUnprocessableEntity).WantJSON(t, refusal("chats", "Нет активных чатов"))
	put(t, m.Client, mailingPath(id, "/archive"), object{"archived": true}).Want(t, http.StatusOK)
	m.Post(t, mailingPath(id, "/send-now"), nil).Want(t, http.StatusUnprocessableEntity).WantJSON(t, refusal("mailing", "Рассылка в архиве"))
}

func TestMAIL_20_SendToSelfLeavesNoTrace(t *testing.T) {
	m := newMailer(t)
	id := add(t, m.Client, "/mailings", daily(nil))
	m.Post(t, mailingPath(id, "/send-self"), nil).Want(t, http.StatusNoContent)
	m.wantPosts(t, "me: Привет!")
	m.wantLog(t, id)
	m.telegram.errs = []error{code("MEDIA_EMPTY")}
	m.Post(t, mailingPath(id, "/send-self"), nil).Want(t, http.StatusServiceUnavailable).WantJSON(t, `{"message":"Ошибка Telegram: MEDIA_EMPTY"}`)
}

func TestMAIL_21_and_24_AFailureIsExplainedAndReportedOnceWithItsBatch(t *testing.T) {
	m := newMailer(t)
	id := add(t, m.Client, "/mailings", twoChats(nil))
	m.telegram.errs = []error{code("CHAT_WRITE_FORBIDDEN")}
	m.sendNow(t, id, 2)
	m.tick(t, 0)
	want(t, "messages before the batch is done", len(m.bot.sent), 0)
	m.tick(t, 2*time.Minute)
	m.tick(t, time.Minute)
	m.wantPosts(t, "1 1/0: Привет!")
	m.wantLog(t, id, "Чат 1 sent", "Чат 2 failed Нет прав на отправку")
	want(t, "messages of the bot", m.bot.sent, []string{"42: Рассылки: ошибки отправки\nЧат 2: Нет прав на отправку"})
}

func TestMAIL_22_AShortWaitIsRepeatedOnceAndALongOneHoldsEverything(t *testing.T) {
	m := newMailer(t)
	id := add(t, m.Client, "/mailings", twoChats(nil))
	m.telegram.errs = []error{flood(20), nil, flood(180)}
	m.sendNow(t, id, 2)
	m.tick(t, 0)
	m.tick(t, 19*time.Second)
	m.wantPosts(t)
	m.tick(t, time.Second)
	m.wantPosts(t, "1 2/0: Привет!")
	m.tick(t, 2*time.Minute)
	other := add(t, m.Client, "/mailings", daily(nil))
	m.sendNow(t, other, 1)
	m.tick(t, 2*time.Minute)
	m.wantLog(t, id, "Чат 1 skipped Пропущено: Telegram ограничил отправку на 3 мин", "Чат 2 sent")
	m.wantLog(t, other, "Чат 1 skipped Пропущено: Telegram ограничил отправку на 3 мин")
	m.sendNow(t, other, 1)
	m.tick(t, time.Minute)
	want(t, "posts after the wait", len(m.telegram.posts), 2)
}

func TestMAIL_22_ASecondShortWaitIsAFailure(t *testing.T) {
	m := newMailer(t)
	id := add(t, m.Client, "/mailings", daily(nil))
	m.telegram.errs = []error{flood(20), flood(20)}
	m.sendNow(t, id, 1)
	for range 3 {
		m.tick(t, 20*time.Second)
	}
	m.wantPosts(t)
	m.wantLog(t, id, "Чат 1 failed Telegram ограничил отправку на 1 мин")
}

func TestMAIL_22_ARepeatedSendPostsOnlyTheFilesTheTextWentOutWith(t *testing.T) {
	for name, isEdited := range map[string]bool{"the same files": false, "other files": true} {
		t.Run(name, func(t *testing.T) {
			m := newMailer(t)
			body := daily(object{"send_mode": "separate", "file_ids": []int64{upload(t, m.Client, "/mailing-files", "a.txt", "a")}})
			id := add(t, m.Client, "/mailings", body)
			m.telegram.errs = []error{nil, flood(20)}
			m.sendNow(t, id, 1)
			m.tick(t, 0)
			if isEdited {
				body["file_ids"] = []int64{upload(t, m.Client, "/mailing-files", "a.txt", "новый")}
				body["chats"] = []object{chat("1", object{"id": 1})}
				put(t, m.Client, mailingPath(id, ""), body).Want(t, http.StatusOK)
			}
			m.tick(t, 20*time.Second)
			if isEdited {
				m.wantPosts(t, "1 1/0: Привет!")
				m.wantLog(t, id, "Чат 1 sent Файлы не отправлены: рассылка изменилась")
				want(t, "files in the log", m.log(t, id)[0]["file_names"], []string{})
				return
			}
			m.wantPosts(t, "1 1/0: Привет!", "1 1/0:  [a.txt=a]")
			want(t, "files in the log", m.log(t, id)[0]["file_names"], []string{"a.txt"})
		})
	}
}

func TestMAIL_23_FailuresInARowPauseTheChat(t *testing.T) {
	m := newMailer(t)
	put(t, m.Client, "/settings", object{"mailing_error_threshold": 2}).Want(t, http.StatusOK)
	id := add(t, m.Client, "/mailings", daily(nil))
	for range 2 {
		m.telegram.errs = []error{code("TOPIC_CLOSED")}
		m.sendNow(t, id, 1)
		m.tick(t, time.Minute)
	}
	state := func() string {
		t.Helper()
		found := chatOf(show(t, m.Client, mailingPath(id, "")), 0)
		return fmt.Sprintf("%v %v %v %v", found["paused"], found["paused_reason"], found["consecutive_errors"], found["next_send_at"])
	}
	want(t, "the chat after two failures", state(), "true errors 2 <nil>")
	want(t, "the last message", m.bot.sent[1], "42: Рассылки: ошибки отправки\nЧат 1: Тема закрыта или удалена (Пауза после ошибок)")
	put(t, m.Client, mailingPath(id, ""), daily(object{"chats": []object{chat("1", object{"id": 1})}})).Want(t, http.StatusOK)
	want(t, "the chat after an edit from an old form", state(), "true errors 2 <nil>")
	put(t, m.Client, mailingPath(id, ""), daily(object{"chats": []object{chat("1", object{"id": 1, "paused": false})}})).Want(t, http.StatusOK)
	want(t, "the resumed chat", state(), "false <nil> 0 2026-01-05T13:00:00Z")
}

func TestMAIL_25_and_26_TheLogKeepsWhatWasSent(t *testing.T) {
	m := newMailer(t)
	file := upload(t, m.Client, "/mailing-files", "cv.pdf", "cv")
	id := add(t, m.Client, "/mailings", daily(object{"send_mode": "caption", "file_ids": []int64{file}}))
	m.sendNow(t, id, 1)
	m.tick(t, 0)
	m.Clock.Add(time.Minute)
	put(t, m.Client, mailingPath(id, ""), daily(object{"text": "Другой", "chats": []object{chat("2", object{"username": nil})}})).Want(t, http.StatusOK)
	m.Get(t, mailingPath(id, "/sends")).Want(t, http.StatusOK).WantJSON(t, `{"data":[{"id":1,"chat_id":null,"chat_title":"Чат 1","topic_title":null,
		"planned_at":"2026-01-05T12:00:00Z","sent_at":"2026-01-05T12:00:00Z","status":"sent","reason":null,"warning":null,
		"link":"https://t.me/chat1/1","format":"plain","text":"Привет!","file_names":["cv.pdf"]}],
		"meta":{"current_page":1,"last_page":1,"per_page":50,"total":1}}`)
	m.Do(t, http.MethodDelete, mailingPath(id, ""), nil).Want(t, http.StatusUnprocessableEntity).
		WantJSON(t, refusal("mailing", "В журнале рассылки есть записи, её можно только отправить в архив"))
	m.sendNow(t, id, 1)
	m.tick(t, 0)
	want(t, "the link to a private chat", m.log(t, id)[0]["link"], nil)
}

func TestMAIL_29_ASendCutOffByAStopIsNotPostedAgain(t *testing.T) {
	m := newMailer(t)
	id := add(t, m.Client, "/mailings", twoChats(nil))
	m.sendNow(t, id, 2)
	ctx, stop := context.WithCancel(context.Background())
	m.telegram.during = stop
	if err := m.App.SendMailings(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want the stop", err)
	}
	m.telegram.during = nil
	// The next chat waits for the pause as after any other post
	m.tick(t, time.Minute)
	m.wantPosts(t)
	m.tick(t, 2*time.Minute)
	m.wantPosts(t, "1 1/0: Привет!")
	m.wantLog(t, id, "Чат 1 sent", "Чат 2 failed Сервер остановился во время отправки, пост мог выйти: проверьте чат")
	want(t, "messages of the bot", len(m.bot.sent), 1)
}

func TestMAIL_29_OverlappingTicksPostOnce(t *testing.T) {
	m := newMailer(t)
	id := add(t, m.Client, "/mailings", daily(nil))
	m.Clock.Add(time.Hour)
	m.telegram.during = func() {
		m.telegram.during = nil
		m.tick(t, 0)
	}
	m.tick(t, 0)
	m.wantPosts(t, "1 1/0: Привет!")
	m.wantLog(t, id, "Чат 1 sent")
}

func TestMAIL_27_AnArchivedMailingSendsNothing(t *testing.T) {
	m := newMailer(t)
	id := add(t, m.Client, "/mailings", daily(nil))
	m.sendNow(t, id, 1)
	put(t, m.Client, mailingPath(id, "/archive"), object{"archived": true}).Want(t, http.StatusOK)
	m.tick(t, time.Hour)
	m.wantPosts(t)
	m.wantLog(t, id, "Чат 1 skipped Пропущено: рассылка или чат недоступны")
}

func TestAUTH_12_EachAccountPostsThroughItsOwnSession(t *testing.T) {
	m := newMailer(t)
	second := m.connect(t, "second@example.com")
	add(t, m.Client, "/mailings", daily(nil))
	m.telegram.errs = nil
	m.tick(t, time.Hour)
	add(t, second, "/mailings", daily(nil))
	m.tick(t, 24*time.Hour)
	slices.Sort(m.telegram.posts)
	m.wantPosts(t, "1 1/0: Привет!", "1 1/0: Привет!", "2 1/0: Привет!")
}

func TestMAIL_13_ASlowAccountDoesNotHoldTheOthers(t *testing.T) {
	m := newMailer(t)
	second := m.connect(t, "second@example.com")
	slow, other := add(t, m.Client, "/mailings", daily(nil)), add(t, second, "/mailings", daily(nil))
	began, release := make(chan struct{}), make(chan struct{})
	var isHeld atomic.Bool
	m.telegram.during = func() {
		if isHeld.CompareAndSwap(false, true) {
			close(began)
			<-release
		}
	}
	var working sync.WaitGroup
	begin := func() {
		t.Helper()
		if err := m.App.Mailings.Begin(context.Background(), &working, func(err error) { t.Error(err) }); err != nil {
			t.Error(err)
		}
	}
	m.sendNow(t, slow, 1)
	begin()
	<-began
	second.Post(t, mailingPath(other, "/send-now"), nil).Want(t, http.StatusAccepted)
	begin()
	isSent := false
	for deadline := time.Now().Add(5 * time.Second); !isSent && time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		var rows []object
		second.Get(t, mailingPath(other, "/sends")).Want(t, http.StatusOK).Into(t, &rows)
		isSent = len(rows) == 1 && rows[0]["status"] == "sent"
	}
	close(release)
	working.Wait()
	if !isSent {
		t.Fatal("the second account waited for the first")
	}
}

func TestMAIL_18_PostsOfAnotherPlaceAreNotDeleted(t *testing.T) {
	place := func(peer string, topic int) object {
		return daily(object{"chats": []object{chat(peer, object{"id": 1, "type": "forum", "topic_id": topic, "topic_title": "Тема", "delete_previous": true})}})
	}
	for name, next := range map[string]object{"another chat": place("2", 55), "another topic": place("1", 56)} {
		for _, isDuringASend := range []bool{false, true} {
			t.Run(fmt.Sprint(name, isDuringASend), func(t *testing.T) {
				m := newMailer(t)
				first := place("1", 55)
				delete(first["chats"].([]object)[0], "id")
				id := add(t, m.Client, "/mailings", first)
				edit := func() { put(t, m.Client, mailingPath(id, ""), next).Want(t, http.StatusOK) }
				if isDuringASend {
					m.telegram.during = func() { m.telegram.during = nil; edit() }
				}
				m.sendNow(t, id, 1)
				m.tick(t, time.Second)
				if !isDuringASend {
					edit()
				}
				m.sendNow(t, id, 1)
				m.tick(t, 5*time.Minute)
				want(t, "deleted posts", m.telegram.deleted, "[]")
				want(t, "number of posts", len(m.telegram.posts), 2)
			})
		}
	}
}
