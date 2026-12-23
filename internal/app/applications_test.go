package app_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/bdumitrua/application-tracker-go/internal/apptest"
)

func path(id int64) string { return fmt.Sprintf("/applications/%d", id) }

func TestAPP_1_ApplicationKeepsEveryField(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	company := add(t, client, "/companies", object{"name": "Альфа", "contacts": []object{{"name": "Анна"}}})
	fields := object{}
	for kind, value := range map[string]any{
		"string": "строка", "number": 1.5, "date": "2026-02-01", "checkbox": false, "url": "https://example.com/?utm_term=x&a=1",
	} {
		fields[fmt.Sprint(add(t, client, "/custom-fields", object{"name": kind, "type": kind, "scope": "application"}))] = value
	}
	id := addApplication(t, client, company, "Go-разработчик", object{
		"vacancy_url": "https://example.com/jobs/1?utm_source=tg", "source_id": 2, "work_format": "remote", "salary_from": 100,
		"salary_to": 200, "salary_currency": "EUR", "applied_at": "2026-01-04", "description": "Описание", "notes": "Заметка",
		"contact_ids": []int64{1}, "field_values": fields,
	})
	got := show(t, client, path(id))
	want(t, "vacancy_url", got["vacancy_url"], "https://example.com/jobs/1")
	want(t, "salary", fmt.Sprint(got["salary_from"], got["salary_to"], got["salary_currency"]), "100 200EUR")
	want(t, "texts", fmt.Sprint(got["description"], got["notes"], got["applied_at"], got["work_format"], got["source_id"]),
		"ОписаниеЗаметка2026-01-04remote2")
	want(t, "company", got["company"], "map[city:<nil> contacts:[map[id:1 name:Анна position:0 value:<nil>]] "+
		"country:<nil> id:1 name:Альфа website:<nil>]")
	values := got["field_values"].(object)
	for key, value := range fields {
		want(t, "field "+key, values[key], strings.Replace(fmt.Sprint(value), "utm_term=x&", "", 1))
	}
	var listed []object
	client.Get(t, "/applications").Want(t, http.StatusOK).Into(t, &listed)
	for _, key := range []string{"highlight", "next_action"} {
		if value, sent := listed[0][key]; !sent || value != nil {
			t.Fatalf("%s = %v, want null", key, value)
		}
	}
	if _, sent := listed[0]["company"].(object)["contacts"]; sent {
		t.Fatal("a listed application has the contacts of its company")
	}
}

func TestAPP_2_WrongFieldsAreRefused(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	company := addCompany(t, client, "Альфа")
	other := add(t, client, "/companies", object{"name": "Бета", "contacts": []object{{"name": "Анна"}}})
	number := add(t, client, "/custom-fields", object{"name": "Опыт", "type": "number", "scope": "application"})
	foreign := add(t, client, "/custom-fields", object{"name": "Размер", "type": "number", "scope": "company"})
	choice := add(t, client, "/custom-fields", object{
		"name": "Уровень", "type": "multiselect", "scope": "application", "options": []object{{"label": "Senior"}},
	})
	for name, test := range map[string]struct {
		body           object
		field, message string
	}{
		"title":           {object{"job_title": " "}, "job_title", "Поле «Должность» обязательно."},
		"company":         {object{"company_id": 99}, "company_id", "Выбранное значение поля «Компания» не существует."},
		"link":            {object{"vacancy_url": "example.com"}, "vacancy_url", "Поле «Ссылка на вакансию» должно быть корректной ссылкой."},
		"salary order":    {object{"salary_from": 5, "salary_to": 4, "salary_currency": "RUB"}, "salary_to", "Поле «Зарплата до» должно быть не меньше 5."},
		"no currency":     {object{"salary_from": 5}, "salary_currency", "Поле «Валюта» обязательно."},
		"foreign contact": {object{"contact_ids": []int64{1}}, "contact_ids", "Контакты должны принадлежать выбранной компании"},
		"unknown field":   {object{"field_values": object{fmt.Sprint(foreign): 1}}, "field_values", "Передано неизвестное поле"},
		"not a number":    {object{"field_values": object{fmt.Sprint(number): "a"}}, fmt.Sprintf("field_values.%d", number), "Поле «Опыт» должно быть числом."},
		"unknown option": {
			object{"field_values": object{fmt.Sprint(choice): []int{7}}},
			fmt.Sprintf("field_values.%d", choice), "Выбранное значение поля «Уровень» не существует.",
		},
	} {
		t.Run(name, func(t *testing.T) {
			client.Post(t, "/applications", application(t, client, company, "Go", test.body)).
				Want(t, http.StatusUnprocessableEntity).WantJSON(t, refusal(test.field, test.message))
		})
	}
	want(t, "company of the contact", other, 2)
	wantIDs(t, client, "/applications")
}

func TestAPP_3_MovingKeepsPositionsWithoutGaps(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	company := addCompany(t, client, "Альфа")
	third, second, first := addApplication(t, client, company, "3", nil), addApplication(t, client, company, "2", nil),
		addApplication(t, client, company, "1", nil)
	column := func(stage int, wanted ...int64) {
		t.Helper()
		var found []struct {
			ID       int64
			Position int
		}
		client.Get(t, fmt.Sprintf("/applications?stage[]=%d", stage)).Want(t, http.StatusOK).Into(t, &found)
		got, expected := "", ""
		for _, one := range found {
			got += fmt.Sprintf("%d@%d ", one.ID, one.Position)
		}
		for index, id := range wanted {
			expected += fmt.Sprintf("%d@%d ", id, index)
		}
		want(t, fmt.Sprintf("stage %d", stage), got, expected)
	}
	move := func(id int64, stage, position int) {
		t.Helper()
		client.Do(t, http.MethodPatch, path(id)+"/move", object{"status_id": stage, "position": position}).Want(t, http.StatusOK)
	}
	column(1, first, second, third)
	move(first, 1, 1)
	column(1, second, first, third)
	want(t, "comments after a move inside a stage", show(t, client, path(first))["comments"], "[]")
	move(first, 2, 50)
	column(1, second, third)
	column(2, first)
	want(t, "the entry of the move", show(t, client, path(first))["comments"].([]any)[0].(object)["meta"],
		"map[from_name:Хочу откликнуться from_status_id:1 to_name:Откликнулся to_status_id:2]")
	put(t, client, path(second), application(t, client, company, "2", object{"status_id": 2})).Want(t, http.StatusOK)
	column(1, third)
	column(2, second, first)
	remove(t, client, path(second))
	column(2, first)
	client.Do(t, http.MethodDelete, "/comments/1", nil).Want(t, http.StatusUnprocessableEntity).
		WantJSON(t, refusal("comment", "Системную запись нельзя изменить или удалить"))
}

func TestAPP_4_FiltersAndSorting(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	alpha, beta := addCompany(t, client, "Альфа"), addCompany(t, client, "бета")
	choice := add(t, client, "/custom-fields", object{
		"name": "Уровень", "type": "multiselect", "scope": "application", "options": []object{{"label": "Middle"}, {"label": "Senior"}},
	})
	flag := add(t, client, "/custom-fields", object{"name": "Важно", "type": "checkbox", "scope": "application"})
	first := addApplication(t, client, beta, "аналитик", object{
		"source_id": 1, "work_format": "remote", "salary_from": 100, "salary_to": 200, "salary_currency": "EUR",
		"applied_at": "2026-01-02", "field_values": object{fmt.Sprint(choice): []int{1, 2}, fmt.Sprint(flag): true},
	})
	second := addApplication(t, client, alpha, "Бэкендер", object{
		"status_id": 2, "source_id": 2, "work_format": "office", "salary_from": 300, "salary_currency": "EUR",
		"applied_at": "2026-01-03", "field_values": object{fmt.Sprint(choice): []int{1}},
	})
	third := addApplication(t, client, alpha, "Водитель", object{"status_id": 2})
	for query, wanted := range map[string][]int64{
		"":                                 {first, third, second},
		"stage[]=2":                        {third, second},
		"source[]=1&source[]=2":            {first, second},
		"format[]=office":                  {second},
		fmt.Sprintf("company[]=%d", alpha): {third, second},
		"applied_from=2026-01-03":          {second},
		"applied_to=2026-01-02":            {first},
		"salary_min=150&salary_max=250":    {first},
		"salary_min=250":                   {second},
		fmt.Sprintf("cf[%d][]=2", choice):  {first},
		fmt.Sprintf("cf[%d][]=1", flag):    {first},
		fmt.Sprintf("cf[%d][]=0", flag):    {third, second},
		"sort=company":                     {second, third, first},
		"sort=job_title&dir=desc":          {third, second, first},
		"sort=salary_from&dir=desc":        {second, first, third},
		"stage[]=2&source[]=1":             {},
	} {
		t.Run(query, func(t *testing.T) { wantIDs(t, client, "/applications?"+query, wanted...) })
	}
	for _, query := range []string{"sort=notes", "dir=up", "format[]=space", "applied_from=1.2.2026", "stage[]=a"} {
		client.Get(t, "/applications?"+query).Want(t, http.StatusUnprocessableEntity)
	}
}

func TestAPP_5_AnotherCompanyTakesTheActionsAlong(t *testing.T) {
	env := apptest.New(t)
	client := env.SignedIn(t, owner)
	alpha := add(t, client, "/companies", object{"name": "Альфа", "contacts": []object{{"name": "Анна"}}})
	beta := addCompany(t, client, "Бета")
	id := addApplication(t, client, alpha, "Go", nil)
	exec(t, env, `INSERT INTO actions (id, user_id, type, title, application_id, company_id, created_at, updated_at)
		VALUES (1, 1, 'other', 'Письмо', ?, ?, '', '')`, id, alpha)
	exec(t, env, `INSERT INTO action_contacts VALUES (1, 1)`)
	put(t, client, path(id), application(t, client, beta, "Go", nil)).Want(t, http.StatusOK)
	var company, contacts int64
	if err := env.DB.QueryRow(`SELECT company_id, (SELECT count(*) FROM action_contacts) FROM actions`).Scan(&company, &contacts); err != nil {
		t.Fatal(err)
	}
	want(t, "company and contacts of the action", fmt.Sprint(company, contacts), fmt.Sprint(beta, 0))
}

func TestAPP_6_ListShowsTheNearestOpenAction(t *testing.T) {
	env := apptest.New(t)
	client := env.SignedIn(t, owner)
	id := addApplication(t, client, addCompany(t, client, "Альфа"), "Go", nil)
	for _, row := range [][]any{
		{"done", "2026-01-01", nil}, {"planned", nil, nil}, {"planned", "2026-01-09", "09:00"}, {"in_progress", "2026-01-09", nil},
	} {
		exec(t, env, `INSERT INTO actions (user_id, type, title, application_id, progress, date, time, created_at, updated_at)
			VALUES (1, 'other', 'Письмо', ?, ?, ?, ?, '', '')`, append([]any{id}, row...)...)
	}
	var listed []object
	client.Get(t, "/applications").Want(t, http.StatusOK).Into(t, &listed)
	want(t, "next_action", listed[0]["next_action"], "map[date:2026-01-09 id:4 time:<nil> type:other]")
}

func vacancy(extra object) object {
	body := object{
		"vacancy_id": "123456", "job_title": "Go-разработчик", "company_name": "Альфа", "employer_id": 77, "city": "Тбилиси",
		"work_format": "remote", "salary_from": 1000, "salary_currency": "USD",
	}
	for key, value := range extra {
		body[key] = value
	}
	return body
}

func TestAPP_7_ImportFromHHIsDoneOnce(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	remove(t, client, "/sources/1")
	var first, second object
	client.Post(t, "/applications/import/hh", vacancy(nil)).Want(t, http.StatusCreated).Into(t, &first)
	want(t, "vacancy_url", first["vacancy_url"], "https://hh.ru/vacancy/123456")
	want(t, "stage and company", fmt.Sprint(first["status_id"], first["company"].(object)["city"]), "1Тбилиси")
	sources := lists(t, client).Sources
	want(t, "source", fmt.Sprint(sources[len(sources)-1].Name, sources[len(sources)-1].ID), fmt.Sprint("hh.ru", first["source_id"]))
	client.Post(t, "/applications/import/hh", vacancy(object{"job_title": "Другое"})).Want(t, http.StatusOK).Into(t, &second)
	want(t, "the second import", fmt.Sprint(second["id"], second["job_title"]), fmt.Sprint(first["id"], first["job_title"]))
	wantIDs(t, client, "/companies", 1)
	client.Post(t, "/applications/import/hh", vacancy(object{"vacancy_id": "1/../2"})).Want(t, http.StatusUnprocessableEntity)
}

func TestAPP_8_ImportReusesTheCompany(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	known := addCompany(t, client, "альфа")
	companyOf := func(body object) any {
		t.Helper()
		var imported object
		client.Post(t, "/applications/import/hh", body).Want(t, http.StatusCreated).Into(t, &imported)
		return imported["company_id"]
	}
	want(t, "company found by name", companyOf(vacancy(nil)), known)
	want(t, "company found by employer", companyOf(vacancy(object{"vacancy_id": "2", "company_name": "Альфа Групп"})), known)
	for _, id := range ids(t, client, "/applications") {
		remove(t, client, path(id))
	}
	remove(t, client, fmt.Sprintf("/companies/%d", known))
	want(t, "company after a delete", companyOf(vacancy(object{"vacancy_id": "3"})), known+1)
}
