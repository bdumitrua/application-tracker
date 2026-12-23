package app_test

import (
	"bufio"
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

func TestAUTH_18_ALongFileNameIsCutAtOnce(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	id := add(t, client, "/actions", interview(nil))
	began := time.Now()
	client.Upload(t, actionPath(id)+"/files", strings.Repeat("ж", 100_000)+".txt", []byte("text")).Want(t, http.StatusCreated)
	if took := time.Since(began); took > 2*time.Second {
		t.Fatalf("a long name takes %v", took)
	}
	name := show(t, client, actionPath(id))["files"].([]any)[0].(object)["name"].(string)
	want(t, "letters of the name", len([]rune(name)), 255)
	want(t, "its end", strings.HasSuffix(name, "ж.txt"), true)
}

func TestAUTH_18_ATextOverItsLimitIsToldAboutOnItsField(t *testing.T) {
	client := apptest.New(t).SignedIn(t, owner)
	company := addCompany(t, client, "Альфа")
	client.Post(t, fmt.Sprintf("/companies/%d/comments", company), object{"body": strings.Repeat("ж", 100_000)}).
		Want(t, http.StatusUnprocessableEntity)
}

// startUpload sends the beginning of a file to a server and returns its connection.
func startUpload(t *testing.T, client *apptest.Client, server *httptest.Server, path, content string, length int) net.Conn {
	t.Helper()
	conn, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	head := "--x\r\nContent-Disposition: form-data; name=\"file\"; filename=\"a.txt\"\r\n\r\n"
	if _, err := fmt.Fprintf(conn, "POST /api%s HTTP/1.1\r\nHost: tracker\r\nCookie: %s\r\nContent-Type: multipart/form-data; boundary=x\r\n"+
		"Content-Length: %d\r\n\r\n%s%s", path, client.Cookie(), len(head)+length, head, content); err != nil {
		t.Fatal(err)
	}
	return conn
}

func TestAUTH_19_AnUploadHasMoreTimeThanOtherBodies(t *testing.T) {
	const bodyTime = 100 * time.Millisecond
	env := apptest.New(t, func(config *app.Config) { config.BodyTime = bodyTime })
	client := env.SignedIn(t, owner)
	id := add(t, client, "/actions", interview(nil))
	server := httptest.NewServer(env.App.Handler())
	// After the connection, which is closed by a cleanup added later
	t.Cleanup(server.Close)
	const end = "\r\n--x--\r\n"
	conn := startUpload(t, client, server, actionPath(id)+"/files", "te", 4+len(end))
	time.Sleep(5 * bodyTime)
	if _, err := io.WriteString(conn, "xt"+end); err != nil {
		t.Fatal(err)
	}
	answer, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = answer.Body.Close()
	want(t, "status", answer.StatusCode, http.StatusCreated)
}

// inAHurry sends a request that does not wait for its turn.
func inAHurry(t *testing.T, client *apptest.Client, method, path, body string) *apptest.Response {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	request := httptest.NewRequestWithContext(ctx, method, apptest.PublicURL+"/api"+path, strings.NewReader(body))
	return client.Send(t, request)
}

func TestAUTH_20_OneAccountHasALimitOfRequestsAtOnce(t *testing.T) {
	env := apptest.New(t)
	client, other := env.SignedIn(t, owner), env.SignedIn(t, "second@example.com")
	id := add(t, client, "/actions", interview(nil))
	server := httptest.NewServer(env.App.Handler())
	// After the connections, which are closed by the cleanups added later
	t.Cleanup(server.Close)
	uploads := make([]net.Conn, limit.RequestsAtOnce)
	for i := range uploads {
		inAHurry(t, client, http.MethodGet, "/user", "").Want(t, http.StatusOK)
		uploads[i] = startUpload(t, client, server, actionPath(id)+"/files", "", 1000)
	}
	code := 0
	for range 100 {
		if code = inAHurry(t, client, http.MethodGet, "/user", "").Code; code != http.StatusOK {
			break
		}
	}
	want(t, "status with every place taken", code, http.StatusTooManyRequests)
	other.Get(t, "/user").Want(t, http.StatusOK)
	_ = uploads[0].Close()
	// This one waits for its turn
	client.Get(t, "/user").Want(t, http.StatusOK)
}

func TestAUTH_20_PasswordsAreCheckedAFewAtOnce(t *testing.T) {
	env := apptest.New(t, func(config *app.Config) { config.PasswordCost = 13 })
	attempt := func(name string) string { return `{"email":"` + name + `@example.com","password":"wrong password"}` }
	code := 0
	// A machine under load may start the first checks late: then once more
	for round := 0; round < 3 && code != http.StatusServiceUnavailable; round++ {
		var checks sync.WaitGroup
		for i := range limit.PasswordsAtOnce {
			checks.Go(func() {
				sendRaw(t, env.Guest(), http.MethodPost, "/login", attempt(fmt.Sprint(round, "-", i)))
			})
		}
		time.Sleep(100 * time.Millisecond)
		code = inAHurry(t, env.Guest(), http.MethodPost, "/login", attempt(fmt.Sprint(round, "-late"))).Code
		checks.Wait()
	}
	want(t, "status of one more sign-in", code, http.StatusServiceUnavailable)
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
	id := add(t, client, "/actions", interview(nil))
	client.Upload(t, actionPath(id)+"/files", "a.txt", []byte("text")).Want(t, http.StatusCreated)
	for _, path := range []string{"/user", "/companies/5", "/none", "/action-files/1"} {
		headers := client.Get(t, path).Header
		want(t, path, fmt.Sprint(headers.Get("Cache-Control"), " ", headers.Get("X-Content-Type-Options")), "no-store nosniff")
	}
}
