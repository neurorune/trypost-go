package app

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const mastodonScopes = "read:accounts read:statuses write:statuses write:media"

type mastodonApp struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}

type mastodonToken struct {
	AccessToken string `json:"access_token"`
	Scope       string `json:"scope"`
}

type mastodonAccount struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	Acct        string `json:"acct"`
	DisplayName string `json:"display_name"`
	Avatar      string `json:"avatar"`
}

// registerConnectRoutes wires the social connection flows. Redirect-based
// OAuth flows need per-instance app credentials; Bluesky is implemented
// end-to-end because it authenticates with an app password instead.
func (s *Server) registerConnectRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /connect/bluesky", s.blueskyConnectPage)
	mux.HandleFunc("POST /connect/bluesky", s.blueskyConnectStore)
	mux.HandleFunc("GET /connect/mastodon", s.mastodonConnectPage)
	mux.HandleFunc("POST /connect/mastodon", s.mastodonConnectStore)
	mux.HandleFunc("GET /accounts/mastodon/callback", s.mastodonCallback)
	mux.HandleFunc("GET /connect/facebook", s.facebookConnect)
	mux.HandleFunc("GET /accounts/facebook/callback", s.facebookCallback)
	mux.HandleFunc("GET /connect/instagram", s.instagramConnect)
	mux.HandleFunc("GET /accounts/instagram/callback", s.instagramCallback)
	mux.HandleFunc("GET /connect/instagram-facebook", s.instagramFacebookConnect)
	mux.HandleFunc("GET /accounts/instagram-facebook/callback", s.instagramFacebookCallback)
	mux.HandleFunc("GET /connect/{platform}", s.connectRedirect)
	mux.HandleFunc("POST /connect/{platform}", s.connectRedirect)
	mux.HandleFunc("GET /connect/{platform}/finish", s.connectFinish)
	mux.HandleFunc("POST /connect/{platform}/finish", s.connectFinishStore)
}

func (s *Server) blueskyConnectPage(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	sess := sessionFrom(r.Context())
	s.rememberConnectTarget(r, sess)
	props := map[string]any{
		"errors":  currentErrors(r),
		"backUrl": connectBackURL(sess),
	}
	s.render(w, r, sess, u, "accounts/BlueskyConnect", props)
}

func (s *Server) blueskyConnectStore(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	identifier := strings.TrimSpace(formOrJSONValue(r, "identifier"))
	password := formOrJSONValue(r, "password")
	if identifier == "" || password == "" {
		message := "The identifier and app password are required."
		if identifier != "" {
			message = "The app password field is required."
		} else if password != "" {
			message = "The identifier field is required."
		}
		s.connectFormError(w, r, "bluesky", "password", message)
		return
	}

	session, err := blueskyCreateSession(r.Context(), identifier, password)
	if err != nil {
		s.connectFormError(w, r, "bluesky", "password", "These credentials do not match our records. Use an app password, not your main password.")
		return
	}
	profile := blueskyProfile(r.Context(), session)
	handle := session.Handle
	if handle == "" {
		handle = identifier
	}
	display := profile.DisplayName
	if display == "" {
		display = handle
	}

	meta := map[string]any{
		"service":    "https://bsky.social",
		"identifier": identifier,
		"did":        session.DID,
		"handle":     handle,
	}
	metaJSON := jsonString(meta)
	now := nowISO()
	var position int
	_ = s.db.QueryRow(r.Context(), `SELECT COALESCE(MAX(position),0)+1 FROM social_accounts WHERE workspace_id = ?`, ws.ID).Scan(&position)
	id := newID()
	created := false
	var existingID string
	_ = s.db.QueryRow(r.Context(),
		`SELECT id FROM social_accounts WHERE workspace_id = ? AND platform = 'bluesky' AND platform_user_id = ?`,
		ws.ID, session.DID).Scan(&existingID)
	if existingID != "" {
		_, err = s.db.Exec(r.Context(),
			`UPDATE social_accounts SET username = ?, display_name = ?, avatar_url = ?, access_token = ?,
			        refresh_token = ?, token_expires_at = ?, meta = ?, status = 'connected',
			        error_message = NULL, disconnected_at = NULL, updated_at = ? WHERE id = ?`,
			handle, display, profile.Avatar, session.AccessJWT, session.RefreshJWT,
			dbISO(time.Now().Add(2*time.Hour)), metaJSON, now, existingID)
	} else {
		created = true
		existingID = id
		_, err = s.db.Exec(r.Context(),
			`INSERT INTO social_accounts (id, workspace_id, platform, platform_user_id, username, display_name,
			        avatar_url, access_token, refresh_token, token_expires_at, scopes, meta, status, timezone,
			        position, created_at, updated_at)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			id, ws.ID, "bluesky", session.DID, handle, display, profile.Avatar,
			session.AccessJWT, session.RefreshJWT, dbISO(time.Now().Add(2*time.Hour)), "atproto", metaJSON,
			"connected", u.Timezone, position, now, now)
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	sess := sessionFrom(r.Context())
	if created && sess.ConnectReconnect == "" {
		if sess.Flash == nil {
			sess.Flash = map[string]any{}
		}
		sess.Flash["connectedChannel"] = map[string]any{"accountId": existingID, "created": true}
	}
	sess.ConnectReconnect = ""
	sess.ConnectReturnTo = ""
	flash(sess, "Bluesky connected.", "success")
	http.Redirect(w, r, "/channels/"+existingID+"/publish", http.StatusSeeOther)
}

type blueskySession struct {
	DID        string `json:"did"`
	Handle     string `json:"handle"`
	AccessJWT  string `json:"accessJwt"`
	RefreshJWT string `json:"refreshJwt"`
}

func blueskyCreateSession(ctx context.Context, identifier, password string) (*blueskySession, error) {
	body, _ := json.Marshal(map[string]string{"identifier": identifier, "password": password})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://bsky.social/xrpc/com.atproto.server.createSession", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("bluesky session: %s", resp.Status)
	}
	var session blueskySession
	if err := json.NewDecoder(resp.Body).Decode(&session); err != nil {
		return nil, err
	}
	if session.AccessJWT == "" {
		return nil, fmt.Errorf("bluesky session missing token")
	}
	return &session, nil
}

type blueskyProfileData struct {
	DisplayName string `json:"displayName"`
	Avatar      string `json:"avatar"`
}

func blueskyProfile(ctx context.Context, session *blueskySession) blueskyProfileData {
	var profile blueskyProfileData
	u := "https://bsky.social/xrpc/app.bsky.actor.getProfile?actor=" + url.QueryEscape(session.DID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return profile
	}
	req.Header.Set("Authorization", "Bearer "+session.AccessJWT)
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return profile
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		_ = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&profile)
	}
	return profile
}

func (s *Server) mastodonConnectPage(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	sess := sessionFrom(r.Context())
	s.rememberConnectTarget(r, sess)
	backURL := connectBackURL(sess)
	s.render(w, r, sess, u, "accounts/MastodonConnect", map[string]any{
		"errors":  currentErrors(r),
		"backUrl": backURL,
	})
}

func (s *Server) mastodonConnectStore(w http.ResponseWriter, r *http.Request) {
	_, _, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	instance := strings.TrimRight(strings.TrimSpace(formOrJSONValue(r, "instance")), "/")
	parsed, err := url.Parse(instance)
	if instance == "" || err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		s.connectFormError(w, r, "mastodon", "instance", "Enter the full URL of your Mastodon instance, for example https://mastodon.social.")
		return
	}

	callback := s.cfg.PublicURL + "/accounts/mastodon/callback"
	app, err := mastodonRegisterApp(r.Context(), instance, callback, s.cfg.PublicURL)
	if err != nil {
		s.log.Error("mastodon app registration", "instance", instance, "err", err)
		s.connectFormError(w, r, "mastodon", "instance", "This Mastodon instance could not be reached or refused the sign-in request. Check the URL and try again.")
		return
	}

	sess := sessionFrom(r.Context())
	state := newToken()
	sess.MastodonInstance = instance
	sess.MastodonClientID = app.ClientID
	sess.MastodonClientSecret = app.ClientSecret
	sess.MastodonState = state
	sess.dirty = true

	params := url.Values{}
	params.Set("client_id", app.ClientID)
	params.Set("response_type", "code")
	params.Set("redirect_uri", callback)
	params.Set("scope", mastodonScopes)
	params.Set("state", state)
	s.redirectExternal(w, r, instance+"/oauth/authorize?"+params.Encode())
}

// mastodonRegisterApp creates a per-instance OAuth application, which is the
// step Mastodon's API expects before it will show the consent screen. No
// operator-supplied client credentials are needed.
func mastodonRegisterApp(ctx context.Context, instance, callback, website string) (*mastodonApp, error) {
	body, _ := json.Marshal(map[string]string{
		"client_name":   "TryPost.it",
		"redirect_uris": callback,
		"scopes":        mastodonScopes,
		"website":       website,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, instance+"/api/v1/apps", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("register app: %s", resp.Status)
	}
	var app mastodonApp
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&app); err != nil {
		return nil, err
	}
	if app.ClientID == "" || app.ClientSecret == "" {
		return nil, fmt.Errorf("register app: response is missing client credentials")
	}
	return &app, nil
}

func (s *Server) mastodonCallback(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	instance := sess.MastodonInstance
	clientID := sess.MastodonClientID
	clientSecret := sess.MastodonClientSecret
	state := sess.MastodonState

	// The callback consumes the pending flow; a replay cannot be used twice.
	sess.MastodonInstance = ""
	sess.MastodonClientID = ""
	sess.MastodonClientSecret = ""
	sess.MastodonState = ""
	sess.dirty = true

	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	if instance == "" || clientID == "" || clientSecret == "" {
		s.connectFailure(w, r, "mastodon", "The sign-in session expired before Mastodon replied. Start the connection again.")
		return
	}
	if subtle.ConstantTimeCompare([]byte(state), []byte(r.URL.Query().Get("state"))) != 1 {
		s.connectFailure(w, r, "mastodon", "The sign-in request could not be verified. Start the connection again.")
		return
	}
	code := r.URL.Query().Get("code")
	if code == "" {
		s.connectFailure(w, r, "mastodon", "Mastodon did not authorize the connection.")
		return
	}

	callback := s.cfg.PublicURL + "/accounts/mastodon/callback"
	token, err := mastodonExchangeCode(r.Context(), instance, clientID, clientSecret, callback, code)
	if err != nil {
		s.log.Error("mastodon token exchange", "instance", instance, "err", err)
		s.connectFailure(w, r, "mastodon", "Mastodon did not accept the authorization. Start the connection again.")
		return
	}
	profile, err := mastodonVerifyCredentials(r.Context(), instance, token.AccessToken)
	if err != nil {
		s.log.Error("mastodon profile", "instance", instance, "err", err)
		s.connectFailure(w, r, "mastodon", "The Mastodon profile could not be read. Start the connection again.")
		return
	}
	if profile.ID == "" {
		s.connectFailure(w, r, "mastodon", "Mastodon returned an empty profile. Start the connection again.")
		return
	}

	handle := profile.Acct
	if handle == "" {
		handle = profile.Username
	}
	display := profile.DisplayName
	if display == "" {
		display = handle
	}
	meta := jsonString(map[string]any{
		"instance":      instance,
		"client_id":     clientID,
		"client_secret": clientSecret,
		"username":      handle,
		"display_name":  display,
		"service":       instance,
	})
	now := nowISO()
	created := false
	var existingID string
	_ = s.db.QueryRow(r.Context(),
		`SELECT id FROM social_accounts WHERE workspace_id = ? AND platform = 'mastodon' AND platform_user_id = ?`,
		ws.ID, profile.ID).Scan(&existingID)
	if existingID != "" {
		_, err = s.db.Exec(r.Context(),
			`UPDATE social_accounts SET username = ?, display_name = ?, avatar_url = ?, access_token = ?,
			        refresh_token = NULL, token_expires_at = NULL, scopes = ?, meta = ?, status = 'connected',
			        error_message = NULL, disconnected_at = NULL, updated_at = ? WHERE id = ?`,
			handle, display, profile.Avatar, token.AccessToken, token.Scope, meta, now, existingID)
	} else {
		created = true
		var position int
		_ = s.db.QueryRow(r.Context(), `SELECT COALESCE(MAX(position),0)+1 FROM social_accounts WHERE workspace_id = ?`, ws.ID).Scan(&position)
		existingID = newID()
		_, err = s.db.Exec(r.Context(),
			`INSERT INTO social_accounts (id, workspace_id, platform, platform_user_id, username, display_name,
			        avatar_url, access_token, refresh_token, token_expires_at, scopes, meta, status, timezone,
			        position, created_at, updated_at)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			existingID, ws.ID, "mastodon", profile.ID, handle, display, profile.Avatar,
			token.AccessToken, nil, nil, token.Scope, meta, "connected", u.Timezone,
			position, now, now)
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	if created && sess.ConnectReconnect == "" {
		if sess.Flash == nil {
			sess.Flash = map[string]any{}
		}
		sess.Flash["connectedChannel"] = map[string]any{"accountId": existingID, "created": true}
	}
	sess.ConnectReconnect = ""
	sess.ConnectReturnTo = ""
	flash(sess, "Mastodon connected.", "success")
	http.Redirect(w, r, "/channels/"+existingID+"/publish", http.StatusSeeOther)
}

func mastodonExchangeCode(ctx context.Context, instance, clientID, clientSecret, callback, code string) (*mastodonToken, error) {
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("client_id", clientID)
	form.Set("client_secret", clientSecret)
	form.Set("redirect_uri", callback)
	form.Set("code", code)
	form.Set("scope", mastodonScopes)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, instance+"/oauth/token", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("token exchange: %s", resp.Status)
	}
	var token mastodonToken
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&token); err != nil {
		return nil, err
	}
	if token.AccessToken == "" {
		return nil, fmt.Errorf("token exchange: response is missing access_token")
	}
	if token.Scope == "" {
		token.Scope = mastodonScopes
	}
	return &token, nil
}

func mastodonVerifyCredentials(ctx context.Context, instance, accessToken string) (*mastodonAccount, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, instance+"/api/v1/accounts/verify_credentials", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")
	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("verify credentials: %s", resp.Status)
	}
	var profile mastodonAccount
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&profile); err != nil {
		return nil, err
	}
	return &profile, nil
}

func (s *Server) connectRedirect(w http.ResponseWriter, r *http.Request) {
	platform := r.PathValue("platform")
	reason := connectUnavailableReason(platform)

	if r.Method == http.MethodPost && jsonWrite(r) {
		writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{
			"message": reason,
			"errors":  map[string]string{"platform": reason},
		})
		return
	}
	if r.Method == http.MethodPost {
		flash(sessionFrom(r.Context()), reason, "danger")
		http.Redirect(w, r, "/settings/workspace/channels", http.StatusSeeOther)
		return
	}

	u, _, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	sess := sessionFrom(r.Context())
	s.render(w, r, sess, u, "accounts/ConnectFinish", map[string]any{
		"platform":     platform,
		"state":        "error",
		"reason":       reason,
		"reconnecting": false,
		"identities":   []any{},
		"retryUrl":     nil,
		"switchUrl":    nil,
		"backUrl":      connectBackURL(sess),
	})
}

func (s *Server) connectFailure(w http.ResponseWriter, r *http.Request, platform, reason string) {
	q := url.Values{}
	q.Set("reason", reason)
	http.Redirect(w, r, "/connect/"+platform+"/finish?"+q.Encode(), http.StatusSeeOther)
}

func connectUnavailableReason(platform string) string {
	switch platform {
	case "telegram":
		return "Telegram is not available on this instance yet because no bot token is configured. Connect Bluesky or Mastodon to publish now."
	case "discord":
		return "Discord needs a developer OAuth app that this instance does not have. Connect Bluesky or Mastodon to publish now."
	case "instagram":
		return "Instagram login is not configured on this instance. Set INSTAGRAM_CLIENT_ID and INSTAGRAM_CLIENT_SECRET, or connect Instagram through Facebook instead."
	case "bluesky", "mastodon":
		return fmt.Sprintf("%s is not available on this instance yet. Connect Bluesky or Mastodon to publish now.", platformLabel(platform))
	default:
		return fmt.Sprintf("%s needs a developer OAuth app that this instance does not have. Connect Bluesky or Mastodon to publish now.", platformLabel(platform))
	}
}

// connectFormError answers an Inertia form post with field errors. A plain
// HTML post falls back to flashing and redirecting, like the other actions.
func (s *Server) connectFormError(w http.ResponseWriter, r *http.Request, platform, field, message string) {
	if wantsJSON(r) {
		w.Header().Set("X-Inertia", "true")
		writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{
			"message": message,
			"errors":  map[string]string{field: message},
		})
		return
	}
	if sess := sessionFrom(r.Context()); sess != nil {
		sess.Errors = map[string]string{field: message}
		sess.dirty = true
	}
	http.Redirect(w, r, "/connect/"+platform, http.StatusSeeOther)
}

// redirectExternal turns an external OAuth URL into a full browser navigation.
// Inertia writes cannot follow cross-origin redirects, so the client gets the
// 409 + X-Inertia-Location handshake that Inertia::location uses.
func (s *Server) redirectExternal(w http.ResponseWriter, r *http.Request, target string) {
	if isInertia(r) {
		w.Header().Set("X-Inertia-Location", target)
		w.WriteHeader(http.StatusConflict)
		return
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}

// rememberConnectTarget stores where a connection started so the OAuth
// callback can return there. Only same-site paths are accepted.
func (s *Server) rememberConnectTarget(r *http.Request, sess *Session) {
	if sess == nil {
		return
	}
	if target := safeReturnTo(r.URL.Query().Get("return_to")); target != "" {
		sess.ConnectReturnTo = target
	}
	if reconnect := strings.TrimSpace(r.URL.Query().Get("reconnect")); reconnect != "" {
		sess.ConnectReconnect = reconnect
	}
}

func connectBackURL(sess *Session) string {
	if sess != nil && sess.ConnectReturnTo != "" {
		return sess.ConnectReturnTo
	}
	return "/settings/workspace/channels"
}

func safeReturnTo(raw string) string {
	raw = strings.TrimSpace(raw)
	if !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") {
		return ""
	}
	return raw
}

func (s *Server) connectFinish(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	platform := r.PathValue("platform")
	reason := strings.TrimSpace(r.URL.Query().Get("reason"))
	if reason == "" {
		reason = "Connection was not completed."
	}
	s.render(w, r, sessionFrom(r.Context()), u, "accounts/ConnectFinish", map[string]any{
		"platform":     platform,
		"state":        "error",
		"reason":       reason,
		"reconnecting": false,
		"identities":   []any{},
		"retryUrl":     "/connect/" + platform,
		"switchUrl":    nil,
		"backUrl":      connectBackURL(sessionFrom(r.Context())),
	})
}

func (s *Server) connectFinishStore(w http.ResponseWriter, r *http.Request) {
	flash(sessionFrom(r.Context()), "Connection was not completed.", "danger")
	http.Redirect(w, r, "/settings/workspace/channels", http.StatusSeeOther)
}

func currentErrors(r *http.Request) map[string]string {
	sess := sessionFrom(r.Context())
	if sess == nil || sess.Errors == nil {
		return map[string]string{}
	}
	return sess.Errors
}
