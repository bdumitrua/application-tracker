// Package app puts an instance together: the services, their routes and the embedded UI.
package app

import (
	"context"
	"crypto/rand"
	"fmt"
	"io/fs"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/account"
	"github.com/bdumitrua/application-tracker-go/internal/action"
	"github.com/bdumitrua/application-tracker-go/internal/application"
	"github.com/bdumitrua/application-tracker-go/internal/comment"
	"github.com/bdumitrua/application-tracker-go/internal/company"
	"github.com/bdumitrua/application-tracker-go/internal/db"
	"github.com/bdumitrua/application-tracker-go/internal/dictionary"
	"github.com/bdumitrua/application-tracker-go/internal/files"
	"github.com/bdumitrua/application-tracker-go/internal/httpx"
	"github.com/bdumitrua/application-tracker-go/internal/limit"
	"github.com/bdumitrua/application-tracker-go/internal/mailing"
	"github.com/bdumitrua/application-tracker-go/internal/resume"
	"github.com/bdumitrua/application-tracker-go/internal/settings"
	"github.com/bdumitrua/application-tracker-go/internal/webui"
)

// passwordCost is the bcrypt cost of new passwords.
const passwordCost = 12

// mailingPeriod is how often the mailings are looked through: the shortest pause between two chats is 5 seconds.
const mailingPeriod = 5 * time.Second

// Config is what an instance needs besides its database.
type Config struct {
	// DataDir is the folder with the database and the uploaded files.
	DataDir string
	// PublicURL is the address people open, without a trailing slash; Telegram messages link to it.
	PublicURL string
	// TrustedProxies may name the client in X-Forwarded-For.
	TrustedProxies []netip.Prefix
	// Now is the clock.
	Now func() time.Time
	// UI is the built interface: index.html and its assets.
	UI fs.FS
	// Notifier sends the reminders; nil in an instance without a bot.
	Notifier settings.Notifier
	// Telegram posts the mailings as the Telegram users of the accounts; nil without the keys of the Telegram API.
	Telegram mailing.Telegram
	// Random replaces the source of random delays and orders, for tests.
	Random mailing.Random
	// PasswordCost replaces the bcrypt cost, for tests.
	PasswordCost int
	// BodyTime replaces limit.BodyTime, for tests.
	BodyTime time.Duration
}

// App is a running instance.
type App struct {
	Accounts *account.Service
	Mailings *mailing.Service

	config  Config
	conn    *db.DB
	files   *files.Store
	actions *action.Service
	auth    *account.HTTP
	mux     *http.ServeMux
	guarded []string
	opened  []string

	requests *limit.Counter
	atOnce   *limit.Gate
}

// New builds an instance over an open database.
func New(config Config, conn *db.DB) (*App, error) {
	if config.Now == nil {
		config.Now = time.Now
	}
	if config.PasswordCost == 0 {
		config.PasswordCost = passwordCost
	}
	if config.BodyTime == 0 {
		config.BodyTime = limit.BodyTime
	}
	if config.Random == nil {
		config.Random = randomBelow
	}
	config.PublicURL = strings.TrimSuffix(config.PublicURL, "/")
	public, err := url.Parse(config.PublicURL)
	if err != nil {
		return nil, fmt.Errorf("read the public address: %w", err)
	}
	accounts, err := account.New(conn, config.Now, config.PasswordCost)
	if err != nil {
		return nil, err
	}
	store, err := files.OpenStore(config.DataDir)
	if err != nil {
		return nil, err
	}
	a := &App{
		Accounts: accounts, config: config, conn: conn, files: store, mux: http.NewServeMux(),
		requests: limit.NewCounter(config.Now, limit.RequestsPerMinute, time.Minute),
		atOnce:   limit.NewGate(limit.RequestsAtOnce, limit.Patience),
	}
	a.auth = &account.HTTP{Accounts: accounts, Secure: public.Scheme == "https", Client: a.clientOf}
	a.routes()
	return a, nil
}

func (a *App) routes() {
	a.open("POST /login", a.auth.SignIn)
	a.open("GET /health", func(w http.ResponseWriter, _ *http.Request) error { return httpx.NoContent(w) })
	a.handle("POST /logout", a.auth.SignOut)
	a.handle("GET /user", a.auth.Me)

	resumes := resume.New(a.conn, a.config.Now, a.files)
	resumes.Routes(a.handle)
	dictionary.New(a.conn, resumes.List).Routes(a.handle)

	companies := company.New(a.conn, a.config.Now)
	companies.Routes(a.handle)
	application.New(a.conn, a.config.Now, companies).Routes(a.handle)
	comment.New(a.conn, a.config.Now).Routes(a.handle)

	a.actions = action.New(a.conn, a.config.Now, a.files, a.config.Notifier, a.config.PublicURL)
	a.actions.Routes(a.handle)
	a.Mailings = mailing.New(a.conn, a.config.Now, a.files, a.config.Telegram, a.config.Notifier, a.config.Random)
	a.Mailings.Routes(a.handle)
	settings.New(a.conn, a.config.Now, a.config.Notifier, a.actions.SettingsChanged, a.Mailings.SettingsChanged).Routes(a.handle)

	a.mux.Handle("/", webui.New(a.config.UI))
	a.mux.Handle("/api/", bounded("", httpx.Handler(func(http.ResponseWriter, *http.Request) error { return httpx.ErrNotFound })))
}

// randomBelow returns a random number from 0 up to limit, limit excluded.
func randomBelow(limit int64) int64 {
	number, err := rand.Int(rand.Reader, big.NewInt(limit))
	if err != nil {
		// crypto/rand does not fail on the systems the tracker runs on
		panic(err)
	}
	return number.Int64()
}

// Guarded returns the patterns of the routes that need a session, without the /api prefix.
func (a *App) Guarded() []string { return slices.Clone(a.guarded) }

// Open returns the patterns of the routes that need no session.
func (a *App) Open() []string { return slices.Clone(a.opened) }

// handle mounts an API route for signed-in accounts.
func (a *App) handle(pattern string, handler httpx.Handler) {
	a.guarded = append(a.guarded, pattern)
	a.mount(pattern, a.auth.Guard(a.limited(handler)))
}

// open mounts an API route anyone may call.
func (a *App) open(pattern string, handler httpx.Handler) {
	a.opened = append(a.opened, pattern)
	a.mount(pattern, handler)
}

func (a *App) mount(pattern string, handler http.Handler) {
	method, path, _ := strings.Cut(pattern, " ")
	a.mux.Handle(method+" /api"+path, bounded(pattern, handler))
}

// Run does the background work of the instance until ctx ends.
func (a *App) Run(ctx context.Context) {
	var jobs sync.WaitGroup
	jobs.Go(func() { every(ctx, time.Hour, "drop expired sessions", a.Accounts.DropExpired) })
	jobs.Go(func() { every(ctx, time.Minute, "send reminders", a.SendReminders) })
	jobs.Go(func() {
		var sending sync.WaitGroup
		every(ctx, mailingPeriod, "send mailings", func(ctx context.Context) error {
			return a.Mailings.Begin(ctx, &sending, func(err error) { slog.Error("job failed", "job", "send mailings", "error", err) })
		})
		sending.Wait()
	})
	jobs.Wait()
}

// SendReminders sends the reminders that are due.
func (a *App) SendReminders(ctx context.Context) error { return a.actions.SendDue(ctx) }

// SendMailings plans and sends the posts of mailings that are due, and returns when they are out.
func (a *App) SendMailings(ctx context.Context) error { return a.Mailings.SendDue(ctx) }

// every runs a job now and then once a period until ctx ends. A failure is logged, and the next run tries again.
func every(ctx context.Context, period time.Duration, name string, job func(ctx context.Context) error) {
	ticker := time.NewTicker(period)
	defer ticker.Stop()
	for {
		if err := job(ctx); err != nil && ctx.Err() == nil {
			slog.Error("background job failed", "job", name, "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Handler serves the instance.
func (a *App) Handler() http.Handler {
	// A write a browser sends on behalf of another site is refused by its Sec-Fetch-Site or Origin header
	guard := http.NewCrossOriginProtection()
	// Behind a proxy that changes the Host header the address in the browser is known only from the settings
	if public, err := url.Parse(a.config.PublicURL); err == nil {
		if err := guard.AddTrustedOrigin(public.Scheme + "://" + public.Host); err != nil {
			slog.Warn("the public address is not an origin", "error", err)
		}
	}
	guard.SetDenyHandler(httpx.Handler(func(http.ResponseWriter, *http.Request) error {
		return &httpx.Error{Status: http.StatusForbidden, Message: "Запрос с другого сайта отклонён"}
	}))
	handler := guard.Handler(a.mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// First of all: what no route reads has to arrive too, before the connection takes the next request
		expectBody(w, r, a.config.BodyTime)
		handler.ServeHTTP(w, r)
	})
}

// clientOf names the browser for the limits by its address: the peer itself, or the last address a trusted proxy added.
func (a *App) clientOf(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	peer, err := netip.ParseAddr(host)
	if err != nil {
		return host
	}
	for _, proxy := range a.config.TrustedProxies {
		if !proxy.Contains(peer.Unmap()) {
			continue
		}
		forwarded := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
		if address, err := netip.ParseAddr(strings.TrimSpace(forwarded[len(forwarded)-1])); err == nil {
			return client(address)
		}
	}
	return client(peer)
}
