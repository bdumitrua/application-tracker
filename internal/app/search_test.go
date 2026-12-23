package app_test

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/bdumitrua/application-tracker-go/internal/apptest"
	"github.com/bdumitrua/application-tracker-go/internal/search"
)

func found(list, text string) string { return "/" + list + "?q=" + url.QueryEscape(text) }

func TestSRCH_1_and_2_WordsAreFoundInEveryTextAndForm(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	field := add(t, client, "/custom-fields", object{
		"name": "Уровень", "type": "select", "scope": "application", "options": []object{{"label": "Старший"}},
	})
	id := addApplication(t, client, addCompany(t, client, "Яндекс"), "Ведущий разработчик", object{
		"description": "Готовим к собеседованиям. Node.js, ещё Kubernetes", "source_id": 2, "field_values": object{fmt.Sprint(field): 1},
		"vacancy_url": "https://jobs.example.com/77",
	})
	add(t, client, path(id)+"/comments", object{"body": "Звонил рекрутер"})
	addApplication(t, client, addCompany(t, client, "Бета"), "Водитель", nil)
	for _, text := range []string{
		"Янд", "я", "собеседование", "СОБЕСЕДОВАНИЯ", "еще", "ещё", "node.js", "разработчики яндекса", "linkedin", "старшие",
		"уровень: старший", "рекрутеры", "77", "kubernetes developer OR", "OR",
	} {
		t.Run(text, func(t *testing.T) {
			if strings.Contains(text, "OR") {
				wantIDs(t, client, found("applications", text))
				return
			}
			wantIDs(t, client, found("applications", text), id)
		})
	}
	wantIDs(t, client, found("applications", "разработчик янд"), id)
	wantIDs(t, client, found("applications", "янд разработчик"))
	wantIDs(t, client, found("applications", "Яндекс водитель"))
}

func TestSRCH_3_and_5_OnlyOwnRecordsAndPlainText(t *testing.T) {
	env := apptest.New(t)
	first, second := env.SignedIn(t, owner), env.SignedIn(t, "second@example.com")
	id := addCompany(t, first, "Альфа (бета)")
	wantIDs(t, first, found("companies", "альфа"), id)
	wantIDs(t, second, found("companies", "альфа"))
	for text, wanted := range map[string][]int64{`"альфа" AND (`: {}, `альфа*)`: {id}, "()": {}, "stems:альфа": {}, "NOT": {}} {
		wantIDs(t, first, found("companies", text), wanted...)
	}
}

func TestSRCH_4_HighlightsShowTheMatches(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	long := strings.Repeat("слово ", 100) + "Нужен опыт " + strings.Repeat("дело ", 100) + "и опыт"
	add(t, client, "/companies", object{
		"name": "Опыт плюс", "about": long, "contacts": []object{{"name": "Анна", "value": "опыт"}, {"name": "Борис"}},
	})
	var listed []struct{ Highlight map[string][]string }
	response := client.Get(t, found("companies", "опыты")).Want(t, http.StatusOK)
	response.Into(t, &listed)
	got := listed[0].Highlight
	want(t, "name", got["name"], "[\u0001Опыт\u0002 плюс]")
	want(t, "contacts", got["contacts"], "[Анна \u0001опыт\u0002]")
	want(t, "fields", len(got), 3)
	want(t, "fragments of a long text", len(got["about"]), 2)
	for _, fragment := range got["about"] {
		if length := len([]rune(fragment)); length > 165 || !strings.Contains(fragment, "\u0001опыт\u0002") {
			t.Fatalf("fragment %q has %d characters", fragment, length)
		}
	}
	if body := string(response.Body); strings.Index(body, `"contacts":`) > strings.Index(body, `"about":`) {
		t.Fatalf("the fields of a highlight lost their order: %s", body)
	}
}

func TestSRCH_7_IndexFollowsTheRecords(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	field := add(t, client, "/custom-fields", object{
		"name": "Уровень", "type": "select", "scope": "application", "options": []object{{"label": "Старший"}},
	})
	company := addCompany(t, client, "Альфа")
	id := addApplication(t, client, company, "Go", object{"source_id": 2, "field_values": object{fmt.Sprint(field): 1}})
	put(t, client, fmt.Sprintf("/companies/%d", company), object{"name": "Омега"}).Want(t, http.StatusOK)
	put(t, client, "/sources/2", object{"name": "Ярмарка"}).Want(t, http.StatusOK)
	put(t, client, fmt.Sprintf("/custom-fields/%d", field), object{
		"name": "Грейд", "type": "select", "options": []object{{"id": 1, "label": "Главный"}},
	}).Want(t, http.StatusOK)
	for _, text := range []string{"омега", "ярмарка", "грейд", "главный"} {
		wantIDs(t, client, found("applications", text), id)
	}
	for _, text := range []string{"альфа", "linkedin", "уровень", "старший"} {
		wantIDs(t, client, found("applications", text))
	}
	remove(t, client, "/sources/2")
	wantIDs(t, client, found("applications", "ярмарка"))
	remove(t, client, fmt.Sprintf("/custom-fields/%d", field))
	wantIDs(t, client, found("applications", "главный"))
	comment := add(t, client, path(id)+"/comments", object{"body": "Созвон"})
	wantIDs(t, client, found("applications", "созвон"), id)
	remove(t, client, fmt.Sprintf("/comments/%d", comment))
	wantIDs(t, client, found("applications", "созвон"))
	remove(t, client, path(id))
	wantIDs(t, client, found("applications", "омега"))
}

func TestSRCH_7_EveryRenameUpdatesTheApplicationsThatShowIt(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	resume, company := add(t, client, "/resumes", object{"name": "Бэкенд"}), addCompany(t, client, "Альфа")
	field := add(t, client, "/custom-fields", object{
		"name": "Уровень", "type": "select", "scope": "application", "options": []object{{"label": "Старший"}},
	})
	id := addApplication(t, client, company, "Go", object{
		"source_id": 2, "resume_ids": []int64{resume}, "field_values": object{fmt.Sprint(field): 1},
	})
	fieldAs := func(name, option string) object {
		return object{"name": name, "type": "select", "options": []object{{"id": 1, "label": option}}}
	}
	// Each rename is alone, so no other save brings the index up to date for it
	for _, one := range []struct {
		method, path string
		body         object
		before, now  string
	}{
		{http.MethodPost, fmt.Sprintf("/resumes/%d/versions", resume), object{"name": "Архитектор"}, "бэкенд", "архитектор"},
		{http.MethodPut, "/sources/2", object{"name": "Ярмарка"}, "linkedin", "ярмарка"},
		{http.MethodPut, fmt.Sprintf("/companies/%d", company), object{"name": "Омега"}, "альфа", "омега"},
		{http.MethodPut, fmt.Sprintf("/custom-fields/%d", field), fieldAs("Грейд", "Старший"), "уровень", "грейд"},
		{http.MethodPut, fmt.Sprintf("/custom-fields/%d", field), fieldAs("Грейд", "Главный"), "старший", "главный"},
	} {
		wantIDs(t, client, found("applications", one.before), id)
		if code := client.Do(t, one.method, one.path, one.body).Code; code != http.StatusOK && code != http.StatusCreated {
			t.Fatalf("%s %s = %d", one.method, one.path, code)
		}
		wantIDs(t, client, found("applications", one.before))
		wantIDs(t, client, found("applications", one.now), id)
	}
}

func TestSRCH_9_LettersWrittenInTwoPartsAreTheSameLetters(t *testing.T) {
	env := apptest.New(t)
	client := env.SignedIn(t, owner)
	// A Mac writes й and ё in the names of files as a letter and a mark
	parts := "И\u0306огурт еще\u0308"
	id := addCompany(t, client, parts)
	for _, text := range []string{"йогурт", "ещё", parts} {
		wantIDs(t, client, found("companies", text), id)
	}
	put(t, client, fmt.Sprintf("/companies/%d", id), object{"name": "Йогурт ещё"}).Want(t, http.StatusOK)
	client.Post(t, "/companies", object{"name": parts}).Want(t, http.StatusUnprocessableEntity).
		WantJSON(t, refusal("name", "Компания с таким названием уже есть"))
	// A link stays as it was written
	link := "https://example.com/и\u0306"
	want(t, "website", show(t, client, fmt.Sprintf("/companies/%d", add(t, client, "/companies", object{"name": "Бета", "website": link})))["website"], link)

	exec(t, env, `UPDATE companies SET about = ? WHERE id = ?`, parts, id)
	if _, _, err := search.Rebuild(context.Background(), env.DB); err != nil {
		t.Fatal(err)
	}
	var listed []struct{ Highlight map[string][]string }
	client.Get(t, found("companies", "йогурт")).Want(t, http.StatusOK).Into(t, &listed)
	want(t, "highlight of an older record", listed[0].Highlight["about"], "[\u0001Йогурт\u0002 ещё]")
}

func TestSRCH_8_RebuildTwiceGivesTheSameIndex(t *testing.T) {
	env := apptest.New(t)
	client := env.SignedIn(t, owner)
	company := addCompany(t, client, "Альфа")
	id := addApplication(t, client, company, "Go", nil)
	exec(t, env, `DELETE FROM application_search`)
	wantIDs(t, client, found("applications", "альфа"))
	for range 2 {
		applications, companies, err := search.Rebuild(context.Background(), env.DB)
		if err != nil {
			t.Fatal(err)
		}
		want(t, "indexed records", fmt.Sprint(applications, companies), "1 1")
		wantIDs(t, client, found("applications", "альфа"), id)
		wantIDs(t, client, found("companies", "альфа"), company)
	}
}
