package app

import (
	"net/http"
	"net/netip"
	"strconv"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/account"
	"github.com/bdumitrua/application-tracker-go/internal/httpx"
	"github.com/bdumitrua/application-tracker-go/internal/limit"
)

// bodies are the routes with another limit of the body than limit.ShortBody.
var bodies = map[string]int64{
	"POST /login": limit.SignInBody,

	"POST /applications/{id}/comments": limit.TextBody,
	"POST /companies/{id}/comments":    limit.TextBody,
	"PUT /comments/{id}":               limit.TextBody,
	"POST /resumes/{id}/versions":      limit.TextBody,
	"POST /mailings/preview":           limit.TextBody,

	"POST /applications":      limit.RecordBody,
	"PUT /applications/{id}":  limit.RecordBody,
	"POST /companies":         limit.RecordBody,
	"PUT /companies/{id}":     limit.RecordBody,
	"POST /actions":           limit.RecordBody,
	"PUT /actions/{id}":       limit.RecordBody,
	"POST /mailings":          limit.RecordBody,
	"PUT /mailings/{id}":      limit.RecordBody,
	"POST /custom-fields":     limit.RecordBody,
	"PUT /custom-fields/{id}": limit.RecordBody,
}

// uploads are the routes that take a file: files.Store.Receive limits its size.
var uploads = map[string]bool{
	"POST /actions/{id}/files": true,
	"POST /resumes/{id}/files": true,
	"POST /mailing-files":      true,
}

// bounded limits the body of a route and keeps its answers out of the caches of browsers and proxies.
func bounded(pattern string, next http.Handler) http.Handler {
	size, ok := bodies[pattern]
	if !ok {
		size = limit.ShortBody
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if uploads[pattern] {
			expectBody(w, r, limit.UploadTime)
		} else {
			r.Body = http.MaxBytesReader(w, r.Body, size)
		}
		next.ServeHTTP(w, r)
	})
}

// expectBody gives the client time to send the body. A request without one gets no deadline: its connection is already
// being read, to learn when the browser leaves. The server ends the deadline itself once the body is read.
func expectBody(w http.ResponseWriter, r *http.Request, within time.Duration) {
	if r.Body != nil && r.Body != http.NoBody {
		// Only the recorder of a test has no deadlines
		_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(within))
	}
}

// limited counts the requests of the signed-in account.
func (a *App) limited(next httpx.Handler) httpx.Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		key := strconv.FormatInt(account.Current(r.Context()).ID, 10)
		if !a.requests.Take(key) {
			return httpx.ErrTooFrequent
		}
		leave, ok := a.atOnce.Enter(r.Context(), key)
		if !ok {
			return httpx.ErrTooFrequent
		}
		defer leave()
		return next(w, r)
	}
}

// client names who asks for the limits: an address, or the network of an IPv6 one, because a provider gives every home
// a whole /64.
func client(address netip.Addr) string {
	address = address.Unmap()
	if network, err := address.Prefix(64); err == nil && address.Is6() {
		return network.String()
	}
	return address.String()
}
