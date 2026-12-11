package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/neurorune/trypost-go/internal/domain"
	"github.com/neurorune/trypost-go/internal/oauth"
)

func oauthTestProvider(t *testing.T, base string) *oauth.Provider {
	t.Helper()
	return &oauth.Provider{
		Platform:     domain.PlatformX,
		Label:        "X",
		AuthURL:      base + "/oauth/authorize",
		TokenURL:     base + "/oauth/token",
		RefreshURL:   base + "/oauth/token",
		ClientID:     "client-id",
		ClientSecret: "client-secret",
		Scopes:       []string{"tweet.read", "tweet.write"},
		UsePKCE:      true,
		Refresh:      true,
		Identity: func(_ context.Context, _ *oauth.Manager, _ *oauth.Provider, token string) (*oauth.Identity, error) {
			if token != "test-access-token" {
				t.Errorf("identity saw token %q", token)
			}
			return &oauth.Identity{
				PlatformUserID: "u-42",
				Username:       "connected",
				DisplayName:    "Connected Account",
				AvatarURL:      "https://example.test/a.png",
				Meta:           map[string]any{"kind": "x"},
			}, nil
		},
	}
}

func TestOAuthConnectFlow(t *testing.T) {
	t.Parallel()
	h := newHarness(t)

	providerSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oauth/token" {
			http.NotFound(w, r)
			return
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse token form: %v", err)
		}
		if r.PostForm.Get("code") != "authorization-code" {
			t.Errorf("wrong code: %q", r.PostForm.Get("code"))
		}
		if r.PostForm.Get("code_verifier") == "" {
			t.Error("PKCE verifier was not sent")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "test-access-token", "refresh_token": "test-refresh-token",
			"expires_in": 3600, "token_type": "bearer", "scope": "tweet.read tweet.write",
		})
	}))
	defer providerSrv.Close()
	h.oauth.ProviderMap[domain.PlatformX] = oauthTestProvider(t, providerSrv.URL)

	// The provider list reflects the configured test app.
	resp, body := h.do(t, http.MethodGet, "/api/v1/oauth/providers", h.token, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("providers status %d", resp.StatusCode)
	}
	list, _ := body["data"].([]any)
	var xInfo map[string]any
	for _, raw := range list {
		info, _ := raw.(map[string]any)
		if info["platform"] == "x" {
			xInfo = info
		}
	}
	if xInfo == nil || xInfo["configured"] != true || xInfo["manual"] != false {
		t.Fatalf("x provider not configured: %+v", body)
	}

	// Browser start: no bearer header, token in the query string.
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	startURL := h.server.URL + "/api/v1/oauth/x/start?return=%2Fchannels&token=" + url.QueryEscape(h.token)
	startResp, err := client.Get(startURL)
	if err != nil {
		t.Fatal(err)
	}
	defer startResp.Body.Close()
	if startResp.StatusCode != http.StatusFound {
		t.Fatalf("start status %d", startResp.StatusCode)
	}
	location, err := url.Parse(startResp.Header.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(location.String(), providerSrv.URL+"/oauth/authorize") {
		t.Fatalf("wrong authorisation URL: %s", location)
	}
	if location.Query().Get("code_challenge") == "" || location.Query().Get("state") == "" {
		t.Fatalf("PKCE/state missing: %s", location)
	}
	state := location.Query().Get("state")

	// Callback is unauthenticated; the signed state carries the workspace.
	callback := h.server.URL + "/api/v1/oauth/x/callback?code=authorization-code&state=" + url.QueryEscape(state)
	callbackResp, err := client.Get(callback)
	if err != nil {
		t.Fatal(err)
	}
	defer callbackResp.Body.Close()
	if callbackResp.StatusCode != http.StatusFound {
		t.Fatalf("callback status %d", callbackResp.StatusCode)
	}
	target, _ := url.Parse(callbackResp.Header.Get("Location"))
	if target.Path != "/channels" || target.Query().Get("oauth") != "connected" || target.Query().Get("platform") != "x" {
		t.Fatalf("unexpected callback redirect: %s", target)
	}

	// The channel exists and credentials are not serialized.
	resp, body = h.do(t, http.MethodGet, "/api/v1/channels", h.token, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("channels status %d", resp.StatusCode)
	}
	channels, _ := body["data"].([]any)
	var connected map[string]any
	for _, raw := range channels {
		ch, _ := raw.(map[string]any)
		if ch["platform_user_id"] == "u-42" {
			connected = ch
		}
	}
	if connected == nil || connected["username"] != "connected" {
		t.Fatalf("OAuth channel was not created: %+v", body)
	}
	for _, secret := range []string{"access_token", "refresh_token"} {
		if _, leaks := connected[secret]; leaks {
			t.Fatalf("channel response leaked %s", secret)
		}
	}
	stored, err := h.store.GetChannel(context.Background(), h.wsID, connected["id"].(string))
	if err != nil {
		t.Fatal(err)
	}
	if stored.AccessToken != "test-access-token" || stored.RefreshToken != "test-refresh-token" {
		t.Fatalf("credentials were not stored: %+v", stored)
	}
	if stored.TokenExpiresAt == nil || !stored.TokenExpiresAt.After(time.Now()) {
		t.Fatalf("token expiry was not stored: %+v", stored.TokenExpiresAt)
	}
}

func TestOAuthStartRequiresToken(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err := client.Get(h.server.URL + "/api/v1/oauth/x/start")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", resp.StatusCode)
	}
}

func TestOAuthCallbackRejectsTamperedState(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err := client.Get(h.server.URL + "/api/v1/oauth/x/callback?code=abc&state=tampered")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", resp.StatusCode)
	}
}
