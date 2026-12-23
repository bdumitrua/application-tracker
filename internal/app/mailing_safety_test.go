package app_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/bdumitrua/application-tracker-go/internal/apptest"
	"github.com/bdumitrua/application-tracker-go/internal/mailing"
	"github.com/bdumitrua/application-tracker-go/internal/settings"
)

const (
	lostReason = "Связь с Telegram прервалась во время отправки, пост мог выйти: проверьте чат"
	justSent   = "Пропущено: пост только что отправлен"
	notAllowed = "Пропущено: рассылка или чат недоступны"
	noFiles    = "Текст опубликован, файлы не отправлены"
)

// cleaning is a mailing to one chat whose previous post is deleted.
func cleaning(extra object) object {
	body := daily(object{"chats": []object{chat("1", object{"delete_previous": true})}, "schedule": once("2026-02-01", "13:00")})
	maps.Copy(body, extra)
	return body
}

func (m *mailer) attach(t *testing.T, name string) []int64 {
	t.Helper()
	return []int64{upload(t, m.Client, "/mailing-files", name, "x")}
}

// post sends a mailing now and waits for the post.
func (m *mailer) post(t *testing.T, id int64) {
	t.Helper()
	m.sendNow(t, id, 1)
	m.tick(t, time.Minute)
}

func (m *mailer) chat(t *testing.T, id int64) object {
	t.Helper()
	return chatOf(show(t, m.Client, mailingPath(id, "")), 0)
}

func TestMAIL_30_AnUnknownPostIsNeitherRepeatedNorCounted(t *testing.T) {
	m := newMailer(t)
	put(t, m.Client, "/settings", object{"mailing_error_threshold": 1}).Want(t, http.StatusOK)
	id := add(t, m.Client, "/mailings", daily(object{"schedule": once("2026-01-05", "13:00")}))
	m.telegram.errs = []error{code(mailing.CodeLost)}
	m.tick(t, time.Hour)
	m.tick(t, time.Minute)
	m.wantPosts(t)
	m.wantLog(t, id, "Чат 1 failed "+lostReason)
	want(t, "the chat", fmt.Sprint(m.chat(t, id)["paused"], m.chat(t, id)["consecutive_errors"]), "false 0")
	want(t, "messages of the bot", m.bot.sent, []string{"42: Рассылки: ошибки отправки\nЧат 1: " + lostReason})
	want(t, "the mailing", show(t, m.Client, mailingPath(id, ""))["status"], "finished")
}

func TestMAIL_30_AFailureBeforeThePostStaysAFailure(t *testing.T) {
	m := newMailer(t)
	id := add(t, m.Client, "/mailings", daily(nil))
	m.telegram.uploadErr = errors.New("upload part: context deadline exceeded")
	m.post(t, id)
	m.wantLog(t, id, "Чат 1 failed Telegram недоступен")
	want(t, "failures in a row", m.chat(t, id)["consecutive_errors"], 1)
}

func TestMAIL_30_SendToSelfSaysThatThePostMayBeOut(t *testing.T) {
	m := newMailer(t)
	id := add(t, m.Client, "/mailings", daily(nil))
	m.telegram.errs = []error{code(mailing.CodeLost)}
	m.Post(t, mailingPath(id, "/send-self"), nil).Want(t, http.StatusServiceUnavailable).WantJSON(t, `{"message":"`+lostReason+`"}`)
}

func TestMAIL_31_APauseOrAnArchiveDuringTheUploadStopsThePost(t *testing.T) {
	for name, change := range map[string]func(t *testing.T, m *mailer, id int64){
		"pause": func(t *testing.T, m *mailer, id int64) {
			put(t, m.Client, mailingPath(id, "/pause"), object{"paused": true}).Want(t, http.StatusOK)
		},
		"archive": func(t *testing.T, m *mailer, id int64) {
			put(t, m.Client, mailingPath(id, "/archive"), object{"archived": true}).Want(t, http.StatusOK)
		},
		"another chat": func(t *testing.T, m *mailer, id int64) {
			put(t, m.Client, mailingPath(id, ""), daily(object{"chats": []object{chat("2", object{"id": 1})}})).Want(t, http.StatusOK)
		},
		"no chat": func(t *testing.T, m *mailer, id int64) {
			put(t, m.Client, mailingPath(id, ""), daily(object{"chats": []object{}})).Want(t, http.StatusOK)
		},
	} {
		t.Run(name, func(t *testing.T) {
			m := newMailer(t)
			id := add(t, m.Client, "/mailings", cleaning(nil))
			m.post(t, id)
			m.telegram.uploading = func() {
				m.telegram.uploading = nil
				change(t, m, id)
			}
			m.post(t, id)
			m.wantPosts(t, "1 1/0: Привет!")
			m.wantLog(t, id, "Чат 1 skipped "+notAllowed, "Чат 1 sent")
			want(t, "deleted posts", m.telegram.deleted, "[]")
		})
	}
}

func TestMAIL_31_ThePreviousPostStaysWhenTheUploadFails(t *testing.T) {
	m := newMailer(t)
	id := add(t, m.Client, "/mailings", cleaning(object{"send_mode": "files", "file_ids": m.attach(t, "a.txt")}))
	m.post(t, id)
	m.telegram.uploadErr = errors.New("upload part: connection reset")
	m.post(t, id)
	want(t, "deleted posts", m.telegram.deleted, "[]")
	m.telegram.uploadErr = nil
	m.post(t, id)
	want(t, "deleted posts after the next one", m.telegram.deleted, "[1 [1]]")
}

func TestMAIL_32_AnotherTelegramUserNeverDeletesTheEarlierPosts(t *testing.T) {
	for name, test := range map[string]struct {
		login   func(t *testing.T, m *mailer)
		deleted string
	}{
		"the same user signs in again": {func(t *testing.T, m *mailer) { m.login(t, m.User.ID, 7001) }, "[1 [1]]"},
		"another user signs in":        {func(t *testing.T, m *mailer) { m.login(t, m.User.ID, 7002) }, "[]"},
		"the same user after a logout": {func(t *testing.T, m *mailer) {
			m.logout(t)
			m.login(t, m.User.ID, 7001)
		}, "[1 [1]]"},
		"another user after a logout": {func(t *testing.T, m *mailer) {
			m.logout(t)
			m.login(t, m.User.ID, 7002)
		}, "[]"},
		// The session file is replaced a moment before the account is
		"another user whose login is not recorded yet": {func(_ *testing.T, m *mailer) { m.telegram.self = 7002 }, "[]"},
	} {
		t.Run(name, func(t *testing.T) {
			m := newMailer(t)
			id := add(t, m.Client, "/mailings", cleaning(nil))
			m.post(t, id)
			test.login(t, m)
			m.post(t, id)
			want(t, "deleted posts", m.telegram.deleted, test.deleted)
			want(t, "number of posts", len(m.telegram.posts), 2)
		})
	}
}

func (m *mailer) logout(t *testing.T) {
	t.Helper()
	if err := m.App.Mailings.Disconnect(context.Background(), m.User.ID); err != nil {
		t.Fatal(err)
	}
}

func TestMAIL_32_AnInstallFromBeforeTheUserWasStored(t *testing.T) {
	username := "anna"
	for name, test := range map[string]struct {
		login   func(t *testing.T, m *mailer)
		deleted string
	}{
		"the same session":                    {func(*testing.T, *mailer) {}, "[1 [1]]"},
		"a new login under the same username": {func(t *testing.T, m *mailer) { m.signIn(t, 7001, &username) }, "[1 [1]]"},
		"a new login under another username": {func(t *testing.T, m *mailer) {
			other := "boris"
			m.signIn(t, 7002, &other)
		}, "[]"},
		"a new login of a user without one": {func(t *testing.T, m *mailer) { m.signIn(t, 7002, nil) }, "[]"},
		"a login after a logout": {func(t *testing.T, m *mailer) {
			m.logout(t)
			m.signIn(t, 7002, &username)
		}, "[]"},
		"another user after the account was looked at": {func(t *testing.T, m *mailer) {
			show(t, m.Client, "/telegram/account")
			m.signIn(t, 7002, &username)
		}, "[]"},
	} {
		t.Run(name, func(t *testing.T) {
			m := newMailer(t)
			id := add(t, m.Client, "/mailings", cleaning(nil))
			m.post(t, id)
			exec(t, m.Env, `UPDATE telegram_accounts SET telegram_id = NULL, username = 'Anna'`)
			exec(t, m.Env, `UPDATE mailing_chats SET last_message_by = NULL`)
			test.login(t, m)
			m.post(t, id)
			want(t, "deleted posts", m.telegram.deleted, test.deleted)
		})
	}
}

func (m *mailer) signIn(t *testing.T, self int64, username *string) {
	t.Helper()
	m.telegram.self = self
	if err := m.App.Mailings.Connect(context.Background(), m.User.ID, &mailing.Profile{ID: self, Username: username}); err != nil {
		t.Fatal(err)
	}
}

func TestMAIL_33_ATextWithoutItsFilesIsDeletedNextTimeAndNamedInTheLog(t *testing.T) {
	m := newMailer(t)
	id := add(t, m.Client, "/mailings", cleaning(object{"send_mode": "separate", "file_ids": m.attach(t, "a.txt")}))
	refused := code("CHAT_SEND_DOCS_FORBIDDEN")
	m.telegram.errs = []error{nil, refused, nil, refused, nil, code(mailing.CodeLost)}
	for range 3 {
		m.post(t, id)
	}
	want(t, "deleted posts", m.telegram.deleted, "[1 [1] 1 [2]]")
	m.wantLog(t, id,
		"Чат 1 failed "+lostReason+" Текст опубликован, файлы могли не выйти",
		"Чат 1 failed Ошибка Telegram: CHAT_SEND_DOCS_FORBIDDEN "+noFiles, "Чат 1 failed Ошибка Telegram: CHAT_SEND_DOCS_FORBIDDEN "+noFiles)
	rows := m.log(t, id)
	want(t, "the link to the text", rows[1]["link"], "https://t.me/chat1/2")
	want(t, "the files of the failed posts", fmt.Sprint(rows[0]["file_names"], rows[1]["file_names"]), "[a.txt] []")
	want(t, "failures in a row", m.chat(t, id)["consecutive_errors"], 2)
}

func TestMAIL_33_ATextWhoseFilesWaitIsNamedWhenTheyAreDropped(t *testing.T) {
	m := newMailer(t)
	id := add(t, m.Client, "/mailings", cleaning(object{"send_mode": "separate", "file_ids": m.attach(t, "a.txt")}))
	m.telegram.errs = []error{nil, flood(20)}
	m.post(t, id)
	for _, value := range []bool{true, false} {
		put(t, m.Client, mailingPath(id, "/pause"), object{"paused": value}).Want(t, http.StatusOK)
	}
	m.wantLog(t, id, "Чат 1 skipped "+notAllowed+" "+noFiles)
	m.post(t, id)
	want(t, "deleted posts", m.telegram.deleted, "[1 [1]]")
}

func TestMAIL_34_ASlotNextToASendNowIsSkipped(t *testing.T) {
	for name, test := range map[string]struct {
		before time.Duration
		answer error
		posts  int
		row    string
	}{
		"an hour before":               {time.Hour, nil, 2, "Чат 1 sent"},
		"59 minutes before":            {59 * time.Minute, nil, 1, "Чат 1 skipped " + justSent},
		"it may be out":                {10 * time.Minute, code(mailing.CodeLost), 0, "Чат 1 skipped " + justSent},
		"it was refused, so it is not": {10 * time.Minute, code("CHAT_WRITE_FORBIDDEN"), 1, "Чат 1 sent"},
	} {
		t.Run(name, func(t *testing.T) {
			m := newMailer(t)
			id := add(t, m.Client, "/mailings", daily(nil))
			m.Clock.Add(time.Hour - test.before)
			m.telegram.errs = []error{test.answer}
			m.sendNow(t, id, 1)
			m.tick(t, 0)
			m.tick(t, test.before)
			want(t, "number of posts", len(m.telegram.posts), test.posts)
			rows := m.log(t, id)
			got := strings.TrimSpace(fmt.Sprintf("%v %v %v", rows[0]["chat_title"], rows[0]["status"], orEmpty(rows[0]["reason"])))
			want(t, "the row of the slot", got, test.row)
			m.tick(t, 24*time.Hour)
			want(t, "posts on the next day", len(m.telegram.posts), test.posts+1)
		})
	}
}

func orEmpty(value any) any {
	if value == nil {
		return ""
	}
	return value
}

func TestMAIL_34_ASlotIsSkippedWhileTheChatWaits(t *testing.T) {
	m := newMailer(t)
	id := add(t, m.Client, "/mailings", twoChats(nil))
	m.Clock.Add(time.Hour - 30*time.Second)
	m.sendNow(t, id, 2)
	m.tick(t, 0)
	m.tick(t, 30*time.Second)
	m.tick(t, 90*time.Second)
	m.tick(t, time.Hour)
	m.wantPosts(t, "1 2/0: Привет!", "1 1/0: Привет!")
}

func TestMAIL_34_ASendNowThatWasCutOffHoldsTheSlot(t *testing.T) {
	m := newMailer(t)
	id := add(t, m.Client, "/mailings", daily(nil))
	m.Clock.Add(30 * time.Minute)
	m.sendNow(t, id, 1)
	ctx, stop := context.WithCancel(context.Background())
	m.telegram.during = stop
	if err := m.App.SendMailings(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want the stop", err)
	}
	m.telegram.during = nil
	m.tick(t, 30*time.Minute)
	m.wantPosts(t)
}

func TestMAIL_35_TheInterfaceDoesNotWaitForAPost(t *testing.T) {
	m := newMailer(t)
	id := add(t, m.Client, "/mailings", daily(nil))
	m.Clock.Add(20 * time.Minute)
	m.telegram.uploading = func() {
		m.telegram.uploading = nil
		m.telegram.profileErr = errors.New("a second connection")
		m.Get(t, "/telegram/account").WantJSON(t, `{"data":{"connected":true,"name":"Анна","username":null}}`)
		const busy = `{"message":"Telegram сейчас занят, попробуйте чуть позже"}`
		for path, method := range map[string]string{
			"/telegram/dialogs": http.MethodGet, "/telegram/dialogs/-1000000000001/topics": http.MethodGet, mailingPath(id, "/send-self"): http.MethodPost,
		} {
			// The browser gives up sooner than the server, so the test does not wait
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
			m.Send(t, httptest.NewRequestWithContext(ctx, method, apptest.PublicURL+"/api"+path, nil)).
				Want(t, http.StatusServiceUnavailable).WantJSON(t, busy)
			cancel()
		}
	}
	m.sendNow(t, id, 1)
	m.tick(t, 0)
	m.wantPosts(t, "1 1/0: Привет!")
}

func TestMAIL_35_APostWaitsForARequestOfTheInterface(t *testing.T) {
	m := newMailer(t)
	id := add(t, m.Client, "/mailings", daily(nil))
	m.sendNow(t, id, 1)
	m.telegram.during = func() {
		m.telegram.during = nil
		m.tick(t, 0)
		want(t, "posts during a request", len(m.telegram.posts), 0)
	}
	m.Post(t, mailingPath(id, "/send-self"), nil).Want(t, http.StatusNoContent)
	m.tick(t, 5*time.Second)
	m.wantPosts(t, "me: Привет!", "1 1/0: Привет!")
}

func TestMAIL_36_ANoticeThatDidNotGetThroughIsSentAgain(t *testing.T) {
	m := newMailer(t)
	id := add(t, m.Client, "/mailings", daily(object{"schedule": once("2026-02-01", "13:00")}))
	m.telegram.errs = []error{code("CHAT_WRITE_FORBIDDEN"), &mailing.TelegramError{Code: "SESSION_REVOKED", IsRevoked: true}}
	m.bot.err = errors.New("the Telegram API answered HTTP 502")
	m.post(t, id)
	m.post(t, id)
	m.bot.err, m.bot.sent = nil, nil
	for range 3 {
		m.tick(t, 10*time.Minute)
	}
	slices.Sort(m.bot.sent)
	want(t, "messages of the bot", m.bot.sent, []string{
		"42: Рассылки остановлены: аккаунт Telegram отключён", "42: Рассылки: ошибки отправки\nЧат 1: Нет прав на отправку",
	})
}

func TestMAIL_36_ANoticeThatMayHaveArrivedIsNotRepeated(t *testing.T) {
	m := newMailer(t)
	id := add(t, m.Client, "/mailings", daily(object{"schedule": once("2026-02-01", "13:00")}))
	m.telegram.errs = []error{code("CHAT_WRITE_FORBIDDEN")}
	m.bot.err = fmt.Errorf("reach the Telegram API: %w", settings.ErrUnanswered)
	m.post(t, id)
	m.bot.err, m.bot.sent = nil, nil
	m.tick(t, time.Hour)
	want(t, "messages of the bot", m.bot.sent, "[]")
}

func TestMAIL_36_ANoticeThatDidNotReachTelegramInTimeIsRepeated(t *testing.T) {
	m := newMailer(t)
	id := add(t, m.Client, "/mailings", daily(object{"schedule": once("2026-02-01", "13:00")}))
	m.telegram.errs = []error{code("CHAT_WRITE_FORBIDDEN")}
	m.bot.err = fmt.Errorf("reach the Telegram API: %w", context.DeadlineExceeded)
	m.post(t, id)
	m.bot.err, m.bot.sent = nil, nil
	m.tick(t, time.Hour)
	want(t, "messages of the bot", len(m.bot.sent), 1)
}

func TestMAIL_36_ALongSummaryIsSplit(t *testing.T) {
	m := newMailer(t)
	put(t, m.Client, "/settings", object{"mailing_pause_min_seconds": 5, "mailing_pause_max_seconds": 5}).Want(t, http.StatusOK)
	chats := []object{}
	for number := range 60 {
		chats = append(chats, chat(fmt.Sprint(number+1), object{"title": fmt.Sprintf("Вакансии 🙂 удалённая работа и офис, канал номер %d", number+1)}))
		m.telegram.errs = append(m.telegram.errs, code("CHAT_WRITE_FORBIDDEN"))
	}
	m.sendNow(t, add(t, m.Client, "/mailings", daily(object{"chats": chats, "schedule": once("2026-02-01", "13:00")})), len(chats))
	for range chats {
		m.tick(t, 5*time.Second)
	}
	lines := 0
	for _, text := range m.bot.sent {
		text = strings.TrimPrefix(text, "42: ")
		if length := len(utf16.Encode([]rune(text))); length > 4096 {
			t.Errorf("a message of %d characters", length)
		}
		lines += strings.Count(text, "\n")
	}
	want(t, "messages and chats in them", fmt.Sprint(len(m.bot.sent), lines), "2 60")
}

func TestMAIL_29_AOneOffMailingFinishesAfterACutOffSend(t *testing.T) {
	m := newMailer(t)
	id := add(t, m.Client, "/mailings", daily(object{"schedule": once("2026-01-05", "13:00")}))
	m.Clock.Add(time.Hour)
	ctx, stop := context.WithCancel(context.Background())
	m.telegram.during = stop
	if err := m.App.SendMailings(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want the stop", err)
	}
	m.telegram.during = nil
	m.tick(t, 5*time.Second)
	want(t, "the mailing", show(t, m.Client, mailingPath(id, ""))["status"], "finished")
}

func TestMAIL_16_AndMAIL_29_ALongStopDoesNotDelayTheRestOfABatch(t *testing.T) {
	m := newMailer(t)
	id := add(t, m.Client, "/mailings", twoChats(object{"own_schedule": once("2026-02-01", "13:00")}))
	m.sendNow(t, id, 2)
	ctx, stop := context.WithCancel(context.Background())
	m.telegram.during = stop
	_ = m.App.SendMailings(ctx)
	m.telegram.during = nil
	m.tick(t, 3*time.Hour)
	m.tick(t, 5*time.Minute)
	m.wantPosts(t)
	m.wantLog(t, id, "Чат 1 skipped Пропущено: сервер был недоступен",
		"Чат 2 failed Сервер остановился во время отправки, пост мог выйти: проверьте чат")
}

func TestMAIL_13_ADelayedSendSurvivesNewSettings(t *testing.T) {
	for name, changed := range map[string]object{
		"another timezone": {"timezone": "Asia/Tbilisi"}, "a shorter delay": {"mailing_jitter_minutes": 5},
	} {
		t.Run(name, func(t *testing.T) {
			m := newMailer(t)
			put(t, m.Client, "/settings", object{"mailing_jitter_minutes": 15, "timezone": "Europe/Moscow"}).Want(t, http.StatusOK)
			schedule := once("2026-01-05", "16:00")
			id := add(t, m.Client, "/mailings", daily(object{"schedule": schedule}))
			// 13:05 UTC: the time has come, the delay runs until 13:15
			m.tick(t, 65*time.Minute)
			put(t, m.Client, "/settings", changed).Want(t, http.StatusOK)
			body := daily(object{"text": "Новый", "schedule": schedule, "chats": []object{chat("1", object{"id": 1})}})
			if name == "a shorter delay" {
				put(t, m.Client, mailingPath(id, ""), body).Want(t, http.StatusOK)
			}
			m.wantPosts(t)
			m.tick(t, 10*time.Minute)
			want(t, "number of posts", len(m.telegram.posts), 1)
		})
	}
}

func TestMAIL_13_AResumedChatSharesTheDelay(t *testing.T) {
	m := newMailer(t)
	put(t, m.Client, "/settings", object{"mailing_jitter_minutes": 15}).Want(t, http.StatusOK)
	id := add(t, m.Client, "/mailings", daily(object{"chats": []object{chat("1", object{"paused": true}), chat("2", nil)}}))
	exec(t, m.Env, `UPDATE mailing_chats SET next_send_at = '2026-01-05T13:03:00Z' WHERE id = 2`)
	put(t, m.Client, mailingPath(id, ""), daily(object{"chats": []object{chat("1", object{"id": 1, "paused": false}), chat("2", object{"id": 2})}})).
		Want(t, http.StatusOK)
	want(t, "the resumed chat", m.chat(t, id)["next_send_at"], "2026-01-05T13:03:00Z")
}

func TestMAIL_10_AGroupAndItsGeneralTopicAreOneChat(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	client.Post(t, "/mailings", daily(object{"chats": []object{
		chat("-1000000000001", object{"type": "group"}), chat("-1000000000001", object{"type": "forum", "topic_id": 1, "topic_title": "General"}),
	}})).Want(t, http.StatusUnprocessableEntity).WantJSON(t, refusal("chats", "Чат уже есть в рассылке"))
}
