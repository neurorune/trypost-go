// Package web embeds the browser client. The assets are plain HTML, CSS and
// JavaScript with no build step, so the binary stays self-contained.
package web

import (
	"bytes"
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"
)

//go:embed assets
var embedded embed.FS

// Handler serves the embedded client. Unknown paths fall back to index.html so
// deep links such as /calendar work on a reload.
func Handler() http.Handler {
	sub, err := fs.Sub(embedded, "assets")
	if err != nil {
		panic(err)
	}
	index, err := fs.ReadFile(sub, "index.html")
	if err != nil {
		panic(err)
	}
	files := http.FileServer(http.FS(sub))
	serveIndex := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Content-Security-Policy",
			"default-src 'self'; img-src 'self' https: data: http:; style-src 'self' 'unsafe-inline'; script-src 'self'; connect-src 'self'; frame-ancestors 'none'")
		http.ServeContent(w, r, "index.html", time.Time{}, bytes.NewReader(index))
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if name == "" || name == "." || name == "index.html" {
			serveIndex(w, r)
			return
		}
		// index.html references /assets/app.js and /assets/styles.css, but
		// the embedded filesystem is rooted at the assets directory itself.
		if asset, ok := strings.CutPrefix(name, "assets/"); ok {
			name = asset
		}
		if _, err := fs.Stat(sub, name); err != nil {
			// Client-side routes have no extension. Missing files (including
			// any /assets/* path) are genuine 404s.
			if strings.Contains(path.Base(name), ".") {
				http.NotFound(w, r)
				return
			}
			serveIndex(w, r)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=3600")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		clone := r.Clone(r.Context())
		clone.URL.Path = "/" + name
		files.ServeHTTP(w, clone)
	})
}
