package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// registerConnectRoutes wires the social connection flows. Redirect-based
// OAuth flows need per-instance app credentials; Bluesky is implemented
// end-to-end because it authenticates with an app password instead.
func (s *Server) registerConnectRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /connect/bluesky", s.blueskyConnectPage)
	mux.HandleFunc("POST /connect/bluesky", s.blueskyConnectStore)
	mux.HandleFunc("GET /connect/mastodon", s.mastodonConnectPage)
	mux.HandleFunc("POST /connect/mastodon", s.mastodonConnectStore)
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
	props := map[string]any{
		"errors":  currentErrors(r),
		"backUrl": "/settings/workspace/channels",
	}
	s.render(w, r, sessionFrom(r.Context()), u, "accounts/BlueskyConnect", props)
}

func (s *Server) blueskyConnectStore(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	identifier := strings.TrimSpace(formOrJSONValue(r, "identifier"))
	password := formOrJSONValue(r, "password")
	if identifier == "" || password == "" {
		sess := sessionFrom(r.Context())
		if sess != nil {
			sess.Errors = map[string]string{}
			if identifier == "" {
				sess.Errors["identifier"] = "The identifier field is required."
			}
			if password == "" {
				sess.Errors["password"] = "The password field is required."
			}
		}
		redirectBack(w, r, "/connect/bluesky")
		return
	}

	session, err := blueskyCreateSession(r.Context(), identifier, password)
	if err != nil {
		sess := sessionFrom(r.Context())
		if sess != nil {
			sess.Errors = map[string]string{"password": "These credentials do not match our records."}
		}
		redirectBack(w, r, "/connect/bluesky")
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
	flash(sessionFrom(r.Context()), "Bluesky connected.", "success")
	http.Redirect(w, r, "/settings/workspace/channels", http.StatusSeeOther)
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
	s.render(w, r, sessionFrom(r.Context()), u, "accounts/MastodonConnect", map[string]any{
		"backUrl": "/settings/workspace/channels",
	})
}

func (s *Server) mastodonConnectStore(w http.ResponseWriter, r *http.Request) {
	flash(sessionFrom(r.Context()), "Mastodon sign-in needs this instance's OAuth app credentials, which are not configured.", "danger")
	redirectBack(w, r, "/connect/mastodon")
}

func (s *Server) connectRedirect(w http.ResponseWriter, r *http.Request) {
	platform := r.PathValue("platform")
	flash(sessionFrom(r.Context()), fmt.Sprintf("%s connections are not configured on this instance.", platformLabel(platform)), "danger")
	http.Redirect(w, r, "/settings/workspace/channels", http.StatusSeeOther)
}

func (s *Server) connectFinish(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	platform := r.PathValue("platform")
	s.render(w, r, sessionFrom(r.Context()), u, "accounts/ConnectFinish", map[string]any{
		"platform":     platform,
		"state":        "error",
		"reason":       "Connection was not completed.",
		"reconnecting": false,
		"identities":   []any{},
		"retryUrl":     "/connect/" + platform,
		"switchUrl":    "/settings/workspace/channels",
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
