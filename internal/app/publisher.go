package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// StartPublishing launches the in-process publishing worker. The upstream
// application pushes this work through Redis and Horizon; here one loop in the
// server claims due posts directly from the database.
func (s *Server) StartPublishing(ctx context.Context) {
	go s.publishingLoop(ctx)
}

func (s *Server) publishingLoop(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.publishDue(ctx)
		}
	}
}

// publishDue claims and runs a small batch of due posts. Claiming is a
// conditional UPDATE, so two workers (or a restart racing the old process)
// cannot publish the same post twice.
func (s *Server) publishDue(ctx context.Context) {
	rows, err := s.db.Query(ctx,
		`SELECT id, COALESCE(scheduled_at,''), status FROM posts
		 WHERE publish_status = 'pending' AND social_account_id IS NOT NULL
		   AND status IN ('scheduled','publishing')
		 ORDER BY scheduled_at, id LIMIT 200`)
	if err != nil {
		s.log.Error("publisher: list due posts", "err", err)
		return
	}
	type candidate struct{ id, scheduledAt, status string }
	var candidates []candidate
	for rows.Next() {
		var c candidate
		if rows.Scan(&c.id, &c.scheduledAt, &c.status) == nil {
			candidates = append(candidates, c)
		}
	}
	rows.Close()

	now := time.Now().UTC()
	for _, c := range candidates {
		if c.status != "publishing" {
			at, ok := parsePostTime(c.scheduledAt)
			if !ok || at.After(now) {
				continue
			}
		}
		res, err := s.db.Exec(ctx,
			`UPDATE posts SET status = 'publishing', publish_status = 'publishing',
			        publication_updated_at = ?, updated_at = ?
			 WHERE id = ? AND publish_status = 'pending' AND status IN ('scheduled','publishing')`,
			nowISO(), nowISO(), c.id)
		if err != nil {
			continue
		}
		if n, _ := res.RowsAffected(); n != 1 {
			continue
		}
		s.publishPost(ctx, c.id)
	}
}

func (s *Server) publishPost(ctx context.Context, postID string) {
	p, err := s.postByID(ctx, postID)
	if err != nil {
		s.log.Error("publisher: load post", "post", postID, "err", err)
		return
	}
	if p.SocialAccountID == "" {
		s.failPost(ctx, p, "This post has no destination channel.")
		return
	}
	account, err := s.socialAccountByID(ctx, p.SocialAccountID)
	if err != nil {
		s.failPost(ctx, p, "The destination channel is no longer connected.")
		return
	}
	if account.Status == "disconnected" {
		s.failPost(ctx, p, "The destination channel is disconnected.")
		return
	}

	platform := strings.ToLower(account.Platform)
	var result publishResult
	switch platform {
	case "bluesky":
		result, err = s.publishToBluesky(ctx, p, account)
	case "mastodon":
		result, err = s.publishToMastodon(ctx, p, account)
	case "facebook":
		result, err = s.publishToFacebook(ctx, p, account)
	case "instagram":
		result, err = s.publishToInstagram(ctx, p, account)
	case "instagram-facebook":
		result, err = s.publishToInstagramFacebook(ctx, p, account)
	default:
		err = fmt.Errorf("publishing to %s is not configured on this instance", platformLabel(platform))
	}
	if err != nil {
		s.failPost(ctx, p, err.Error())
		return
	}

	now := nowISO()
	_, _ = s.db.Exec(ctx,
		`UPDATE posts SET status = 'published', publish_status = 'published', published_at = ?,
		        platform = ?, platform_name = ?, platform_username = ?, platform_avatar = ?,
		        platform_post_id = ?, platform_url = ?, error_message = NULL, error_context = NULL,
		        retry_at = NULL, publication_updated_at = ?, updated_at = ?
		 WHERE id = ?`,
		now, account.Platform, account.DisplayName, account.Username, account.AvatarURL,
		result.ID, result.URL, now, now, p.ID)
	_, _ = s.db.Exec(ctx, `UPDATE social_accounts SET last_used_at = ?, updated_at = ? WHERE id = ?`,
		now, now, account.ID)
	s.scheduleNextOccurrence(ctx, p, account)
}

// scheduleNextOccurrence queues the next post of a recurring series. The
// published post keeps no recurrence rule; the new occurrence carries the
// series origin and the remaining count, mirroring ScheduleNextOccurrence
// upstream. Occurrences are advanced in the channel's time zone, from the
// series origin, so a monthly series keeps its wall-clock time across DST.
func (s *Server) scheduleNextOccurrence(ctx context.Context, p *Post, account *SocialAccount) {
	frequency := strings.ToLower(strings.TrimSpace(p.RecurrenceFrequency))
	if frequency == "" || !p.RecurrenceInterval.Valid || p.RecurrenceInterval.Int64 <= 0 {
		s.clearRecurrence(ctx, p.ID)
		return
	}
	current, ok := parsePostTime(firstNonEmpty(p.RecurrenceAnchorAt, p.ScheduledAt))
	if !ok {
		s.clearRecurrence(ctx, p.ID)
		return
	}
	loc := time.UTC
	if account != nil {
		if l, err := time.LoadLocation(account.Timezone); err == nil {
			loc = l
		}
	}
	interval := int(p.RecurrenceInterval.Int64)
	remaining := 0
	if p.RecurrenceRemaining.Valid {
		remaining = int(p.RecurrenceRemaining.Int64)
	}
	if remaining < 0 {
		remaining = 0
	}

	origin := current
	index := 0
	if at, ok := parsePostTime(p.RecurrenceOriginAt); ok {
		local := at.In(loc)
		for i := 0; i <= 10000; i++ {
			occ := advanceOccurrence(local, frequency, interval*i)
			if !occ.Before(current.In(loc)) {
				if occ.Equal(current.In(loc)) {
					origin = local
					index = i
				}
				break
			}
		}
	} else {
		origin = current.In(loc)
	}

	steps := 1
	next := advanceOccurrence(origin, frequency, interval*(index+steps))
	ceiling := time.Date(2037, 12, 31, 23, 59, 59, 0, time.UTC)
	for steps <= remaining && !next.After(time.Now().UTC()) {
		steps++
		next = advanceOccurrence(origin, frequency, interval*(index+steps))
	}
	left := remaining - steps
	if left < 0 || next.After(ceiling) {
		s.clearRecurrence(ctx, p.ID)
		return
	}

	id := newID()
	now := nowISO()
	groupID := newID()
	_, err := s.db.Exec(ctx,
		`INSERT INTO posts (id, workspace_id, user_id, content, media, status, scheduled_at,
		        created_at, updated_at, created_via, post_group_id, schedule_mode,
		        recurrence_interval, recurrence_frequency, recurrence_remaining,
		        recurrence_origin_at, recurrence_anchor_at, social_account_id,
		        content_type, meta, platform)
		 VALUES (?,?,?,?,?,'scheduled',?,?,?,?,?,?,?,?,?,?,NULL,?,?,?,?)`,
		id, p.WorkspaceID, p.UserID, p.Content, p.Media, iso(next.UTC()), now, now,
		p.CreatedVia, groupID, strOrNil(p.ScheduleMode),
		interval, frequency, left, iso(origin.UTC()), p.SocialAccountID,
		p.ContentType, p.Meta, p.Platform)
	if err == nil {
		rows, _ := s.db.Query(ctx, `SELECT workspace_label_id FROM post_workspace_label WHERE post_id = ?`, p.ID)
		if rows != nil {
			var labelIDs []string
			for rows.Next() {
				var labelID string
				if rows.Scan(&labelID) == nil {
					labelIDs = append(labelIDs, labelID)
				}
			}
			rows.Close()
			for _, labelID := range labelIDs {
				_, _ = s.db.Exec(ctx, `INSERT INTO post_workspace_label (post_id, workspace_label_id) VALUES (?,?)`, id, labelID)
			}
		}
	}
	s.clearRecurrence(ctx, p.ID)
}

func (s *Server) clearRecurrence(ctx context.Context, postID string) {
	_, _ = s.db.Exec(ctx,
		`UPDATE posts SET recurrence_interval = NULL, recurrence_frequency = NULL,
		        recurrence_remaining = NULL, recurrence_anchor_at = NULL, recurrence_origin_at = NULL
		 WHERE id = ?`, postID)
}

func advanceOccurrence(from time.Time, frequency string, steps int) time.Time {
	switch frequency {
	case "day":
		return from.AddDate(0, 0, steps)
	case "week":
		return from.AddDate(0, 0, 7*steps)
	case "month":
		return addMonthsNoOverflow(from, steps)
	case "year":
		return addMonthsNoOverflow(from, 12*steps)
	}
	return from
}

// addMonthsNoOverflow matches Carbon's addMonthsNoOverflow: 31 January plus a
// month is 28/29 February, not March.
func addMonthsNoOverflow(from time.Time, months int) time.Time {
	y, m, d := from.Date()
	target := time.Date(y, m+time.Month(months), 1, from.Hour(), from.Minute(), from.Second(), from.Nanosecond(), from.Location())
	last := time.Date(target.Year(), target.Month()+1, 0, 0, 0, 0, 0, from.Location()).Day()
	if d > last {
		d = last
	}
	return time.Date(target.Year(), target.Month(), d, from.Hour(), from.Minute(), from.Second(), from.Nanosecond(), from.Location())
}

func (s *Server) failPost(ctx context.Context, p *Post, message string) {
	now := nowISO()
	message = strings.TrimSpace(message)
	if message == "" {
		message = "Publishing failed."
	}
	if len(message) > 1000 {
		message = message[:1000]
	}
	contextJSON := jsonString(map[string]any{"category": "unknown", "raw_response": message})
	_, _ = s.db.Exec(ctx,
		`UPDATE posts SET status = 'failed', publish_status = 'failed', error_message = ?,
		        error_context = ?, retry_at = NULL, publication_updated_at = ?, updated_at = ?
		 WHERE id = ?`,
		message, contextJSON, now, now, p.ID)
	s.log.Warn("publish failed", "post", p.ID, "err", message)
}

type publishResult struct {
	ID  string
	URL string
}

// --- Bluesky ----------------------------------------------------------------

func (s *Server) publishToBluesky(ctx context.Context, p *Post, account *SocialAccount) (publishResult, error) {
	service, token, err := s.blueskyAccess(ctx, account)
	if err != nil {
		return publishResult{}, err
	}
	media := parsePostMedia(p.Media)
	if len(media) > 0 {
		hasVideo := false
		images := 0
		for _, item := range media {
			if item.IsVideo() {
				hasVideo = true
			}
			if item.IsImage() {
				images++
			}
		}
		if hasVideo && images == 0 {
			return publishResult{}, fmt.Errorf("Bluesky video publishing is not implemented on this instance")
		}
	}

	record := map[string]any{
		"$type":     "app.bsky.feed.post",
		"text":      p.Content,
		"createdAt": time.Now().UTC().Format("2006-01-02T15:04:05.000Z"),
	}
	if facets := linkFacets(p.Content); len(facets) > 0 {
		record["facets"] = facets
	}
	if embed, err := s.blueskyImageEmbed(ctx, service, token, media); err != nil {
		return publishResult{}, err
	} else if embed != nil {
		record["embed"] = embed
	}

	repo := account.PlatformUserID
	if repo == "" {
		return publishResult{}, fmt.Errorf("the Bluesky channel is missing its DID")
	}
	payload := map[string]any{
		"repo":       repo,
		"collection": "app.bsky.feed.post",
		"record":     record,
		"rkey":       p.ID,
	}
	var out struct {
		URI string `json:"uri"`
		CID string `json:"cid"`
	}
	if err := s.blueskyJSON(ctx, http.MethodPost, service+"/xrpc/com.atproto.repo.createRecord", token, payload, &out); err != nil {
		if isUnauthorized(err) {
			if newToken, refreshErr := s.refreshBluesky(ctx, account); refreshErr == nil {
				if retryErr := s.blueskyJSON(ctx, http.MethodPost, service+"/xrpc/com.atproto.repo.createRecord", newToken, payload, &out); retryErr == nil {
					return blueskyResult(account, out.URI, out.CID), nil
				}
			}
		}
		return publishResult{}, fmt.Errorf("Bluesky rejected the post: %v", err)
	}
	return blueskyResult(account, out.URI, out.CID), nil
}

func blueskyResult(account *SocialAccount, uri, cid string) publishResult {
	rkey := uri
	if i := strings.LastIndex(rkey, "/"); i >= 0 {
		rkey = rkey[i+1:]
	}
	handle := account.Username
	if handle == "" {
		handle = account.PlatformUserID
	}
	return publishResult{ID: rkey, URL: fmt.Sprintf("https://bsky.app/profile/%s/post/%s", handle, rkey)}
}

func (s *Server) blueskyAccess(ctx context.Context, account *SocialAccount) (string, string, error) {
	meta := parseJSONMap(account.Meta)
	service := strings.TrimRight(stringField(meta, "service"), "/")
	if service == "" {
		service = "https://bsky.social"
	}
	if account.AccessToken == "" {
		return "", "", fmt.Errorf("the Bluesky channel has no access token; reconnect it")
	}
	if at, ok := parsePostTime(account.TokenExpiresAt); ok && time.Now().Add(time.Minute).After(at) {
		if token, err := s.refreshBluesky(ctx, account); err == nil {
			return service, token, nil
		}
	}
	return service, account.AccessToken, nil
}

func (s *Server) refreshBluesky(ctx context.Context, account *SocialAccount) (string, error) {
	if account.RefreshToken == "" {
		return "", fmt.Errorf("the Bluesky channel has no refresh token; reconnect it")
	}
	meta := parseJSONMap(account.Meta)
	service := strings.TrimRight(stringField(meta, "service"), "/")
	if service == "" {
		service = "https://bsky.social"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, service+"/xrpc/com.atproto.server.refreshSession", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+account.RefreshToken)
	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("refresh session: %s", strings.TrimSpace(string(raw)))
	}
	var out blueskySession
	if err := json.Unmarshal(raw, &out); err != nil || out.AccessJWT == "" {
		return "", fmt.Errorf("refresh session: unexpected response")
	}
	expires := time.Now().Add(2 * time.Hour)
	_, _ = s.db.Exec(ctx,
		`UPDATE social_accounts SET access_token = ?, refresh_token = ?, token_expires_at = ?, status = 'connected', updated_at = ? WHERE id = ?`,
		out.AccessJWT, out.RefreshJWT, dbISO(expires), nowISO(), account.ID)
	account.AccessToken = out.AccessJWT
	if out.RefreshJWT != "" {
		account.RefreshToken = out.RefreshJWT
	}
	return out.AccessJWT, nil
}

func (s *Server) blueskyImageEmbed(ctx context.Context, service, token string, media []postMedia) (map[string]any, error) {
	images := make([]map[string]any, 0, 4)
	for _, item := range media {
		if len(images) >= 4 {
			break
		}
		if !item.IsImage() {
			continue
		}
		data, contentType, err := s.readPostMedia(ctx, item)
		if err != nil {
			return nil, fmt.Errorf("Bluesky media: %v", err)
		}
		blob, err := s.blueskyUploadBlob(ctx, service, token, data, contentType)
		if err != nil {
			return nil, err
		}
		image := map[string]any{"image": blob}
		if alt := item.AltText(); alt != "" {
			image["alt"] = truncateRunes(alt, 2000)
		}
		images = append(images, image)
	}
	if len(images) == 0 {
		return nil, nil
	}
	return map[string]any{"$type": "app.bsky.embed.images", "images": images}, nil
}

func (s *Server) blueskyUploadBlob(ctx context.Context, service, token string, data []byte, contentType string) (map[string]any, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, service+"/xrpc/com.atproto.repo.uploadBlob", bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", contentType)
	resp, err := (&http.Client{Timeout: 60 * time.Second}).Do(req)
	if err != nil {
		return nil, fmt.Errorf("Bluesky media upload: %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("Bluesky media upload: %s", strings.TrimSpace(string(raw)))
	}
	var out struct {
		Blob map[string]any `json:"blob"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || out.Blob == nil {
		return nil, fmt.Errorf("Bluesky media upload: unexpected response")
	}
	return out.Blob, nil
}

// --- Mastodon ---------------------------------------------------------------

// publishToMastodon uses a stored access token for a Mastodon (or compatible)
// instance. The connect screen is gated on per-instance app credentials, but
// an account provisioned through the API publishes normally.
func (s *Server) publishToMastodon(ctx context.Context, p *Post, account *SocialAccount) (publishResult, error) {
	meta := parseJSONMap(account.Meta)
	base := strings.TrimRight(firstNonEmpty(stringField(meta, "instance"), stringField(meta, "service")), "/")
	if base == "" || account.AccessToken == "" {
		return publishResult{}, fmt.Errorf("the Mastodon channel is missing its instance or access token")
	}
	var mediaIDs []string
	for _, item := range parsePostMedia(p.Media) {
		if len(mediaIDs) >= 4 {
			break
		}
		data, contentType, err := s.readPostMedia(ctx, item)
		if err != nil {
			return publishResult{}, fmt.Errorf("Mastodon media: %v", err)
		}
		var out struct {
			ID string `json:"id"`
		}
		if err := s.mastodonUpload(ctx, base, account.AccessToken, item, data, contentType, &out); err != nil {
			return publishResult{}, err
		}
		if out.ID != "" {
			mediaIDs = append(mediaIDs, out.ID)
		}
	}
	form := url.Values{}
	form.Set("status", p.Content)
	for _, id := range mediaIDs {
		form.Add("media_ids[]", id)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/api/v1/statuses", strings.NewReader(form.Encode()))
	if err != nil {
		return publishResult{}, err
	}
	req.Header.Set("Authorization", "Bearer "+account.AccessToken)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return publishResult{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return publishResult{}, fmt.Errorf("Mastodon rejected the post: %s", strings.TrimSpace(string(raw)))
	}
	var out struct {
		ID  string `json:"id"`
		URL string `json:"url"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || out.ID == "" {
		return publishResult{}, fmt.Errorf("Mastodon returned an unexpected response")
	}
	return publishResult{ID: out.ID, URL: out.URL}, nil
}

func (s *Server) mastodonUpload(ctx context.Context, base, token string, item postMedia, data []byte, contentType string, out any) error {
	var body bytes.Buffer
	boundary := "----trypost" + newToken()
	body.WriteString("--" + boundary + "\r\n")
	body.WriteString("Content-Disposition: form-data; name=\"file\"; filename=\"" + filepath.Base(item.Path) + "\"\r\n")
	body.WriteString("Content-Type: " + contentType + "\r\n\r\n")
	body.Write(data)
	body.WriteString("\r\n--" + boundary + "--\r\n")
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/api/v2/media", &body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "multipart/form-data; boundary="+boundary)
	resp, err := (&http.Client{Timeout: 60 * time.Second}).Do(req)
	if err != nil {
		return fmt.Errorf("Mastodon media upload: %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("Mastodon media upload: %s", strings.TrimSpace(string(raw)))
	}
	return json.Unmarshal(raw, out)
}

func (s *Server) blueskyJSON(ctx context.Context, method, url, token string, in, out any) error {
	body, err := json.Marshal(in)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &httpStatusError{Status: resp.StatusCode, Body: strings.TrimSpace(string(raw))}
	}
	return json.Unmarshal(raw, out)
}

type httpStatusError struct {
	Status int
	Body   string
}

func (e *httpStatusError) Error() string { return e.Body }

func isUnauthorized(err error) bool {
	e, ok := err.(*httpStatusError)
	return ok && e.Status == http.StatusUnauthorized
}

// --- media ------------------------------------------------------------------

type postMedia struct {
	ID               string
	Path             string
	URL              string
	Type             string
	MIMEType         string
	OriginalFilename string
	Size             int64
	Meta             map[string]any
}

func parsePostMedia(raw string) []postMedia {
	var list []map[string]any
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return nil
	}
	out := make([]postMedia, 0, len(list))
	for _, item := range list {
		meta, _ := item["meta"].(map[string]any)
		out = append(out, postMedia{
			ID:               stringField(item, "id"),
			Path:             stringField(item, "path"),
			URL:              stringField(item, "url"),
			Type:             stringField(item, "type"),
			MIMEType:         stringField(item, "mime_type"),
			OriginalFilename: stringField(item, "original_filename"),
			Size:             int64Field(item, "size"),
			Meta:             meta,
		})
	}
	return out
}

func (m postMedia) IsImage() bool {
	if m.Type != "" {
		return m.Type == "image"
	}
	return strings.HasPrefix(m.MIMEType, "image/")
}

func (m postMedia) IsVideo() bool {
	if m.Type != "" {
		return m.Type == "video"
	}
	return strings.HasPrefix(m.MIMEType, "video/")
}

func (m postMedia) AltText() string {
	if m.Meta == nil {
		return ""
	}
	return stringField(m.Meta, "alt_text")
}

// readPostMedia loads the bytes a publisher must upload. Composer uploads live
// under MediaDir, but posts created through the API or MCP may reference media
// by URL only, so those are fetched on demand. A /storage URL that points back
// at this instance is resolved to MediaDir instead of round-tripping over HTTP.
func (s *Server) readPostMedia(ctx context.Context, item postMedia) ([]byte, string, error) {
	path := s.postMediaPath(item)
	if path != "" {
		data, err := os.ReadFile(filepath.Join(s.cfg.MediaDir, path))
		if err == nil {
			contentType := item.MIMEType
			if contentType == "" {
				contentType = http.DetectContentType(data)
			}
			if ext := filepath.Ext(path); ext != "" && item.MIMEType == "" {
				if mt := mime.TypeByExtension(ext); mt != "" {
					contentType = mt
				}
			}
			return data, contentType, nil
		}
		if !os.IsNotExist(err) {
			return nil, "", fmt.Errorf("read %s: %v", item.Path, err)
		}
	}
	raw := strings.TrimSpace(item.URL)
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		return s.fetchPostMediaURL(ctx, item, raw)
	}
	if path == "" {
		return nil, "", fmt.Errorf("invalid media path")
	}
	return nil, "", fmt.Errorf("read %s: file not found", item.Path)
}

// postMediaPath resolves the MediaDir-relative path, including media payloads
// that only carry a /storage URL.
func (s *Server) postMediaPath(item postMedia) string {
	raw := strings.TrimSpace(item.Path)
	if raw == "" {
		u := strings.TrimSpace(item.URL)
		switch {
		case strings.HasPrefix(u, "/storage/"):
			raw = strings.TrimPrefix(u, "/storage/")
		case s.cfg.PublicURL != "":
			base := strings.TrimRight(s.cfg.PublicURL, "/") + "/storage/"
			if strings.HasPrefix(u, base) {
				raw = strings.TrimPrefix(u, base)
			}
		}
	}
	if raw == "" {
		return ""
	}
	path := strings.TrimPrefix(filepath.Clean("/"+raw), "/")
	if path == "" || path == "." || strings.Contains(path, "..") {
		return ""
	}
	return path
}

func (s *Server) fetchPostMediaURL(ctx context.Context, item postMedia, rawURL string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, "", fmt.Errorf("media URL: %v", err)
	}
	req.Header.Set("User-Agent", "TryPost/1.0")
	resp, err := (&http.Client{Timeout: 90 * time.Second}).Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("media URL: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", fmt.Errorf("media URL: HTTP %d", resp.StatusCode)
	}
	kind := "image"
	if item.IsVideo() {
		kind = "video"
	}
	limit := mediaMaxBytes(kind)
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, "", fmt.Errorf("media URL: %v", err)
	}
	if int64(len(data)) > limit {
		return nil, "", fmt.Errorf("media URL: file is larger than %d MB", limit/(1024*1024))
	}
	contentType := item.MIMEType
	if contentType == "" {
		contentType = strings.TrimSpace(strings.Split(resp.Header.Get("Content-Type"), ";")[0])
	}
	if contentType == "" || contentType == "application/octet-stream" {
		contentType = http.DetectContentType(data)
	}
	return data, contentType, nil
}

func parseJSONMap(raw string) map[string]any {
	out := map[string]any{}
	_ = json.Unmarshal([]byte(raw), &out)
	return out
}

func int64Field(m map[string]any, key string) int64 {
	switch v := m[key].(type) {
	case float64:
		return int64(v)
	case int64:
		return v
	case int:
		return int64(v)
	case json.Number:
		n, _ := v.Int64()
		return n
	}
	return 0
}

func parsePostTime(raw string) (time.Time, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, false
	}
	layouts := []string{time.RFC3339Nano, "2006-01-02 15:04:05", "2006-01-02T15:04:05", "2006-01-02"}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, raw); err == nil {
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}

// linkFacets marks plain URLs as clickable. Offsets are UTF-8 byte offsets.
func linkFacets(text string) []map[string]any {
	facets := make([]map[string]any, 0)
	searchFrom := 0
	for _, token := range strings.Fields(text) {
		if !strings.HasPrefix(token, "http://") && !strings.HasPrefix(token, "https://") {
			continue
		}
		cleaned := strings.TrimRight(token, ".,;:!?)\"']")
		offset := strings.Index(text[searchFrom:], cleaned)
		if offset < 0 {
			continue
		}
		start := searchFrom + offset
		searchFrom = start + len(cleaned)
		facets = append(facets, map[string]any{
			"index": map[string]any{"byteStart": start, "byteEnd": start + len(cleaned)},
			"features": []map[string]any{{
				"$type": "app.bsky.richtext.facet#link",
				"uri":   cleaned,
			}},
		})
	}
	if len(facets) == 0 {
		return nil
	}
	return facets
}

func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}
