package api

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/neurorune/trypost-go/internal/domain"
)

// handleOAuthProviders lists which networks can use a hosted connect flow and
// which must be connected with a manually supplied token.
func (s *Server) handleOAuthProviders(w http.ResponseWriter, _ *http.Request) {
	if s.oauth == nil {
		writeJSON(w, http.StatusOK, map[string]any{"data": []any{}})
		return
	}
	infos := s.oauth.Providers()
	out := make([]map[string]any, 0, len(infos))
	for _, info := range infos {
		out = append(out, map[string]any{
			"platform":   info.Platform,
			"label":      info.Label,
			"configured": info.Configured,
			"manual":     info.Manual,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": out})
}

// handleOAuthStart returns the authorisation URL as JSON. The browser uses
// the public GET route below; API clients can call this with a bearer token.
func (s *Server) handleOAuthStart(w http.ResponseWriter, r *http.Request) {
	if s.oauth == nil {
		writeAPIError(w, http.StatusServiceUnavailable, "oauth_disabled", "OAuth is not configured", "")
		return
	}
	platform := domain.Platform(strings.TrimSpace(r.PathValue("platform")))
	returnPath := sanitizeReturnPath(r.URL.Query().Get("return"))
	instance := strings.TrimSpace(r.URL.Query().Get("instance"))
	authURL, err := s.oauth.ConnectURL(platform, instance, workspaceID(r), returnPath)
	if err != nil {
		writeError(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"url": authURL}})
}

// handleOAuthStartBrowser starts a flow from a browser navigation. Browsers
// cannot attach the bearer header to a top-level redirect, so the web client
// passes the token in the query string. The request log records only the path.
func (s *Server) handleOAuthStartBrowser(w http.ResponseWriter, r *http.Request) {
	if s.oauth == nil {
		s.oauthError(w, r, "OAuth is not configured")
		return
	}
	plaintext := bearerOrQuery(r)
	if plaintext == "" {
		s.oauthErrorStatus(w, r, http.StatusUnauthorized, "missing API token; sign in again")
		return
	}
	token, err := s.tokens.Resolve(r.Context(), plaintext)
	if err != nil {
		s.oauthErrorStatus(w, r, http.StatusUnauthorized, "invalid or expired API token")
		return
	}
	if !token.HasScope("channels:write") {
		s.oauthErrorStatus(w, r, http.StatusForbidden, "token lacks channels:write scope")
		return
	}
	s.touchToken(token.ID)

	platform := domain.Platform(strings.TrimSpace(r.PathValue("platform")))
	returnPath := sanitizeReturnPath(r.URL.Query().Get("return"))
	instance := strings.TrimSpace(r.URL.Query().Get("instance"))
	authURL, err := s.oauth.ConnectURL(platform, instance, token.WorkspaceID, returnPath)
	if err != nil {
		s.oauthError(w, r, err.Error())
		return
	}
	http.Redirect(w, r, authURL, http.StatusFound)
}

// handleOAuthCallback completes a flow. It is unauthenticated by design: the
// signed, short-lived state carries the workspace and is verified by the
// oauth package before any channel is written.
func (s *Server) handleOAuthCallback(w http.ResponseWriter, r *http.Request) {
	if s.oauth == nil {
		s.oauthError(w, r, "OAuth is not configured")
		return
	}
	platform := domain.Platform(strings.TrimSpace(r.PathValue("platform")))
	if providerErr := r.URL.Query().Get("error"); providerErr != "" {
		message := r.URL.Query().Get("error_description")
		if message == "" {
			message = providerErr
		}
		s.oauthError(w, r, message)
		return
	}
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	state := strings.TrimSpace(r.URL.Query().Get("state"))
	if code == "" || state == "" {
		s.oauthError(w, r, "the provider did not return a code")
		return
	}
	channel, returnPath, err := s.oauth.Complete(r.Context(), platform, code, state)
	if err != nil {
		s.log.Warn("oauth callback failed", "platform", platform, "error", err)
		s.oauthError(w, r, err.Error())
		return
	}
	s.log.Info("oauth channel connected", "platform", channel.Platform, "channel_id", channel.ID)
	target := sanitizeReturnPath(returnPath)
	query := url.Values{}
	query.Set("oauth", "connected")
	query.Set("platform", string(channel.Platform))
	http.Redirect(w, r, withQuery(target, query), http.StatusFound)
}

// oauthError sends the browser back to the app with a readable message. HTML
// clients get a redirect; API clients get JSON.
func (s *Server) oauthError(w http.ResponseWriter, r *http.Request, message string) {
	s.oauthErrorStatus(w, r, http.StatusBadRequest, message)
}

func (s *Server) oauthErrorStatus(w http.ResponseWriter, r *http.Request, status int, message string) {
	message = strings.TrimSpace(message)
	if len(message) > 300 {
		message = message[:300]
	}
	if strings.Contains(r.Header.Get("Accept"), "text/html") && s.web != nil {
		query := url.Values{}
		query.Set("oauth", "error")
		query.Set("message", message)
		http.Redirect(w, r, withQuery("/", query), http.StatusFound)
		return
	}
	writeAPIError(w, status, "oauth_error", message, "")
}

func sanitizeReturnPath(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "/channels"
	}
	if !strings.HasPrefix(value, "/") || strings.HasPrefix(value, "//") || strings.ContainsAny(value, "\r\n") {
		return "/channels"
	}
	return value
}

func withQuery(path string, query url.Values) string {
	if len(query) == 0 {
		return path
	}
	separator := "?"
	if strings.Contains(path, "?") {
		separator = "&"
	}
	return path + separator + query.Encode()
}

func bearerOrQuery(r *http.Request) string {
	if header := r.Header.Get("Authorization"); strings.HasPrefix(header, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
	}
	return strings.TrimSpace(r.URL.Query().Get("token"))
}
