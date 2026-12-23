package app_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/bdumitrua/application-tracker-go/internal/apptest"
)

func TestCMP_1_CompanyKeepsEveryField(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	field := add(t, client, "/custom-fields", object{"name": "Размер", "type": "number", "scope": "company"})
	client.Post(t, "/companies", object{
		"name": " Альфа ", "website": "https://alpha.example.com/?utm_source=tg", "country": "Грузия", "city": "", "about": "О нас",
		"contacts":     []object{{"name": "Анна, HR", "value": "anna@example.com"}, {"name": "Борис"}},
		"field_values": object{fmt.Sprint(field): 120},
	}).Want(t, http.StatusCreated).WantJSON(t, fmt.Sprintf(`{"data":{"id":1,"name":"Альфа","website":"https://alpha.example.com/",
		"country":"Грузия","city":null,"about":"О нас","notes":null,"applications_count":0,"comments_count":0,"comments":[],
		"applications":[],"field_values":{"%d":120},"contacts":[
			{"id":1,"name":"Анна, HR","value":"anna@example.com","position":0},{"id":2,"name":"Борис","value":null,"position":1}],
		"created_at":"2026-01-05T12:00:00Z","updated_at":"2026-01-05T12:00:00Z"}}`, field))
}

func TestCMP_2_NameIsUniqueAmongLiveCompanies(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	first := addCompany(t, client, "Альфа")
	taken := refusal("name", "Компания с таким названием уже есть")
	client.Post(t, "/companies", object{"name": "АЛЬФА"}).Want(t, http.StatusUnprocessableEntity).WantJSON(t, taken)
	remove(t, client, fmt.Sprintf("/companies/%d", first))
	addCompany(t, client, "альфа")
}

func TestCMP_3_CompanyWithApplicationsStays(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	id := addCompany(t, client, "Альфа")
	first, second := addApplication(t, client, id, "Go", nil), addApplication(t, client, id, "PHP", nil)
	path := fmt.Sprintf("/companies/%d", id)
	client.Do(t, http.MethodDelete, path, nil).Want(t, http.StatusUnprocessableEntity).
		WantJSON(t, refusal("company", "У компании 2 отклика — сначала удалите их"))
	remove(t, client, fmt.Sprintf("/applications/%d", first))
	remove(t, client, fmt.Sprintf("/applications/%d", second))
	remove(t, client, path)
	client.Get(t, path).Want(t, http.StatusNotFound)
	wantIDs(t, client, "/companies")
}

func TestCMP_4_ContactsAreReplacedAndUnlinked(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	id := add(t, client, "/companies", object{"name": "Альфа", "contacts": []object{{"name": "Анна"}, {"name": "Борис"}}})
	application := addApplication(t, client, id, "Go", object{"contact_ids": []int64{1, 2}})
	path := fmt.Sprintf("/companies/%d", id)
	put(t, client, path, object{"name": "Альфа", "contacts": []object{{"name": "Вера"}, {"id": 2, "name": "Борис", "value": "@boris"}}}).
		Want(t, http.StatusOK)
	contacts := show(t, client, path)["contacts"]
	want(t, "contacts", contacts, "[map[id:3 name:Вера position:0 value:<nil>] map[id:2 name:Борис position:1 value:@boris]]")
	want(t, "contacts of the application", show(t, client, fmt.Sprintf("/applications/%d", application))["contact_ids"], "[2]")

	other := addCompany(t, client, "Бета")
	put(t, client, fmt.Sprintf("/companies/%d", other), object{"name": "Бета", "contacts": []object{{"id": 2, "name": "Чужой"}}}).
		Want(t, http.StatusUnprocessableEntity).
		WantJSON(t, refusal("contacts.0.id", "Выбранное значение поля «Контакт» не существует."))
}

func TestCMP_5_ListIsSortedAndFiltered(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	field := add(t, client, "/custom-fields", object{
		"name": "Тип", "type": "select", "scope": "company", "options": []object{{"label": "Продукт"}, {"label": "Аутсорс"}},
	})
	beta := add(t, client, "/companies", object{"name": "бета", "country": "Грузия", "field_values": object{fmt.Sprint(field): 2}})
	alpha := add(t, client, "/companies", object{"name": "Альфа", "country": "Кипр", "field_values": object{fmt.Sprint(field): 1}})
	none := addCompany(t, client, "Гамма")
	addApplication(t, client, beta, "Go", nil)
	wantIDs(t, client, "/companies", alpha, beta, none)
	wantIDs(t, client, "/companies?sort=country", none, beta, alpha)
	wantIDs(t, client, "/companies?sort=applications_count&dir=desc", beta, alpha, none)
	wantIDs(t, client, "/companies?country[]=Кипр&country[]=Чехия", alpha)
	wantIDs(t, client, fmt.Sprintf("/companies?cf[%d][]=2", field), beta)
	client.Get(t, "/companies?sort=about").Want(t, http.StatusUnprocessableEntity)
	client.Get(t, "/companies?cf[99][]=2").Want(t, http.StatusUnprocessableEntity).WantJSON(t, refusal("cf", "Передано неизвестное поле"))
	client.Get(t, "/companies/options").Want(t, http.StatusOK).WantJSON(t, fmt.Sprintf(`{"data":{"companies":[
		{"id":%d,"name":"Альфа"},{"id":%d,"name":"бета"},{"id":%d,"name":"Гамма"}],"countries":["Грузия","Кипр"]}}`, alpha, beta, none))
}

func TestCommentsAreAddedChangedAndDeleted(t *testing.T) {
	env := apptest.New(t)
	client := env.SignedIn(t, owner)
	id := addCompany(t, client, "Альфа")
	added := add(t, client, fmt.Sprintf("/companies/%d/comments", id), object{"body": " Звонили "})
	env.Clock.Add(60e9)
	put(t, client, fmt.Sprintf("/comments/%d", added), object{"body": "Перезвонили"}).Want(t, http.StatusOK).
		WantJSON(t, `{"data":{"id":1,"type":"comment","body":"Перезвонили","meta":null,
			"created_at":"2026-01-05T12:00:00Z","updated_at":"2026-01-05T12:01:00Z"}}`)
	want(t, "comments", len(show(t, client, fmt.Sprintf("/companies/%d", id))["comments"].([]any)), 1)
	client.Post(t, fmt.Sprintf("/companies/%d/comments", id), object{"body": " "}).Want(t, http.StatusUnprocessableEntity)
	remove(t, client, fmt.Sprintf("/comments/%d", added))
	want(t, "comments", show(t, client, fmt.Sprintf("/companies/%d", id))["comments"], "[]")
}
