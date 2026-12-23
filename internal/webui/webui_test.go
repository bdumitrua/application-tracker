package webui_test

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/bdumitrua/application-tracker-go/internal/webui"
)

func TestAUTH_22_ThePageRunsOnlyItsOwnCode(t *testing.T) {
	recorder := httptest.NewRecorder()
	webui.New(fstest.MapFS{"index.html": {Data: []byte("page")}}).
		ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/applications/5", nil))
	policy := recorder.Header().Get("Content-Security-Policy")
	for _, rule := range []string{"default-src 'self'", "script-src 'self'", "connect-src 'self'", "frame-ancestors 'none'"} {
		if !slices.Contains(strings.Split(policy, "; "), rule) {
			t.Errorf("no %q in the policy %q", rule, policy)
		}
	}
	if got := recorder.Header().Get("Cross-Origin-Opener-Policy"); got != "same-origin" {
		t.Errorf("opener policy = %q", got)
	}
}

func TestServesFilesAndThePageForEveryOtherAddress(t *testing.T) {
	ui := webui.New(fstest.MapFS{
		"index.html":       {Data: []byte("page")},
		"icon.svg":         {Data: []byte("icon")},
		"assets/app-1a.js": {Data: []byte("script")},
	})
	const immutable = "public, max-age=31536000, immutable"
	tests := map[string]struct {
		method, path string
		status       int
		body, cache  string
	}{
		"root":            {http.MethodGet, "/", 200, "page", "no-cache"},
		"screen":          {http.MethodGet, "/applications/5?tab=notes", 200, "page", "no-cache"},
		"page by name":    {http.MethodGet, "/index.html", 301, "", "no-cache"},
		"folder":          {http.MethodGet, "/assets/", 200, "page", "no-cache"},
		"file":            {http.MethodGet, "/icon.svg", 200, "icon", "no-cache"},
		"asset":           {http.MethodGet, "/assets/app-1a.js", 200, "script", immutable},
		"asset that left": {http.MethodGet, "/assets/app-0f.js", 404, "404 page not found\n", ""},
		"outside":         {http.MethodGet, "/../../etc/passwd", 400, "invalid URL path\n", ""},
		"write":           {http.MethodPost, "/", 405, "method not allowed\n", ""},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			ui.ServeHTTP(recorder, httptest.NewRequest(test.method, test.path, nil))
			if recorder.Code != test.status || recorder.Body.String() != test.body {
				t.Fatalf("answer = %d %q, want %d %q", recorder.Code, recorder.Body, test.status, test.body)
			}
			if got := recorder.Header().Get("Cache-Control"); got != test.cache {
				t.Fatalf("cache = %q, want %q", got, test.cache)
			}
		})
	}
}
