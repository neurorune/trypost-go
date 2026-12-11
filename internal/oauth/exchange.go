package oauth

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/neurorune/trypost-go/internal/domain"
)

// HTTPError is a non-2xx response. Body is sanitised, bounded and safe to
// return to an operator; tokens are never read into it by this package.
type HTTPError struct {
	Status int
	Body   string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("oauth: HTTP %d: %s", e.Status, e.Body)
}

// Exchange validates the callback state, exchanges the authorization code and
// fetches the connected account profile.
func (m *Manager) Exchange(ctx context.Context, platform domain.Platform, code, state string) (*Result, error) {
	if strings.TrimSpace(code) == "" {
		return nil, errors.New("oauth: authorization code is empty")
	}
	payload, err := m.decodeState(state)
	if err != nil {
		return nil, err
	}
	if payload.Platform != platform {
		return nil, fmt.Errorf("oauth: state belongs to %s, not %s", payload.Platform, platform)
	}

	p := m.ProviderMap[platform]
	if p == nil {
		return nil, fmt.Errorf("oauth: %s is not supported", platform)
	}
	if p.Manual {
		return nil, fmt.Errorf("oauth: %s uses manual credentials, not OAuth", platform)
	}
	if !p.configured() {
		return nil, fmt.Errorf("oauth: %s is not configured", platform)
	}
	if platform == domain.PlatformMastodon {
		instance := payload.Instance
		if instance == "" {
			instance = p.Instance
		}
		p, err = m.mastodonProvider(ctx, instance)
		if err != nil {
			return nil, err
		}
	}

	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", m.RedirectURL(platform))
	if payload.Verifier != "" {
		form.Set("code_verifier", payload.Verifier)
	}
	for key, values := range p.ExtraToken {
		for _, value := range values {
			form.Set(key, value)
		}
	}

	raw, err := m.tokenRequest(ctx, p, form)
	if err != nil {
		return nil, err
	}
	token, err := decodeTokenResponse(raw)
	if err != nil {
		return nil, err
	}

	scopes := p.Scopes
	if parsed := parseScopes(token.Scope); len(parsed) > 0 {
		scopes = parsed
	}

	identity := &Identity{}
	fetch := p.Identity
	if fetch == nil {
		fetch = defaultIdentity(platform)
	}
	if fetch == nil {
		return nil, fmt.Errorf("oauth: %s has no identity endpoint", platform)
	}
	identity, err = fetch(ctx, m, p, token.AccessToken)
	if err != nil {
		return nil, err
	}
	if identity == nil {
		identity = &Identity{}
	}
	meta := identity.Meta
	if meta == nil {
		meta = map[string]any{}
	}

	accessToken := token.AccessToken
	if identity.AccessToken != "" {
		// Instagram swaps the user token for the selected page token.
		accessToken = identity.AccessToken
	}
	refreshToken := token.RefreshToken
	if refreshToken == "" && (p.refreshGrant() == GrantFacebookLongLived || p.refreshGrant() == GrantThreadsRefresh) {
		// Facebook's long-lived exchange and Threads' refresh endpoint take
		// the current access token rather than a separate refresh token.
		refreshToken = accessToken
	}

	return &Result{
		Platform:       platform,
		PlatformUserID: identity.PlatformUserID,
		Username:       identity.Username,
		DisplayName:    identity.DisplayName,
		AvatarURL:      identity.AvatarURL,
		AccessToken:    accessToken,
		RefreshToken:   refreshToken,
		ExpiresAt:      m.expiry(token.ExpiresIn),
		Scopes:         scopes,
		Meta:           meta,
		WorkspaceID:    payload.Workspace,
		ReturnPath:     payload.Return,
	}, nil
}

type tokenResponse struct {
	AccessToken      string  `json:"access_token"`
	RefreshToken     string  `json:"refresh_token"`
	ExpiresIn        flexInt `json:"expires_in"`
	Scope            string  `json:"scope"`
	TokenType        string  `json:"token_type"`
	Error            string  `json:"error"`
	ErrorDescription string  `json:"error_description"`
}

// flexInt accepts both JSON numbers and strings, which providers disagree on.
type flexInt int64

func (f *flexInt) UnmarshalJSON(raw []byte) error {
	text := strings.TrimSpace(string(raw))
	if text == "" || text == "null" {
		*f = 0
		return nil
	}
	text = strings.Trim(text, `"`)
	if text == "" {
		*f = 0
		return nil
	}
	n, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		// Some providers return a float; truncate rather than fail the flow.
		value, ferr := strconv.ParseFloat(text, 64)
		if ferr != nil {
			return err
		}
		n = int64(value)
	}
	*f = flexInt(n)
	return nil
}

func decodeTokenResponse(raw []byte) (*tokenResponse, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil, errors.New("oauth: token endpoint returned an empty response")
	}

	var token tokenResponse
	if trimmed[0] == '{' {
		if err := json.Unmarshal(trimmed, &token); err != nil {
			return nil, fmt.Errorf("oauth: decode token response: %w", err)
		}
	} else {
		values, err := url.ParseQuery(string(trimmed))
		if err != nil {
			return nil, fmt.Errorf("oauth: decode token response: %w", err)
		}
		token.AccessToken = values.Get("access_token")
		token.RefreshToken = values.Get("refresh_token")
		token.Scope = values.Get("scope")
		token.TokenType = values.Get("token_type")
		token.Error = values.Get("error")
		token.ErrorDescription = values.Get("error_description")
		if seconds := values.Get("expires_in"); seconds != "" {
			if n, err := strconv.ParseInt(seconds, 10, 64); err == nil {
				token.ExpiresIn = flexInt(n)
			}
		}
	}

	if token.Error != "" {
		message := token.Error
		if token.ErrorDescription != "" {
			message += ": " + token.ErrorDescription
		}
		return nil, errors.New("oauth: token endpoint error: " + message)
	}
	if token.AccessToken == "" {
		return nil, errors.New("oauth: token response did not include access_token")
	}
	return &token, nil
}

func parseScopes(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ' ' || r == ',' || r == '\t' || r == '\n'
	})
	out := make([]string, 0, len(fields))
	for _, field := range fields {
		if field = strings.TrimSpace(field); field != "" {
			out = append(out, field)
		}
	}
	return out
}

func (m *Manager) expiry(seconds flexInt) *time.Time {
	if seconds <= 0 {
		return nil
	}
	at := m.now().Add(time.Duration(seconds) * time.Second)
	return &at
}

// tokenRequest posts a form to a provider's token endpoint, adding client
// credentials with either HTTP Basic or client_secret_post.
func (m *Manager) tokenRequest(ctx context.Context, p *Provider, form url.Values) ([]byte, error) {
	if p.TokenURL == "" {
		return nil, fmt.Errorf("oauth: %s has no token endpoint", p.Platform)
	}
	headers := map[string]string{}
	form.Set(p.clientIDParam(), p.ClientID)
	if p.tokenAuth() == TokenAuthBasic && p.ClientSecret != "" {
		credentials := base64.StdEncoding.EncodeToString([]byte(p.ClientID + ":" + p.ClientSecret))
		headers["Authorization"] = "Basic " + credentials
	} else if p.ClientSecret != "" {
		form.Set("client_secret", p.ClientSecret)
	}
	return m.request(ctx, http.MethodPost, p.TokenURL, strings.NewReader(form.Encode()),
		"application/x-www-form-urlencoded", headers)
}

func (m *Manager) postForm(ctx context.Context, endpoint string, form url.Values, headers map[string]string, out any) error {
	raw, err := m.request(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()),
		"application/x-www-form-urlencoded", headers)
	if err != nil {
		return err
	}
	if out == nil {
		return nil
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return errors.New("oauth: provider returned an empty response")
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("oauth: decode response: %w", err)
	}
	return nil
}

func (m *Manager) getJSON(ctx context.Context, endpoint, accessToken string, out any) error {
	headers := map[string]string{}
	if accessToken != "" {
		headers["Authorization"] = "Bearer " + accessToken
	}
	raw, err := m.request(ctx, http.MethodGet, endpoint, nil, "", headers)
	if err != nil {
		return err
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return errors.New("oauth: provider returned an empty response")
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("oauth: decode identity response: %w", err)
	}
	return nil
}

// request performs one HTTP call, bounds the response body and turns non-2xx
// responses into *HTTPError. It never includes credentials in the URL.
func (m *Manager) request(ctx context.Context, method, endpoint string, body io.Reader, contentType string, headers map[string]string) ([]byte, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, fmt.Errorf("oauth: build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "trypost-go/0.1")
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	client := m.HTTP
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		// url.Error includes the full URL, which for one refresh endpoint can
		// contain a token. Keep only the underlying cause.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return nil, fmt.Errorf("oauth: request failed: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return nil, fmt.Errorf("oauth: read response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &HTTPError{Status: resp.StatusCode, Body: sanitizeErrorBody(raw)}
	}
	return raw, nil
}

// sanitizeErrorBody collapses whitespace, removes control characters and
// truncates an error body so it is safe to surface.
func sanitizeErrorBody(raw []byte) string {
	text := strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, string(raw))
	text = strings.Join(strings.Fields(text), " ")
	runes := []rune(text)
	if len(runes) > maxErrorBody {
		text = string(runes[:maxErrorBody])
	}
	return text
}
