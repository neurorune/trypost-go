package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"
)

// Facebook Pages connect through a Meta developer app. The operator supplies
// FACEBOOK_CLIENT_ID / FACEBOOK_CLIENT_SECRET, exactly like the upstream .env;
// the app cannot ship credentials of its own.
const facebookGraphVersion = "v25.0"

// facebookGraphBase is a variable so tests can point the Graph client at an
// httptest server. Production always uses Meta's endpoint.
var facebookGraphBase = "https://graph.facebook.com/" + facebookGraphVersion + "/"

func (s *Server) facebookConfigured() bool {
	return s.cfg.FacebookClientID != "" && s.cfg.FacebookClientSecret != "" && s.cfg.FacebookRedirect != ""
}

func (s *Server) facebookConnect(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := s.workspaceContext(w, r); !ok {
		return
	}
	sess := sessionFrom(r.Context())
	s.rememberConnectTarget(r, sess)
	// Match upstream: even an unconfigured instance redirects to Facebook's
	// dialog. With an empty client_id Facebook answers "Invalid App ID", which
	// is exactly what the original does; with credentials it shows the consent
	// screen. Do not replace the redirect with a local error page.
	if !s.facebookConfigured() {
		s.log.Warn("facebook connect without app credentials; Facebook will reject the dialog")
	}
	state := newToken()
	if sess != nil {
		sess.FacebookState = state
		sess.dirty = true
	}
	q := url.Values{}
	q.Set("client_id", s.cfg.FacebookClientID)
	q.Set("redirect_uri", s.cfg.FacebookRedirect)
	q.Set("state", state)
	q.Set("response_type", "code")
	q.Set("auth_type", "rerequest")
	q.Set("scope", "public_profile,pages_show_list,pages_read_engagement,pages_manage_posts,read_insights,business_management")
	target := "https://www.facebook.com/" + facebookGraphVersion + "/dialog/oauth?" + q.Encode()
	s.redirectExternal(w, r, target)
}

type facebookPage struct {
	ID           string
	Name         string
	AccessToken  string
	Tasks        []string
	AvatarURL    string
	InstagramBID string
	Instagram    *instagramBusiness
}

// instagramBusiness is the professional account linked to a Facebook Page.
// Pages without a linked Instagram account leave it nil.
type instagramBusiness struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
	Avatar   string `json:"profile_picture_url"`
}

func (s *Server) facebookCallback(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	sess := sessionFrom(r.Context())
	if errParam := r.URL.Query().Get("error"); errParam != "" {
		s.connectFailure(w, r, "facebook", "Facebook cancelled the connection.")
		return
	}
	if state := r.URL.Query().Get("state"); state == "" || sess == nil || state != sess.FacebookState {
		s.connectFailure(w, r, "facebook", "The Facebook sign-in expired. Start again.")
		return
	}
	sess.FacebookState = ""
	sess.dirty = true
	code := r.URL.Query().Get("code")
	if code == "" {
		s.connectFailure(w, r, "facebook", "Facebook did not return an authorization code.")
		return
	}

	ctx := r.Context()
	token, err := s.facebookUserToken(ctx, code, s.cfg.FacebookRedirect)
	if err != nil {
		s.log.Error("facebook token exchange", "err", err)
		s.connectFailure(w, r, "facebook", "Facebook rejected the sign-in. Check the app redirect URI and try again.")
		return
	}
	pages, err := s.facebookPages(ctx, token, false)
	if err != nil {
		s.log.Error("facebook pages", "err", err)
		s.connectFailure(w, r, "facebook", "Facebook did not return any Pages this app can manage.")
		return
	}
	if len(pages) == 0 {
		s.connectFailure(w, r, "facebook", "This Facebook account has no Pages the app can manage. Grant the requested Page permissions and try again.")
		return
	}

	now := nowISO()
	firstID := ""
	createdCount := 0
	for _, page := range pages {
		if page.ID == "" || page.AccessToken == "" {
			continue
		}
		meta, _ := json.Marshal(map[string]any{"page_id": page.ID, "tasks": page.Tasks, "instagram_business_id": page.InstagramBID})
		var existingID string
		_ = s.db.QueryRow(ctx,
			`SELECT id FROM social_accounts WHERE workspace_id = ? AND platform = 'facebook' AND platform_user_id = ?`,
			ws.ID, page.ID).Scan(&existingID)
		if existingID != "" {
			_, err = s.db.Exec(ctx,
				`UPDATE social_accounts SET username = ?, display_name = ?, avatar_url = ?, access_token = ?,
				        meta = ?, status = 'connected', error_message = NULL, disconnected_at = NULL, updated_at = ?
				 WHERE id = ?`,
				page.Name, page.Name, page.AvatarURL, page.AccessToken, string(meta), now, existingID)
		} else {
			var position int
			_ = s.db.QueryRow(ctx, `SELECT COALESCE(MAX(position),0)+1 FROM social_accounts WHERE workspace_id = ?`, ws.ID).Scan(&position)
			existingID = newID()
			_, err = s.db.Exec(ctx,
				`INSERT INTO social_accounts (id, workspace_id, platform, platform_user_id, username, display_name,
				        avatar_url, access_token, refresh_token, token_expires_at, scopes, meta, status, timezone,
				        position, created_at, updated_at)
				 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
				existingID, ws.ID, "facebook", page.ID, page.Name, page.Name, page.AvatarURL,
				page.AccessToken, nil, nil, "pages_show_list pages_read_engagement pages_manage_posts",
				string(meta), "connected", u.Timezone, position, now, now)
			createdCount++
		}
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		if firstID == "" {
			firstID = existingID
		}
	}

	if sess.Flash == nil {
		sess.Flash = map[string]any{}
	}
	sess.Flash["connectedChannel"] = map[string]any{"accountId": firstID, "created": createdCount > 0}
	flash(sess, "Facebook connected.", "success")
	sess.ConnectReconnect = ""
	sess.ConnectReturnTo = ""
	http.Redirect(w, r, "/channels/"+firstID+"/publish", http.StatusSeeOther)
}

// facebookCodeExchange trades an OAuth code for an access token and reports
// the token's lifetime. Facebook Login for Business system-user tokens never
// expire and come back with expires_in 0.
func (s *Server) facebookCodeExchange(ctx context.Context, code, redirectURI string) (string, int64, error) {
	q := url.Values{}
	q.Set("client_id", s.cfg.FacebookClientID)
	q.Set("client_secret", s.cfg.FacebookClientSecret)
	q.Set("redirect_uri", redirectURI)
	q.Set("code", code)
	var out struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
	}
	if err := s.facebookJSON(ctx, http.MethodGet, "oauth/access_token", q, &out); err != nil {
		return "", 0, err
	}
	if out.AccessToken == "" {
		return "", 0, fmt.Errorf("empty access token")
	}
	return out.AccessToken, out.ExpiresIn, nil
}

func (s *Server) facebookUserToken(ctx context.Context, code, redirectURI string) (string, error) {
	token, _, err := s.facebookCodeExchange(ctx, code, redirectURI)
	if err != nil {
		return "", err
	}
	// The code exchange returns a short-lived user token. Page tokens derived
	// from it would stop working within an hour, so extend it first; the Page
	// tokens obtained from a long-lived user token stay valid for weeks.
	long, err := s.facebookExtendToken(ctx, token)
	if err != nil {
		s.log.Warn("facebook long-lived token exchange", "err", err)
		return token, nil
	}
	return long, nil
}

func (s *Server) facebookExtendToken(ctx context.Context, short string) (string, error) {
	q := url.Values{}
	q.Set("grant_type", "fb_exchange_token")
	q.Set("client_id", s.cfg.FacebookClientID)
	q.Set("client_secret", s.cfg.FacebookClientSecret)
	q.Set("fb_exchange_token", short)
	var out struct {
		AccessToken string `json:"access_token"`
	}
	if err := s.facebookJSON(ctx, http.MethodGet, "oauth/access_token", q, &out); err != nil {
		return "", err
	}
	if out.AccessToken == "" {
		return "", fmt.Errorf("empty long-lived token")
	}
	return out.AccessToken, nil
}

func (s *Server) facebookPages(ctx context.Context, token string, instagramProfiles bool) ([]facebookPage, error) {
	q := url.Values{}
	q.Set("access_token", token)
	fields := "id,name,access_token,tasks,picture{url},instagram_business_account{id}"
	if instagramProfiles {
		fields = "id,name,access_token,tasks,picture{url},instagram_business_account{id,username,name,profile_picture_url}"
	}
	q.Set("fields", fields)
	q.Set("limit", "100")
	var out struct {
		Data []struct {
			ID          string   `json:"id"`
			Name        string   `json:"name"`
			AccessToken string   `json:"access_token"`
			Tasks       []string `json:"tasks"`
			Picture     struct {
				Data struct {
					URL string `json:"url"`
				} `json:"data"`
			} `json:"picture"`
			InstagramBusinessAccount *instagramBusiness `json:"instagram_business_account"`
		} `json:"data"`
	}
	if err := s.facebookJSON(ctx, http.MethodGet, "me/accounts", q, &out); err != nil {
		return nil, err
	}
	pages := make([]facebookPage, 0, len(out.Data))
	for _, p := range out.Data {
		bid := ""
		if p.InstagramBusinessAccount != nil {
			bid = p.InstagramBusinessAccount.ID
		}
		pages = append(pages, facebookPage{
			ID: p.ID, Name: p.Name, AccessToken: p.AccessToken, Tasks: p.Tasks,
			AvatarURL: p.Picture.Data.URL, InstagramBID: bid,
			Instagram: p.InstagramBusinessAccount,
		})
	}
	return pages, nil
}

func (s *Server) facebookJSON(ctx context.Context, method, path string, form url.Values, dst any) error {
	return graphJSON(ctx, facebookGraphBase, "facebook", method, path, form, dst)
}

// graphJSON speaks to one Graph host. Facebook and Instagram Login share the
// response shapes but not the host (graph.facebook.com vs graph.instagram.com).
func graphJSON(ctx context.Context, graphBase, network, method, path string, form url.Values, dst any) error {
	base := graphBase + strings.TrimPrefix(path, "/")
	var req *http.Request
	var err error
	if method == http.MethodGet {
		req, err = http.NewRequestWithContext(ctx, method, base+"?"+form.Encode(), nil)
	} else {
		req, err = http.NewRequestWithContext(ctx, method, base, strings.NewReader(form.Encode()))
		if err == nil {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
	}
	if err != nil {
		return err
	}
	resp, err := (&http.Client{Timeout: 45 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("%s %s: %s %s", network, path, resp.Status, graphErrorText(body))
	}
	if dst == nil {
		return nil
	}
	if err := json.Unmarshal(body, dst); err != nil {
		return fmt.Errorf("%s %s decode: %w", network, path, err)
	}
	return nil
}

func graphErrorText(body []byte) string {
	var out struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
		ErrorMessage string `json:"error_message"`
	}
	if json.Unmarshal(body, &out) == nil {
		if out.Error.Message != "" {
			return out.Error.Message
		}
		if out.ErrorMessage != "" {
			return out.ErrorMessage
		}
	}
	text := strings.TrimSpace(string(body))
	if len(text) > 200 {
		text = text[:200]
	}
	return text
}

// facebookGraphMultipart posts a file to the Graph API. Facebook accepts the
// binary directly, so the instance does not need to expose media publicly.
func (s *Server) facebookGraphMultipart(ctx context.Context, path string, fields map[string]string, formFile string, fileName string, fileData []byte) (map[string]any, error) {
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	for key, value := range fields {
		_ = writer.WriteField(key, value)
	}
	part, err := writer.CreateFormFile(formFile, fileName)
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(fileData); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	base := facebookGraphBase + strings.TrimPrefix(path, "/")
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base, &buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	resp, err := (&http.Client{Timeout: 10 * time.Minute}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("facebook %s: %s %s", path, resp.Status, graphErrorText(body))
	}
	out := map[string]any{}
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("facebook %s decode: %w", path, err)
	}
	return out, nil
}

func (s *Server) publishToFacebook(ctx context.Context, p *Post, account *SocialAccount) (publishResult, error) {
	pageID := strings.TrimSpace(account.PlatformUserID)
	token := strings.TrimSpace(account.AccessToken)
	if pageID == "" || token == "" {
		return publishResult{}, fmt.Errorf("the Facebook channel is missing its Page access token; reconnect it")
	}
	media := parsePostMedia(p.Media)
	images := make([]postMedia, 0, len(media))
	videos := make([]postMedia, 0, 1)
	for _, item := range media {
		switch {
		case item.IsImage():
			images = append(images, item)
		case item.IsVideo():
			videos = append(videos, item)
		}
	}
	if len(videos) > 0 {
		return s.facebookPublishVideo(ctx, pageID, token, p.Content, videos[0])
	}
	if len(images) == 1 {
		return s.facebookPublishPhoto(ctx, pageID, token, p.Content, images[0])
	}
	if len(images) > 1 {
		return s.facebookPublishAlbum(ctx, pageID, token, p.Content, images)
	}
	form := url.Values{}
	form.Set("message", p.Content)
	form.Set("access_token", token)
	var out struct {
		ID string `json:"id"`
	}
	if err := s.facebookJSON(ctx, http.MethodPost, pageID+"/feed", form, &out); err != nil {
		return publishResult{}, err
	}
	return publishResult{ID: out.ID, URL: "https://www.facebook.com/" + out.ID}, nil
}

func (s *Server) facebookPublishPhoto(ctx context.Context, pageID, token, message string, item postMedia) (publishResult, error) {
	data, mimeType, err := s.readPostMedia(ctx, item)
	if err != nil {
		return publishResult{}, err
	}
	fields := map[string]string{"access_token": token, "published": "true"}
	if strings.TrimSpace(message) != "" {
		fields["message"] = message
	}
	if alt := item.AltText(); alt != "" {
		fields["alt_text_custom"] = alt
	}
	out, err := s.facebookGraphMultipart(ctx, pageID+"/photos", fields, "source", facebookMediaName(item, mimeType), data)
	if err != nil {
		return publishResult{}, err
	}
	id := stringField(out, "post_id")
	if id == "" {
		id = stringField(out, "id")
	}
	return publishResult{ID: id, URL: "https://www.facebook.com/" + id}, nil
}

func (s *Server) facebookPublishVideo(ctx context.Context, pageID, token, message string, item postMedia) (publishResult, error) {
	data, mimeType, err := s.readPostMedia(ctx, item)
	if err != nil {
		return publishResult{}, err
	}
	fields := map[string]string{"access_token": token}
	if strings.TrimSpace(message) != "" {
		fields["description"] = message
	}
	out, err := s.facebookGraphMultipart(ctx, pageID+"/videos", fields, "source", facebookMediaName(item, mimeType), data)
	if err != nil {
		return publishResult{}, err
	}
	id := stringField(out, "id")
	return publishResult{ID: id, URL: "https://www.facebook.com/" + id}, nil
}

func (s *Server) facebookPublishAlbum(ctx context.Context, pageID, token, message string, images []postMedia) (publishResult, error) {
	attachments := make([]map[string]string, 0, len(images))
	for _, item := range images {
		data, mimeType, err := s.readPostMedia(ctx, item)
		if err != nil {
			continue
		}
		out, err := s.facebookGraphMultipart(ctx, pageID+"/photos",
			map[string]string{"access_token": token, "published": "false"},
			"source", facebookMediaName(item, mimeType), data)
		if err != nil {
			continue
		}
		if id := stringField(out, "id"); id != "" {
			attachments = append(attachments, map[string]string{"media_fbid": id})
		}
	}
	if len(attachments) == 0 {
		return publishResult{}, fmt.Errorf("Facebook did not accept any of the images")
	}
	form := url.Values{}
	form.Set("access_token", token)
	if strings.TrimSpace(message) != "" {
		form.Set("message", message)
	}
	encoded, _ := json.Marshal(attachments)
	form.Set("attached_media", string(encoded))
	var out struct {
		ID string `json:"id"`
	}
	if err := s.facebookJSON(ctx, http.MethodPost, pageID+"/feed", form, &out); err != nil {
		return publishResult{}, err
	}
	return publishResult{ID: out.ID, URL: "https://www.facebook.com/" + out.ID}, nil
}

func facebookMediaName(item postMedia, mimeType string) string {
	name := strings.TrimSpace(item.OriginalFilename)
	if name == "" {
		name = strings.TrimSpace(filepath.Base(item.Path))
	}
	if name == "" || name == "." || name == "/" {
		name = "upload"
	}
	if filepath.Ext(name) == "" {
		switch {
		case strings.HasPrefix(mimeType, "image/"):
			name += ".jpg"
		case strings.HasPrefix(mimeType, "video/"):
			name += ".mp4"
		}
	}
	return name
}
