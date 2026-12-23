// Package app puts an instance together: the services, their routes and the embedded UI.
package app

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/account"
	"github.com/bdumitrua/application-tracker-go/internal/dictionary"
	"github.com/bdumitrua/application-tracker-go/internal/httpx"
	"github.com/bdumitrua/application-tracker-go/internal/webui"
)

// passwordCost is the bcrypt cost of new passwords.
const passwordCost = 12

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
	// PasswordCost replaces the bcrypt cost, for tests.
	PasswordCost int
}

// App is a running instance.
type App struct {
	Accounts *account.Service

	config  Config
	conn    *sql.DB
	auth    *account.HTTP
	mux     *http.ServeMux
	guarded []string
}

// New builds an instance over an open database.
func New(config Config, conn *sql.DB) (*App, error) {
	if config.Now == nil {
		config.Now = time.Now
	}
	if config.PasswordCost == 0 {
		config.PasswordCost = passwordCost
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
	a := &App{Accounts: accounts, config: config, conn: conn, mux: http.NewServeMux()}
	a.auth = &account.HTTP{Accounts: accounts, Secure: public.Scheme == "https", ClientIP: a.clientIP}
	a.routes()
	return a, nil
}

func (a *App) routes() {
	a.open("POST /login", a.auth.SignIn)
	a.open("GET /health", func(w http.ResponseWriter, _ *http.Request) error { return httpx.NoContent(w) })
	a.handle("POST /logout", a.auth.SignOut)
	a.handle("GET /user", a.auth.Me)

	// Resumes are not written yet: the list is empty until then
	dictionary.New(a.conn, func(context.Context) (any, error) { return []any{}, nil }).Routes(a.handle)

	a.mux.Handle("/", webui.New(a.config.UI))
	a.mux.Handle("/api/", httpx.Handler(func(http.ResponseWriter, *http.Request) error { return httpx.ErrNotFound }))
}

// Guarded returns the patterns of the routes that need a session, without the /api prefix.
func (a *App) Guarded() []string { return slices.Clone(a.guarded) }

// handle mounts an API route for signed-in accounts.
func (a *App) handle(pattern string, handler httpx.Handler) {
	a.guarded = append(a.guarded, pattern)
	a.mount(pattern, a.auth.Guard(handler))
}

// open mounts an API route anyone may call.
func (a *App) open(pattern string, handler httpx.Handler) {
	a.mount(pattern, handler)
}

func (a *App) mount(pattern string, handler http.Handler) {
	method, path, _ := strings.Cut(pattern, " ")
	a.mux.Handle(method+" /api"+path, handler)
}

// Run does the background work of the instance until ctx ends.
func (a *App) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		if err := a.Accounts.DropExpired(ctx); err != nil && ctx.Err() == nil {
			slog.Error("drop expired sessions", "error", err)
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
	guard.SetDenyHandler(httpx.Handler(func(http.ResponseWriter, *http.Request) error {
		return &httpx.Error{Status: http.StatusForbidden, Message: "Запрос с другого сайта отклонён"}
	}))
	return guard.Handler(a.mux)
}

// clientIP is the address of the browser: the peer itself, or the last address a trusted proxy added.
func (a *App) clientIP(r *http.Request) string {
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
		if client, err := netip.ParseAddr(strings.TrimSpace(forwarded[len(forwarded)-1])); err == nil {
			return client.Unmap().String()
		}
	}
	return peer.Unmap().String()
}
