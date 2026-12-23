package app_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bdumitrua/application-tracker/internal/app"
	"github.com/bdumitrua/application-tracker/internal/apptest"
	"github.com/bdumitrua/application-tracker/internal/telegram"
)

// bot records what is sent instead of sending it.
type bot struct {
	sent []string
	err  error
}

func (b *bot) Send(_ context.Context, chatID, text string) error {
	if b.err == nil {
		b.sent = append(b.sent, chatID+": "+text)
	}
	return b.err
}

func withBot(b *bot) func(*app.Config) {
	return func(config *app.Config) { config.Notifier = b }
}

func actionPath(id int64) string { return fmt.Sprintf("/actions/%d", id) }

func interview(extra object) object {
	body := object{"type": "interview", "title": "Созвон", "date": "2026-01-07", "time": "15:00"}
	maps.Copy(body, extra)
	return body
}

func TestACT_1_ActionKeepsEveryField(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	company := add(t, client, "/companies", object{"name": "Альфа", "contacts": []object{{"name": "Анна"}}})
	other := addCompany(t, client, "Бета")
	application := addApplication(t, client, company, "Go", nil)
	field := add(t, client, "/custom-fields", object{"name": "Оффер", "type": "string", "scope": "action", "action_types": []string{"interview"}})
	client.Post(t, "/actions", interview(object{
		"application_id": application, "company_id": other, "contact_ids": []int64{1}, "notes": "Взять паспорт",
		"details":   object{"format": "online", "location": "https://meet.example.com/1", "rating": 4, "url": "лишнее"},
		"reminders": []object{{"offset_minutes": 60}, {"at": "2026-01-07 09:00"}}, "field_values": object{fmt.Sprint(field): "да"},
		"recurrence": object{"frequency": "weekly", "interval": 1, "weekdays": []int{5, 3}, "ends": "never"},
	})).Want(t, http.StatusCreated).WantJSON(t, fmt.Sprintf(`{"data":{"id":1,"type":"interview","title":"Созвон","progress":"planned",
		"date":"2026-01-07","time":"15:00","duration_minutes":60,"notes":"Взять паспорт","contact_ids":[1],"files":[],"completed_at":null,
		"details":{"format":"online","location":"https://meet.example.com/1","stage":null,"outcome":null,"rating":4},
		"recurrence":{"frequency":"weekly","interval":1,"weekdays":[3,5],"ends":"never","until":null,"count":null,"occurrence":1},
		"application":{"id":1,"job_title":"Go"},"company":{"id":1,"name":"Альфа"},"field_values":{"%d":"да"},
		"reminders":[{"id":1,"offset_minutes":60,"at":null,"sent_at":null},{"id":2,"offset_minutes":null,"at":"2026-01-07 09:00","sent_at":null}],
		"created_at":"2026-01-05T12:00:00Z","updated_at":"2026-01-05T12:00:00Z"}}`, field))
	var changed object
	put(t, client, actionPath(1), object{
		"type": "test_task", "title": "Тестовое", "date": "2026-01-08", "field_values": object{fmt.Sprint(field): "да"},
		"details": object{"task_url": "https://example.com/task?utm_source=x"},
	}).Want(t, http.StatusOK).Into(t, &changed)
	want(t, "details of the new type", changed["details"], "map[issued_on:<nil> submit_to:<nil> task_text:<nil> task_url:https://example.com/task]")
	want(t, "what the type and the save drop", fmt.Sprint(changed["field_values"], changed["duration_minutes"], changed["recurrence"],
		changed["company"], changed["reminders"]), "map[] <nil> <nil> <nil> []")
}

func TestACT_2_WrongFieldsAreRefused(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	add(t, client, "/companies", object{"name": "Альфа", "contacts": []object{{"name": "Анна"}}})
	beta := addCompany(t, client, "Бета")
	for name, test := range map[string]struct {
		body           object
		field, message string
	}{
		"interview without a time": {object{"time": nil}, "time", "Для собеседования нужно указать время."},
		"no date":                  {object{"type": "follow_up", "date": nil}, "date", "Укажите дату."},
		"repeat without a date": {
			object{"type": "other", "date": nil, "recurrence": object{"frequency": "daily", "interval": 1, "ends": "never"}},
			"date", "Для повтора нужна дата.",
		},
		"no weekdays": {
			object{"recurrence": object{"frequency": "weekly", "interval": 1, "ends": "never"}},
			"recurrence.weekdays", "Выберите дни недели.",
		},
		"contact of another company": {
			object{"company_id": beta, "contact_ids": []int{1}}, "contact_ids", "Контакт не относится к компании задачи.",
		},
		"contact without a company": {object{"contact_ids": []int{1}}, "contact_ids", "Контакт не относится к компании задачи."},
		"empty reminder": {
			object{"reminders": []object{{}}}, "reminders.0.offset_minutes", "Укажите, за сколько напомнить, или точное время.",
		},
		"two kinds in a reminder": {
			object{"reminders": []object{{"offset_minutes": 0, "at": "2026-01-07 09:00"}}},
			"reminders.0.offset_minutes", "Укажите что-то одно: за сколько напомнить или точное время.",
		},
		"six reminders": {
			object{"reminders": slices.Repeat([]object{{"offset_minutes": 1}}, 6)},
			"reminders", "В поле «Напоминания» должно быть не больше 5 элементов.",
		},
	} {
		t.Run(name, func(t *testing.T) {
			client.Post(t, "/actions", interview(test.body)).Want(t, http.StatusUnprocessableEntity).
				WantJSON(t, refusal(test.field, test.message))
		})
	}
	wantIDs(t, client, "/actions")
}

func TestACT_3_ListOrderFiltersAndHiddenActions(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	company := addCompany(t, client, "Альфа")
	application := addApplication(t, client, company, "Go", nil)
	undated := add(t, client, "/actions", object{"type": "other", "title": "Когда-нибудь"})
	late := add(t, client, "/actions", interview(object{"application_id": application}))
	allDay := add(t, client, "/actions", object{"type": "follow_up", "title": "Ответ", "date": "2026-01-07", "company_id": company, "progress": "done"})
	wantIDs(t, client, "/actions", allDay, late, undated)
	wantIDs(t, client, "/actions?progress[]=planned&progress[]=in_progress", late, undated)
	wantIDs(t, client, "/actions?type[]=interview", late)
	wantIDs(t, client, fmt.Sprintf("/actions?company[]=%d", company), allDay, late)
	wantIDs(t, client, fmt.Sprintf("/actions?application=%d", application), late)
	wantIDs(t, client, fmt.Sprintf("/actions?company_id=%d", company), allDay, late)
	file := upload(t, client, actionPath(late)+"/files", "a.txt", "a")
	remove(t, client, path(application))
	wantIDs(t, client, "/actions", allDay, undated)
	client.Get(t, actionPath(late)).Want(t, http.StatusNotFound)
	client.Get(t, fmt.Sprintf("/action-files/%d", file)).Want(t, http.StatusNotFound)
}

func TestACT_5_ClosingAnInstanceAddsTheNextOneOnce(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	company := add(t, client, "/companies", object{"name": "Альфа", "contacts": []object{{"name": "Анна"}}})
	id := add(t, client, "/actions", interview(object{
		"date": "2026-01-05", "company_id": company, "contact_ids": []int{1}, "notes": "Заметка",
		"details": object{"format": "phone", "outcome": "Хорошо", "rating": 5}, "reminders": []object{{"offset_minutes": 60}, {"at": "2026-01-05 13:00"}},
		"recurrence": object{"frequency": "daily", "interval": 1, "ends": "count", "count": 2},
	}))
	progress := func(id int64, value string) object {
		t.Helper()
		var answer object
		client.Do(t, http.MethodPatch, actionPath(id)+"/progress", object{"progress": value}).Want(t, http.StatusOK).Into(t, &answer)
		return answer
	}
	first := progress(id, "done")
	want(t, "completed_at", first["action"].(object)["completed_at"], "2026-01-05T12:00:00Z")
	next := first["next"].(object)
	want(t, "the next instance", fmt.Sprint(next["date"], next["time"], next["progress"], next["notes"], next["contact_ids"], next["details"],
		next["recurrence"].(object)["occurrence"], len(next["reminders"].([]any))),
		"2026-01-0615:00planned<nil> [1] map[format:phone location:<nil> outcome:<nil> rating:<nil> stage:<nil>] 2 1")
	want(t, "after a reopen", progress(id, "planned")["next"], nil)
	want(t, "after a second close", progress(id, "cancelled")["next"], nil)
	want(t, "after the last of the series", progress(id+1, "done")["next"], nil)
	wantIDs(t, client, "/actions", id, id+1)
}

func TestACT_5_ClosingByASaveCopiesTheNewFieldsButNoFiles(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	daily := object{"frequency": "daily", "interval": 1, "ends": "never"}
	id := add(t, client, "/actions", interview(object{"recurrence": daily}))
	upload(t, client, actionPath(id)+"/files", "a.txt", "a")
	changed := interview(object{"title": "Второй созвон", "date": "2026-01-10", "recurrence": daily, "progress": "done"})
	put(t, client, actionPath(id), changed).Want(t, http.StatusOK)
	next := show(t, client, actionPath(id+1))
	want(t, "the next instance", fmt.Sprint(next["title"], next["date"], next["progress"], next["files"]), "Второй созвон2026-01-11planned[]")
	put(t, client, actionPath(id), changed).Want(t, http.StatusOK)
	wantIDs(t, client, "/actions", id, id+1)
}

func TestACT_5_ASeriesGoesOnAfterItsEndIsMoved(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	weekly := func(until string) object {
		return object{
			"type": "other", "title": "План", "date": "2026-01-05", "progress": "planned",
			"recurrence": object{"frequency": "weekly", "interval": 1, "weekdays": []int{1}, "ends": "until", "until": until},
		}
	}
	id := add(t, client, "/actions", weekly("2026-01-06"))
	closing := func() any {
		t.Helper()
		var answer object
		client.Do(t, http.MethodPatch, actionPath(id)+"/progress", object{"progress": "done"}).Want(t, http.StatusOK).Into(t, &answer)
		if next, ok := answer["next"].(object); ok {
			return next["date"]
		}
		return nil
	}
	want(t, "the instance after the last one", closing(), nil)
	put(t, client, actionPath(id), weekly("2026-02-01")).Want(t, http.StatusOK)
	calendar := show(t, client, "/actions/calendar?from=2026-01-01&to=2026-02-28")
	want(t, "projected instances after the end was moved", len(calendar["projected"].([]any)), 3)
	want(t, "the instance after a second close", closing(), "2026-01-12")
}

func TestACT_6_CalendarShowsTheRestOfASeries(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	id := add(t, client, "/actions", object{
		"type": "other", "title": "План", "date": "2026-01-31",
		"recurrence": object{"frequency": "monthly", "interval": 1, "ends": "until", "until": "2026-03-31"},
	})
	dates := func() string {
		t.Helper()
		calendar, found := show(t, client, "/actions/calendar?from=2026-01-31&to=2026-04-02"), ""
		for _, one := range calendar["projected"].([]any) {
			found += one.(object)["date"].(string) + " "
		}
		return found
	}
	want(t, "projected dates", dates(), "2026-02-28 2026-03-31 ")
	client.Do(t, http.MethodPatch, actionPath(id)+"/progress", object{"progress": "done"}).Want(t, http.StatusOK)
	client.Do(t, http.MethodPatch, actionPath(id)+"/progress", object{"progress": "planned"}).Want(t, http.StatusOK)
	want(t, "projected dates after a reopen", dates(), "2026-03-31 ")
	client.Get(t, "/actions/calendar?from=2026-01-01&to=2026-03-04").Want(t, http.StatusUnprocessableEntity).
		WantJSON(t, refusal("to", "Период — не больше 62 дней."))
}

func TestACT_12_DatesAreOfOurTime(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	const message = "Поле «%s» должно быть датой с 1970 по 2200 год."
	for _, date := range []string{"0026-01-07", "1969-12-31", "2201-01-01"} {
		client.Post(t, "/actions", interview(object{"date": date})).Want(t, http.StatusUnprocessableEntity).
			WantJSON(t, refusal("date", fmt.Sprintf(message, "Дата")))
	}
	client.Post(t, "/actions", interview(object{"date": "2200-12-31"})).Want(t, http.StatusCreated)
	client.Get(t, "/actions/calendar?from=2200-12-31&to=2201-01-01").Want(t, http.StatusUnprocessableEntity).
		WantJSON(t, refusal("to", fmt.Sprintf(message, "Конец периода")))
	// A company may be older, and a filter gets such a year while it is being typed
	founded := add(t, client, "/custom-fields", object{"name": "Основана", "type": "date", "scope": "company"})
	client.Post(t, "/companies", object{"name": "Альфа", "field_values": object{fmt.Sprint(founded): "1898-05-01"}}).Want(t, http.StatusCreated)
	wantIDs(t, client, "/applications?applied_from=0002-01-01")
}

func TestACT_8_and_AUTH_11_DueRemindersAreSentOnceToTheOwner(t *testing.T) {
	recorder := &bot{}
	instance := apptest.New(t, withBot(recorder))
	client, silent := instance.SignedIn(t, owner), instance.SignedIn(t, "second@example.com")
	put(t, client, "/settings", object{"telegram_chat_id": "-100", "timezone": "Asia/Tbilisi"}).Want(t, http.StatusOK)
	application := addApplication(t, client, addCompany(t, client, "Альфа"), "Go", nil)
	id := add(t, client, "/actions", interview(object{
		"date": "2026-01-05", "time": "18:00", "application_id": application, "details": object{"location": "ул. Мира, 1"},
		"reminders": []object{{"offset_minutes": 60}, {"offset_minutes": 1440}},
	}))
	add(t, silent, "/actions", interview(object{"date": "2026-01-05", "time": "14:00", "reminders": []object{{"offset_minutes": 60}}}))
	run := func(at string) []string {
		t.Helper()
		moment, err := time.Parse(time.RFC3339, at)
		if err != nil {
			t.Fatal(err)
		}
		instance.Clock.Set(moment)
		recorder.sent = nil
		if err := instance.App.SendReminders(context.Background()); err != nil {
			t.Fatal(err)
		}
		return recorder.sent
	}
	want(t, "before the time", run("2026-01-05T12:59:00Z"), "[]")
	want(t, "at the time", run("2026-01-05T13:00:00Z"), "[-100: ⏰ Собеседование через 1 час\nСозвон\nGo\nСегодня, 18:00–19:00\n"+
		"Место: ул. Мира, 1\nОткрыть: http://tracker.test/actions/1]")
	want(t, "a minute later", run("2026-01-05T13:01:00Z"), "[]")
	sent := show(t, client, actionPath(id))["reminders"].([]any)[0].(object)
	want(t, "sent_at", sent["sent_at"], "2026-01-05T13:00:00Z")

	again := interview(object{"date": "2026-01-05", "time": "18:00", "reminders": []object{{"id": sent["id"], "offset_minutes": 60}}})
	put(t, client, actionPath(id), again).Want(t, http.StatusOK)
	want(t, "after a save without changes", run("2026-01-05T13:02:00Z"), "[]")
	again["time"] = "18:10"
	put(t, client, actionPath(id), again).Want(t, http.StatusOK)
	want(t, "after a change of the time", len(run("2026-01-05T13:10:00Z")), 1)
}

func TestACT_9_MissedAndPointlessRemindersAreDropped(t *testing.T) {
	recorder := &bot{}
	instance := apptest.New(t, withBot(recorder))
	client := instance.SignedIn(t, owner)
	put(t, client, "/settings", object{"telegram_chat_id": "100"}).Want(t, http.StatusOK)
	remind := object{"date": "2026-01-05", "time": "13:00", "reminders": []object{{"offset_minutes": 0}}}
	closed := add(t, client, "/actions", interview(remind))
	client.Do(t, http.MethodPatch, actionPath(closed)+"/progress", object{"progress": "cancelled"}).Want(t, http.StatusOK)
	instance.Clock.Add(time.Hour)
	if err := instance.App.SendReminders(context.Background()); err != nil {
		t.Fatal(err)
	}
	want(t, "messages about a closed action", recorder.sent, "[]")
	remind["time"] = "14:00"
	add(t, client, "/actions", interview(remind))
	instance.Clock.Add(time.Hour + 11*time.Minute)
	if err := instance.App.SendReminders(context.Background()); err != nil {
		t.Fatal(err)
	}
	want(t, "messages 11 minutes late", recorder.sent, "[]")
}

func TestACT_9_RemindersOfHiddenActionsAndWithoutAChatIDAreDropped(t *testing.T) {
	recorder := &bot{}
	instance := apptest.New(t, withBot(recorder))
	client := instance.SignedIn(t, owner)
	remindAt := func(at string, extra object) {
		t.Helper()
		action := object{"date": "2026-01-05", "time": at, "reminders": []object{{"offset_minutes": 0}}}
		maps.Copy(action, extra)
		add(t, client, "/actions", interview(action))
	}
	run := func() {
		t.Helper()
		if err := instance.App.SendReminders(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	remindAt("13:00", nil)
	instance.Clock.Add(time.Hour)
	run()
	// The chat id comes too late for that reminder
	put(t, client, "/settings", object{"telegram_chat_id": "100"}).Want(t, http.StatusOK)
	run()
	want(t, "messages without a chat id", recorder.sent, "[]")

	company := add(t, client, "/companies", object{"name": "Acme"})
	remindAt("14:00", object{"company_id": company})
	client.Do(t, http.MethodDelete, fmt.Sprintf("/companies/%d", company), nil).Want(t, http.StatusNoContent)
	instance.Clock.Add(time.Hour)
	run()
	want(t, "messages about an action of a deleted company", recorder.sent, "[]")
}

func TestACT_10_AFailedReminderIsTriedThreeTimes(t *testing.T) {
	recorder := &bot{err: errors.New("no network")}
	instance := apptest.New(t, withBot(recorder))
	client := instance.SignedIn(t, owner)
	put(t, client, "/settings", object{"telegram_chat_id": "100"}).Want(t, http.StatusOK)
	add(t, client, "/actions", interview(object{"date": "2026-01-05", "time": "13:00", "reminders": []object{{"offset_minutes": 0}}}))
	instance.Clock.Add(time.Hour)
	for range 3 {
		if err := instance.App.SendReminders(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	recorder.err = nil
	if err := instance.App.SendReminders(context.Background()); err != nil {
		t.Fatal(err)
	}
	want(t, "messages after three failures", recorder.sent, "[]")
	client.Post(t, "/notifications/test", nil).Want(t, http.StatusNoContent)
	want(t, "the test message", recorder.sent, "[100: Тестовое сообщение: уведомления о задачах приходят сюда.]")
}

func TestACT_11_FilesOfAnAction(t *testing.T) {
	instance := apptest.New(t)
	client := instance.SignedIn(t, owner)
	id := add(t, client, "/actions", interview(nil))
	var last int64
	for range 5 {
		last = upload(t, client, actionPath(id)+"/files", "a.txt", "a")
	}
	client.Upload(t, actionPath(id)+"/files", "a.txt", []byte("a")).Want(t, http.StatusUnprocessableEntity).
		WantJSON(t, refusal("file", "Можно прикрепить не больше 5 файлов."))
	remove(t, client, fmt.Sprintf("/action-files/%d", last))
	wantFilesOnDisk(t, instance, 4)
	remove(t, client, actionPath(id))
	wantFilesOnDisk(t, instance, 0)
}

func TestSET_1_and_AUTH_15_SettingsAreSavedByKey(t *testing.T) {
	client := apptest.New(t, withBot(&bot{})).SignedIn(t, owner)
	client.Get(t, "/settings").Want(t, http.StatusOK).WantJSON(t, `{"data":{"timezone":null,"all_day_reminder_time":"10:00",
		"default_reminders":{"interview":[1440,60],"test_task":[1440],"reach_out":[],"follow_up":[],"other":[]},
		"telegram_configured":false,"telegram_chat_id":null,"mailing_jitter_minutes":15,"mailing_pause_min_seconds":30,
		"mailing_pause_max_seconds":120,"mailing_daily_limit":20,"mailing_error_threshold":3}}`)
	client.Post(t, "/notifications/test", nil).Want(t, http.StatusUnprocessableEntity).WantJSON(t, refusal("telegram", "Сначала сохраните Chat ID."))
	var saved object
	put(t, client, "/settings", object{
		"timezone": "Asia/Tbilisi", "telegram_chat_id": -100123, "default_reminders": object{"interview": []int{60, 0}, "other": []int{60}},
	}).Want(t, http.StatusOK).Into(t, &saved)
	want(t, "saved settings", fmt.Sprint(saved["timezone"], saved["telegram_chat_id"], saved["telegram_configured"], saved["default_reminders"]),
		"Asia/Tbilisi-100123true map[follow_up:[] interview:[60 0] other:[60] reach_out:[] test_task:[1440]]")
	put(t, client, "/settings", object{"telegram_chat_id": ""}).Want(t, http.StatusOK).Into(t, &saved)
	want(t, "cleared chat", fmt.Sprint(saved["telegram_chat_id"], saved["timezone"]), "<nil>Asia/Tbilisi")
	for field, test := range map[string]struct {
		value   any
		message string
	}{
		"telegram_chat_id":          {"@me", "Chat ID состоит из цифр"},
		"timezone":                  {"Mars/Base", "Неизвестный часовой пояс."},
		"mailing_pause_min_seconds": {600, "Максимальная пауза не может быть меньше минимальной"},
		"mailing_daily_limit":       {0, "Поле «Лимит в сутки» должно быть от 1 до 500."},
	} {
		put(t, client, "/settings", object{field: test.value}).Want(t, http.StatusUnprocessableEntity).WantJSON(t, refusal(field, test.message))
	}
}

func TestSET_2_ANewTimezoneMovesTheWaitingReminders(t *testing.T) {
	recorder := &bot{}
	instance := apptest.New(t, withBot(recorder))
	client := instance.SignedIn(t, owner)
	put(t, client, "/settings", object{"telegram_chat_id": "100"}).Want(t, http.StatusOK)
	add(t, client, "/actions", interview(object{"date": "2026-01-05", "time": "18:00", "reminders": []object{{"offset_minutes": 0}}}))
	put(t, client, "/settings", object{"timezone": "Asia/Tbilisi"}).Want(t, http.StatusOK)
	instance.Clock.Add(2 * time.Hour)
	if err := instance.App.SendReminders(context.Background()); err != nil {
		t.Fatal(err)
	}
	want(t, "messages at 18:00 in Tbilisi", len(recorder.sent), 1)
}

func TestSET_2_AReopenedActionRemindsInTheNewTimezone(t *testing.T) {
	recorder := &bot{}
	instance := apptest.New(t, withBot(recorder))
	client := instance.SignedIn(t, owner)
	put(t, client, "/settings", object{"telegram_chat_id": "100"}).Want(t, http.StatusOK)
	id := add(t, client, "/actions", interview(object{"date": "2026-01-05", "time": "18:00", "reminders": []object{{"offset_minutes": 0}}}))
	progress := func(value string) {
		t.Helper()
		client.Do(t, http.MethodPatch, actionPath(id)+"/progress", object{"progress": value}).Want(t, http.StatusOK)
	}
	progress("done")
	put(t, client, "/settings", object{"timezone": "Asia/Tbilisi"}).Want(t, http.StatusOK)
	progress("planned")
	instance.Clock.Add(2 * time.Hour)
	if err := instance.App.SendReminders(context.Background()); err != nil {
		t.Fatal(err)
	}
	want(t, "messages at 18:00 in Tbilisi", len(recorder.sent), 1)
}

func TestSET_2_ANewAllDayTimeMovesTheWaitingReminders(t *testing.T) {
	recorder := &bot{}
	instance := apptest.New(t, withBot(recorder))
	client := instance.SignedIn(t, owner)
	put(t, client, "/settings", object{"telegram_chat_id": "100"}).Want(t, http.StatusOK)
	add(t, client, "/actions", object{"type": "other", "title": "Без времени", "date": "2026-01-05", "reminders": []object{{"offset_minutes": 0}}})
	add(t, client, "/actions", object{"type": "other", "title": "Завтра", "date": "2026-01-06", "reminders": []object{{"offset_minutes": 0}}})
	put(t, client, "/settings", object{"all_day_reminder_time": "09:00"}).Want(t, http.StatusOK)
	instance.Clock.Add(21 * time.Hour)
	if err := instance.App.SendReminders(context.Background()); err != nil {
		t.Fatal(err)
	}
	want(t, "messages at 09:00", len(recorder.sent), 1)
}

// stopping ends the job right after a message is out, as a stop of the server may.
type stopping struct {
	bot
	stop func()
}

func (s *stopping) Send(ctx context.Context, chatID, text string) error {
	err := s.bot.Send(ctx, chatID, text)
	s.stop()
	return err
}

func TestACT_8_AReminderSentDuringAStopIsNotRepeated(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	recorder := &stopping{stop: stop}
	instance := apptest.New(t, func(config *app.Config) { config.Notifier = recorder })
	client := instance.SignedIn(t, owner)
	put(t, client, "/settings", object{"telegram_chat_id": "100"}).Want(t, http.StatusOK)
	add(t, client, "/actions", interview(object{"date": "2026-01-05", "time": "13:00", "reminders": []object{{"offset_minutes": 0}}}))
	instance.Clock.Add(time.Hour)
	_ = instance.App.SendReminders(ctx)
	if err := instance.App.SendReminders(context.Background()); err != nil {
		t.Fatal(err)
	}
	want(t, "messages", len(recorder.sent), 1)
}

// deleting deletes an action while the message about another one goes out.
type deleting struct {
	bot
	delete func()
}

func (d *deleting) Send(ctx context.Context, chatID, text string) error {
	err := d.bot.Send(ctx, chatID, text)
	if d.delete != nil {
		d.delete()
		d.delete = nil
	}
	return err
}

func TestACT_10_OneReminderDoesNotHoldTheOthers(t *testing.T) {
	recorder := &deleting{}
	instance := apptest.New(t, func(config *app.Config) { config.Notifier = recorder })
	client := instance.SignedIn(t, owner)
	put(t, client, "/settings", object{"telegram_chat_id": "100"}).Want(t, http.StatusOK)
	for range 3 {
		add(t, client, "/actions", interview(object{"date": "2026-01-05", "time": "13:00", "reminders": []object{{"offset_minutes": 0}}}))
	}
	recorder.delete = func() { remove(t, client, actionPath(2)) }
	instance.Clock.Add(time.Hour)
	if err := instance.App.SendReminders(context.Background()); err != nil {
		t.Fatal(err)
	}
	want(t, "messages in one run", len(recorder.sent), 2)
}

func TestACT_10_AFailureOfOneReminderDoesNotEndTheRun(t *testing.T) {
	recorder := &bot{}
	instance := apptest.New(t, withBot(recorder))
	client := instance.SignedIn(t, owner)
	put(t, client, "/settings", object{"telegram_chat_id": "100"}).Want(t, http.StatusOK)
	for range 3 {
		add(t, client, "/actions", interview(object{"date": "2026-01-05", "time": "13:00", "reminders": []object{{"offset_minutes": 0}}}))
	}
	exec(t, instance, `UPDATE actions SET recurrence = '"broken"' WHERE id = 2`)
	instance.Clock.Add(time.Hour)
	if err := instance.App.SendReminders(context.Background()); err == nil {
		t.Fatal("the failure is not told about")
	}
	want(t, "messages in one run", len(recorder.sent), 2)
}

func TestACT_10_AReminderWithoutAnAnswerIsNotSentAgain(t *testing.T) {
	var received atomic.Int32
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Telegram has the message, and the connection breaks before its answer
		_, _ = io.Copy(io.Discard, r.Body)
		received.Add(1)
		conn, _, err := http.NewResponseController(w).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		_ = conn.Close()
	}))
	defer api.Close()
	instance := apptest.New(t, func(config *app.Config) { config.Notifier = telegram.NewBot(api.URL, "token") })
	client := instance.SignedIn(t, owner)
	put(t, client, "/settings", object{"telegram_chat_id": "100"}).Want(t, http.StatusOK)
	id := add(t, client, "/actions", interview(object{"date": "2026-01-05", "time": "13:00", "reminders": []object{{"offset_minutes": 0}}}))
	instance.Clock.Add(time.Hour)
	for range 2 {
		if err := instance.App.SendReminders(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	want(t, "messages", int(received.Load()), 1)
	want(t, "sent_at", show(t, client, actionPath(id))["reminders"].([]any)[0].(object)["sent_at"], "2026-01-05T13:00:00Z")
}

func TestACT_10_TheThirdTryStillSends(t *testing.T) {
	recorder := &bot{err: errors.New("no network")}
	instance := apptest.New(t, withBot(recorder))
	client := instance.SignedIn(t, owner)
	put(t, client, "/settings", object{"telegram_chat_id": "100"}).Want(t, http.StatusOK)
	add(t, client, "/actions", interview(object{"date": "2026-01-05", "time": "13:00", "reminders": []object{{"offset_minutes": 0}}}))
	instance.Clock.Add(time.Hour)
	for try := range 3 {
		if try == 2 {
			recorder.err = nil
		}
		if err := instance.App.SendReminders(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	want(t, "messages", len(recorder.sent), 1)
}
