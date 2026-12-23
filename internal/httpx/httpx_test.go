package httpx_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bdumitrua/application-tracker-go/internal/httpx"
)

func serve(t *testing.T, body string, handler httpx.Handler) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/x", strings.NewReader(body)))
	return recorder
}

// read runs one reader over a JSON body and returns the answer of the handler.
func read(t *testing.T, body string, reader func(in *httpx.Input)) string {
	t.Helper()
	return serve(t, body, func(w http.ResponseWriter, r *http.Request) error {
		in, err := httpx.Body(w, r)
		if err != nil {
			return err
		}
		reader(in)
		if err := in.Err(); err != nil {
			return err
		}
		return httpx.NoContent(w)
	}).Body.String()
}

func TestErrorsBecomeAnswers(t *testing.T) {
	tests := map[string]struct {
		err    error
		status int
		body   string
	}{
		"missing record": {httpx.ErrNotFound, 404, `{"message":"Запись не найдена"}`},
		"business rule": {
			httpx.Refuse("name", "Нельзя"), 422, `{"errors":{"name":["Нельзя"]},"message":"Нельзя"}`,
		},
		"unexpected": {
			errors.New("disk is full"), 500, `{"message":"Что-то пошло не так, попробуйте ещё раз"}`,
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got := serve(t, "", func(http.ResponseWriter, *http.Request) error { return test.err })
			if got.Code != test.status || got.Body.String() != test.body {
				t.Fatalf("answer = %d %s, want %d %s", got.Code, got.Body, test.status, test.body)
			}
		})
	}
}

func TestBodyRefusesWhatIsNotJSON(t *testing.T) {
	got := serve(t, "{", func(w http.ResponseWriter, r *http.Request) error {
		_, err := httpx.Body(w, r)
		return err
	})
	if got.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", got.Code)
	}
}

func TestInputTrimsTextAndReadsEmptyAsMissing(t *testing.T) {
	in := httpx.NewInput(map[string]any{"name": "  Анна ", "note": "   "})
	if got := in.Text("name", "Название", 4); got == nil || *got != "Анна" {
		t.Fatalf("name = %v, want Анна", got)
	}
	if got := in.Text("note", "Заметка", 4); got != nil {
		t.Fatalf("note = %q, want nil", *got)
	}
	if err := in.Err(); err != nil {
		t.Fatalf("error = %v", err)
	}
}

func TestInputNamesTheWrongField(t *testing.T) {
	tests := map[string]struct {
		body   string
		reader func(in *httpx.Input)
		want   string
	}{
		"required": {
			`{"name":" "}`, func(in *httpx.Input) { in.Line("name", "Название") },
			`"name":["Поле «Название» обязательно."]`,
		},
		"length in characters": {
			`{"name":"абвг"}`, func(in *httpx.Input) { in.Text("name", "Название", 3) },
			`"name":["Поле «Название» должно быть не длиннее 3 символов."]`,
		},
		"text": {
			`{"name":5}`, func(in *httpx.Input) { in.Text("name", "Название", 3) },
			`"name":["Поле «Название» должно быть строкой."]`,
		},
		"link without a scheme": {
			`{"url":"example.com"}`, func(in *httpx.Input) { in.URL("url", "Ссылка") },
			`"url":["Поле «Ссылка» должно быть корректной ссылкой."]`,
		},
		"script link": {
			`{"url":"javascript:alert(1)"}`, func(in *httpx.Input) { in.URL("url", "Ссылка") },
			`"url":["Поле «Ссылка» должно быть корректной ссылкой."]`,
		},
		"fraction": {
			`{"n":1.5}`, func(in *httpx.Input) { in.Int("n", "Число", 1, 9) },
			`"n":["Поле «Число» должно быть целым числом."]`,
		},
		"above the range": {
			`{"n":10}`, func(in *httpx.Input) { in.Int("n", "Число", 1, 9) },
			`"n":["Поле «Число» должно быть от 1 до 9."]`,
		},
		"date that does not exist": {
			`{"d":"2026-02-30"}`, func(in *httpx.Input) { in.Date("d", "Дата") },
			`"d":["Поле «Дата» должно быть датой в формате ГГГГ-ММ-ДД."]`,
		},
		"time without a leading zero": {
			`{"t":"9:05"}`, func(in *httpx.Input) { in.Clock("t", "Время") },
			`"t":["Поле «Время» должно быть датой в формате ЧЧ:ММ."]`,
		},
		"unknown value": {
			`{"c":"pink"}`, func(in *httpx.Input) { httpx.Enum(in, "c", "Цвет", []string{"blue"}) },
			`"c":["Недопустимое значение поля «Цвет»."]`,
		},
		"item of a list": {
			`{"rows":[{"name":"a"},{}]}`,
			func(in *httpx.Input) {
				for _, row := range in.Objects("rows", "Строки", 5) {
					row.Line("name", "Название")
				}
			},
			`"rows.1.name":["Поле «Название» обязательно."]`,
		},
		"too many items": {
			`{"rows":[1,2,3]}`, func(in *httpx.Input) { in.List("rows", "Строки", 2) },
			`"rows":["В поле «Строки» должно быть не больше 2 элементов."]`,
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			if got := read(t, test.body, test.reader); !strings.Contains(got, `"errors":{`+test.want+`}`) {
				t.Fatalf("answer = %s, want errors {%s}", got, test.want)
			}
		})
	}
}

func TestInputAcceptsTheEdgesOfARange(t *testing.T) {
	for _, body := range []string{`{"n":1}`, `{"n":9}`, `{"n":null}`, `{}`} {
		if got := read(t, body, func(in *httpx.Input) { in.Int("n", "Число", 1, 9) }); got != "" {
			t.Errorf("%s: answer = %s, want none", body, got)
		}
	}
}

func TestIDsDropRepeatsAndKeepTheOrder(t *testing.T) {
	read(t, `{"ids":[3,1,3,2]}`, func(in *httpx.Input) {
		got := in.IDs("ids", "Список")
		if len(got) != 3 || got[0] != 3 || got[1] != 1 || got[2] != 2 {
			t.Fatalf("ids = %v, want [3 1 2]", got)
		}
	})
}
