package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/neurorune/trypost-go/internal/domain"
	"github.com/neurorune/trypost-go/internal/media"
	"github.com/neurorune/trypost-go/internal/oauth"
	"github.com/neurorune/trypost-go/internal/publish"
	"github.com/neurorune/trypost-go/internal/service"
	"github.com/neurorune/trypost-go/internal/store/memory"
)

type harness struct {
	store   *memory.Store
	server  *httptest.Server
	wsID    string
	chID    string
	token   string
	handler http.Handler
	oauth   *oauth.Manager
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	st := memory.New()
	ws, err := st.EnsureWorkspace(context.Background(), "API")
	if err != nil {
		t.Fatal(err)
	}
	ch := &domain.Channel{
		ID: "11111111-1111-4111-8111-111111111111", WorkspaceID: ws.ID,
		Platform: domain.PlatformX, PlatformUserID: "u1", Username: "api",
		DisplayName: "API", AccessToken: "super-secret", Status: domain.ChannelConnected,
	}
	if err := st.CreateChannel(context.Background(), ch); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	posts := service.NewPosts(st, 3, time.Now)
	channels := service.NewChannels(st)
	tokens := service.NewTokens(st)
	registry := publish.NewRegistry(publish.NewClient(5 * time.Second))
	mediaSvc, err := media.New(st, t.TempDir(), "", 8<<20)
	if err != nil {
		t.Fatal(err)
	}
	oauthManager := oauth.NewManager(&http.Client{Timeout: 5 * time.Second}, "http://localhost:8080", []byte("0123456789abcdef0123456789abcdef"))
	oauthSvc := service.NewOAuth(oauthManager, channels, st)
	srv := New(st, posts, channels, tokens, registry, log, "test").WithMedia(mediaSvc).WithOAuth(oauthSvc)
	hs := &harness{store: st, wsID: ws.ID, chID: ch.ID, handler: srv.Handler(), oauth: oauthManager}

	plaintext, _, err := tokens.Create(context.Background(), ws.ID, "wildcard", []string{"*"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	hs.token = plaintext
	hs.server = httptest.NewServer(hs.handler)
	t.Cleanup(hs.server.Close)
	return hs
}

func (h *harness) do(t *testing.T, method, path, token string, body any) (*http.Response, map[string]any) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, h.server.URL+path, reader)
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := h.server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var decoded map[string]any
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &decoded)
	}
	return resp, decoded
}

func TestHealth(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	resp, body := h.do(t, http.MethodGet, "/healthz", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	data, _ := body["data"].(map[string]any)
	if data["status"] != "ok" {
		t.Fatalf("unexpected health body: %+v", body)
	}
}

func TestAuthRequired(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	resp, _ := h.do(t, http.MethodGet, "/api/v1/posts", "", nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", resp.StatusCode)
	}
	resp, _ = h.do(t, http.MethodGet, "/api/v1/posts", "tp_nope", nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("want 401 for a bad token, got %d", resp.StatusCode)
	}
}

func TestPostLifecycle(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	resp, body := h.do(t, http.MethodPost, "/api/v1/posts", h.token, map[string]any{
		"channel_id": h.chID,
		"content":    "hello world",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create status %d: %+v", resp.StatusCode, body)
	}
	data, _ := body["data"].(map[string]any)
	id, _ := data["id"].(string)
	if id == "" || data["content"] != "hello world" {
		t.Fatalf("unexpected create body: %+v", body)
	}
	if data["channel_id"] != h.chID {
		t.Fatalf("channel did not round-trip: %+v", data)
	}

	resp, body = h.do(t, http.MethodGet, "/api/v1/posts/"+id, h.token, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get status %d", resp.StatusCode)
	}

	resp, body = h.do(t, http.MethodGet, "/api/v1/posts?limit=10", h.token, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list status %d", resp.StatusCode)
	}
	meta, _ := body["meta"].(map[string]any)
	if meta["total"].(float64) != 1 {
		t.Fatalf("unexpected list body: %+v", body)
	}

	resp, body = h.do(t, http.MethodPatch, "/api/v1/posts/"+id, h.token, map[string]any{"content": "edited"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("update status %d: %+v", resp.StatusCode, body)
	}

	resp, _ = h.do(t, http.MethodPost, "/api/v1/posts/"+id+"/publish", h.token, nil)
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("publish status %d", resp.StatusCode)
	}

	resp, _ = h.do(t, http.MethodDelete, "/api/v1/posts/"+id, h.token, nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status %d", resp.StatusCode)
	}

	resp, _ = h.do(t, http.MethodGet, "/api/v1/posts/"+id, h.token, nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("want 404 after delete, got %d", resp.StatusCode)
	}
}

func TestUnknownJSONFieldIsRejected(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	resp, body := h.do(t, http.MethodPost, "/api/v1/posts", h.token, map[string]any{
		"channel_id": h.chID, "content": "hi", "totally_unknown": true,
	})
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("want 422, got %d: %+v", resp.StatusCode, body)
	}
}

func TestScopeEnforcement(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	readOnly, _, err := service.NewTokens(h.store).Create(context.Background(), h.wsID, "read", []string{"posts:read"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, _ := h.do(t, http.MethodGet, "/api/v1/posts", readOnly, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("read scope should list posts, got %d", resp.StatusCode)
	}
	resp, _ = h.do(t, http.MethodPost, "/api/v1/posts", readOnly, map[string]any{"channel_id": h.chID, "content": "x"})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("write without scope: want 403, got %d", resp.StatusCode)
	}
}

func TestChannelResponseHidesTokens(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	resp, body := h.do(t, http.MethodGet, "/api/v1/channels", h.token, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	raw, _ := json.Marshal(body)
	if strings.Contains(string(raw), "super-secret") {
		t.Fatal("channel response leaked the access token")
	}
	list, _ := body["data"].([]any)
	if len(list) != 1 {
		t.Fatalf("want one channel, got %d", len(list))
	}
	ch, _ := list[0].(map[string]any)
	if ch["platform"] != "x" || ch["username"] != "api" {
		t.Fatalf("unexpected channel: %+v", ch)
	}
}

func TestCreateToken(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	resp, body := h.do(t, http.MethodPost, "/api/v1/tokens", h.token, map[string]any{
		"name": "agent", "scopes": []string{"posts:read"},
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status %d: %+v", resp.StatusCode, body)
	}
	data, _ := body["data"].(map[string]any)
	token, _ := data["token"].(string)
	if !strings.HasPrefix(token, "tp_") {
		t.Fatalf("token does not look like a trypost token: %q", token)
	}
}

func TestMethodAndPathHandling(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	resp, _ := h.do(t, http.MethodPost, "/api/v1/posts", h.token, map[string]any{})
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("empty body should be a validation error, got %d", resp.StatusCode)
	}
	resp, _ = h.do(t, http.MethodGet, "/api/v1/does-not-exist", h.token, nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("want 404, got %d", resp.StatusCode)
	}
}
