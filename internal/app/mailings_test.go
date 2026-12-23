package app_test

import (
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/apptest"
)

func mailingPath(id int64, rest string) string { return fmt.Sprintf("/mailings/%d%s", id, rest) }

func chat(peerID string, extra object) object {
	body := object{"peer_id": peerID, "title": "Чат " + peerID, "type": "channel", "username": "chat" + strings.TrimPrefix(peerID, "-"), "delete_previous": false}
	maps.Copy(body, extra)
	return body
}

// daily is a mailing to chat 1 every day at 13:00, an hour after the start of the test clock.
func daily(extra object) object {
	body := object{
		"name": "Вакансии", "format": "plain", "send_mode": "text", "text": "Привет!", "file_ids": []int64{}, "chats": []object{chat("1", nil)},
		"schedule": object{"type": "interval", "every_days": 1, "start_date": "2026-01-01", "time": "13:00"},
	}
	maps.Copy(body, extra)
	return body
}

func once(date, clock string) object { return object{"type": "once", "date": date, "time": clock} }

func chatOf(mailing object, index int) object { return mailing["chats"].([]any)[index].(object) }

func TestMAIL_3_and_11_MailingKeepsEveryField(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	put(t, client, "/settings", object{"mailing_jitter_minutes": 0}).Want(t, http.StatusOK)
	first, second := upload(t, client, "/mailing-files", "a.pdf", "%PDF-1.7"), upload(t, client, "/mailing-files", "b.txt", "b")
	client.Post(t, "/mailings", daily(object{
		"send_mode": "caption", "file_ids": []int64{second, first},
		"chats": []object{
			chat("-1000000000001", object{
				"type": "forum", "topic_id": 5, "topic_title": "Работа", "delete_previous": true,
				"own_schedule": object{"type": "weekdays", "weekdays": []int{5, 1}, "time": "15:00", "every_days": 3},
			}),
			chat("42", object{"username": nil, "type": "group", "paused": true}),
		},
	})).Want(t, http.StatusCreated).WantJSON(t, `{"data":{"id":1,"name":"Вакансии","status":"active","format":"plain","send_mode":"caption",
		"text":"Привет!","files":[{"id":2,"name":"b.txt","size":1},{"id":1,"name":"a.pdf","size":8}],
		"schedule":{"type":"interval","every_days":1,"start_date":"2026-01-01","weekdays":[],"date":null,"time":"13:00"},
		"chats":[{"id":1,"peer_id":"-1000000000001","title":"Чат -1000000000001","type":"forum","username":"chat1000000000001",
			"topic_id":5,"topic_title":"Работа","delete_previous":true,"paused":false,"paused_reason":null,"consecutive_errors":0,
			"own_schedule":{"type":"weekdays","every_days":null,"start_date":null,"weekdays":[1,5],"date":null,"time":"15:00"},
			"last_sent_at":null,"next_send_at":"2026-01-05T15:00:00Z"},
		{"id":2,"peer_id":"42","title":"Чат 42","type":"group","username":null,"topic_id":null,"topic_title":null,"own_schedule":null,
			"delete_previous":false,"paused":true,"paused_reason":"manual","consecutive_errors":0,"last_sent_at":null,"next_send_at":null}],
		"next_send_at":"2026-01-05T15:00:00Z","last_sent_at":null,"can_delete":true,
		"created_at":"2026-01-05T12:00:00Z","updated_at":"2026-01-05T12:00:00Z"}}`)
	client.Get(t, "/mailings").Want(t, http.StatusOK).WantJSON(t, `{"data":[{"id":1,"name":"Вакансии","status":"active","chats_count":2,
		"next_send_at":"2026-01-05T15:00:00Z","last_sent_at":null,"can_delete":true,"created_at":"2026-01-05T12:00:00Z"}]}`)
	client.Get(t, "/mailings/1/sends").Want(t, http.StatusOK).
		WantJSON(t, `{"data":[],"meta":{"current_page":1,"last_page":1,"per_page":50,"total":0}}`)
	want(t, "a file", string(client.Get(t, "/mailing-files/2?download=1").Want(t, http.StatusOK).Body), "b")
}

func TestMAIL_3_FilesOfAMailing(t *testing.T) {
	instance := apptest.New(t)
	client := instance.SignedIn(t, owner)
	var own []int64
	for range 11 {
		own = append(own, upload(t, client, "/mailing-files", "a.txt", "a"))
	}
	client.Post(t, "/mailings", daily(object{"file_ids": own})).Want(t, http.StatusUnprocessableEntity).
		WantJSON(t, refusal("file_ids", "Можно прикрепить не больше 10 файлов."))
	id := add(t, client, "/mailings", daily(object{"send_mode": "files", "file_ids": own[:10]}))
	client.Post(t, "/mailings", daily(object{"file_ids": own[9:]})).Want(t, http.StatusUnprocessableEntity).
		WantJSON(t, refusal("file_ids", "Файл недоступен для этой рассылки"))
	put(t, client, mailingPath(id, ""), daily(object{"send_mode": "files", "file_ids": []int64{own[10], own[0]}})).Want(t, http.StatusOK)
	wantFilesOnDisk(t, instance, 2)
	client.Get(t, "/mailing-files/2").Want(t, http.StatusNotFound)
}

func TestMAIL_4_and_5_PreviewShowsTheTextAsTelegram(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	client.Post(t, "/mailings/preview", object{"format": "markdown", "text": "🙂 **x** [y](https://example.org)"}).Want(t, http.StatusOK).
		WantJSON(t, `{"data":{"text":"🙂 x y","visible_length":5,"entities":[{"type":"bold","offset":3,"length":1},
			{"type":"text_link","offset":5,"length":1,"url":"https://example.org"}]}}`)
	client.Post(t, "/mailings/preview", object{"format": "plain", "text": ""}).Want(t, http.StatusOK).
		WantJSON(t, `{"data":{"text":"","visible_length":0,"entities":[]}}`)
	refused := refusal("text", "Тег <table> Telegram не поддерживает")
	content := object{"format": "html", "text": "<table>hi</table>"}
	client.Post(t, "/mailings/preview", content).Want(t, http.StatusUnprocessableEntity).WantJSON(t, refused)
	client.Post(t, "/mailings", daily(content)).Want(t, http.StatusUnprocessableEntity).WantJSON(t, refused)
}

func TestMAIL_7_8_10_and_12_WrongMailingsAreRefused(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	file := upload(t, client, "/mailing-files", "a.txt", "a")
	long := func(length int) string { return "**" + strings.Repeat("я", length) + "**" }
	topic := chat("7", object{"type": "forum", "topic_id": 5})
	tests := map[string]struct {
		extra          object
		field, message string
	}{
		"no text":  {object{"text": " "}, "text", "Добавьте текст"},
		"no files": {object{"send_mode": "separate"}, "file_ids", "Добавьте файлы"},
		"long caption": {
			object{"send_mode": "caption", "format": "markdown", "file_ids": []int64{file}, "text": long(1025)},
			"text", "Подпись к файлам не длиннее 1024 символов, выберите «Текст и файлы отдельно»",
		},
		"long text":        {object{"format": "markdown", "text": long(4097)}, "text", "Текст не длиннее 4096 символов"},
		"the same chat":    {object{"chats": []object{topic, topic}}, "chats", "Чат уже есть в рассылке"},
		"a chat of others": {object{"chats": []object{chat("1", object{"id": 99})}}, "chats", "Чат не относится к рассылке"},
		"a forum without a topic": {
			object{"chats": []object{chat("7", object{"type": "forum"})}}, "chats.0.topic_id", "Поле «Тема» обязательно.",
		},
		"a wrong peer": {object{"chats": []object{chat("abc", nil)}}, "chats.0.peer_id", "Некорректный идентификатор чата"},
		"no days":      {object{"schedule": object{"type": "weekdays", "time": "10:00"}}, "schedule.weekdays", "Поле «Дни недели» обязательно."},
		"no step": {
			object{"schedule": object{"type": "interval", "start_date": "2026-01-01", "time": "10:00"}},
			"schedule.every_days", "Поле «Каждые N дней» обязательно.",
		},
		"a time in the past": {object{"schedule": once("2026-01-05", "12:00")}, "schedule", "Это время уже прошло"},
		"a time in the past of a chat": {
			object{"chats": []object{chat("1", object{"own_schedule": once("2026-01-04", "12:00")})}}, "chats.0.own_schedule", "Это время уже прошло",
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			client.Post(t, "/mailings", daily(test.extra)).Want(t, http.StatusUnprocessableEntity).WantJSON(t, refusal(test.field, test.message))
		})
	}
	wantIDs(t, client, "/mailings")
	add(t, client, "/mailings", daily(object{"send_mode": "caption", "format": "markdown", "file_ids": []int64{file}, "text": long(1024)}))
	add(t, client, "/mailings", daily(object{"format": "markdown", "text": long(4096)}))
	add(t, client, "/mailings", daily(object{"chats": []object{topic, chat("7", object{"type": "forum", "topic_id": 6})}}))
}

func TestMAIL_12_ANewTimezoneMovesThePlannedTimes(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	put(t, client, "/settings", object{"mailing_jitter_minutes": 0}).Want(t, http.StatusOK)
	id := add(t, client, "/mailings", daily(object{"schedule": once("2026-01-05", "17:00")}))
	put(t, client, "/settings", object{"timezone": "Asia/Tbilisi"}).Want(t, http.StatusOK)
	want(t, "the moment in the new timezone", show(t, client, mailingPath(id, ""))["next_send_at"], "2026-01-05T13:00:00Z")
}

func TestMAIL_12_AnEditKeepsAOneOffMailingThatHasGone(t *testing.T) {
	instance := apptest.New(t)
	client := instance.SignedIn(t, owner)
	put(t, client, "/settings", object{"mailing_jitter_minutes": 5}).Want(t, http.StatusOK)
	id := add(t, client, "/mailings", daily(object{"schedule": once("2026-01-05", "13:00")}))
	planned := show(t, client, mailingPath(id, ""))["next_send_at"]
	// MAIL-13: an edit after the planned time and before the delayed send does not lose the send
	instance.Clock.Set(time.Date(2026, 1, 5, 13, 0, 0, 0, time.UTC))
	same := daily(object{"text": "Новый", "schedule": once("2026-01-05", "13:00"), "chats": []object{chat("1", object{"id": 1})}})
	var edited object
	put(t, client, mailingPath(id, ""), same).Want(t, http.StatusOK).Into(t, &edited)
	want(t, "the send after an edit", fmt.Sprint(edited["status"], edited["next_send_at"]), fmt.Sprint("active", planned))
}

func TestMAIL_17_and_27_PauseAndArchive(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	id := add(t, client, "/mailings", daily(nil))
	change := func(action string, value bool) object {
		t.Helper()
		var changed object
		put(t, client, mailingPath(id, "/"+action), object{map[string]string{"pause": "paused", "archive": "archived"}[action]: value}).
			Want(t, http.StatusOK).Into(t, &changed)
		return changed
	}
	paused := change("pause", true)
	want(t, "a paused mailing", fmt.Sprint(paused["status"], paused["next_send_at"]), "paused<nil>")
	want(t, "a resumed mailing", change("pause", false)["status"], "active")
	want(t, "an archived mailing", change("archive", true)["status"], "archived")
	for path, body := range map[string]object{"": daily(nil), "/pause": {"paused": true}} {
		put(t, client, mailingPath(id, path), body).Want(t, http.StatusUnprocessableEntity).WantJSON(t, refusal("mailing", "Рассылка в архиве"))
	}
	want(t, "a returned mailing", change("archive", false)["status"], "paused")
}

func TestMAIL_26_AMailingWithoutALogIsDeletedWithItsFiles(t *testing.T) {
	instance := apptest.New(t)
	client := instance.SignedIn(t, owner)
	file := upload(t, client, "/mailing-files", "a.txt", "a")
	id := add(t, client, "/mailings", daily(object{"send_mode": "files", "file_ids": []int64{file}}))
	remove(t, client, mailingPath(id, ""))
	wantIDs(t, client, "/mailings")
	wantFilesOnDisk(t, instance, 0)
}

func TestMAIL_1_WithoutTelegramNothingIsConnected(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	id := add(t, client, "/mailings", daily(nil))
	client.Get(t, "/telegram/account").Want(t, http.StatusOK).WantJSON(t, `{"data":{"connected":false,"name":null,"username":null}}`)
	refused := refusal("telegram", "Аккаунт Telegram не подключён")
	client.Get(t, "/telegram/dialogs").Want(t, http.StatusUnprocessableEntity).WantJSON(t, refused)
	for _, action := range []string{"/send-now", "/send-self"} {
		client.Post(t, mailingPath(id, action), nil).Want(t, http.StatusUnprocessableEntity).WantJSON(t, refused)
	}
	if !slices.Contains(ids(t, client, "/mailings"), id) {
		t.Fatal("the mailing is gone")
	}
}

func TestMAIL_28_SettingsOfTheMailings(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	for key, limits := range map[string][3]int{
		"mailing_jitter_minutes": {15, 0, 120}, "mailing_pause_min_seconds": {30, 5, 120}, "mailing_pause_max_seconds": {120, 30, 3600},
		"mailing_daily_limit": {20, 1, 500}, "mailing_error_threshold": {3, 1, 20},
	} {
		want(t, "the default of "+key, show(t, client, "/settings")[key], limits[0])
		for _, wrong := range []int{limits[1] - 1, limits[2] + 1} {
			put(t, client, "/settings", object{key: wrong}).Want(t, http.StatusUnprocessableEntity)
		}
		put(t, client, "/settings", object{key: nil}).Want(t, http.StatusUnprocessableEntity)
		for _, value := range []int{limits[1], limits[2], limits[0]} {
			put(t, client, "/settings", object{key: value}).Want(t, http.StatusOK)
		}
	}
}
