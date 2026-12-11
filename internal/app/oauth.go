package app

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// A small OAuth 2.1 authorization server for MCP connectors. Claude, ChatGPT
// and other MCP clients expect to discover it, register themselves, send the
// user through the browser once, and then call /mcp/trypost with the token.
// The browser step reuses the normal login session.

const oauthTokenTTL = 30 * 24 * time.Hour

func (s *Server) oauthOrigin(r *http.Request) string {
	if s.cfg.PublicURL != "" {
		return strings.TrimRight(s.cfg.PublicURL, "/")
	}
	return strings.TrimRight(forwardURL(r), "/")
}

func (s *Server) oauthProtectedResource(w http.ResponseWriter, r *http.Request) {
	origin := s.oauthOrigin(r)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, map[string]any{
		"resource":                 origin + "/mcp/trypost",
		"authorization_servers":    []string{origin},
		"bearer_methods_supported": []string{"header"},
		"scopes_supported":         []string{"mcp"},
	})
}

func (s *Server) oauthServerMetadata(w http.ResponseWriter, r *http.Request) {
	origin := s.oauthOrigin(r)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, map[string]any{
		"issuer":                                origin,
		"authorization_endpoint":                origin + "/oauth/authorize",
		"token_endpoint":                        origin + "/oauth/token",
		"registration_endpoint":                 origin + "/oauth/register",
		"response_types_supported":              []string{"code"},
		"grant_types_supported":                 []string{"authorization_code"},
		"code_challenge_methods_supported":      []string{"S256", "plain"},
		"token_endpoint_auth_methods_supported": []string{"none", "client_secret_post"},
		"scopes_supported":                      []string{"mcp"},
	})
}

func (s *Server) oauthRegister(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ClientName   string   `json:"client_name"`
		RedirectURIs []string `json:"redirect_uris"`
	}
	if err := decodeJSONBody(r, &in); err != nil || len(in.RedirectURIs) == 0 {
		apiError(w, http.StatusBadRequest, "redirect_uris is required.")
		return
	}
	for _, raw := range in.RedirectURIs {
		parsed, err := url.Parse(raw)
		if err != nil || parsed.Scheme == "" || parsed.Host == "" {
			apiError(w, http.StatusBadRequest, "redirect_uris must be absolute URLs.")
			return
		}
	}
	name := strings.TrimSpace(in.ClientName)
	if name == "" {
		name = "MCP client"
	}
	id := "mcp_" + newToken()
	secret := newToken()
	encoded, _ := json.Marshal(in.RedirectURIs)
	if _, err := s.db.Exec(r.Context(),
		`INSERT INTO oauth_clients (id, secret, name, redirect_uris, created_at) VALUES (?,?,?,?,?)`,
		id, hashToken(secret), name, string(encoded), nowISO()); err != nil {
		apiError(w, http.StatusInternalServerError, "The client could not be registered.")
		return
	}
	apiJSON(w, http.StatusCreated, map[string]any{
		"client_id": id, "client_secret": secret, "client_name": name,
		"redirect_uris": in.RedirectURIs, "token_endpoint_auth_method": "client_secret_post",
	})
}

type oauthClient struct {
	ID           string
	Name         string
	RedirectURIs []string
}

func (s *Server) oauthClientByID(r *http.Request, id string) (*oauthClient, error) {
	var name, raw string
	if err := s.db.QueryRow(r.Context(),
		`SELECT name, redirect_uris FROM oauth_clients WHERE id = ?`, id).Scan(&name, &raw); err != nil {
		return nil, err
	}
	var uris []string
	_ = json.Unmarshal([]byte(raw), &uris)
	return &oauthClient{ID: id, Name: name, RedirectURIs: uris}, nil
}

func (c *oauthClient) allows(redirect string) bool {
	for _, uri := range c.RedirectURIs {
		if uri == redirect {
			return true
		}
	}
	return false
}

func (s *Server) oauthAuthorize(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		s.oauthAuthorizeApprove(w, r)
		return
	}
	q := r.URL.Query()
	clientID := q.Get("client_id")
	redirectURI := q.Get("redirect_uri")
	client, err := s.oauthClientByID(r, clientID)
	if err != nil || redirectURI == "" || !client.allows(redirectURI) {
		http.Error(w, "Invalid OAuth client or redirect URI.", http.StatusBadRequest)
		return
	}
	if q.Get("response_type") != "code" {
		http.Error(w, "Only the authorization code flow is supported.", http.StatusBadRequest)
		return
	}
	sess := sessionFrom(r.Context())
	if sess == nil || sess.UserID == "" {
		if sess != nil {
			sess.LoginRedirect = r.URL.RequestURI()
			sess.dirty = true
		}
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}

	var b strings.Builder
	b.WriteString("<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><meta name=\"viewport\" content=\"width=device-width,initial-scale=1\"><title>Authorize ")
	b.WriteString(html.EscapeString(client.Name))
	b.WriteString("</title><style>body{font-family:system-ui,sans-serif;max-width:32rem;margin:4rem auto;padding:0 1.5rem;color:#111}button{background:#111;color:#fff;border:0;border-radius:.5rem;padding:.75rem 1.25rem;font-size:1rem;cursor:pointer}code{background:#f3f4f6;padding:.15rem .35rem;border-radius:.25rem}</style></head><body><h1>Connect ")
	b.WriteString(html.EscapeString(client.Name))
	b.WriteString(" to TryPost</h1><p>This app will be able to read and manage posts, ideas, channels and settings in your current workspace.</p><form method=\"post\" action=\"/oauth/authorize\">")
	fields := map[string]string{
		"_token": sess.CSRF, "client_id": client.ID, "redirect_uri": redirectURI,
		"response_type": "code", "state": q.Get("state"), "scope": q.Get("scope"),
		"code_challenge": q.Get("code_challenge"), "code_challenge_method": q.Get("code_challenge_method"),
	}
	for _, key := range []string{"_token", "client_id", "redirect_uri", "response_type", "state", "scope", "code_challenge", "code_challenge_method"} {
		if fields[key] == "" {
			continue
		}
		b.WriteString("<input type=\"hidden\" name=\"" + key + "\" value=\"" + html.EscapeString(fields[key]) + "\">")
	}
	b.WriteString("<p><button type=\"submit\">Authorize</button></p></form></body></html>")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(b.String()))
}

func (s *Server) oauthAuthorizeApprove(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	if sess == nil || sess.UserID == "" {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	clientID := r.PostFormValue("client_id")
	redirectURI := r.PostFormValue("redirect_uri")
	client, err := s.oauthClientByID(r, clientID)
	if err != nil || redirectURI == "" || !client.allows(redirectURI) {
		http.Error(w, "Invalid OAuth client or redirect URI.", http.StatusBadRequest)
		return
	}
	u, err := s.userByID(r.Context(), sess.UserID)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	ws, err := s.currentWorkspace(r.Context(), u)
	if err != nil {
		http.Error(w, "No workspace selected.", http.StatusConflict)
		return
	}

	code := newToken()
	_, err = s.db.Exec(r.Context(),
		`INSERT INTO oauth_codes (code_hash, client_id, user_id, workspace_id, redirect_uri,
		        code_challenge, code_challenge_method, expires_at, used, created_at)
		 VALUES (?,?,?,?,?,?,?,?,0,?)`,
		hashToken(code), client.ID, u.ID, ws.ID, redirectURI,
		r.PostFormValue("code_challenge"), r.PostFormValue("code_challenge_method"),
		dbISO(time.Now().Add(10*time.Minute)), nowISO())
	if err != nil {
		http.Error(w, "The authorization could not be stored.", http.StatusInternalServerError)
		return
	}

	target, err := url.Parse(redirectURI)
	if err != nil {
		http.Error(w, "Invalid redirect URI.", http.StatusBadRequest)
		return
	}
	values := target.Query()
	values.Set("code", code)
	if state := r.PostFormValue("state"); state != "" {
		values.Set("state", state)
	}
	target.RawQuery = values.Encode()
	http.Redirect(w, r, target.String(), http.StatusSeeOther)
}

func (s *Server) oauthToken(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		apiJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_request"})
		return
	}
	if r.PostFormValue("grant_type") != "authorization_code" {
		apiJSON(w, http.StatusBadRequest, map[string]any{"error": "unsupported_grant_type"})
		return
	}
	code := r.PostFormValue("code")
	clientID := r.PostFormValue("client_id")
	redirectURI := r.PostFormValue("redirect_uri")
	if code == "" || clientID == "" {
		apiJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_request"})
		return
	}
	client, err := s.oauthClientByID(r, clientID)
	if err != nil {
		apiJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_client"})
		return
	}
	if secret := r.PostFormValue("client_secret"); secret != "" {
		var stored string
		_ = s.db.QueryRow(r.Context(), `SELECT secret FROM oauth_clients WHERE id = ?`, clientID).Scan(&stored)
		if subtle.ConstantTimeCompare([]byte(stored), []byte(hashToken(secret))) != 1 {
			apiJSON(w, http.StatusUnauthorized, map[string]any{"error": "invalid_client"})
			return
		}
	}

	var userID, workspaceID, storedRedirect, challenge, method, expires string
	var used int
	err = s.db.QueryRow(r.Context(),
		`SELECT user_id, workspace_id, redirect_uri, COALESCE(code_challenge,''), COALESCE(code_challenge_method,''),
		        expires_at, used
		 FROM oauth_codes WHERE code_hash = ? AND client_id = ?`, hashToken(code), clientID).
		Scan(&userID, &workspaceID, &storedRedirect, &challenge, &method, &expires, &used)
	if err != nil || used != 0 || (redirectURI != "" && redirectURI != storedRedirect) {
		apiJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_grant"})
		return
	}
	if when, valid := parseTime(expires); !valid || when.Before(time.Now()) {
		apiJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_grant"})
		return
	}
	if challenge != "" {
		verifier := r.PostFormValue("code_verifier")
		computed := verifier
		if method != "plain" {
			sum := sha256.Sum256([]byte(verifier))
			computed = base64.RawURLEncoding.EncodeToString(sum[:])
		}
		if subtle.ConstantTimeCompare([]byte(challenge), []byte(computed)) != 1 {
			apiJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_grant", "error_description": "PKCE verification failed"})
			return
		}
	}
	if _, err := s.db.Exec(r.Context(), `UPDATE oauth_codes SET used = 1 WHERE code_hash = ?`, hashToken(code)); err != nil {
		apiJSON(w, http.StatusInternalServerError, map[string]any{"error": "server_error"})
		return
	}

	access := "tp_" + newToken()
	now := nowISO()
	_, err = s.db.Exec(r.Context(),
		`INSERT INTO api_tokens (id, workspace_id, user_id, name, token_hash, abilities, client_id, expires_at, created_at, updated_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?)`,
		newID(), workspaceID, userID, client.Name, hashToken(access), `["mcp"]`, client.ID,
		dbISO(time.Now().Add(oauthTokenTTL)), now, now)
	if err != nil {
		apiJSON(w, http.StatusInternalServerError, map[string]any{"error": "server_error"})
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	apiJSON(w, http.StatusOK, map[string]any{
		"access_token": access, "token_type": "Bearer", "expires_in": int(oauthTokenTTL.Seconds()),
		"scope": "mcp",
	})
}

func oauthPKCEChallenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

var _ = fmt.Sprintf
