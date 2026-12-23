package app_test

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/bdumitrua/application-tracker-go/internal/apptest"
)

// object is a JSON object of a request or an answer.
type object = map[string]any

// add posts a record and returns its id.
func add(t *testing.T, client *apptest.Client, path string, body object) int64 {
	t.Helper()
	var added struct{ ID int64 }
	client.Post(t, path, body).Want(t, http.StatusCreated).Into(t, &added)
	return added.ID
}

func put(t *testing.T, client *apptest.Client, path string, body object) *apptest.Response {
	t.Helper()
	return client.Do(t, http.MethodPut, path, body)
}

func remove(t *testing.T, client *apptest.Client, path string) {
	t.Helper()
	client.Do(t, http.MethodDelete, path, nil).Want(t, http.StatusNoContent)
}

// show returns the data of a GET answer.
func show(t *testing.T, client *apptest.Client, path string) object {
	t.Helper()
	var found object
	client.Get(t, path).Want(t, http.StatusOK).Into(t, &found)
	return found
}

// ids returns the ids of a list in their order.
func ids(t *testing.T, client *apptest.Client, path string) []int64 {
	t.Helper()
	var found []struct{ ID int64 }
	client.Get(t, path).Want(t, http.StatusOK).Into(t, &found)
	list := []int64{}
	for _, one := range found {
		list = append(list, one.ID)
	}
	return list
}

func wantIDs(t *testing.T, client *apptest.Client, path string, want ...int64) {
	t.Helper()
	if got := ids(t, client, path); !slices.Equal(got, want) {
		t.Fatalf("%s = %v, want %v", path, got, want)
	}
}

// want compares values as they print: JSON numbers are floats.
func want(t *testing.T, what string, got, wanted any) {
	t.Helper()
	if fmt.Sprint(got) != fmt.Sprint(wanted) {
		t.Fatalf("%s = %v, want %v", what, got, wanted)
	}
}

func exec(t *testing.T, env *apptest.Env, query string, args ...any) {
	t.Helper()
	if _, err := env.DB.ExecContext(context.Background(), query, args...); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

func addCompany(t *testing.T, client *apptest.Client, name string) int64 {
	t.Helper()
	return add(t, client, "/companies", object{"name": name})
}

// addApplication adds an application to a company in the first stage; extra adds or replaces fields.
func addApplication(t *testing.T, client *apptest.Client, companyID int64, title string, extra object) int64 {
	t.Helper()
	return add(t, client, "/applications", application(t, client, companyID, title, extra))
}

func application(t *testing.T, client *apptest.Client, companyID int64, title string, extra object) object {
	t.Helper()
	body := object{"company_id": companyID, "job_title": title, "status_id": lists(t, client).Statuses[0].ID}
	for key, value := range extra {
		body[key] = value
	}
	return body
}
