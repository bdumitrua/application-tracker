package app_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/bdumitrua/application-tracker-go/internal/apptest"
)

// fill gives an account one record of every kind; each has id 1 in a new instance. The order matters: the deleted
// default stage 1 would hide nothing, so the default ones stay.
func fill(t *testing.T, client *apptest.Client) {
	t.Helper()
	company := add(t, client, "/companies", object{"name": "Альфа", "contacts": []object{{"name": "Анна"}}})
	resume := add(t, client, "/resumes", object{"name": "Go"})
	upload(t, client, "/resumes/1/files", "a.txt", "a")
	add(t, client, "/custom-fields", object{"name": "Опыт", "type": "number", "scope": "application"})
	add(t, client, "/companies/1/comments", object{"body": "Заметка"})
	addApplication(t, client, company, "Go", object{"resume_ids": []int64{resume}})
	add(t, client, "/actions", interview(object{"application_id": 1}))
	upload(t, client, "/actions/1/files", "a.txt", "a")
	file := upload(t, client, "/mailing-files", "a.txt", "a")
	add(t, client, "/mailings", daily(object{"send_mode": "files", "file_ids": []int64{file}}))
}

func TestAUTH_5_AnotherAccountsRecordIsNotFound(t *testing.T) {
	instance := apptest.New(t)
	first, second := instance.SignedIn(t, owner), instance.SignedIn(t, "second@example.com")
	fill(t, first)
	tables := []string{
		"statuses", "sources", "custom_fields", "companies", "resumes", "resume_versions", "applications", "comments",
		"actions", "resume_files", "action_files",
		"mailings", "mailing_files", "mailing_chats", "mailing_sends",
	}
	count := func() string {
		t.Helper()
		found := ""
		for _, table := range tables {
			var rows int
			if err := instance.DB.QueryRow(`SELECT count(*) FROM ` + table).Scan(&rows); err != nil {
				t.Fatal(err)
			}
			found += fmt.Sprintf("%s=%d ", table, rows)
		}
		return found
	}
	before := count()
	body := object{
		"name": "Чужое", "color": "blue", "type": "number", "body": "Чужое", "job_title": "Чужое", "title": "Чужое",
		"status_id": 9, "position": 0, "progress": "done", "archived": true, "paused": true,
	}
	for _, pattern := range instance.App.Guarded() {
		if !strings.Contains(pattern, "{") {
			continue
		}
		t.Run(pattern, func(t *testing.T) {
			method, address, _ := strings.Cut(pattern, " ")
			address = strings.NewReplacer("{id}", "1", "{peer_id}", "1").Replace(address)
			if strings.HasSuffix(address, "/files") {
				second.Upload(t, address, "b.txt", []byte("b")).Want(t, http.StatusNotFound)
				return
			}
			second.Do(t, method, address, body).Want(t, http.StatusNotFound).WantJSON(t, `{"message":"Запись не найдена"}`)
		})
	}
	want(t, "rows of every table", count(), before)
}

func TestAUTH_6_ListsShowOnlyOwnRecords(t *testing.T) {
	instance := apptest.New(t)
	first, second := instance.SignedIn(t, owner), instance.SignedIn(t, "second@example.com")
	fill(t, first)
	for _, address := range []string{"/applications", "/companies", "/actions", "/mailings", "/applications?q=go", "/companies?q=альфа"} {
		wantIDs(t, second, address)
	}
	want(t, "calendar", show(t, second, "/actions/calendar?from=2026-01-01&to=2026-01-31"), "map[actions:[] projected:[]]")
	want(t, "options", show(t, second, "/companies/options"), "map[companies:[] countries:[]]")
	want(t, "resumes", len(resumes(t, second)), 0)
	want(t, "custom fields", len(lists(t, second).CustomFields), 0)
	put(t, first, "/settings", object{"timezone": "Asia/Tbilisi"}).Want(t, http.StatusOK)
	want(t, "timezone", show(t, second, "/settings")["timezone"], nil)
	addCompany(t, second, "Альфа")
}

func TestAUTH_7_PayloadsDoNotPointToAnotherAccount(t *testing.T) {
	instance := apptest.New(t)
	first, second := instance.SignedIn(t, owner), instance.SignedIn(t, "second@example.com")
	fill(t, first)
	company := addCompany(t, second, "Бета")
	for field, message := range map[string]string{
		"company_id": "Компания", "status_id": "Статус", "source_id": "Источник",
	} {
		second.Post(t, "/applications", application(t, second, company, "Go", object{field: 1})).
			Want(t, http.StatusUnprocessableEntity).
			WantJSON(t, refusal(field, "Выбранное значение поля «"+message+"» не существует."))
	}
	second.Post(t, "/applications", application(t, second, company, "Go", object{"resume_ids": []int{1}})).
		Want(t, http.StatusUnprocessableEntity).WantJSON(t, refusal("resume_ids.0", "Выбранное значение поля «Резюме» не существует."))
	second.Post(t, "/actions", interview(object{"application_id": 1})).Want(t, http.StatusUnprocessableEntity).
		WantJSON(t, refusal("application_id", "Выбранное значение поля «Отклик» не существует."))
	second.Post(t, "/mailings", daily(object{"file_ids": []int{1}})).Want(t, http.StatusUnprocessableEntity).
		WantJSON(t, refusal("file_ids", "Файл недоступен для этой рассылки"))
	put(t, second, "/stages/reorder", object{"ids": []int{8, 1}}).Want(t, http.StatusNoContent)
	want(t, "the first stage of the other account", lists(t, first).Statuses[0].ID, 1)
}
