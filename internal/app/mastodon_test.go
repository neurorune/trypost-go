package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func mastodonTestServer(t *testing.T) *Server {
	t.Helper()
	s := testServer(t)
	s.cfg.PublicURL = "https://trypost.test"
	ctx := context.Background()
	if _, err := s.db.Exec(ctx,
		`INSERT INTO accounts (id, name) VALUES (?, ?)`, "acct-1", "Account"); err != nil {
		t.Fatalf("insert account: %v", err)
	}
	if _, err := s.db.Exec(ctx,
		`INSERT INTO workspaces (id, account_id, name) VALUES (?, ?, ?)`, "ws-1", "acct-1", "Workspace"); err != nil {
		t.Fatalf("insert workspace: %v", err)
	}
	if _, err := s.db.Exec(ctx,
		`INSERT INTO users (id, name, email, password, account_id, current_workspace_id)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		"user-1", "Admin", "admin@example.com", "hash", "acct-1", "ws-1"); err != nil {
		t.Fatalf("insert user: %v", err)
	}
	return s
}

func TestMastodonOAuthConnectFlow(t *testing.T) {
	var tokenCalls int
	instance := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/apps":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"client_id": "client-id", "client_secret": "client-secret",
			})
		case r.Method == http.MethodPost && r.URL.Path == "/oauth/token":
			tokenCalls++
			_ = r.ParseForm()
			if r.PostFormValue("code") != "auth-code" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": "access-token", "scope": "read:accounts write:statuses",
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/verify_credentials":
			if r.Header.Get("Authorization") != "Bearer access-token" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": "42", "username": "alice", "acct": "alice@example.social",
				"display_name": "Alice", "avatar": "https://cdn.test/alice.png",
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer instance.Close()

	s := mastodonTestServer(t)
	sess := &Session{ID: "sess-1", UserID: "user-1", CSRF: "csrf", Flash: map[string]any{}}

	body := `{"instance":"` + instance.URL + `","return_to":"/settings/workspace/channels"}`
	req := httptest.NewRequest(http.MethodPost, "/connect/mastodon", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Inertia", "true")
	req = req.WithContext(context.WithValue(req.Context(), sessionCtxKey, sess))
	w := httptest.NewRecorder()
	s.mastodonConnectStore(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("start status = %d, body = %s", w.Code, w.Body.String())
	}
	location := w.Header().Get("X-Inertia-Location")
	parsed, err := url.Parse(location)
	if err != nil {
		t.Fatalf("authorize url: %v", err)
	}
	if parsed.Path != "/oauth/authorize" {
		t.Fatalf("authorize path = %q", parsed.Path)
	}
	state := parsed.Query().Get("state")
	if state == "" || state != sess.MastodonState {
		t.Fatalf("state = %q, session = %q", state, sess.MastodonState)
	}
	if sess.MastodonInstance != instance.URL || sess.MastodonClientID != "client-id" {
		t.Fatalf("session was not prepared: %#v", sess)
	}

	callback := httptest.NewRequest(http.MethodGet,
		"/accounts/mastodon/callback?code=auth-code&state="+url.QueryEscape(state), nil)
	callback = callback.WithContext(context.WithValue(callback.Context(), sessionCtxKey, sess))
	cw := httptest.NewRecorder()
	s.mastodonCallback(cw, callback)

	if cw.Code != http.StatusSeeOther {
		t.Fatalf("callback status = %d, body = %s", cw.Code, cw.Body.String())
	}
	if tokenCalls != 1 {
		t.Fatalf("token calls = %d", tokenCalls)
	}
	if sess.MastodonInstance != "" || sess.MastodonState != "" {
		t.Fatalf("session was not cleared: %#v", sess)
	}

	var platform, username, display, token, meta string
	err = s.db.QueryRow(context.Background(),
		`SELECT platform, username, display_name, access_token, meta FROM social_accounts WHERE workspace_id = ?`,
		"ws-1").Scan(&platform, &username, &display, &token, &meta)
	if err != nil {
		t.Fatalf("social account: %v", err)
	}
	if platform != "mastodon" || username != "alice@example.social" || display != "Alice" || token != "access-token" {
		t.Fatalf("account = %q %q %q %q", platform, username, display, token)
	}
	if !strings.Contains(meta, instance.URL) {
		t.Fatalf("meta = %s", meta)
	}
	if got := cw.Header().Get("Location"); !strings.HasPrefix(got, "/channels/") || !strings.HasSuffix(got, "/publish") {
		t.Fatalf("location = %q", got)
	}
	if sess.Flash["connectedChannel"] == nil {
		t.Fatalf("missing connectedChannel flash: %#v", sess.Flash)
	}
}

func TestMastodonConnectRejectsBadInstance(t *testing.T) {
	s := mastodonTestServer(t)
	sess := &Session{ID: "sess-1", UserID: "user-1", CSRF: "csrf", Flash: map[string]any{}}
	req := httptest.NewRequest(http.MethodPost, "/connect/mastodon",
		strings.NewReader(`{"instance":"not a url"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Inertia", "true")
	req = req.WithContext(context.WithValue(req.Context(), sessionCtxKey, sess))
	w := httptest.NewRecorder()

	s.mastodonConnectStore(w, req)

	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	var body struct {
		Errors map[string]string `json:"errors"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Errors["instance"] == "" {
		t.Fatalf("missing instance error: %s", w.Body.String())
	}
}
