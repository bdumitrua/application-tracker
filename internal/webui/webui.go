// Package webui serves the built interface.
package webui

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

const index = "index.html"

// policy lets the page run only what the build holds. Two libraries need the exceptions: Radix and FullCalendar add
// style elements, and FullCalendar carries its icon font inside its styles.
const policy = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; " +
	"font-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

// New serves the files of ui. Any other address answers with the page itself: the interface reads the address and
// shows the screen or its own "not found".
func New(ui fs.FS) http.Handler {
	files := http.FileServerFS(ui)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", policy)
		w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
		w.Header().Set("Referrer-Policy", "same-origin")

		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		info, err := fs.Stat(ui, name)
		isFile := err == nil && !info.IsDir() && name != index
		switch {
		case isFile && strings.HasPrefix(name, "assets/"):
			// The name of an asset changes with its content
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			files.ServeHTTP(w, r)
		case isFile:
			w.Header().Set("Cache-Control", "no-cache")
			files.ServeHTTP(w, r)
		case strings.HasPrefix(name, "assets/"):
			// A page from before an upgrade asks for a script that is gone: the page itself would not run as one
			http.NotFound(w, r)
		default:
			w.Header().Set("Cache-Control", "no-cache")
			http.ServeFileFS(w, r, ui, index)
		}
	})
}
