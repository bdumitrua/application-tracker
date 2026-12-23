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
