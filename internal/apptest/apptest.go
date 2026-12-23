// Package apptest runs a whole instance over a temporary data folder, so tests talk to it as a browser does.
package apptest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/bdumitrua/application-tracker-go/internal/account"
	"github.com/bdumitrua/application-tracker-go/internal/app"
	"github.com/bdumitrua/application-tracker-go/internal/db"
)

// Password is the password of every account made by SignedIn.
const Password = "correct horse"

// PublicURL is the address of the instance in tests.
const PublicURL = "http://tracker.test"

// Clock is a clock a test moves by hand.
type Clock struct {
	mu  sync.Mutex
	now time.Time
}

// Now returns the current moment of the clock.
func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

// Set moves the clock to a moment.
func (c *Clock) Set(moment time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = moment
}

// Add moves the clock forward.
func (c *Clock) Add(step time.Duration) { c.Set(c.Now().Add(step)) }

// Env is an instance under test.
type Env struct {
	App   *app.App
	DB    *db.DB
	Clock *Clock
	// Dir is the data folder.
	Dir string

	config app.Config
}

// New starts an instance on Monday 2026-01-05 12:00 UTC; options change its config first.
func New(t *testing.T, options ...func(*app.Config)) *Env {
	t.Helper()
	env := &Env{Clock: &Clock{now: time.Date(2026, 1, 5, 12, 0, 0, 0, time.UTC)}, Dir: t.TempDir()}
	env.config = app.Config{
		DataDir: env.Dir, PublicURL: PublicURL, Now: env.Clock.Now, PasswordCost: bcrypt.MinCost,
		UI: fstest.MapFS{"index.html": {Data: []byte("<!doctype html>")}},
	}
	for _, option := range options {
		option(&env.config)
	}
	env.start(t)
	return env
}

// start opens the instance in its data folder.
func (e *Env) start(t *testing.T) {
	t.Helper()
	conn, err := db.Open(context.Background(), e.Dir)
	if err != nil {
		t.Fatalf("open the database: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	e.DB = conn
	if e.App, err = app.New(e.config, conn); err != nil {
		t.Fatalf("build the app: %v", err)
	}
}

// Restart stops the instance and starts it again on the same data; its clients keep their cookies.
func (e *Env) Restart(t *testing.T) {
	t.Helper()
	if err := e.DB.Close(); err != nil {
		t.Fatalf("close the database: %v", err)
	}
	e.start(t)
}

// AddUser creates an account with Password.
func (e *Env) AddUser(t *testing.T, email string) account.User {
	t.Helper()
	user, err := e.App.Accounts.Create(context.Background(), email, Password)
	if err != nil {
		t.Fatalf("add %s: %v", email, err)
	}
	return user
}

// SignedIn creates an account and returns its browser.
func (e *Env) SignedIn(t *testing.T, email string) *Client {
	t.Helper()
	client := &Client{env: e, User: e.AddUser(t, email)}
	client.Post(t, "/login", map[string]any{"email": email, "password": Password}).Want(t, http.StatusOK)
	return client
}

// Guest returns a browser without a session.
func (e *Env) Guest() *Client { return &Client{env: e} }

// Client is a browser: it keeps the cookie the instance gave it.
type Client struct {
	User account.User
	// RemoteAddr is the address requests come from.
	RemoteAddr string
	// Header is added to every request.
	Header http.Header

	env    *Env
	cookie *http.Cookie
}

// Cookie is the header with the session, for a request the test writes itself.
func (c *Client) Cookie() string { return c.cookie.Name + "=" + c.cookie.Value }

// Response is an answer of the instance.
type Response struct {
	Code   int
	Header http.Header
	Body   []byte
}

// Do sends a request to a path under /api; a body that is not nil goes as JSON.
func (c *Client) Do(t *testing.T, method, path string, body any) *Response {
	t.Helper()
	var payload bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&payload).Encode(body); err != nil {
			t.Fatalf("encode the body: %v", err)
		}
	}
	request := httptest.NewRequest(method, PublicURL+"/api"+path, &payload)
	request.Header.Set("Content-Type", "application/json")
	return c.Send(t, request)
}

// Send sends a request made by the test.
func (c *Client) Send(t *testing.T, request *http.Request) *Response {
	t.Helper()
	if c.RemoteAddr != "" {
		request.RemoteAddr = c.RemoteAddr
	}
	for name, values := range c.Header {
		request.Header[name] = values
	}
	if c.cookie != nil {
		request.AddCookie(c.cookie)
	}
	recorder := httptest.NewRecorder()
	c.env.App.Handler().ServeHTTP(recorder, request)
	result := recorder.Result()
	defer func() { _ = result.Body.Close() }()
	for _, cookie := range result.Cookies() {
		c.cookie = cookie
	}
	return &Response{Code: recorder.Code, Header: recorder.Header(), Body: recorder.Body.Bytes()}
}

// Over sends a request to a path under /api of a server at address, with a body when it is not empty, and returns the
// status: what a connection does is seen only there.
func (c *Client) Over(t *testing.T, address, method, path, body string) int {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), method, address+"/api"+path, strings.NewReader(body))
	if err != nil {
		t.Errorf("make a request: %v", err)
		return 0
	}
	request.Header.Set("Content-Type", "application/json")
	if c.cookie != nil {
		request.AddCookie(c.cookie)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Errorf("%s %s: %v", method, path, err)
		return 0
	}
	_, _ = io.Copy(io.Discard, response.Body)
	_ = response.Body.Close()
	return response.StatusCode
}

// Upload posts a file as a form does.
func (c *Client) Upload(t *testing.T, path, name string, content []byte) *Response {
	t.Helper()
	var payload bytes.Buffer
	form := multipart.NewWriter(&payload)
	part, err := form.CreateFormFile("file", name)
	if err == nil {
		_, err = part.Write(content)
	}
	if err = errors.Join(err, form.Close()); err != nil {
		t.Fatalf("write the form: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, PublicURL+"/api"+path, &payload)
	request.Header.Set("Content-Type", form.FormDataContentType())
	return c.Send(t, request)
}

// Get sends a GET request.
func (c *Client) Get(t *testing.T, path string) *Response {
	t.Helper()
	return c.Do(t, http.MethodGet, path, nil)
}

// Post sends a POST request.
func (c *Client) Post(t *testing.T, path string, body any) *Response {
	t.Helper()
	return c.Do(t, http.MethodPost, path, body)
}

// Want fails the test unless the answer has the status.
func (r *Response) Want(t *testing.T, status int) *Response {
	t.Helper()
	if r.Code != status {
		t.Fatalf("status = %d, want %d; body: %s", r.Code, status, r.Body)
	}
	return r
}

// WantJSON fails the test unless the body is the same JSON value as want.
func (r *Response) WantJSON(t *testing.T, want string) {
	t.Helper()
	if got, expected := canonical(t, r.Body), canonical(t, []byte(want)); got != expected {
		t.Fatalf("body = %s\nwant   %s", got, expected)
	}
}

// Into decodes what the answer holds under "data".
func (r *Response) Into(t *testing.T, target any) {
	t.Helper()
	envelope := struct {
		Data any `json:"data"`
	}{Data: target}
	if err := json.Unmarshal(r.Body, &envelope); err != nil {
		t.Fatalf("decode %s: %v", r.Body, err)
	}
}

func canonical(t *testing.T, body []byte) string {
	t.Helper()
	var value any
	if err := json.Unmarshal(body, &value); err != nil {
		t.Fatalf("decode %q: %v", body, err)
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	return string(encoded)
}
