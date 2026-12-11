package app

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io/fs"
	"net/http"
	"strings"
	"text/template"
)

//go:embed data/static.json
var dataFS embed.FS

type assets struct {
	JS  string
	CSS string
}

type manifestEntry struct {
	File string   `json:"file"`
	CSS  []string `json:"css"`
}

// loadAssets resolves the two Vite entry points once. Everything else is read
// straight from the embedded public directory by the file server.
func loadAssets(public fs.FS) (assets, string, error) {
	raw, err := fs.ReadFile(public, "build/manifest.json")
	if err != nil {
		return assets{}, "", fmt.Errorf("read build manifest: %w", err)
	}
	var manifest map[string]manifestEntry
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return assets{}, "", fmt.Errorf("parse build manifest: %w", err)
	}
	var out assets
	if e, ok := manifest["resources/js/app.ts"]; ok {
		out.JS = "/build/" + e.File
	}
	if e, ok := manifest["resources/css/app.css"]; ok {
		out.CSS = "/build/" + e.File
	}
	if out.JS == "" {
		return out, "", errors.New("build manifest has no resources/js/app.ts entry")
	}
	sum := sha256.Sum256(raw)
	return out, hex.EncodeToString(sum[:])[:32], nil
}

func loadStaticData() (map[string]any, error) {
	raw, err := dataFS.ReadFile("data/static.json")
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// page is the Inertia page object, including the v3 merge and scroll metadata
// the Vue client reads for infinite lists.
type page struct {
	Component    string         `json:"component"`
	Props        map[string]any `json:"props"`
	URL          string         `json:"url"`
	Version      string         `json:"version"`
	SharedProps  []string       `json:"sharedProps,omitempty"`
	MergeProps   []string       `json:"mergeProps,omitempty"`
	MatchPropsOn []string       `json:"matchPropsOn,omitempty"`
	ScrollProps  map[string]any `json:"scrollProps,omitempty"`
}

// renderOptions carries the optional Inertia v3 metadata for list pages.
type renderOptions struct {
	Merge  []string
	Match  []string
	Scroll map[string]any
}

func (s *Server) render(w http.ResponseWriter, r *http.Request, sess *Session, u *User, component string, props map[string]any) {
	s.renderWith(w, r, sess, u, component, props, renderOptions{})
}

func isInertia(r *http.Request) bool {
	return strings.EqualFold(r.Header.Get("X-Inertia"), "true")
}

// render builds the shared props, hands them to the page and answers either
// with the Inertia JSON protocol or with the HTML shell.
func (s *Server) renderWith(w http.ResponseWriter, r *http.Request, sess *Session, u *User, component string, props map[string]any, opts renderOptions) {
	if props == nil {
		props = map[string]any{}
	}
	shared := s.sharedProps(r, sess, u)
	for k, v := range shared {
		if _, exists := props[k]; !exists {
			props[k] = v
		}
	}

	p := page{
		Component:    component,
		Props:        props,
		URL:          r.URL.RequestURI(),
		Version:      s.version,
		SharedProps:  sharedKeys,
		MergeProps:   opts.Merge,
		MatchPropsOn: opts.Match,
		ScrollProps:  opts.Scroll,
	}

	// Errors and flash are one-shot: the page that consumes them clears them.
	if sess != nil {
		sess.Errors = nil
		sess.Flash = map[string]any{}
		sess.dirty = true
	}

	if isInertia(r) {
		w.Header().Set("Vary", "X-Inertia")
		w.Header().Set("X-Inertia", "true")
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		enc := json.NewEncoder(w)
		w.WriteHeader(http.StatusOK)
		_ = enc.Encode(p)
		return
	}

	theme := "system"
	if u != nil && u.Theme != "" {
		theme = u.Theme
	}
	body, err := json.Marshal(p)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	data := shellData{
		Locale:   localeOf(u),
		Dir:      "ltr",
		Theme:    theme,
		Dark:     theme == "dark",
		CSRF:     sess.CSRF,
		Title:    "TryPost.it",
		JS:       s.assets.JS,
		CSS:      s.assets.CSS,
		PageJSON: string(body),
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Vary", "X-Inertia")
	if err := shellTemplate.Execute(w, data); err != nil {
		s.log.Error("render shell", "err", err)
	}
}

type shellData struct {
	Locale   string
	Dir      string
	Theme    string
	Dark     bool
	CSRF     string
	Title    string
	JS       string
	CSS      string
	PageJSON string
}

var shellTemplate = template.Must(template.New("shell").Parse(`<!DOCTYPE html>
<html lang="{{.Locale}}" dir="{{.Dir}}" data-theme="{{.Theme}}"{{if .Dark}} class="dark"{{end}}>
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="csrf-token" content="{{.CSRF}}">
<script>
(function () {
  var root = document.documentElement;
  var media = window.matchMedia('(prefers-color-scheme: dark)');
  var apply = function () {
    if (root.dataset.theme === 'system') {
      root.classList.toggle('dark', media.matches);
    }
  };
  apply();
  media.addEventListener('change', apply);
})();
</script>
<style>
html { background-color: #ffffff; color-scheme: light; }
html.dark { background-color: #111111; color-scheme: dark; }
.trypost-source { position: fixed; right: 6px; bottom: 4px; z-index: 2147483647; padding: 2px 5px; border-radius: 4px; font: 10px/1.4 ui-sans-serif, system-ui, sans-serif; color: inherit; opacity: .4; text-decoration: none; background: rgba(127,127,127,.10); }
.trypost-source:hover, .trypost-source:focus { opacity: .9; }
</style>
<title data-inertia>{{.Title}}</title>
<link rel="icon" href="/favicon.ico" sizes="any">
<link rel="icon" href="/favicon.svg" type="image/svg+xml">
<link rel="apple-touch-icon" href="/apple-touch-icon.png">
<link rel="preconnect" href="https://fonts.googleapis.com">
<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link href="https://fonts.googleapis.com/css2?family=Inter:wght@400..700&family=Outfit:wght@400;500;600;700&family=Roboto+Slab:wght@700&family=JetBrains+Mono:wght@400;500;700&display=swap" rel="stylesheet">
<link rel="stylesheet" href="{{.CSS}}">
<script type="module" src="{{.JS}}"></script>
</head>
<body class="font-sans antialiased">
<script data-page="app" type="application/json">{{.PageJSON}}</script>
<div id="app"></div>
<a class="trypost-source" href="/source" title="Download the source code of this instance (AGPL-3.0)">Source &middot; AGPL-3.0</a>
</body>
</html>
`))

func localeOf(u *User) string {
	if u != nil && u.Locale != "" {
		return u.Locale
	}
	return "en"
}

func (s *Server) serverError(w http.ResponseWriter, r *http.Request, err error) {
	s.log.Error("request failed", "method", r.Method, "path", r.URL.Path, "err", err)
	http.Error(w, "Something went wrong.", http.StatusInternalServerError)
}

func escapeAttr(v any) string {
	b, _ := json.Marshal(v)
	return html.EscapeString(string(b))
}
