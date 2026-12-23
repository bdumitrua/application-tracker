package app_test

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/app"
	"github.com/bdumitrua/application-tracker-go/internal/apptest"
	"github.com/bdumitrua/application-tracker-go/internal/limit"
)

const (
	tooLarge    = `{"message":"Слишком большой запрос"}`
	tooFrequent = `{"message":"Слишком много запросов, попробуйте через минуту"}`
)

// sendRaw sends a body that is not made by a JSON encoder.
func sendRaw(t *testing.T, client *apptest.Client, method, path, body string) *apptest.Response {
	t.Helper()
	request := httptest.NewRequest(method, apptest.PublicURL+"/api"+path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	return client.Send(t, request)
}

func TestAUTH_17_SignInsAreCountedByTheAddressBeforeTheBodyIsRead(t *testing.T) {
	proxy := netip.MustParsePrefix("192.0.2.10/32")
	env := apptest.New(t, func(config *app.Config) { config.TrustedProxies = []netip.Prefix{proxy} })
	env.AddUser(t, owner)
	attempt := func(address, body string) *apptest.Response {
		t.Helper()
		guest := env.Guest()
		guest.RemoteAddr, guest.Header = "192.0.2.10:1", http.Header{"X-Forwarded-For": {address}}
		return sendRaw(t, guest, http.MethodPost, "/login", body)
	}
	// Every address of one IPv6 network is the same client
	for i := range limit.SignInsPerMinute {
		attempt(fmt.Sprintf("2001:db8:1:2::%x", i+1), fmt.Sprintf(`{"email":"%d@example.com","password":"wrong"}`, i)).
			Want(t, http.StatusUnprocessableEntity)
	}
	right := fmt.Sprintf(`{"email":%q,"password":%q}`, owner, apptest.Password)
	attempt("2001:db8:1:2::ffff", "{").Want(t, http.StatusTooManyRequests).WantJSON(t, tooMany)
	attempt("2001:db8:1:3::1", right).Want(t, http.StatusOK)
	attempt("198.51.100.1", right).Want(t, http.StatusOK)
	env.Clock.Add(time.Minute)
	attempt("2001:db8:1:2::1", right).Want(t, http.StatusOK)
}

func TestAUTH_3_AnIPv6ClientIsItsNetwork(t *testing.T) {
	env := apptest.New(t)
	env.AddUser(t, owner)
	guest := env.Guest()
	for i := range 5 {
		guest.RemoteAddr = fmt.Sprintf("[2001:db8:1:2::%x]:1", i+1)
		signIn(t, guest, owner, "wrong password").Want(t, http.StatusUnprocessableEntity)
	}
	guest.RemoteAddr = "[2001:db8:1:2::ff]:1"
	signIn(t, guest, owner, apptest.Password).Want(t, http.StatusTooManyRequests)
}

func TestAUTH_18_ABodyOverItsLimitIsRefused(t *testing.T) {
	env := apptest.New(t)
	client := env.SignedIn(t, owner)
	company := addCompany(t, client, "Альфа")
	for _, test := range []struct {
		method, path string
		size         int
	}{
		{http.MethodPost, "/login", limit.SignInBody},
		{http.MethodPost, "/sources", limit.ShortBody},
		{http.MethodPut, "/settings", limit.ShortBody},
		{http.MethodPost, fmt.Sprintf("/companies/%d/comments", company), limit.TextBody},
		{http.MethodPut, fmt.Sprintf("/companies/%d", company), limit.RecordBody},
	} {
		sendRaw(t, client, test.method, test.path, `{"x":"`+strings.Repeat("a", test.size)+`"}`).
			Want(t, http.StatusRequestEntityTooLarge).WantJSON(t, tooLarge)
	}
}

func TestAUTH_18_TheLongestTextsFit(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	// An emoji takes four bytes
	text := strings.Repeat("🙂", 16000)
	company := add(t, client, "/companies", object{"name": "Альфа", "about": text, "notes": text})
	id := addApplication(t, client, company, "Go", object{"description": text, "notes": text})
	add(t, client, path(id)+"/comments", object{"body": text})
	add(t, client, "/actions", interview(object{"notes": text, "details": object{"outcome": text}}))
	resume := add(t, client, "/resumes", object{"name": "Go"})
	add(t, client, fmt.Sprintf("/resumes/%d/versions", resume), object{"name": "Go", "text": text})
	client.Post(t, "/mailings/preview", object{"format": "plain", "text": text}).Want(t, http.StatusOK)
	options := make([]object, 200)
	for i := range options {
		options[i] = object{"label": fmt.Sprint(i, strings.Repeat("ж", 250))}
	}
	add(t, client, "/custom-fields", object{"name": "Город", "type": "select", "scope": "company", "options": options})
}

func TestAUTH_18_ABodyOfManySmallPartsIsRefused(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	company := addCompany(t, client, "Альфа")
	record := fmt.Sprintf("/companies/%d", company)
	for name, body := range map[string]string{
		"objects": `{"contacts":[` + strings.Repeat("{},", 100_000) + `{}]}`,
		"keys":    "{" + strings.Repeat(`"":0,`, 100_000) + `"":0}`,
		"nesting": `{"x":` + strings.Repeat("[", 1000) + strings.Repeat("]", 1000) + "}",
	} {
		t.Run(name, func(t *testing.T) {
			sendRaw(t, client, http.MethodPut, record, body).Want(t, http.StatusRequestEntityTooLarge).WantJSON(t, tooLarge)
		})
	}
	// Brackets and commas inside a text are not parts
	put(t, client, record, object{"name": "Альфа", "notes": strings.Repeat(`,"[{\`, 3000)}).Want(t, http.StatusOK)

	client.Do(t, http.MethodPut, "/stages/reorder", object{"ids": make([]int, 5000)}).Want(t, http.StatusUnprocessableEntity).
		WantJSON(t, refusal("ids", "В поле «Список» должно быть не больше 1000 элементов."))
	answer := client.Do(t, http.MethodPut, "/stages/reorder", object{"ids": make([]int, 1000)}).Want(t, http.StatusUnprocessableEntity)
	if len(answer.Body) > 20_000 {
		t.Fatalf("an answer about 1000 wrong items takes %d bytes", len(answer.Body))
	}
}

func TestAUTH_19_AnUnfinishedBodyIsNotWaitedForForever(t *testing.T) {
	env := apptest.New(t, func(config *app.Config) { config.BodyTime = 200 * time.Millisecond })
	env.AddUser(t, owner)
	server := httptest.NewServer(env.App.Handler())
	defer server.Close()
	for _, path := range []string{"/api/login", "/api/companies", "/api/none", "/"} {
		conn, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", server.Listener.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fmt.Fprintf(conn, "POST %s HTTP/1.1\r\nHost: tracker\r\nContent-Length: 1000\r\n\r\n{", path); err != nil {
			t.Fatal(err)
		}
		if err := conn.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
			t.Fatal(err)
		}
		// The server answers and closes the connection
		answer, err := io.ReadAll(conn)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if path == "/api/login" && !strings.Contains(string(answer), "408 Request Timeout") {
			t.Fatalf("answer = %s, want 408", answer)
		}
		_ = conn.Close()
	}
}

// slowBot takes its time to send.
type slowBot struct{ takes time.Duration }

func (b *slowBot) Send(ctx context.Context, _, _ string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(b.takes):
		return nil
	}
}

func TestAUTH_19_ALongAnswerIsNotCutByTheTimeOfTheBody(t *testing.T) {
	const bodyTime = 50 * time.Millisecond
	recorder := &slowBot{takes: 4 * bodyTime}
	env := apptest.New(t, func(config *app.Config) { config.Notifier, config.BodyTime = recorder, bodyTime })
	client := env.SignedIn(t, owner)
	put(t, client, "/settings", object{"telegram_chat_id": "100"}).Want(t, http.StatusOK)
	server := httptest.NewServer(env.App.Handler())
	defer server.Close()
	for _, body := range []string{"", "{}"} {
		if code := client.Over(t, server.URL, http.MethodPost, "/notifications/test", body); code != http.StatusNoContent {
			t.Fatalf("body %q: status = %d, want 204", body, code)
		}
	}
}

func TestAUTH_18_AnUploadHasOnePartWithTheFile(t *testing.T) {
	env := apptest.New(t)
	client := env.SignedIn(t, owner)
	id := add(t, client, "/actions", interview(nil))
	send := func(fields int, end string) *apptest.Response {
		t.Helper()
		body := strings.Repeat("--x\r\nContent-Disposition: form-data; name=\"a\"\r\n\r\n1\r\n", fields) +
			"--x\r\nContent-Disposition: form-data; name=\"file\"; filename=\"a.txt\"\r\n\r\ntext" + end
		request := httptest.NewRequest(http.MethodPost, apptest.PublicURL+"/api"+actionPath(id)+"/files", strings.NewReader(body))
		request.Header.Set("Content-Type", "multipart/form-data; boundary=x")
		return client.Send(t, request)
	}
	send(3, "\r\n--x--\r\n").Want(t, http.StatusCreated)
	send(5000, "\r\n--x--\r\n").Want(t, http.StatusUnprocessableEntity)
	send(0, "").Want(t, http.StatusRequestTimeout)
	wantFilesOnDisk(t, env, 1)
}

func TestAUTH_20_OneAccountHasALimitOfRequests(t *testing.T) {
	env := apptest.New(t)
	first, second := env.SignedIn(t, owner), env.SignedIn(t, "second@example.com")
	for range limit.RequestsPerMinute {
		first.Get(t, "/user").Want(t, http.StatusOK)
	}
	first.Get(t, "/user").Want(t, http.StatusTooManyRequests).WantJSON(t, tooFrequent)
	second.Get(t, "/user").Want(t, http.StatusOK)
	env.Clock.Add(time.Minute)
	first.Get(t, "/user").Want(t, http.StatusOK)
}

func TestAUTH_20_ParallelSignInsDoNotHoldTheOthers(t *testing.T) {
	env := apptest.New(t, func(config *app.Config) { config.PasswordCost = 9 })
	client := env.SignedIn(t, owner)
	server := httptest.NewServer(env.App.Handler())
	defer server.Close()
	codes := make(chan int, 100)
	var attempts sync.WaitGroup
	for i := range cap(codes) {
		attempts.Go(func() {
			body := fmt.Sprintf(`{"email":"%d@example.com","password":"wrong password"}`, i)
			codes <- env.Guest().Over(t, server.URL, http.MethodPost, "/login", body)
		})
	}
	for range 20 {
		if code := client.Over(t, server.URL, http.MethodGet, "/dictionaries", ""); code != http.StatusOK {
			t.Errorf("a signed-in user got %d", code)
		}
	}
	attempts.Wait()
	close(codes)
	answers := map[int]int{}
	for code := range codes {
		answers[code]++
	}
	if answers[http.StatusUnprocessableEntity] != limit.SignInsPerMinute || answers[http.StatusTooManyRequests] != cap(codes)-limit.SignInsPerMinute {
		t.Fatalf("answers = %v, want 422 for %d and 429 for the rest", answers, limit.SignInsPerMinute)
	}
}

func TestAUTH_21_TestMessagesAreLimited(t *testing.T) {
	recorder := &bot{}
	env := apptest.New(t, withBot(recorder))
	client := env.SignedIn(t, owner)
	put(t, client, "/settings", object{"telegram_chat_id": "100"}).Want(t, http.StatusOK)
	for range limit.TestMessagesPerMinute {
		client.Post(t, "/notifications/test", nil).Want(t, http.StatusNoContent)
	}
	client.Post(t, "/notifications/test", nil).Want(t, http.StatusTooManyRequests).WantJSON(t, tooMany)
	want(t, "messages", len(recorder.sent), limit.TestMessagesPerMinute)
	env.Clock.Add(time.Minute)
	client.Post(t, "/notifications/test", nil).Want(t, http.StatusNoContent)
}

func TestAUTH_22_AnswersOfTheAPIAreNotStored(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	for _, path := range []string{"/user", "/companies/5", "/none"} {
		headers := client.Get(t, path).Header
		want(t, path, fmt.Sprint(headers.Get("Cache-Control"), " ", headers.Get("X-Content-Type-Options")), "no-store nosniff")
	}
}
