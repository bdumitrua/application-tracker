package app_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/account"
	"github.com/bdumitrua/application-tracker-go/internal/app"
	"github.com/bdumitrua/application-tracker-go/internal/apptest"
)

const (
	owner   = "owner@example.com"
	tooMany = `{"message":"Слишком много попыток, попробуйте через минуту"}`
	wrong   = `{"message":"Неверный email или пароль","errors":{"email":["Неверный email или пароль"]}}`
)

func signIn(t *testing.T, client *apptest.Client, email, password string) *apptest.Response {
	t.Helper()
	return client.Post(t, "/login", map[string]any{"email": email, "password": password})
}

func TestAUTH_1_EveryRouteAnswers401ToAGuest(t *testing.T) {
	env := apptest.New(t)
	for _, pattern := range env.App.Guarded() {
		method, path, _ := strings.Cut(pattern, " ")
		path = strings.NewReplacer("{", "", "}", "").Replace(path)
		t.Run(pattern, func(t *testing.T) {
			env.Guest().Do(t, method, path, nil).Want(t, http.StatusUnauthorized).
				WantJSON(t, `{"message":"Войдите в аккаунт"}`)
		})
	}
}

func TestAUTH_2_RightPasswordSignsIn(t *testing.T) {
	env := apptest.New(t)
	user := env.AddUser(t, owner)
	guest := env.Guest()

	signIn(t, guest, "  Owner@Example.com ", apptest.Password).Want(t, http.StatusOK).
		WantJSON(t, `{"data":{"id":1,"email":"owner@example.com"}}`)
	var me account.User
	guest.Get(t, "/user").Want(t, http.StatusOK).Into(t, &me)
	if me != user {
		t.Fatalf("user = %+v, want %+v", me, user)
	}
}

func TestAUTH_2_WrongPasswordAndUnknownEmailGetTheSameAnswer(t *testing.T) {
	env := apptest.New(t)
	env.AddUser(t, owner)
	signIn(t, env.Guest(), owner, "wrong password").Want(t, http.StatusUnprocessableEntity).WantJSON(t, wrong)
	signIn(t, env.Guest(), "nobody@example.com", apptest.Password).Want(t, http.StatusUnprocessableEntity).WantJSON(t, wrong)
}

func TestAUTH_2_AWriteFromAnotherSiteIsRefused(t *testing.T) {
	env := apptest.New(t)
	client := env.SignedIn(t, owner)
	client.Header = http.Header{"Origin": {"https://evil.example"}}
	client.Post(t, "/logout", nil).Want(t, http.StatusForbidden).
		WantJSON(t, `{"message":"Запрос с другого сайта отклонён"}`)

	client.Header = http.Header{"Origin": {apptest.PublicURL}}
	client.Get(t, "/user").Want(t, http.StatusOK)
	client.Post(t, "/logout", nil).Want(t, http.StatusNoContent)
}

func TestAUTH_3_TheSixthAttemptAfterFiveFailuresIsRefused(t *testing.T) {
	env := apptest.New(t)
	env.AddUser(t, owner)
	for range 5 {
		signIn(t, env.Guest(), owner, "wrong password").Want(t, http.StatusUnprocessableEntity)
	}
	signIn(t, env.Guest(), owner, apptest.Password).Want(t, http.StatusTooManyRequests).WantJSON(t, tooMany)

	env.Clock.Add(59 * time.Second)
	signIn(t, env.Guest(), owner, apptest.Password).Want(t, http.StatusTooManyRequests)
	env.Clock.Add(time.Second)
	signIn(t, env.Guest(), owner, apptest.Password).Want(t, http.StatusOK)
}

func TestAUTH_3_ASuccessForgetsEarlierFailures(t *testing.T) {
	env := apptest.New(t)
	env.AddUser(t, owner)
	for range 2 {
		for range 4 {
			signIn(t, env.Guest(), owner, "wrong password").Want(t, http.StatusUnprocessableEntity)
		}
		signIn(t, env.Guest(), owner, apptest.Password).Want(t, http.StatusOK)
	}
}

func TestAUTH_3_TheLimitIsPerEmailAndAddress(t *testing.T) {
	env := apptest.New(t, func(config *app.Config) {
		config.TrustedProxies = []netip.Prefix{netip.MustParsePrefix("192.0.2.10/32")}
	})
	env.AddUser(t, owner)
	env.AddUser(t, "second@example.com")
	from := func(peer, forwarded string) *apptest.Client {
		client := env.Guest()
		client.RemoteAddr = peer
		client.Header = http.Header{"X-Forwarded-For": {forwarded}}
		return client
	}
	for range 5 {
		signIn(t, from("192.0.2.10:1", "198.51.100.1"), owner, "wrong password").Want(t, http.StatusUnprocessableEntity)
	}
	signIn(t, from("192.0.2.10:1", "198.51.100.1"), owner, apptest.Password).Want(t, http.StatusTooManyRequests)
	// An address the client itself put first changes nothing: only what the proxy added counts
	signIn(t, from("192.0.2.10:1", "203.0.113.9, 198.51.100.1"), owner, apptest.Password).Want(t, http.StatusTooManyRequests)
	// Neither does the header of a peer that is not a proxy
	signIn(t, from("198.51.100.1:1", "203.0.113.9"), owner, apptest.Password).Want(t, http.StatusTooManyRequests)

	signIn(t, from("192.0.2.10:1", "198.51.100.1"), "second@example.com", apptest.Password).Want(t, http.StatusOK)
	signIn(t, from("192.0.2.10:1", "198.51.100.2"), owner, apptest.Password).Want(t, http.StatusOK)
}

func TestAUTH_4_LogoutEndsTheSession(t *testing.T) {
	env := apptest.New(t)
	client := env.SignedIn(t, owner)
	before := *client
	client.Post(t, "/logout", nil).Want(t, http.StatusNoContent)
	before.Get(t, "/user").Want(t, http.StatusUnauthorized)
}

func TestAUTH_16_ASessionLives30DaysAfterItsLastUse(t *testing.T) {
	env := apptest.New(t)
	client := env.SignedIn(t, owner)
	day := 24 * time.Hour
	env.Clock.Add(29 * day)
	client.Get(t, "/user").Want(t, http.StatusOK)
	env.Clock.Add(29 * day)
	client.Get(t, "/user").Want(t, http.StatusOK)
	env.Clock.Add(30 * day)
	client.Get(t, "/user").Want(t, http.StatusUnauthorized)
}

func TestAUTH_16_AChangedPasswordEndsTheSessions(t *testing.T) {
	env := apptest.New(t)
	client := env.SignedIn(t, owner)
	other := env.SignedIn(t, "second@example.com")
	if err := env.App.Accounts.SetPassword(context.Background(), owner, "another password"); err != nil {
		t.Fatalf("set the password: %v", err)
	}
	client.Get(t, "/user").Want(t, http.StatusUnauthorized)
	other.Get(t, "/user").Want(t, http.StatusOK)
	signIn(t, env.Guest(), owner, "another password").Want(t, http.StatusOK)
}

func TestAUTH_9_OneEmailIsTakenOnce(t *testing.T) {
	env := apptest.New(t)
	var created atomic.Int32
	var commands sync.WaitGroup
	for range 8 {
		commands.Go(func() {
			_, err := env.App.Accounts.Create(context.Background(), owner, apptest.Password)
			if err == nil {
				created.Add(1)
			} else if !errors.Is(err, account.ErrEmailTaken) {
				t.Errorf("error = %v, want %v", err, account.ErrEmailTaken)
			}
		})
	}
	commands.Wait()
	want(t, "accounts", created.Load(), 1)
}

func TestAUTH_16_ALongWriteDoesNotEndTheReads(t *testing.T) {
	env := apptest.New(t)
	client := env.SignedIn(t, owner)
	env.Clock.Add(2 * time.Hour)
	writing, err := env.DB.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	// The session waits for its renewal, which is not worth an error
	began := time.Now()
	client.Get(t, "/dictionaries").Want(t, http.StatusOK)
	if waited := time.Since(began); waited > 5*time.Second {
		t.Errorf("a read waited %v for the renewal", waited)
	}
	if err := writing.Rollback(); err != nil {
		t.Fatal(err)
	}
	if cookie := client.Get(t, "/dictionaries").Want(t, http.StatusOK).Header.Get("Set-Cookie"); cookie == "" {
		t.Fatal("the session was not prolonged by the next request")
	}
}

func TestTheSessionCookieIsForHTTPSWhenTheInstanceIs(t *testing.T) {
	for address, secure := range map[string]bool{"https://tracker.example.com": true, "http://192.0.2.1:8080": false} {
		env := apptest.New(t, func(config *app.Config) { config.PublicURL = address })
		env.AddUser(t, owner)
		cookie := signIn(t, env.Guest(), owner, apptest.Password).Want(t, http.StatusOK).Header.Get("Set-Cookie")
		if !strings.Contains(cookie, "HttpOnly") || !strings.Contains(cookie, "SameSite=Lax") ||
			strings.Contains(cookie, "Secure") != secure {
			t.Errorf("%s: cookie = %s", address, cookie)
		}
	}
}

func TestAUTH_1_OnlySignInAndHealthAreOpen(t *testing.T) {
	if got := apptest.New(t).App.Open(); !slices.Equal(got, []string{"POST /login", "GET /health"}) {
		t.Fatalf("open routes = %q", got)
	}
}

func TestAUTH_2_TheAddressOfTheInstanceIsNotAnotherSite(t *testing.T) {
	env := apptest.New(t)
	for origin, status := range map[string]int{apptest.PublicURL: http.StatusUnprocessableEntity, "http://other.test": http.StatusForbidden} {
		// A proxy replaced the Host header, so only the settings tell what the address is
		request := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/login", strings.NewReader(`{"email":"you@example.com","password":"wrong"}`))
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Origin", origin)
		env.Guest().Send(t, request).Want(t, status)
	}
}
