package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Instagram has two connection paths, mirroring upstream:
//
//   - "instagram" (Instagram API with Instagram Login): the operator's
//     Instagram app credentials drive Instagram's own OAuth window and the
//     token works against graph.instagram.com. No Facebook Page is involved.
//   - "instagram-facebook" (Professional account linked to a Facebook Page):
//     reuses the Facebook app; pages_show_list returns each Page's linked
//     instagram_business_account and the Page token doubles as the publishing
//     token. The fixed callback below matches upstream.
//
// Both use the same container/publish endpoints, so only the Graph host and the
// credentials differ.

const (
	instagramFacebookScopes = "public_profile,pages_show_list,pages_read_engagement,business_management,instagram_basic,instagram_content_publish,instagram_manage_insights"

	// instagramLoginScopes are the Instagram Login equivalents. The
	// instagram_business_* names replaced the old business_* ones; Meta
	// rejects the deprecated values.
	instagramLoginScopes = "instagram_business_basic,instagram_business_content_publish,instagram_business_manage_insights,instagram_business_manage_comments"
)

// Package variables so tests can shorten the media-processing wait and point
// the Graph/Instagram hosts at httptest servers.
var (
	instagramPollInterval = 3 * time.Second
	instagramPollTimeout  = 3 * time.Minute

	instagramGraphBase     = "https://graph.instagram.com/" + facebookGraphVersion + "/"
	instagramAuthorizeBase = "https://www.instagram.com/oauth/authorize"
	instagramTokenURL      = "https://api.instagram.com/oauth/access_token"
	instagramLongTokenURL  = "https://graph.instagram.com/access_token"
	instagramRefreshURL    = "https://graph.instagram.com/refresh_access_token"
)

func (s *Server) instagramJSON(ctx context.Context, method, path string, form url.Values, dst any) error {
	return graphJSON(ctx, instagramGraphBase, "instagram", method, path, form, dst)
}

// --- Instagram API with Instagram Login ------------------------------------

func (s *Server) instagramConfigured() bool {
	return s.cfg.InstagramClientID != "" && s.cfg.InstagramClientSecret != ""
}

func (s *Server) instagramConnect(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := s.workspaceContext(w, r); !ok {
		return
	}
	sess := sessionFrom(r.Context())
	s.rememberConnectTarget(r, sess)
	// Match upstream: an unconfigured instance still redirects so Instagram
	// shows its own error, rather than failing behind a local page.
	if !s.instagramConfigured() {
		s.log.Warn("instagram connect without app credentials; Instagram will reject the dialog")
	} else if s.cfg.InstagramClientID == s.cfg.FacebookClientID {
		// Very common mix-up: the Facebook app ID is not the Instagram app ID.
		s.log.Warn("INSTAGRAM_CLIENT_ID equals FACEBOOK_CLIENT_ID; Instagram Login needs the separate Instagram app ID from Business login settings")
	}
	state := newToken()
	if sess != nil {
		sess.InstagramState = state
		sess.dirty = true
	}
	s.redirectExternal(w, r, s.instagramLoginAuthorizeURL(state))
}

// instagramLoginAuthorizeURL builds the Business Login for Instagram dialog.
// The scope names are the Instagram business_* ones, not the Facebook ones.
func (s *Server) instagramLoginAuthorizeURL(state string) string {
	q := url.Values{}
	q.Set("client_id", s.cfg.InstagramClientID)
	q.Set("redirect_uri", s.cfg.InstagramRedirect)
	q.Set("response_type", "code")
	q.Set("scope", s.cfg.InstagramScopes)
	if state != "" {
		q.Set("state", state)
	}
	return instagramAuthorizeBase + "?" + q.Encode()
}

func (s *Server) instagramCallback(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	sess := sessionFrom(r.Context())
	q := r.URL.Query()
	if q.Get("error") != "" || q.Get("error_reason") != "" {
		s.connectFailure(w, r, "instagram", "Instagram cancelled the connection.")
		return
	}
	if state := q.Get("state"); state == "" || sess == nil || state != sess.InstagramState {
		s.connectFailure(w, r, "instagram", "The Instagram sign-in expired. Start again.")
		return
	}
	sess.InstagramState = ""
	sess.dirty = true
	code := q.Get("code")
	if code == "" {
		s.connectFailure(w, r, "instagram", "Instagram did not return an authorization code.")
		return
	}

	ctx := r.Context()
	token, userID, permissions, err := s.instagramExchangeCode(ctx, code)
	if err != nil {
		s.log.Error("instagram token exchange", "err", err)
		s.connectFailure(w, r, "instagram", "Instagram rejected the sign-in. Check the Instagram app ID and secret and that the callback URL is registered on the app.")
		return
	}
	expiresAt := ""
	if long, expiresIn, err := s.instagramLongLivedToken(ctx, token); err != nil {
		// The short-lived token still works for an hour, so keep it and let the
		// operator reconnect if Meta refused the exchange.
		s.log.Warn("instagram long-lived token", "err", err)
		expiresAt = dbISO(time.Now().Add(time.Hour))
	} else {
		token = long
		if expiresIn > 0 {
			expiresAt = dbISO(time.Now().Add(expiresIn))
		}
	}

	igID := strings.TrimSpace(userID)
	var profile instagramSelf
	if p, err := s.instagramProfile(ctx, token); err != nil {
		s.log.Warn("instagram profile", "err", err)
	} else {
		profile = p
		if profile.UserID != "" {
			igID = profile.UserID
		}
	}
	if igID == "" {
		s.connectFailure(w, r, "instagram", "Instagram did not return the professional account this app can publish to.")
		return
	}

	ch := instagramChannel{
		ID:             igID,
		Username:       profile.Username,
		Name:           profile.Name,
		Avatar:         profile.Avatar,
		AccessToken:    token,
		Scopes:         permissions,
		TokenExpiresAt: expiresAt,
		Meta: map[string]any{
			"instagram_business_id": igID,
			"login":                 "instagram",
			"account_type":          profile.AccountType,
		},
	}
	id, created, err := s.upsertInstagramAccount(ctx, ws.ID, u.Timezone, "instagram", ch)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	if sess.Flash == nil {
		sess.Flash = map[string]any{}
	}
	sess.Flash["connectedChannel"] = map[string]any{"accountId": id, "created": created}
	flash(sess, "Instagram connected.", "success")
	sess.ConnectReconnect = ""
	sess.ConnectReturnTo = ""
	http.Redirect(w, r, "/channels/"+id+"/publish", http.StatusSeeOther)
}

// instagramSelf is the /me payload for an Instagram Login token. The endpoint
// answers with the app-scoped id plus the professional account id in user_id;
// publishing needs the latter.
type instagramSelf struct {
	UserID      string
	Username    string
	Name        string
	AccountType string
	Avatar      string
}

func (s *Server) instagramProfile(ctx context.Context, token string) (instagramSelf, error) {
	q := url.Values{}
	q.Set("access_token", token)
	q.Set("fields", "user_id,username,name,account_type,profile_picture_url")
	var out struct {
		ID          string `json:"id"`
		UserID      string `json:"user_id"`
		Username    string `json:"username"`
		Name        string `json:"name"`
		AccountType string `json:"account_type"`
		Avatar      string `json:"profile_picture_url"`
		// Some responses wrap the user in data[]; accept both shapes.
		Data []struct {
			ID          string `json:"id"`
			UserID      string `json:"user_id"`
			Username    string `json:"username"`
			Name        string `json:"name"`
			AccountType string `json:"account_type"`
			Avatar      string `json:"profile_picture_url"`
		} `json:"data"`
	}
	if err := s.instagramJSON(ctx, http.MethodGet, "me", q, &out); err != nil {
		return instagramSelf{}, err
	}
	me := instagramSelf{
		UserID:      out.UserID,
		Username:    out.Username,
		Name:        out.Name,
		AccountType: out.AccountType,
		Avatar:      out.Avatar,
	}
	if me.UserID == "" && len(out.Data) > 0 {
		d := out.Data[0]
		me = instagramSelf{
			UserID:      d.UserID,
			Username:    d.Username,
			Name:        d.Name,
			AccountType: d.AccountType,
			Avatar:      d.Avatar,
		}
	}
	if me.UserID == "" {
		me.UserID = out.ID
	}
	return me, nil
}

// instagramExchangeCode trades the OAuth code for a short-lived Instagram user
// token. Meta returns the fields inside data[] for the Instagram Login flow but
// flattens them for older Basic Display apps, so both shapes are accepted.
func (s *Server) instagramExchangeCode(ctx context.Context, code string) (token, userID, permissions string, err error) {
	form := url.Values{}
	form.Set("client_id", s.cfg.InstagramClientID)
	form.Set("client_secret", s.cfg.InstagramClientSecret)
	form.Set("grant_type", "authorization_code")
	form.Set("redirect_uri", s.cfg.InstagramRedirect)
	form.Set("code", code)
	var out struct {
		AccessToken string `json:"access_token"`
		UserID      string `json:"user_id"`
		Permissions string `json:"permissions"`
		Data        []struct {
			AccessToken string `json:"access_token"`
			UserID      string `json:"user_id"`
			Permissions string `json:"permissions"`
		} `json:"data"`
	}
	if err := instagramForm(ctx, instagramTokenURL, form, &out); err != nil {
		return "", "", "", err
	}
	token, userID, permissions = out.AccessToken, out.UserID, out.Permissions
	if token == "" && len(out.Data) > 0 {
		token, userID, permissions = out.Data[0].AccessToken, out.Data[0].UserID, out.Data[0].Permissions
	}
	if token == "" {
		return "", "", "", fmt.Errorf("instagram oauth: response is missing access_token")
	}
	return token, userID, permissions, nil
}

func (s *Server) instagramLongLivedToken(ctx context.Context, token string) (string, time.Duration, error) {
	q := url.Values{}
	q.Set("grant_type", "ig_exchange_token")
	q.Set("client_secret", s.cfg.InstagramClientSecret)
	q.Set("access_token", token)
	var out struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
	}
	if err := instagramGET(ctx, instagramLongTokenURL, q, &out); err != nil {
		return "", 0, err
	}
	if out.AccessToken == "" {
		return "", 0, fmt.Errorf("instagram oauth: response is missing access_token")
	}
	return out.AccessToken, time.Duration(out.ExpiresIn) * time.Second, nil
}

// instagramRefreshAccessToken renews a long-lived token for another 60 days.
// Meta accepts the current token directly; there is no separate refresh token.
func (s *Server) instagramRefreshAccessToken(ctx context.Context, token string) (string, time.Duration, error) {
	q := url.Values{}
	q.Set("grant_type", "ig_refresh_token")
	q.Set("access_token", token)
	var out struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
	}
	if err := instagramGET(ctx, instagramRefreshURL, q, &out); err != nil {
		return "", 0, err
	}
	if out.AccessToken == "" {
		return "", 0, fmt.Errorf("instagram oauth: response is missing access_token")
	}
	return out.AccessToken, time.Duration(out.ExpiresIn) * time.Second, nil
}

func instagramForm(ctx context.Context, endpoint string, form url.Values, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	return instagramOAuthDo(req, dst)
}

func instagramGET(ctx context.Context, endpoint string, q url.Values, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	return instagramOAuthDo(req, dst)
}

func instagramOAuthDo(req *http.Request, dst any) error {
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("instagram oauth %s: %s", resp.Status, graphErrorText(body))
	}
	if dst == nil {
		return nil
	}
	if err := json.Unmarshal(body, dst); err != nil {
		return fmt.Errorf("instagram oauth decode: %w", err)
	}
	return nil
}

func (s *Server) instagramFacebookRedirect() string {
	return s.cfg.PublicURL + "/accounts/instagram-facebook/callback"
}

func (s *Server) instagramFacebookConnect(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := s.workspaceContext(w, r); !ok {
		return
	}
	sess := sessionFrom(r.Context())
	s.rememberConnectTarget(r, sess)
	if s.cfg.FacebookClientID == "" || s.cfg.FacebookClientSecret == "" {
		s.log.Warn("instagram-facebook connect without app credentials; Facebook will reject the dialog")
	}
	state := newToken()
	if sess != nil {
		sess.InstagramFBState = state
		sess.dirty = true
	}
	s.redirectExternal(w, r, s.instagramFacebookAuthorizeURL(state))
}

// instagramFacebookAuthorizeURL builds the Facebook Login dialog URL. When a
// Facebook Login for Business configuration is set, config_id replaces scope:
// Unified Login apps reject explicit scope lists with "Invalid Scopes", and a
// system-user configuration also requires response_type=code to be forced with
// override_default_response_type.
func (s *Server) instagramFacebookAuthorizeURL(state string) string {
	q := url.Values{}
	q.Set("client_id", s.cfg.FacebookClientID)
	q.Set("redirect_uri", s.instagramFacebookRedirect())
	q.Set("state", state)
	q.Set("response_type", "code")
	if cfgID := strings.TrimSpace(s.cfg.InstagramFacebookConfigID); cfgID != "" {
		q.Set("config_id", cfgID)
		q.Set("override_default_response_type", "true")
	} else {
		q.Set("auth_type", "rerequest")
		q.Set("scope", instagramFacebookScopes)
	}
	return "https://www.facebook.com/" + facebookGraphVersion + "/dialog/oauth?" + q.Encode()
}

func (s *Server) instagramFacebookCallback(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	sess := sessionFrom(r.Context())
	if r.URL.Query().Get("error") != "" {
		s.connectFailure(w, r, "instagram-facebook", "Instagram cancelled the connection.")
		return
	}
	if state := r.URL.Query().Get("state"); state == "" || sess == nil || state != sess.InstagramFBState {
		s.connectFailure(w, r, "instagram-facebook", "The Facebook sign-in expired. Start again.")
		return
	}
	sess.InstagramFBState = ""
	sess.dirty = true
	code := r.URL.Query().Get("code")
	if code == "" {
		s.connectFailure(w, r, "instagram-facebook", "Facebook did not return an authorization code.")
		return
	}

	ctx := r.Context()
	token, err := s.instagramFacebookUserToken(ctx, code)
	if err != nil {
		s.log.Error("instagram-facebook token exchange", "err", err)
		s.connectFailure(w, r, "instagram-facebook", "Facebook rejected the sign-in. Check the app redirect URI and try again.")
		return
	}
	channels, err := s.instagramFacebookChannels(ctx, token)
	if err != nil {
		s.log.Error("instagram-facebook accounts", "err", err)
		s.connectFailure(w, r, "instagram-facebook", "Facebook did not return the Instagram accounts this app can access. Check the app permissions and try again.")
		return
	}

	firstID := ""
	createdCount := 0
	for _, ch := range channels {
		id, created, err := s.upsertInstagramFacebookAccount(ctx, ws.ID, u.Timezone, ch)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		if created {
			createdCount++
		}
		if firstID == "" {
			firstID = id
		}
	}
	if firstID == "" {
		s.connectFailure(w, r, "instagram-facebook", "No Instagram professional account was shared with this app. Reconnect and select the Instagram account.")
		return
	}

	if sess.Flash == nil {
		sess.Flash = map[string]any{}
	}
	sess.Flash["connectedChannel"] = map[string]any{"accountId": firstID, "created": createdCount > 0}
	flash(sess, "Instagram connected.", "success")
	sess.ConnectReconnect = ""
	sess.ConnectReturnTo = ""
	http.Redirect(w, r, "/channels/"+firstID+"/publish", http.StatusSeeOther)
}

// instagramChannel is one Instagram professional account discovered during
// the Facebook flow, independent of whether it came from a Page-linked grant
// or a Unified Login system-user token.
type instagramChannel struct {
	ID          string
	Username    string
	Name        string
	Avatar      string
	AccessToken string
	// RefreshToken is unused by Instagram (long-lived tokens refresh
	// themselves) but the column is shared with the other networks.
	RefreshToken string
	// TokenExpiresAt is an ISO timestamp for tokens that expire, which is
	// every Instagram Login token and no Facebook Page token.
	TokenExpiresAt string
	Scopes         string
	Meta           map[string]any
}

// instagramFacebookUserToken exchanges the OAuth code. Facebook Login for
// Business system-user tokens cannot be swapped for a long-lived user token;
// they are already non-expiring, so the original token is kept if the
// exchange is rejected.
func (s *Server) instagramFacebookUserToken(ctx context.Context, code string) (string, error) {
	token, expiresIn, err := s.facebookCodeExchange(ctx, code, s.instagramFacebookRedirect())
	if err != nil {
		return "", err
	}
	long, err := s.facebookExtendToken(ctx, token)
	if err != nil {
		// A system-user configuration is expected to reject this; a real
		// user-token configuration should not, so only warn for the latter.
		if expiresIn > 0 || strings.TrimSpace(s.cfg.InstagramFacebookConfigID) == "" {
			s.log.Warn("instagram-facebook long-lived token exchange", "err", err)
		}
		return token, nil
	}
	return long, nil
}

// instagramFacebookChannels lists the Instagram accounts the app received.
// With a Unified Login configuration the system-user token exposes them via
// /me/assigned_instagram_accounts; the Page-linked flow exposes them through
// /me/accounts. The latter also works as a fallback for configurations that
// only shared Pages.
func (s *Server) instagramFacebookChannels(ctx context.Context, token string) ([]instagramChannel, error) {
	if strings.TrimSpace(s.cfg.InstagramFacebookConfigID) != "" {
		accounts, err := s.instagramAssignedAccounts(ctx, token)
		if err != nil {
			s.log.Warn("instagram-facebook assigned accounts", "err", err)
		} else if len(accounts) > 0 {
			return accounts, nil
		}
	}

	pages, err := s.facebookPages(ctx, token, true)
	if err != nil {
		return nil, err
	}
	channels := make([]instagramChannel, 0, len(pages))
	for _, page := range pages {
		ig := page.Instagram
		if ig == nil || ig.ID == "" || page.AccessToken == "" {
			continue
		}
		username := strings.TrimSpace(ig.Username)
		if username == "" {
			username = page.Name
		}
		display := strings.TrimSpace(ig.Name)
		if display == "" {
			display = page.Name
		}
		avatar := strings.TrimSpace(ig.Avatar)
		if avatar == "" {
			avatar = page.AvatarURL
		}
		channels = append(channels, instagramChannel{
			ID:          ig.ID,
			Username:    username,
			Name:        display,
			Avatar:      avatar,
			AccessToken: page.AccessToken,
			Scopes:      "instagram_basic instagram_content_publish instagram_manage_insights",
			Meta: map[string]any{
				"page_id":                 page.ID,
				"page_name":               page.Name,
				"instagram_business_id":   ig.ID,
				"instagram_business_name": ig.Name,
				"tasks":                   page.Tasks,
			},
		})
	}
	return channels, nil
}

// instagramAssignedAccounts implements the Unified Login discovery step. The
// system-user token is the publishing credential; no Page token is involved.
func (s *Server) instagramAssignedAccounts(ctx context.Context, token string) ([]instagramChannel, error) {
	q := url.Values{}
	q.Set("access_token", token)
	q.Set("fields", "id,username")
	q.Set("limit", "100")
	var out struct {
		Data []struct {
			ID       string `json:"id"`
			Username string `json:"username"`
		} `json:"data"`
	}
	if err := s.facebookJSON(ctx, http.MethodGet, "me/assigned_instagram_accounts", q, &out); err != nil {
		return nil, err
	}
	channels := make([]instagramChannel, 0, len(out.Data))
	for _, a := range out.Data {
		if a.ID == "" {
			continue
		}
		ch := instagramChannel{
			ID:          a.ID,
			Username:    a.Username,
			AccessToken: token,
			Scopes:      "instagram_basic instagram_content_publish",
			Meta: map[string]any{
				"instagram_business_id": a.ID,
				"login":                 "unified",
			},
		}
		// The edge only guarantees id and username; fetch the display name
		// and avatar from the IG User node. Failure here is cosmetic.
		pq := url.Values{}
		pq.Set("access_token", token)
		pq.Set("fields", "username,name,profile_picture_url")
		var profile instagramBusiness
		if err := s.facebookJSON(ctx, http.MethodGet, a.ID, pq, &profile); err == nil {
			if profile.Username != "" {
				ch.Username = profile.Username
			}
			if profile.Name != "" {
				ch.Name = profile.Name
			}
			if profile.Avatar != "" {
				ch.Avatar = profile.Avatar
			}
		}
		channels = append(channels, ch)
	}
	return channels, nil
}

func (s *Server) upsertInstagramFacebookAccount(ctx context.Context, workspaceID, timezone string, ch instagramChannel) (string, bool, error) {
	return s.upsertInstagramAccount(ctx, workspaceID, timezone, "instagram-facebook", ch)
}

func (s *Server) upsertInstagramAccount(ctx context.Context, workspaceID, timezone, platform string, ch instagramChannel) (string, bool, error) {
	meta, _ := json.Marshal(ch.Meta)
	username := strings.TrimSpace(ch.Username)
	if username == "" {
		username = strings.TrimSpace(ch.Name)
	}
	if username == "" {
		username = ch.ID
	}
	display := strings.TrimSpace(ch.Name)
	if display == "" {
		display = username
	}
	avatar := strings.TrimSpace(ch.Avatar)
	scopes := strings.TrimSpace(ch.Scopes)
	if scopes == "" {
		scopes = "instagram_basic instagram_content_publish"
	}
	var refreshToken any
	if v := strings.TrimSpace(ch.RefreshToken); v != "" {
		refreshToken = v
	}
	var expiresAt any
	if v := strings.TrimSpace(ch.TokenExpiresAt); v != "" {
		expiresAt = v
	}
	now := nowISO()

	var existingID string
	_ = s.db.QueryRow(ctx,
		`SELECT id FROM social_accounts WHERE workspace_id = ? AND platform = ? AND platform_user_id = ?`,
		workspaceID, platform, ch.ID).Scan(&existingID)
	if existingID != "" {
		_, err := s.db.Exec(ctx,
			`UPDATE social_accounts SET username = ?, display_name = ?, avatar_url = ?, access_token = ?,
			        refresh_token = ?, token_expires_at = ?,
			        scopes = ?, meta = ?, status = 'connected', error_message = NULL, disconnected_at = NULL, updated_at = ?
			 WHERE id = ?`,
			username, display, avatar, ch.AccessToken, refreshToken, expiresAt,
			scopes, string(meta), now, existingID)
		return existingID, false, err
	}

	var position int
	_ = s.db.QueryRow(ctx, `SELECT COALESCE(MAX(position),0)+1 FROM social_accounts WHERE workspace_id = ?`, workspaceID).Scan(&position)
	id := newID()
	_, err := s.db.Exec(ctx,
		`INSERT INTO social_accounts (id, workspace_id, platform, platform_user_id, username, display_name,
		        avatar_url, access_token, refresh_token, token_expires_at, scopes, meta, status, timezone,
		        position, created_at, updated_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		id, workspaceID, platform, ch.ID, username, display, avatar,
		ch.AccessToken, refreshToken, expiresAt, scopes,
		string(meta), "connected", timezoneOrUTC(timezone), position, now, now)
	if err != nil {
		return "", false, err
	}
	return id, true, nil
}

// graphCaller is the credential-appropriate Graph client: facebookJSON for the
// Page-linked flow, instagramJSON for Instagram Login.
type graphCaller func(ctx context.Context, method, path string, form url.Values, dst any) error

// publishToInstagramFacebook publishes through the Instagram Graph API using
// the token stored at connect time: a Page token for the classic flow, or a
// business system-user token for Unified Login. Media is handed to Meta as a
// public URL served by this instance, so TRYPOST_PUBLIC_URL must be reachable
// from the internet for image and video posts.
func (s *Server) publishToInstagramFacebook(ctx context.Context, p *Post, account *SocialAccount) (publishResult, error) {
	return s.publishInstagram(ctx, p, account, s.facebookJSON)
}

// publishToInstagram publishes with the token from Instagram Login against
// graph.instagram.com. Long-lived tokens are refreshed shortly before they
// expire so scheduled posts keep working.
func (s *Server) publishToInstagram(ctx context.Context, p *Post, account *SocialAccount) (publishResult, error) {
	token, err := s.instagramAccessToken(ctx, account)
	if err != nil {
		return publishResult{}, err
	}
	clone := *account
	clone.AccessToken = token
	return s.publishInstagram(ctx, p, &clone, s.instagramJSON)
}

// instagramAccessToken returns a usable token, refreshing the 60-day Instagram
// Login token when it is within a week of expiring. A failed refresh is not
// fatal: publishing will fail with Meta's own message if the token is dead.
func (s *Server) instagramAccessToken(ctx context.Context, account *SocialAccount) (string, error) {
	token := strings.TrimSpace(account.AccessToken)
	if token == "" {
		return "", fmt.Errorf("the Instagram channel is missing its access token; reconnect it")
	}
	expiresAt, ok := parsePostTime(account.TokenExpiresAt)
	if !ok || time.Now().Add(7*24*time.Hour).Before(expiresAt) {
		return token, nil
	}
	refreshed, lifetime, err := s.instagramRefreshAccessToken(ctx, token)
	if err != nil {
		s.log.Warn("instagram token refresh", "err", err)
		return token, nil
	}
	next := ""
	if lifetime > 0 {
		next = dbISO(time.Now().Add(lifetime))
	}
	_, _ = s.db.Exec(ctx,
		`UPDATE social_accounts SET access_token = ?, token_expires_at = ?, updated_at = ? WHERE id = ?`,
		refreshed, next, nowISO(), account.ID)
	account.AccessToken = refreshed
	account.TokenExpiresAt = next
	return refreshed, nil
}

func (s *Server) publishInstagram(ctx context.Context, p *Post, account *SocialAccount, call graphCaller) (publishResult, error) {
	igID := strings.TrimSpace(account.PlatformUserID)
	token := strings.TrimSpace(account.AccessToken)
	if igID == "" || token == "" {
		return publishResult{}, fmt.Errorf("the Instagram channel is missing its access token; reconnect it")
	}
	media := parsePostMedia(p.Media)
	contentType := strings.ToLower(strings.TrimSpace(p.ContentType))
	if contentType == "" {
		contentType = "instagram_feed"
	}
	caption := p.Content

	var mediaID string
	var err error
	switch contentType {
	case "instagram_story":
		mediaID, err = s.instagramPublishStory(ctx, igID, token, media, call)
	case "instagram_reel":
		mediaID, err = s.instagramPublishReel(ctx, igID, token, caption, media, p.Meta, call)
	default:
		mediaID, err = s.instagramPublishFeed(ctx, igID, token, caption, media, call)
	}
	if err != nil {
		return publishResult{}, err
	}
	return publishResult{ID: mediaID, URL: s.instagramPermalink(ctx, mediaID, token, call)}, nil
}

func (s *Server) instagramPublishFeed(ctx context.Context, igID, token, caption string, media []postMedia, call graphCaller) (string, error) {
	if len(media) == 0 {
		return "", fmt.Errorf("Instagram requires at least one image or video")
	}
	if len(media) > 10 {
		return "", fmt.Errorf("Instagram feed posts support at most 10 images and videos")
	}
	if len(media) == 1 {
		item := media[0]
		src, video, err := s.instagramMediaSource(item)
		if err != nil {
			return "", err
		}
		fields := url.Values{}
		fields.Set("caption", caption)
		if video {
			// A single feed video is published as a Reel, matching upstream.
			fields.Set("media_type", "REELS")
			fields.Set("video_url", src)
			fields.Set("share_to_feed", "true")
		} else {
			fields.Set("image_url", src)
			if alt := item.AltText(); alt != "" {
				fields.Set("alt_text", alt)
			}
		}
		container, err := s.instagramCreateContainer(ctx, igID, token, fields, call)
		if err != nil {
			return "", err
		}
		return s.instagramPublishContainer(ctx, igID, token, container, call)
	}

	children := make([]string, 0, len(media))
	for _, item := range media {
		src, video, err := s.instagramMediaSource(item)
		if err != nil {
			return "", err
		}
		fields := url.Values{"is_carousel_item": {"true"}}
		if video {
			fields.Set("media_type", "VIDEO")
			fields.Set("video_url", src)
		} else {
			fields.Set("image_url", src)
			if alt := item.AltText(); alt != "" {
				fields.Set("alt_text", alt)
			}
		}
		child, err := s.instagramCreateContainer(ctx, igID, token, fields, call)
		if err != nil {
			return "", err
		}
		children = append(children, child)
	}
	fields := url.Values{}
	fields.Set("media_type", "CAROUSEL")
	fields.Set("children", strings.Join(children, ","))
	fields.Set("caption", caption)
	container, err := s.instagramCreateContainer(ctx, igID, token, fields, call)
	if err != nil {
		return "", err
	}
	return s.instagramPublishContainer(ctx, igID, token, container, call)
}

func (s *Server) instagramPublishReel(ctx context.Context, igID, token, caption string, media []postMedia, meta string, call graphCaller) (string, error) {
	var video *postMedia
	for i := range media {
		if media[i].IsVideo() {
			video = &media[i]
			break
		}
	}
	if video == nil {
		return "", fmt.Errorf("Instagram Reels require a video")
	}
	src, _, err := s.instagramMediaSource(*video)
	if err != nil {
		return "", err
	}
	fields := url.Values{}
	fields.Set("media_type", "REELS")
	fields.Set("video_url", src)
	fields.Set("caption", caption)
	fields.Set("share_to_feed", "true")
	if !instagramShareToFeed(meta) {
		fields.Set("share_to_feed", "false")
	}
	if audioID := instagramAudioID(meta); audioID != "" {
		return "", fmt.Errorf("music on reels is not supported on this instance yet; remove the music and retry")
	}
	container, err := s.instagramCreateContainer(ctx, igID, token, fields, call)
	if err != nil {
		return "", err
	}
	return s.instagramPublishContainer(ctx, igID, token, container, call)
}

func (s *Server) instagramPublishStory(ctx context.Context, igID, token string, media []postMedia, call graphCaller) (string, error) {
	if len(media) != 1 {
		return "", fmt.Errorf("Instagram Stories take exactly one image or video")
	}
	src, video, err := s.instagramMediaSource(media[0])
	if err != nil {
		return "", err
	}
	// Stories send no caption; Instagram also rejects one.
	fields := url.Values{"media_type": {"STORIES"}}
	if video {
		fields.Set("video_url", src)
	} else {
		fields.Set("image_url", src)
	}
	container, err := s.instagramCreateContainer(ctx, igID, token, fields, call)
	if err != nil {
		return "", err
	}
	return s.instagramPublishContainer(ctx, igID, token, container, call)
}

func (s *Server) instagramCreateContainer(ctx context.Context, igID, token string, fields url.Values, call graphCaller) (string, error) {
	fields.Set("access_token", token)
	var out struct {
		ID string `json:"id"`
	}
	if err := call(ctx, http.MethodPost, igID+"/media", fields, &out); err != nil {
		return "", err
	}
	if out.ID == "" {
		return "", fmt.Errorf("Instagram did not return a media container id")
	}
	return out.ID, nil
}

func (s *Server) instagramPublishContainer(ctx context.Context, igID, token, containerID string, call graphCaller) (string, error) {
	if err := s.instagramWaitForContainer(ctx, containerID, token, call); err != nil {
		return "", err
	}
	form := url.Values{}
	form.Set("creation_id", containerID)
	form.Set("access_token", token)
	var out struct {
		ID string `json:"id"`
	}
	if err := call(ctx, http.MethodPost, igID+"/media_publish", form, &out); err != nil {
		return "", err
	}
	if out.ID == "" {
		return "", fmt.Errorf("Instagram did not return a published media id")
	}
	return out.ID, nil
}

// instagramWaitForContainer waits until Meta has fetched and processed the
// media. Images finish almost at once; reels and videos take longer, which is
// why publishing runs in the background scheduler.
func (s *Server) instagramWaitForContainer(ctx context.Context, containerID, token string, call graphCaller) error {
	deadline := time.Now().Add(instagramPollTimeout)
	for {
		q := url.Values{}
		q.Set("fields", "status_code,status")
		q.Set("access_token", token)
		var out struct {
			StatusCode string `json:"status_code"`
			Status     string `json:"status"`
		}
		if err := call(ctx, http.MethodGet, containerID, q, &out); err != nil {
			return err
		}
		switch out.StatusCode {
		case "", "FINISHED":
			return nil
		case "ERROR", "EXPIRED":
			if out.Status != "" {
				return fmt.Errorf("Instagram could not process the media: %s", out.Status)
			}
			return fmt.Errorf("Instagram could not process the media (%s)", out.StatusCode)
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("Instagram is still processing the media; try again shortly")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(instagramPollInterval):
		}
	}
}

func (s *Server) instagramPermalink(ctx context.Context, mediaID, token string, call graphCaller) string {
	q := url.Values{}
	q.Set("fields", "permalink")
	q.Set("access_token", token)
	var out struct {
		Permalink string `json:"permalink"`
	}
	if err := call(ctx, http.MethodGet, mediaID, q, &out); err == nil {
		if out.Permalink != "" {
			return out.Permalink
		}
	}
	return "https://www.instagram.com/"
}

// instagramMediaSource returns the public URL Meta will fetch. Media stored by
// this instance is served from /storage, which is public and unauthenticated.
func (s *Server) instagramMediaSource(item postMedia) (string, bool, error) {
	video := item.IsVideo()
	raw := strings.TrimSpace(item.URL)
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		return raw, video, nil
	}
	path := strings.TrimSpace(item.Path)
	if path == "" {
		path = strings.TrimPrefix(raw, "/storage/")
	}
	if path == "" {
		return "", video, fmt.Errorf("the selected media has no file to upload")
	}
	if s.cfg.PublicURL == "" {
		return "", video, fmt.Errorf("TRYPOST_PUBLIC_URL must be set so Instagram can download media")
	}
	return s.cfg.PublicURL + mediaURL(path), video, nil
}

func instagramShareToFeed(raw string) bool {
	var meta map[string]any
	if json.Unmarshal([]byte(raw), &meta) != nil {
		return true
	}
	if v, ok := meta["share_to_feed"].(bool); ok {
		return v
	}
	return true
}

func instagramAudioID(raw string) string {
	var meta map[string]any
	if json.Unmarshal([]byte(raw), &meta) != nil {
		return ""
	}
	switch v := meta["audio"].(type) {
	case string:
		return strings.TrimSpace(v)
	case map[string]any:
		id, _ := v["id"].(string)
		return strings.TrimSpace(id)
	}
	return ""
}
