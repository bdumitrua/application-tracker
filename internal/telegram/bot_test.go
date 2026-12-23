package telegram_test

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/settings"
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
		if errors.Is(err, settings.ErrUnanswered) {
			t.Fatalf("error = %v, but the message surely did not arrive", err)
		}
	}
}

func TestACT_10_EveryMessageGoesOverANewConnection(t *testing.T) {
	connections := map[string]bool{}
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { connections[r.RemoteAddr] = true }))
	defer server.Close()
	bot := telegram.NewBot(server.URL, "token")
	for range 3 {
		if err := bot.Send(context.Background(), "100", "Привет"); err != nil {
			t.Fatal(err)
		}
	}
	if len(connections) != 3 {
		t.Fatalf("3 messages went over %d connections: a kept one may be dead", len(connections))
	}
}

func TestACT_10_OnlyAMessageThatWentOutMayHaveArrived(t *testing.T) {
	// The server takes the connection and is silent: over HTTPS the message is not sent before the server speaks
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	for scheme, want := range map[string]bool{"http": true, "https": false} {
		ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
		err := telegram.NewBot(scheme+"://"+listener.Addr().String(), "token").Send(ctx, "100", "Привет")
		cancel()
		if err == nil || errors.Is(err, settings.ErrUnanswered) != want {
			t.Errorf("%s: error = %v, may have arrived: want %t", scheme, err, want)
		}
	}
}
