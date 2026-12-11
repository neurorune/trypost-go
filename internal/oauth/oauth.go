// Package oauth implements the OAuth 2.0 authorisation-code connect flows and
// token refresh for the social networks supported by TryPost.
//
// The package is deliberately free of any storage or HTTP routing concerns.
// The API calls AuthorizeURL (or AuthorizeURLInstance for Mastodon) to start a
// flow and Exchange from the callback route; the worker calls Refresh when a
// stored access token is close to expiry. Every stateful concern except the
// short-lived in-memory Mastodon app cache is derived from signed state, so a
// callback works across multiple API instances that share the same state key.
package oauth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/neurorune/trypost-go/internal/domain"
)

// TokenAuth selects how client credentials are sent to the token endpoint.
const (
	TokenAuthPost  = "post"
	TokenAuthBasic = "basic"
)

// Refresh grants understood by Refresh. The zero value is a standard
// refresh_token grant.
const (
	GrantRefreshToken      = "refresh_token"
	GrantFacebookLongLived = "fb_exchange_token"
	GrantThreadsRefresh    = "th_refresh_token"
)

const (
	// DefaultStateTTL is how long a user has to finish an authorisation.
	DefaultStateTTL = 10 * time.Minute
	// maxBody bounds every response body we read.
	maxBody = 1 << 20
	// maxErrorBody is the number of characters kept from an error response.
	maxErrorBody = 500
)

// ErrNoRefreshToken is returned by Refresh when the caller has no refresh
// token stored for the channel.
var ErrNoRefreshToken = errors.New("oauth: no refresh token stored")

// Identity is the profile returned by a provider after exchanging a code.
type Identity struct {
	PlatformUserID string
	Username       string
	DisplayName    string
	AvatarURL      string
	// AccessToken may override the token returned by the token endpoint. The
	// Instagram flow uses this to return the page token instead of the user
	// token.
	AccessToken string
	Meta        map[string]any
}

// IdentityFunc fetches the connected account profile with an access token.
type IdentityFunc func(ctx context.Context, m *Manager, p *Provider, accessToken string) (*Identity, error)

// Provider describes one OAuth application and the endpoints it talks to.
type Provider struct {
	Platform domain.Platform
	Label    string

	AuthURL    string
	TokenURL   string
	RefreshURL string
	Scopes     []string

	ClientID     string
	ClientSecret string

	UsePKCE    bool
	ExtraAuth  url.Values
	ExtraToken url.Values

	Refresh      bool
	RefreshGrant string
	TokenAuth    string
	// ClientIDParam is the form/query parameter used for the client ID. It is
	// "client_id" by default; TikTok uses "client_key".
	ClientIDParam string
	// ScopeSeparator is the string joining Scopes in the authorisation URL.
	// Most providers use a space, but Facebook, Instagram, Threads, TikTok and
	// Pinterest expect a comma.
	ScopeSeparator string

	// Manual platforms connect with an operator-supplied token instead of
	// OAuth (Bluesky, Telegram, Discord).
	Manual bool
	// Dynamic providers discover or register their application per instance
	// (Mastodon).
	Dynamic bool
	// Instance is the Mastodon instance host when one was configured on the
	// provider itself.
	Instance string

	Identity IdentityFunc
}

// ProviderInfo is the safe, public description of a provider used by the API.
type ProviderInfo struct {
	Platform   domain.Platform `json:"platform"`
	Label      string          `json:"label"`
	Configured bool            `json:"configured"`
	Manual     bool            `json:"manual"`
}

// Manager owns the configured providers and signs OAuth state.
type Manager struct {
	HTTP         *http.Client
	RedirectBase string
	StateKey     []byte

	// ProviderMap holds one entry per platform. It is exported so tests and
	// embedders can replace the environment-built table. Providers() returns
	// the safe public view of this map.
	ProviderMap map[domain.Platform]*Provider

	// StateTTL and Now are overridable in tests. Zero values mean the default
	// TTL and time.Now.
	StateTTL time.Duration
	Now      func() time.Time

	mu           sync.Mutex
	mastodonApps map[string]mastodonApp
}

// Result is a completed connection. AccessToken and RefreshToken are written
// to the encrypted channel record and must never be logged.
type Result struct {
	Platform       domain.Platform
	PlatformUserID string
	Username       string
	DisplayName    string
	AvatarURL      string
	AccessToken    string
	RefreshToken   string
	ExpiresAt      *time.Time
	Scopes         []string
	Meta           map[string]any

	// WorkspaceID and ReturnPath are copied from the signed state so the
	// callback can complete the flow without decoding it again.
	WorkspaceID string
	ReturnPath  string
}

type statePayload struct {
	Workspace string          `json:"workspace"`
	Platform  domain.Platform `json:"platform"`
	Return    string          `json:"return"`
	Verifier  string          `json:"verifier,omitempty"`
	Nonce     string          `json:"nonce"`
	Exp       int64           `json:"exp"`
	Instance  string          `json:"instance,omitempty"`
}

type mastodonApp struct {
	ClientID     string
	ClientSecret string
	ExpiresAt    time.Time
}

// NewManager builds the provider table from environment variables:
//
//	TRYPOST_X_CLIENT_ID/SECRET
//	TRYPOST_LINKEDIN_CLIENT_ID/SECRET
//	TRYPOST_MASTODON_CLIENT_ID/SECRET (optional; dynamic registration otherwise)
//	TRYPOST_FACEBOOK_CLIENT_ID/SECRET
//	TRYPOST_THREADS_CLIENT_ID/SECRET
//	TRYPOST_TIKTOK_CLIENT_ID/SECRET
//	TRYPOST_GOOGLE_CLIENT_ID/SECRET
//	TRYPOST_PINTEREST_CLIENT_ID/SECRET
//
// Instagram reuses the Facebook app. YouTube and Google Business Profile reuse
// the Google app.
func NewManager(httpClient *http.Client, redirectBase string, stateKey []byte) *Manager {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	m := &Manager{
		HTTP:         httpClient,
		RedirectBase: strings.TrimRight(strings.TrimSpace(redirectBase), "/"),
		StateKey:     append([]byte(nil), stateKey...),
		StateTTL:     DefaultStateTTL,
		Now:          time.Now,
		mastodonApps: map[string]mastodonApp{},
	}
	if len(m.StateKey) == 0 {
		// A random key still makes state tamper-proof inside one process. A
		// deployment that restarts between start and callback should configure
		// a stable key.
		key := make([]byte, 32)
		if _, err := rand.Read(key); err == nil {
			m.StateKey = key
		}
	}

	xID, xSecret := envClient("X")
	liID, liSecret := envClient("LINKEDIN")
	maID, maSecret := envClient("MASTODON")
	fbID, fbSecret := envClient("FACEBOOK")
	thID, thSecret := envClient("THREADS")
	ttID, ttSecret := envClient("TIKTOK")
	googID, googSecret := envClient("GOOGLE")
	pinID, pinSecret := envClient("PINTEREST")

	m.ProviderMap = map[domain.Platform]*Provider{
		domain.PlatformX: {
			Platform:     domain.PlatformX,
			Label:        "X",
			AuthURL:      "https://twitter.com/i/oauth2/authorize",
			TokenURL:     "https://api.x.com/2/oauth2/token",
			Scopes:       []string{"tweet.read", "tweet.write", "users.read", "offline.access", "media.write"},
			ClientID:     xID,
			ClientSecret: xSecret,
			UsePKCE:      true,
			Refresh:      true,
			TokenAuth:    TokenAuthBasic,
			Identity:     identityX,
		},
		domain.PlatformLinkedIn: {
			Platform:     domain.PlatformLinkedIn,
			Label:        "LinkedIn",
			AuthURL:      "https://www.linkedin.com/oauth/v2/authorization",
			TokenURL:     "https://www.linkedin.com/oauth/v2/accessToken",
			Scopes:       []string{"openid", "profile", "w_member_social"},
			ClientID:     liID,
			ClientSecret: liSecret,
			Refresh:      true,
			TokenAuth:    TokenAuthPost,
			Identity:     identityLinkedIn,
		},
		domain.PlatformLinkedInPage: {
			Platform:     domain.PlatformLinkedInPage,
			Label:        "LinkedIn Page",
			AuthURL:      "https://www.linkedin.com/oauth/v2/authorization",
			TokenURL:     "https://www.linkedin.com/oauth/v2/accessToken",
			Scopes:       []string{"openid", "profile", "w_organization_social", "r_organization_social", "rw_organization_admin"},
			ClientID:     liID,
			ClientSecret: liSecret,
			Refresh:      true,
			TokenAuth:    TokenAuthPost,
			Identity:     identityLinkedIn,
		},
		domain.PlatformInstagram: {
			Platform:       domain.PlatformInstagram,
			Label:          "Instagram",
			AuthURL:        "https://www.facebook.com/v21.0/dialog/oauth",
			TokenURL:       "https://graph.facebook.com/v21.0/oauth/access_token",
			Scopes:         []string{"instagram_basic", "instagram_content_publish", "pages_show_list", "pages_read_engagement"},
			ClientID:       fbID,
			ClientSecret:   fbSecret,
			Refresh:        true,
			RefreshGrant:   GrantFacebookLongLived,
			TokenAuth:      TokenAuthPost,
			ScopeSeparator: ",",
			Identity:       identityInstagram,
		},
		domain.PlatformFacebook: {
			Platform:       domain.PlatformFacebook,
			Label:          "Facebook Page",
			AuthURL:        "https://www.facebook.com/v21.0/dialog/oauth",
			TokenURL:       "https://graph.facebook.com/v21.0/oauth/access_token",
			Scopes:         []string{"pages_show_list", "pages_manage_posts", "pages_read_engagement"},
			ClientID:       fbID,
			ClientSecret:   fbSecret,
			Refresh:        true,
			RefreshGrant:   GrantFacebookLongLived,
			TokenAuth:      TokenAuthPost,
			ScopeSeparator: ",",
			Identity:       identityFacebook,
		},
		domain.PlatformThreads: {
			Platform:       domain.PlatformThreads,
			Label:          "Threads",
			AuthURL:        "https://threads.net/oauth/authorize",
			TokenURL:       "https://graph.threads.net/oauth/access_token",
			RefreshURL:     "https://graph.threads.net/refresh_access_token",
			Scopes:         []string{"threads_basic", "threads_content_publish"},
			ClientID:       thID,
			ClientSecret:   thSecret,
			Refresh:        true,
			RefreshGrant:   GrantThreadsRefresh,
			TokenAuth:      TokenAuthPost,
			ScopeSeparator: ",",
			Identity:       identityThreads,
		},
		domain.PlatformTikTok: {
			Platform:       domain.PlatformTikTok,
			Label:          "TikTok",
			AuthURL:        "https://www.tiktok.com/v2/auth/authorize/",
			TokenURL:       "https://open.tiktokapis.com/v2/oauth/token/",
			Scopes:         []string{"user.info.basic", "video.publish"},
			ClientID:       ttID,
			ClientSecret:   ttSecret,
			Refresh:        true,
			TokenAuth:      TokenAuthPost,
			ClientIDParam:  "client_key",
			ScopeSeparator: ",",
			Identity:       identityTikTok,
		},
		domain.PlatformYouTube: {
			Platform:     domain.PlatformYouTube,
			Label:        "YouTube",
			AuthURL:      "https://accounts.google.com/o/oauth2/v2/auth",
			TokenURL:     "https://oauth2.googleapis.com/token",
			Scopes:       []string{"https://www.googleapis.com/auth/youtube.upload", "https://www.googleapis.com/auth/youtube.readonly"},
			ClientID:     googID,
			ClientSecret: googSecret,
			ExtraAuth:    url.Values{"access_type": {"offline"}, "prompt": {"consent"}},
			Refresh:      true,
			TokenAuth:    TokenAuthPost,
			Identity:     identityYouTube,
		},
		domain.PlatformPinterest: {
			Platform:       domain.PlatformPinterest,
			Label:          "Pinterest",
			AuthURL:        "https://www.pinterest.com/oauth/",
			TokenURL:       "https://api.pinterest.com/v5/oauth/token",
			Scopes:         []string{"pins:read", "pins:write", "boards:read"},
			ClientID:       pinID,
			ClientSecret:   pinSecret,
			Refresh:        true,
			TokenAuth:      TokenAuthBasic,
			ScopeSeparator: ",",
			Identity:       identityPinterest,
		},
		domain.PlatformMastodon: {
			Platform:     domain.PlatformMastodon,
			Label:        "Mastodon",
			Scopes:       []string{"read", "write"},
			ClientID:     maID,
			ClientSecret: maSecret,
			Dynamic:      true,
			TokenAuth:    TokenAuthPost,
			Identity:     identityMastodon,
		},
		domain.PlatformGoogleBusiness: {
			Platform:     domain.PlatformGoogleBusiness,
			Label:        "Google Business Profile",
			AuthURL:      "https://accounts.google.com/o/oauth2/v2/auth",
			TokenURL:     "https://oauth2.googleapis.com/token",
			Scopes:       []string{"https://www.googleapis.com/auth/business.manage"},
			ClientID:     googID,
			ClientSecret: googSecret,
			ExtraAuth:    url.Values{"access_type": {"offline"}, "prompt": {"consent"}},
			Refresh:      true,
			TokenAuth:    TokenAuthPost,
			Identity:     identityGoogleBusiness,
		},
		domain.PlatformBluesky: {
			Platform: domain.PlatformBluesky,
			Label:    "Bluesky",
			Manual:   true,
		},
		domain.PlatformTelegram: {
			Platform: domain.PlatformTelegram,
			Label:    "Telegram",
			Manual:   true,
		},
		domain.PlatformDiscord: {
			Platform: domain.PlatformDiscord,
			Label:    "Discord",
			Manual:   true,
		},
	}
	return m
}

// NewManagerWithProviders builds a manager with an explicit provider table.
// It is useful for tests and for embedders that load credentials from a
// source other than the environment.
func NewManagerWithProviders(httpClient *http.Client, redirectBase string, stateKey []byte, providers map[domain.Platform]*Provider) *Manager {
	m := NewManager(httpClient, redirectBase, stateKey)
	if providers != nil {
		m.ProviderMap = providers
	}
	return m
}

func envClient(prefix string) (string, string) {
	return strings.TrimSpace(os.Getenv("TRYPOST_" + prefix + "_CLIENT_ID")),
		strings.TrimSpace(os.Getenv("TRYPOST_" + prefix + "_CLIENT_SECRET"))
}

// Providers returns the public provider list in a stable order.
func (m *Manager) Providers() []ProviderInfo {
	order := []domain.Platform{
		domain.PlatformX,
		domain.PlatformLinkedIn,
		domain.PlatformLinkedInPage,
		domain.PlatformInstagram,
		domain.PlatformFacebook,
		domain.PlatformThreads,
		domain.PlatformTikTok,
		domain.PlatformYouTube,
		domain.PlatformPinterest,
		domain.PlatformMastodon,
		domain.PlatformGoogleBusiness,
		domain.PlatformBluesky,
		domain.PlatformTelegram,
		domain.PlatformDiscord,
	}
	out := make([]ProviderInfo, 0, len(order))
	for _, platform := range order {
		p := m.ProviderMap[platform]
		if p == nil {
			continue
		}
		out = append(out, ProviderInfo{
			Platform:   platform,
			Label:      p.Label,
			Configured: p.configured(),
			Manual:     p.Manual,
		})
	}
	return out
}

// Configured reports whether a platform has enough configuration to start a
// flow. Manual platforms are always "configured" because the operator supplies
// their credentials directly.
func (m *Manager) Configured(platform domain.Platform) bool {
	p := m.ProviderMap[platform]
	return p != nil && p.configured()
}

func (p *Provider) configured() bool {
	if p == nil {
		return false
	}
	if p.Manual || p.Dynamic {
		return true
	}
	return p.ClientID != "" && p.ClientSecret != ""
}

func (p *Provider) clientIDParam() string {
	if p.ClientIDParam != "" {
		return p.ClientIDParam
	}
	return "client_id"
}

func (p *Provider) scopeSeparator() string {
	if p.ScopeSeparator != "" {
		return p.ScopeSeparator
	}
	return " "
}

func (p *Provider) refreshGrant() string {
	if p.RefreshGrant != "" {
		return p.RefreshGrant
	}
	return GrantRefreshToken
}

func (p *Provider) tokenAuth() string {
	if p.TokenAuth != "" {
		return p.TokenAuth
	}
	return TokenAuthPost
}

// RedirectURL is the callback URL registered with the provider. The platform
// segment is escaped so an unexpected platform value cannot change the route.
func (m *Manager) RedirectURL(platform domain.Platform) string {
	return strings.TrimRight(m.RedirectBase, "/") +
		"/api/v1/oauth/" + url.PathEscape(string(platform)) + "/callback"
}

// AuthorizeURL builds the provider consent URL and a signed, stateless state
// value. returnPath is sanitised to a relative path; an invalid value becomes
// "/" rather than an open redirect.
func (m *Manager) AuthorizeURL(platform domain.Platform, workspaceID, returnPath string) (string, string, error) {
	return m.authorizeURL(platform, "", workspaceID, returnPath)
}

// AuthorizeURLInstance is AuthorizeURL for Mastodon, where the user supplies
// the instance host. If instance is empty the provider's Instance field is
// used. Other platforms have fixed endpoints, so the instance is ignored.
//
// The signed state is part of the returned URL; callers that also need it as
// a separate value can use AuthorizeURLInstanceWithState.
func (m *Manager) AuthorizeURLInstance(platform domain.Platform, instance, workspaceID, returnPath string) (string, error) {
	authURL, _, err := m.authorizeURLInstance(platform, instance, workspaceID, returnPath)
	return authURL, err
}

// AuthorizeURLInstanceWithState behaves like AuthorizeURLInstance and also
// returns the signed state value.
func (m *Manager) AuthorizeURLInstanceWithState(platform domain.Platform, instance, workspaceID, returnPath string) (string, string, error) {
	return m.authorizeURLInstance(platform, instance, workspaceID, returnPath)
}

func (m *Manager) authorizeURLInstance(platform domain.Platform, instance, workspaceID, returnPath string) (string, string, error) {
	if platform != domain.PlatformMastodon {
		return m.authorizeURL(platform, "", workspaceID, returnPath)
	}
	return m.authorizeURL(platform, instance, workspaceID, returnPath)
}

func (m *Manager) authorizeURL(platform domain.Platform, instance, workspaceID, returnPath string) (string, string, error) {
	base := m.ProviderMap[platform]
	if base == nil {
		return "", "", fmt.Errorf("oauth: %s is not supported", platform)
	}
	if base.Manual {
		return "", "", fmt.Errorf("oauth: %s uses manual credentials, not OAuth", platform)
	}
	if !base.configured() {
		return "", "", fmt.Errorf("oauth: %s is not configured", platform)
	}

	p := base
	if platform == domain.PlatformMastodon {
		inst := instance
		if inst == "" {
			inst = base.Instance
		}
		if inst == "" {
			return "", "", errors.New("oauth: mastodon requires an instance")
		}
		var err error
		p, err = m.mastodonProvider(context.Background(), inst)
		if err != nil {
			return "", "", err
		}
	}

	verifier := ""
	if p.UsePKCE {
		var err error
		verifier, _, err = newPKCE()
		if err != nil {
			return "", "", err
		}
	}
	nonce, err := randomToken(16)
	if err != nil {
		return "", "", err
	}

	payload := statePayload{
		Workspace: workspaceID,
		Platform:  platform,
		Return:    sanitizeReturnPath(returnPath),
		Verifier:  verifier,
		Nonce:     nonce,
		Exp:       m.now().Add(m.stateTTL()).Unix(),
		Instance:  p.Instance,
	}
	state, err := m.encodeState(payload)
	if err != nil {
		return "", "", err
	}
	authURL, err := m.buildAuthorizeURL(p, state, verifier)
	if err != nil {
		return "", "", err
	}
	return authURL, state, nil
}

func (m *Manager) buildAuthorizeURL(p *Provider, state, verifier string) (string, error) {
	if p.AuthURL == "" {
		return "", fmt.Errorf("oauth: %s has no authorization endpoint", p.Platform)
	}
	u, err := url.Parse(p.AuthURL)
	if err != nil {
		return "", fmt.Errorf("oauth: invalid authorization endpoint: %w", err)
	}
	q := u.Query()
	q.Set("response_type", "code")
	q.Set(p.clientIDParam(), p.ClientID)
	q.Set("redirect_uri", m.RedirectURL(p.Platform))
	if len(p.Scopes) > 0 {
		q.Set("scope", strings.Join(p.Scopes, p.scopeSeparator()))
	}
	q.Set("state", state)
	for key, values := range p.ExtraAuth {
		for _, value := range values {
			q.Set(key, value)
		}
	}
	if p.UsePKCE {
		q.Set("code_challenge", pkceChallenge(verifier))
		q.Set("code_challenge_method", "S256")
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func (m *Manager) stateTTL() time.Duration {
	if m.StateTTL > 0 {
		return m.StateTTL
	}
	return DefaultStateTTL
}

func (m *Manager) now() time.Time {
	if m.Now != nil {
		return m.Now()
	}
	return time.Now()
}

func (m *Manager) encodeState(payload statePayload) (string, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("oauth: encode state: %w", err)
	}
	encoded := base64.RawURLEncoding.EncodeToString(raw)
	return encoded + "." + m.signState(encoded), nil
}

func (m *Manager) signState(encoded string) string {
	mac := hmac.New(sha256.New, m.StateKey)
	_, _ = mac.Write([]byte(encoded))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (m *Manager) decodeState(state string) (statePayload, error) {
	var payload statePayload
	parts := strings.Split(state, ".")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return payload, errors.New("oauth: malformed state")
	}
	expected := m.signState(parts[0])
	if !hmac.Equal([]byte(expected), []byte(parts[1])) {
		return payload, errors.New("oauth: invalid state signature")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return payload, errors.New("oauth: malformed state payload")
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return payload, errors.New("oauth: malformed state payload")
	}
	if payload.Platform == "" || !payload.Platform.Valid() {
		return payload, errors.New("oauth: state has an unknown platform")
	}
	if payload.Exp == 0 || !m.now().Before(time.Unix(payload.Exp, 0)) {
		return payload, errors.New("oauth: state has expired")
	}
	payload.Return = sanitizeReturnPath(payload.Return)
	return payload, nil
}

// sanitizeReturnPath keeps only relative paths beginning with exactly one
// slash. Anything that could be an absolute or protocol-relative URL becomes
// the application root.
func sanitizeReturnPath(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "/"
	}
	if strings.ContainsAny(raw, "\r\n\\") {
		return "/"
	}
	for _, r := range raw {
		if r < 0x20 || r == 0x7f {
			return "/"
		}
	}
	if !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") {
		return "/"
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "" || u.Host != "" || u.User != nil {
		return "/"
	}
	if u.Path == "" {
		return "/"
	}
	return raw
}

func randomToken(bytes int) (string, error) {
	buf := make([]byte, bytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("oauth: generate random value: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// newPKCE returns a verifier and its S256 challenge.
func newPKCE() (string, string, error) {
	verifier, err := randomToken(32)
	if err != nil {
		return "", "", err
	}
	return verifier, pkceChallenge(verifier), nil
}

// pkceChallenge is the RFC 7636 S256 transformation.
func pkceChallenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// normalizeInstance accepts "mastodon.social", "https://mastodon.social" or a
// test server origin and returns an origin without a trailing slash.
func normalizeInstance(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("oauth: mastodon instance is required")
	}
	if strings.ContainsAny(raw, "\r\n\t ") {
		return "", errors.New("oauth: invalid mastodon instance")
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("oauth: invalid mastodon instance: %w", err)
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return "", errors.New("oauth: mastodon instance must use http or https")
	}
	if u.Host == "" || u.User != nil {
		return "", errors.New("oauth: invalid mastodon instance")
	}
	if strings.Trim(u.Path, "/") != "" || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("oauth: mastodon instance must be a host without a path")
	}
	if strings.ContainsAny(u.Host, "\r\n\t ") {
		return "", errors.New("oauth: invalid mastodon instance")
	}
	return u.Scheme + "://" + strings.ToLower(u.Host), nil
}

func (m *Manager) mastodonProvider(ctx context.Context, instance string) (*Provider, error) {
	base := m.ProviderMap[domain.PlatformMastodon]
	if base == nil {
		return nil, errors.New("oauth: mastodon is not supported")
	}
	origin, err := normalizeInstance(instance)
	if err != nil {
		return nil, err
	}
	p := *base
	p.Instance = origin
	p.AuthURL = origin + "/oauth/authorize"
	p.TokenURL = origin + "/oauth/token"

	if base.ClientID == "" || base.ClientSecret == "" {
		app, err := m.mastodonApp(ctx, origin, base)
		if err != nil {
			return nil, err
		}
		p.ClientID = app.ClientID
		p.ClientSecret = app.ClientSecret
	}
	return &p, nil
}

func (m *Manager) mastodonApp(ctx context.Context, origin string, p *Provider) (mastodonApp, error) {
	m.mu.Lock()
	if app, ok := m.mastodonApps[origin]; ok && m.now().Before(app.ExpiresAt) {
		m.mu.Unlock()
		return app, nil
	}
	m.mu.Unlock()

	form := url.Values{}
	form.Set("client_name", "TryPost")
	form.Set("redirect_uris", m.RedirectURL(domain.PlatformMastodon))
	form.Set("scopes", strings.Join(p.Scopes, " "))

	var out struct {
		ClientID     string `json:"client_id"`
		ClientSecret string `json:"client_secret"`
	}
	if err := m.postForm(ctx, origin+"/api/v1/apps", form, nil, &out); err != nil {
		return mastodonApp{}, fmt.Errorf("oauth: register mastodon app: %w", err)
	}
	if out.ClientID == "" || out.ClientSecret == "" {
		return mastodonApp{}, errors.New("oauth: mastodon app registration did not return credentials")
	}
	app := mastodonApp{
		ClientID:     out.ClientID,
		ClientSecret: out.ClientSecret,
		ExpiresAt:    m.now().Add(24 * time.Hour),
	}

	m.mu.Lock()
	if m.mastodonApps == nil {
		m.mastodonApps = map[string]mastodonApp{}
	}
	m.mastodonApps[origin] = app
	m.mu.Unlock()
	return app, nil
}
