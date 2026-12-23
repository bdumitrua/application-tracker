package app_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/bdumitrua/application-tracker-go/internal/apptest"
	"github.com/bdumitrua/application-tracker-go/internal/dictionary"
)

type dictionaries struct {
	Statuses     []dictionary.Stage  `json:"statuses"`
	Sources      []dictionary.Source `json:"sources"`
	CustomFields []dictionary.Field  `json:"custom_fields"`
}

func lists(t *testing.T, client *apptest.Client) dictionaries {
	t.Helper()
	var all dictionaries
	client.Get(t, "/dictionaries").Want(t, http.StatusOK).Into(t, &all)
	return all
}

func refusal(field, message string) string {
	return fmt.Sprintf(`{"message":%q,"errors":{%q:[%q]}}`, message, field, message)
}

func TestStagesAreAddedRenamedReorderedAndDeleted(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	client.Post(t, "/stages", map[string]any{"name": " Пауза ", "color": "orange"}).Want(t, http.StatusCreated).
		WantJSON(t, `{"data":{"id":9,"name":"Пауза","color":"orange","position":8,"applications_count":0}}`)
	client.Do(t, http.MethodPut, "/stages/9", map[string]any{"name": "На паузе", "color": "rose"}).Want(t, http.StatusOK).
		WantJSON(t, `{"data":{"id":9,"name":"На паузе","color":"rose","position":8,"applications_count":0}}`)
	client.Do(t, http.MethodPut, "/stages/reorder", map[string]any{"ids": []int{9, 1, 2, 3, 4, 5, 6, 7, 8}}).
		Want(t, http.StatusNoContent)
	if got := lists(t, client).Statuses; got[0].ID != 9 || got[1].ID != 1 || got[8].ID != 8 {
		t.Fatalf("stages after a reorder = %+v", got)
	}
	client.Do(t, http.MethodDelete, "/stages/9", nil).Want(t, http.StatusNoContent)
	if got := len(lists(t, client).Statuses); got != 8 {
		t.Fatalf("stages after a delete = %d, want 8", got)
	}
}

func TestTheLastStageStays(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	for id := range 7 {
		client.Do(t, http.MethodDelete, fmt.Sprintf("/stages/%d", id+1), nil).Want(t, http.StatusNoContent)
	}
	client.Do(t, http.MethodDelete, "/stages/8", nil).Want(t, http.StatusUnprocessableEntity).
		WantJSON(t, refusal("status", "Нельзя удалить последний статус"))
}

func TestAUTH_8_NamesAreUniquePerAccountIgnoringCase(t *testing.T) {
	env := apptest.New(t)
	first, second := env.SignedIn(t, owner), env.SignedIn(t, "second@example.com")
	taken := refusal("name", "Такое значение поля «Название» уже существует.")
	first.Post(t, "/sources", map[string]any{"name": "ХАБР карьера"}).Want(t, http.StatusUnprocessableEntity).WantJSON(t, taken)
	first.Post(t, "/stages", map[string]any{"name": "оффер", "color": "blue"}).Want(t, http.StatusUnprocessableEntity).WantJSON(t, taken)
	first.Post(t, "/sources", map[string]any{"name": "Форум"}).Want(t, http.StatusCreated)
	second.Post(t, "/sources", map[string]any{"name": "Форум"}).Want(t, http.StatusCreated)
	// The same row may keep its name in another case
	first.Do(t, http.MethodPut, "/sources/1", map[string]any{"name": "HH.ru"}).Want(t, http.StatusOK)
}

func TestAUTH_5_DictionariesOfAnotherAccountAreNotFound(t *testing.T) {
	env := apptest.New(t)
	first, second := env.SignedIn(t, owner), env.SignedIn(t, "second@example.com")
	first.Post(t, "/custom-fields", map[string]any{"name": "Стек", "type": "string", "scope": "application"}).Want(t, http.StatusCreated)
	before := lists(t, first)
	for path, body := range map[string]any{
		"/stages/1":        map[string]any{"name": "Чужой", "color": "blue"},
		"/sources/1":       map[string]any{"name": "Чужой"},
		"/custom-fields/1": map[string]any{"name": "Чужой", "type": "string"},
	} {
		second.Do(t, http.MethodPut, path, body).Want(t, http.StatusNotFound).WantJSON(t, `{"message":"Запись не найдена"}`)
		second.Do(t, http.MethodDelete, path, nil).Want(t, http.StatusNotFound)
	}
	second.Do(t, http.MethodPut, "/stages/reorder", map[string]any{"ids": []int{8, 7}}).Want(t, http.StatusNoContent)
	if after := lists(t, first); fmt.Sprint(after.Statuses, after.Sources, after.CustomFields[0].Name) !=
		fmt.Sprint(before.Statuses, before.Sources, before.CustomFields[0].Name) {
		t.Fatalf("lists changed: %+v, want %+v", after, before)
	}
}

func TestCustomFieldKeepsOptionIDsAndDropsMissingOnes(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	client.Post(t, "/custom-fields", map[string]any{
		"name": "Грейд", "type": "select", "scope": "application", "is_default": true, "action_types": []string{"other"},
		"options": []any{map[string]any{"label": "Middle"}, map[string]any{"label": "Senior"}},
	}).Want(t, http.StatusCreated).WantJSON(t, `{"data":{"id":1,"name":"Грейд","type":"select","scope":"application",
		"is_default":true,"position":0,"values_count":0,"action_types":[],"options":[
		{"id":1,"label":"Middle","position":0,"usage_count":0},{"id":2,"label":"Senior","position":1,"usage_count":0}]}}`)
	client.Do(t, http.MethodPut, "/custom-fields/1", map[string]any{
		"name": "Грейд", "type": "select", "scope": "company",
		"options": []any{map[string]any{"label": "Lead"}, map[string]any{"id": 2, "label": "Senior+"}},
	}).Want(t, http.StatusOK).WantJSON(t, `{"data":{"id":1,"name":"Грейд","type":"select","scope":"application",
		"is_default":false,"position":0,"values_count":0,"action_types":[],"options":[
		{"id":3,"label":"Lead","position":0,"usage_count":0},{"id":2,"label":"Senior+","position":1,"usage_count":0}]}}`)
}

func TestCustomFieldRefusesWrongOptions(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	client.Post(t, "/custom-fields", map[string]any{
		"name": "Стек", "type": "string", "scope": "application", "options": []any{map[string]any{"label": "Go"}},
	}).Want(t, http.StatusUnprocessableEntity).WantJSON(t, refusal("options", "Поле «Варианты» здесь не допускается."))
	client.Post(t, "/custom-fields", map[string]any{
		"name": "Стек", "type": "select", "scope": "application", "options": []any{map[string]any{"id": 5, "label": "Go"}},
	}).Want(t, http.StatusUnprocessableEntity).
		WantJSON(t, refusal("options.0.id", "Выбранное значение поля «Вариант» не существует."))
}
