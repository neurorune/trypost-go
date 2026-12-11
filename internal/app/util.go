package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// iso renders a timestamp in the exact shape Laravel's toISOString() produces,
// which the frontend parses without ambiguity.
func iso(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05.000000Z")
}

// parseTime accepts the timestamp formats the frontend and the database send.
func parseTime(raw string) (time.Time, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, false
	}
	layouts := []string{
		time.RFC3339Nano,
		"2006-01-02T15:04:05.000000Z",
		"2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04",
		"2006-01-02",
	}
	for _, l := range layouts {
		if t, err := time.Parse(l, raw); err == nil {
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}

func dayKeyIn(t time.Time, location *time.Location) string {
	if location == nil {
		location = time.UTC
	}
	return t.In(location).Format("2006-01-02")
}

func loadLocation(name string) *time.Location {
	if name == "" {
		return time.UTC
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return time.UTC
	}
	return loc
}

func strOrNil(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func intBool(v int) bool { return v != 0 }

// requestUUID returns a query value only when it looks like a UUID; stale or
// malformed ids in links resolve to nothing instead of hitting the database.
func requestUUID(r *http.Request, key string) string {
	v := strings.TrimSpace(r.URL.Query().Get(key))
	if len(v) != 36 {
		return ""
	}
	for i, c := range v {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if c != '-' {
				return ""
			}
			continue
		}
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return ""
		}
	}
	return v
}

// decodeJSONBody reads a JSON request body into dst. Inertia requests from the
// Vue client are JSON; plain HTML forms are also accepted. The raw body is
// cached so a handler can read several fields without consuming the stream.
func decodeJSONBody(r *http.Request, dst any) error {
	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "application/json") {
		if cached, ok := r.Context().Value(jsonBodyCtxKey{}).(*jsonBodyCache); ok && cached.loaded {
			if cached.err != nil {
				return cached.err
			}
			if len(cached.body) == 0 {
				return io.ErrUnexpectedEOF
			}
			return json.Unmarshal(cached.body, dst)
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
		_ = r.Body.Close()
		if err != nil {
			return err
		}
		if existing, ok := r.Context().Value(jsonBodyCtxKey{}).(*jsonBodyCache); ok {
			existing.body = body
			existing.loaded = true
		} else {
			// Handlers often read several fields one at a time. Without the
			// middleware's cache, put the body back so the next read works.
			r.Body = io.NopCloser(bytes.NewReader(body))
		}
		if len(body) == 0 {
			return io.ErrUnexpectedEOF
		}
		return json.Unmarshal(body, dst)
	}
	if err := r.ParseForm(); err != nil {
		return err
	}
	return nil
}

type jsonBodyCtxKey struct{}

type jsonBodyCache struct {
	body   []byte
	err    error
	loaded bool
}

// jsonText keeps raw JSON (media arrays, meta objects) embeddable in a payload.
func jsonText(raw string) any {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return nil
	}
	var out any
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil
	}
	return out
}

// jsonStringArray decodes a JSON string column that holds a list of strings.
// Webhook events are stored this way and the UI calls .length on them, so a
// missing or invalid column must serialise as [] instead of null.
func jsonStringArray(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return []string{}
	}
	var out []string
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return []string{}
	}
	if out == nil {
		return []string{}
	}
	return out
}

func jsonString(v any) string {
	if v == nil {
		return ""
	}
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(b)
}

// queryIDs accepts both `labels[]=a&labels[]=b` and `labels=a,b` (and the same
// for every other list parameter the frontend builds).
func queryIDs(r *http.Request, key string) []string {
	q := r.URL.Query()
	values := append([]string{}, q[key+"[]"]...)
	values = append(values, q[key]...)
	out := []string{}
	seen := map[string]bool{}
	for _, v := range values {
		for _, part := range strings.Split(v, ",") {
			part = strings.TrimSpace(part)
			if part == "" || seen[part] {
				continue
			}
			seen[part] = true
			out = append(out, part)
		}
	}
	return out
}

func queryBool(r *http.Request, key string) bool {
	v := strings.ToLower(strings.TrimSpace(r.URL.Query().Get(key)))
	return v == "1" || v == "true" || v == "yes" || v == "on"
}

// queryDefault returns the query value for key, or fallback when absent.
func queryDefault(r *http.Request, key, fallback string) string {
	if v := strings.TrimSpace(r.URL.Query().Get(key)); v != "" {
		return v
	}
	return fallback
}

func queryInt(r *http.Request, key string, fallback int) int {
	v := strings.TrimSpace(r.URL.Query().Get(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

// flash adds a one-shot toast the frontend renders from the shared `flash`
// props: banner is the message, bannerStyle is its severity.
func flash(sess *Session, message, style string) {
	if sess == nil {
		return
	}
	if sess.Flash == nil {
		sess.Flash = map[string]any{}
	}
	sess.Flash["banner"] = message
	if style != "" {
		sess.Flash["bannerStyle"] = style
	}
	sess.dirty = true
}

// redirectBack honours the Referer set by Inertia visits so an action returns
// to the page it was triggered from, as Laravel's back() does.
func redirectBack(w http.ResponseWriter, r *http.Request, fallback string) {
	target := r.Header.Get("Referer")
	if target != "" {
		if u, err := url.Parse(target); err == nil && u.Path != "" {
			target = u.RequestURI()
		}
	}
	if !strings.HasPrefix(target, "/") || strings.HasPrefix(target, "//") {
		target = fallback
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}

// paginate builds the Laravel LengthAwarePaginator JSON the Vue pages read.
// baseURL is the page URL without its own page parameter.
func paginate(baseURL string, page, perPage, total int, data []any, pageParam string) map[string]any {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 25
	}
	lastPage := 1
	if total > 0 {
		lastPage = (total + perPage - 1) / perPage
	}
	if page > lastPage {
		page = lastPage
	}
	if data == nil {
		data = []any{}
	}

	pageURL := func(n int) string {
		u, err := url.Parse(baseURL)
		if err != nil {
			return baseURL
		}
		q := u.Query()
		q.Set(pageParam, strconv.Itoa(n))
		u.RawQuery = q.Encode()
		return u.String()
	}

	var prevURL, nextURL any
	prevPage, nextPage := any(nil), any(nil)
	if page > 1 {
		prevURL = pageURL(page - 1)
		prevPage = page - 1
	}
	if page < lastPage {
		nextURL = pageURL(page + 1)
		nextPage = page + 1
	}

	links := []any{}
	prevLink := map[string]any{"url": prevURL, "label": "&laquo; Previous", "page": prevPage, "active": false}
	links = append(links, prevLink)
	for n := 1; n <= lastPage; n++ {
		links = append(links, map[string]any{
			"url":    pageURL(n),
			"label":  strconv.Itoa(n),
			"page":   n,
			"active": n == page,
		})
	}
	nextLink := map[string]any{"url": nextURL, "label": "Next &raquo;", "page": nextPage, "active": false}
	links = append(links, nextLink)

	from := any(nil)
	to := any(nil)
	if len(data) > 0 {
		from = (page-1)*perPage + 1
		to = from.(int) + len(data) - 1
	}

	return map[string]any{
		"current_page":   page,
		"data":           data,
		"first_page_url": pageURL(1),
		"from":           from,
		"last_page":      lastPage,
		"last_page_url":  pageURL(lastPage),
		"links":          links,
		"next_page_url":  nextURL,
		"path":           baseURL,
		"per_page":       perPage,
		"prev_page_url":  prevURL,
		"to":             to,
		"total":          total,
	}
}

// scrollPagination describes one infinite-scroll prop to the Inertia client.
func scrollPagination(pageName string, page, lastPage int) map[string]any {
	prev, next := any(nil), any(nil)
	if page > 1 {
		prev = page - 1
	}
	if page < lastPage {
		next = page + 1
	}
	return map[string]any{
		"pageName":     pageName,
		"previousPage": prev,
		"nextPage":     next,
		"currentPage":  page,
		"reset":        false,
	}
}

// pageSlice returns the rows for one page of an in-memory list, so handlers
// that build their list from a query can still paginate it for InfiniteScroll.
func pageSlice(data []any, page, perPage int) []any {
	if perPage < 1 {
		perPage = 25
	}
	if page < 1 {
		page = 1
	}
	start := (page - 1) * perPage
	if start >= len(data) {
		return []any{}
	}
	end := start + perPage
	if end > len(data) {
		end = len(data)
	}
	return data[start:end]
}

// scrollPage builds the paginator shape produced by Inertia::scroll(). It is
// used by infinite-scroll props (feeds, ideas columns, repurposes, channels).
func scrollPage(baseURL string, page, perPage, total int, data []any, pageParam string) map[string]any {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 25
	}
	lastPage := 1
	if total > 0 {
		lastPage = (total + perPage - 1) / perPage
	}
	if page > lastPage {
		page = lastPage
	}
	if data == nil {
		data = []any{}
	}
	pageURL := func(n int) string {
		u, err := url.Parse(baseURL)
		if err != nil {
			return baseURL
		}
		q := u.Query()
		q.Set(pageParam, strconv.Itoa(n))
		u.RawQuery = q.Encode()
		return u.String()
	}
	var prev, next any
	if page > 1 {
		prev = pageURL(page - 1)
	}
	if page < lastPage {
		next = pageURL(page + 1)
	}
	prevValue, nextValue := any(nil), any(nil)
	if page > 1 {
		prevValue = page - 1
	}
	if page < lastPage {
		nextValue = page + 1
	}
	links := []any{map[string]any{"url": prev, "label": "&laquo; Previous", "page": prevValue, "active": false}}
	for n := 1; n <= lastPage; n++ {
		links = append(links, map[string]any{
			"url":    pageURL(n),
			"label":  strconv.Itoa(n),
			"page":   n,
			"active": n == page,
		})
	}
	links = append(links, map[string]any{"url": next, "label": "Next &raquo;", "page": nextValue, "active": false})
	from := any(nil)
	to := any(nil)
	if len(data) > 0 {
		from = (page-1)*perPage + 1
		to = from.(int) + len(data) - 1
	}
	return map[string]any{
		"data": data,
		"links": map[string]any{
			"first": pageURL(1),
			"last":  pageURL(lastPage),
			"prev":  prev,
			"next":  next,
		},
		"meta": map[string]any{
			"current_page": page,
			"from":         from,
			"last_page":    lastPage,
			"links":        links,
			"path":         baseURL,
			"per_page":     perPage,
			"to":           to,
			"total":        total,
		},
	}
}

func forwardURL(r *http.Request) string {
	return r.Header.Get("X-Forwarded-Proto") + "://" + r.Host
}

// baseURL reconstructs the public URL of the current request without its page
// parameter, so paginator links look like Laravel's.
func (s *Server) baseURL(r *http.Request) string {
	origin := s.cfg.PublicURL
	if origin == "" {
		origin = forwardURL(r)
	}
	u, err := url.Parse(origin + r.URL.Path)
	if err != nil {
		return origin + r.URL.Path
	}
	q := u.Query()
	q.Del("page")
	u.RawQuery = q.Encode()
	return u.String()
}

func esc(s string) string { return html.EscapeString(s) }

func emojiSafe(s string) string { return s }

func requestScheme(r *http.Request) string {
	if r.TLS != nil {
		return "https"
	}
	if p := r.Header.Get("X-Forwarded-Proto"); p != "" {
		return p
	}
	return "http"
}

func absoluteURL(base, path string) string {
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return strings.TrimRight(base, "/") + path
}

func fmtInt(v int) string { return strconv.Itoa(v) }

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func truthy(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "on", "yes":
		return true
	}
	return false
}

func containsString(list []string, v string) bool {
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}

func fmtErr(format string, args ...any) error { return fmt.Errorf(format, args...) }

func timeNow() time.Time { return time.Now() }
