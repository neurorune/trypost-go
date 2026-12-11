package oauth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/neurorune/trypost-go/internal/domain"
)

func testManager() *Manager {
	m := NewManager(
		&http.Client{Timeout: 5 * time.Second},
		"https://app.example.test/",
		[]byte("test-state-key-that-is-32-bytes!!"),
	)
	m.ProviderMap = map[domain.Platform]*Provider{
		domain.PlatformX: {
			Platform:     domain.PlatformX,
			Label:        "X",
			AuthURL:      "https://provider.example.test/authorize",
			TokenURL:     "https://provider.example.test/token",
			Scopes:       []string{"tweet.read", "tweet.write"},
			ClientID:     "client-id",
			ClientSecret: "client-secret",
			UsePKCE:      true,
			Refresh:      true,
			TokenAuth:    TokenAuthPost,
		},
	}
	return m
}

func TestAuthorizeURLStateRoundTrip(t *testing.T) {
	m := testManager()
	authURL, state, err := m.AuthorizeURL(domain.PlatformX, "workspace-1", "/posts/42?tab=queue")
	if err != nil {
		t.Fatalf("AuthorizeURL: %v", err)
	}

	parsed, err := url.Parse(authURL)
	if err != nil {
		t.Fatalf("parse auth URL: %v", err)
	}
	q := parsed.Query()
	if q.Get("state") != state {
		t.Fatal("state query parameter does not match returned state")
	}
	if q.Get("client_id") != "client-id" {
		t.Fatalf("client_id = %q", q.Get("client_id"))
	}
	if q.Get("redirect_uri") != "https://app.example.test/api/v1/oauth/x/callback" {
		t.Fatalf("redirect_uri = %q", q.Get("redirect_uri"))
	}
	if q.Get("scope") != "tweet.read tweet.write" {
		t.Fatalf("scope = %q", q.Get("scope"))
	}
	if q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" {
		t.Fatal("PKCE challenge missing from authorization URL")
	}

	payload, err := m.decodeState(state)
	if err != nil {
		t.Fatalf("decodeState: %v", err)
	}
	if payload.Workspace != "workspace-1" || payload.Platform != domain.PlatformX {
		t.Fatalf("unexpected state payload: %+v", payload)
	}
	if payload.Return != "/posts/42?tab=queue" {
		t.Fatalf("return = %q", payload.Return)
	}
	if payload.Verifier == "" || payload.Nonce == "" {
		t.Fatal("state is missing verifier or nonce")
	}
	if time.Unix(payload.Exp, 0).Before(time.Now()) {
		t.Fatal("state already expired")
	}
	if pkceChallenge(payload.Verifier) != q.Get("code_challenge") {
		t.Fatal("stored verifier does not match the authorization challenge")
	}
}

func TestDecodeStateRejectsTampering(t *testing.T) {
	m := testManager()
	_, state, err := m.AuthorizeURL(domain.PlatformX, "workspace-1", "/")
	if err != nil {
		t.Fatalf("AuthorizeURL: %v", err)
	}

	tampered := "A" + state[1:]
	if _, err := m.decodeState(tampered); err == nil {
		t.Fatal("expected tampered state to be rejected")
	}

	parts := strings.Split(state, ".")
	if _, err := m.decodeState(parts[0] + ".A" + parts[1][1:]); err == nil {
		t.Fatal("expected tampered signature to be rejected")
	}
}

func TestDecodeStateRejectsExpiredState(t *testing.T) {
	m := testManager()
	state, err := m.encodeState(statePayload{
		Workspace: "workspace-1",
		Platform:  domain.PlatformX,
		Return:    "/",
		Nonce:     "nonce",
		Exp:       time.Now().Add(-time.Minute).Unix(),
	})
	if err != nil {
		t.Fatalf("encodeState: %v", err)
	}
	if _, err := m.decodeState(state); err == nil {
		t.Fatal("expected expired state to be rejected")
	}
}

func TestSanitizeReturnPath(t *testing.T) {
	tests := map[string]string{
		"":                       "/",
		"/":                      "/",
		"/posts/1":               "/posts/1",
		"/posts/1?tab=queue#top": "/posts/1?tab=queue#top",
		"posts/1":                "/",
		"https://evil.example":   "/",
		"//evil.example/path":    "/",
		"/\\evil.example":        "/",
		"/line\nbreak":           "/",
		"  /trimmed  ":           "/trimmed",
		"javascript:alert(1)":    "/",
	}
	for input, want := range tests {
		if got := sanitizeReturnPath(input); got != want {
			t.Errorf("sanitizeReturnPath(%q) = %q, want %q", input, got, want)
		}
	}

	m := testManager()
	_, state, err := m.AuthorizeURL(domain.PlatformX, "workspace-1", "https://evil.example/steal")
	if err != nil {
		t.Fatalf("AuthorizeURL: %v", err)
	}
	payload, err := m.decodeState(state)
	if err != nil {
		t.Fatalf("decodeState: %v", err)
	}
	if payload.Return != "/" {
		t.Fatalf("unsafe return path was not sanitised: %q", payload.Return)
	}
}

func TestPKCEChallenge(t *testing.T) {
	// RFC 7636 appendix B test vector.
	const verifier = "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
	const want = "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"
	if got := pkceChallenge(verifier); got != want {
		t.Fatalf("pkceChallenge = %q, want %q", got, want)
	}
}

func TestProviderInfoAndConfigured(t *testing.T) {
	for _, key := range []string{
		"TRYPOST_X_CLIENT_ID", "TRYPOST_X_CLIENT_SECRET",
		"TRYPOST_LINKEDIN_CLIENT_ID", "TRYPOST_LINKEDIN_CLIENT_SECRET",
		"TRYPOST_MASTODON_CLIENT_ID", "TRYPOST_MASTODON_CLIENT_SECRET",
		"TRYPOST_FACEBOOK_CLIENT_ID", "TRYPOST_FACEBOOK_CLIENT_SECRET",
		"TRYPOST_THREADS_CLIENT_ID", "TRYPOST_THREADS_CLIENT_SECRET",
		"TRYPOST_TIKTOK_CLIENT_ID", "TRYPOST_TIKTOK_CLIENT_SECRET",
		"TRYPOST_GOOGLE_CLIENT_ID", "TRYPOST_GOOGLE_CLIENT_SECRET",
		"TRYPOST_PINTEREST_CLIENT_ID", "TRYPOST_PINTEREST_CLIENT_SECRET",
	} {
		t.Setenv(key, "")
	}
	t.Setenv("TRYPOST_X_CLIENT_ID", "x-id")
	t.Setenv("TRYPOST_X_CLIENT_SECRET", "x-secret")
	t.Setenv("TRYPOST_FACEBOOK_CLIENT_ID", "fb-id")
	t.Setenv("TRYPOST_FACEBOOK_CLIENT_SECRET", "fb-secret")

	m := NewManager(nil, "https://app.example.test", []byte("state-key"))
	if !m.Configured(domain.PlatformX) {
		t.Fatal("X should be configured")
	}
	if m.Configured(domain.PlatformLinkedIn) {
		t.Fatal("LinkedIn should not be configured")
	}
	if !m.Configured(domain.PlatformMastodon) {
		t.Fatal("Mastodon should be configured for dynamic registration")
	}
	if !m.Configured(domain.PlatformBluesky) {
		t.Fatal("manual Bluesky provider should be configured")
	}
	if !m.Configured(domain.PlatformInstagram) {
		t.Fatal("Instagram should share the Facebook credentials")
	}

	infos := m.Providers()
	byPlatform := map[domain.Platform]ProviderInfo{}
	for _, info := range infos {
		byPlatform[info.Platform] = info
	}
	if info := byPlatform[domain.PlatformX]; !info.Configured || info.Manual {
		t.Fatalf("unexpected X info: %+v", info)
	}
	if info := byPlatform[domain.PlatformTelegram]; !info.Configured || !info.Manual {
		t.Fatalf("unexpected Telegram info: %+v", info)
	}
	if info := byPlatform[domain.PlatformInstagram]; info.Label != "Instagram" {
		t.Fatalf("unexpected Instagram info: %+v", info)
	}
	if _, ok := byPlatform[domain.PlatformInstagramFB]; ok {
		t.Fatal("instagram-facebook should not be a separate OAuth provider")
	}
}

func TestExchange(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			if r.Method != http.MethodPost {
				t.Errorf("token method = %s", r.Method)
			}
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse token form: %v", err)
			}
			if r.PostForm.Get("grant_type") != "authorization_code" {
				t.Errorf("grant_type = %q", r.PostForm.Get("grant_type"))
			}
			if r.PostForm.Get("code") != "auth-code" {
				t.Errorf("code = %q", r.PostForm.Get("code"))
			}
			if r.PostForm.Get("client_id") != "client-id" || r.PostForm.Get("client_secret") != "client-secret" {
				t.Errorf("missing client credentials: %v", r.PostForm)
			}
			if r.PostForm.Get("code_verifier") == "" {
				t.Error("missing code_verifier")
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token":  "access-token",
				"refresh_token": "refresh-token",
				"expires_in":    3600,
				"scope":         "tweet.read tweet.write",
			})
		case "/identity":
			if got := r.Header.Get("Authorization"); got != "Bearer access-token" {
				t.Errorf("identity Authorization = %q", got)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"42","username":"alice"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	m := testManager()
	m.HTTP = server.Client()
	provider := m.ProviderMap[domain.PlatformX]
	provider.TokenURL = server.URL + "/token"
	provider.AuthURL = server.URL + "/authorize"
	provider.Identity = func(ctx context.Context, m *Manager, p *Provider, token string) (*Identity, error) {
		if token != "access-token" {
			t.Fatalf("identity token = %q", token)
		}
		return &Identity{
			PlatformUserID: "42",
			Username:       "alice",
			DisplayName:    "Alice",
			AvatarURL:      "https://example.test/alice.png",
			Meta:           map[string]any{"kind": "test"},
		}, nil
	}

	_, state, err := m.AuthorizeURL(domain.PlatformX, "workspace-1", "/dashboard")
	if err != nil {
		t.Fatalf("AuthorizeURL: %v", err)
	}
	result, err := m.Exchange(context.Background(), domain.PlatformX, "auth-code", state)
	if err != nil {
		t.Fatalf("Exchange: %v", err)
	}
	if result.Platform != domain.PlatformX || result.PlatformUserID != "42" {
		t.Fatalf("unexpected result: %+v", result)
	}
	if result.Username != "alice" || result.DisplayName != "Alice" {
		t.Fatalf("unexpected identity: %+v", result)
	}
	if result.AccessToken != "access-token" || result.RefreshToken != "refresh-token" {
		t.Fatalf("unexpected tokens: %+v", result)
	}
	if result.WorkspaceID != "workspace-1" || result.ReturnPath != "/dashboard" {
		t.Fatalf("unexpected state data: %+v", result)
	}
	if len(result.Scopes) != 2 || result.Scopes[1] != "tweet.write" {
		t.Fatalf("unexpected scopes: %v", result.Scopes)
	}
	if result.ExpiresAt == nil || time.Until(*result.ExpiresAt) < 59*time.Minute {
		t.Fatalf("unexpected expiry: %v", result.ExpiresAt)
	}
}

func TestExchangePlatformMismatch(t *testing.T) {
	m := testManager()
	_, state, err := m.AuthorizeURL(domain.PlatformX, "workspace-1", "/")
	if err != nil {
		t.Fatalf("AuthorizeURL: %v", err)
	}
	if _, err := m.Exchange(context.Background(), domain.PlatformLinkedIn, "code", state); err == nil {
		t.Fatal("expected platform mismatch to be rejected")
	}
}

func TestHTTPErrorIsSanitizedAndBounded(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(strings.Repeat("bad\n", 400)))
	}))
	defer server.Close()

	m := testManager()
	m.HTTP = server.Client()
	provider := m.ProviderMap[domain.PlatformX]
	provider.TokenURL = server.URL + "/token"
	_, state, err := m.AuthorizeURL(domain.PlatformX, "workspace-1", "/")
	if err != nil {
		t.Fatalf("AuthorizeURL: %v", err)
	}

	_, err = m.Exchange(context.Background(), domain.PlatformX, "auth-code", state)
	if err == nil {
		t.Fatal("expected HTTP error")
	}
	var httpErr *HTTPError
	if !errors.As(err, &httpErr) {
		t.Fatalf("error type = %T, want *HTTPError", err)
	}
	if httpErr.Status != http.StatusBadRequest {
		t.Fatalf("status = %d", httpErr.Status)
	}
	if strings.Contains(httpErr.Body, "\n") {
		t.Fatal("error body was not sanitised")
	}
	if len([]rune(httpErr.Body)) > maxErrorBody {
		t.Fatalf("error body was not truncated: %d runes", len([]rune(httpErr.Body)))
	}
}

func TestMastodonDynamicRegistration(t *testing.T) {
	var registrations int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/apps":
			atomic.AddInt32(&registrations, 1)
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse app form: %v", err)
			}
			if got := r.PostForm.Get("redirect_uris"); got != "https://app.example.test/api/v1/oauth/mastodon/callback" {
				t.Errorf("redirect_uris = %q", got)
			}
			if got := r.PostForm.Get("scopes"); got != "read write" {
				t.Errorf("scopes = %q", got)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"client_id":"mastodon-client","client_secret":"mastodon-secret"}`))
		case "/oauth/token":
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse token form: %v", err)
			}
			if r.PostForm.Get("client_id") != "mastodon-client" || r.PostForm.Get("client_secret") != "mastodon-secret" {
				t.Errorf("missing app credentials: %v", r.PostForm)
			}
			if r.PostForm.Get("code") != "mastodon-code" {
				t.Errorf("code = %q", r.PostForm.Get("code"))
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"access_token":"mastodon-token","scope":"read write"}`))
		case "/api/v1/accounts/verify_credentials":
			if got := r.Header.Get("Authorization"); got != "Bearer mastodon-token" {
				t.Errorf("Authorization = %q", got)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"99","username":"alice","acct":"alice@example.test","display_name":"Alice","avatar":"https://example.test/a.png"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	m := NewManager(server.Client(), "https://app.example.test", []byte("state-key"))
	m.ProviderMap = map[domain.Platform]*Provider{
		domain.PlatformMastodon: {
			Platform:  domain.PlatformMastodon,
			Label:     "Mastodon",
			Scopes:    []string{"read", "write"},
			Dynamic:   true,
			TokenAuth: TokenAuthPost,
			Identity:  identityMastodon,
		},
	}

	authURL, err := m.AuthorizeURLInstance(domain.PlatformMastodon, server.URL, "workspace-1", "/")
	if err != nil {
		t.Fatalf("AuthorizeURLInstance: %v", err)
	}
	parsed, err := url.Parse(authURL)
	if err != nil {
		t.Fatalf("parse auth URL: %v", err)
	}
	if !strings.HasPrefix(authURL, server.URL+"/oauth/authorize?") {
		t.Fatalf("auth URL = %q", authURL)
	}
	state := parsed.Query().Get("state")
	if state == "" {
		t.Fatal("auth URL is missing state")
	}
	if parsed.Query().Get("client_id") != "mastodon-client" {
		t.Fatalf("client_id = %q", parsed.Query().Get("client_id"))
	}
	if parsed.Query().Get("scope") != "read write" {
		t.Fatalf("scope = %q", parsed.Query().Get("scope"))
	}

	// The registration is cached per instance for 24 hours.
	if _, err := m.AuthorizeURLInstance(domain.PlatformMastodon, server.URL, "workspace-1", "/"); err != nil {
		t.Fatalf("second AuthorizeURLInstance: %v", err)
	}
	if got := atomic.LoadInt32(&registrations); got != 1 {
		t.Fatalf("registered %d times, want 1", got)
	}

	result, err := m.Exchange(context.Background(), domain.PlatformMastodon, "mastodon-code", state)
	if err != nil {
		t.Fatalf("Exchange: %v", err)
	}
	if result.PlatformUserID != "99" || result.Username != "alice@example.test" {
		t.Fatalf("unexpected identity: %+v", result)
	}
	if result.AccessToken != "mastodon-token" {
		t.Fatalf("access token = %q", result.AccessToken)
	}
	if result.Meta["instance"] != strings.TrimRight(server.URL, "/") {
		t.Fatalf("meta instance = %v", result.Meta["instance"])
	}
}

func TestRefresh(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		if r.PostForm.Get("grant_type") != "refresh_token" {
			t.Errorf("grant_type = %q", r.PostForm.Get("grant_type"))
		}
		if r.PostForm.Get("refresh_token") != "old-refresh" {
			t.Errorf("refresh_token = %q", r.PostForm.Get("refresh_token"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"new-access","refresh_token":"new-refresh","expires_in":"120"}`))
	}))
	defer server.Close()

	m := testManager()
	m.HTTP = server.Client()
	m.ProviderMap[domain.PlatformX].TokenURL = server.URL + "/token"

	access, refresh, expires, err := m.Refresh(context.Background(), domain.PlatformX, "old-refresh")
	if err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if access != "new-access" || refresh != "new-refresh" {
		t.Fatalf("unexpected tokens: %q %q", access, refresh)
	}
	if expires == nil || time.Until(*expires) < 119*time.Second {
		t.Fatalf("unexpected expiry: %v", expires)
	}

	if _, _, _, err := m.Refresh(context.Background(), domain.PlatformX, ""); !errors.Is(err, ErrNoRefreshToken) {
		t.Fatalf("empty refresh token error = %v, want ErrNoRefreshToken", err)
	}
}
