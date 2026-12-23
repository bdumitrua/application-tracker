// Package webui serves the built interface.
package webui

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

const index = "index.html"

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
