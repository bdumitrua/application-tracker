package telegram_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bdumitrua/application-tracker-go/internal/telegram"
)

func TestBotSendsATextToAChat(t *testing.T) {
	var got string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got = r.URL.Path + " " + string(body)
		if strings.Contains(string(body), "unknown") {
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	bot := telegram.NewBot(server.URL, "1:hidden")
	if err := bot.Send(context.Background(), "-100", "Привет"); err != nil {
		t.Fatal(err)
	}
	if want := `/bot1:hidden/sendMessage {"chat_id":"-100","text":"Привет"}`; got != want {
		t.Fatalf("request = %s, want %s", got, want)
	}
	refused := bot.Send(context.Background(), "unknown", "Привет")
	server.Close()
	for _, err := range []error{refused, bot.Send(context.Background(), "-100", "Привет")} {
		if err == nil || strings.Contains(err.Error(), "hidden") {
			t.Fatalf("error = %v, want one without the token", err)
		}
	}
}
