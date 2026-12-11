package app

import (
	"bytes"
	"context"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// registerMiscRoutes wires the remaining upstream app routes: onboarding
// redirects, account callbacks, media helpers, integration stubs and the
// smaller action endpoints.
func (s *Server) registerMiscRoutes(mux *http.ServeMux) {
	// Onboarding is disabled on self-hosted instances; every entry point
	// lands on the calendar like upstream.
	for _, p := range []string{
		"/subscribe", "/welcome", "/welcome/persona", "/welcome/goals",
		"/welcome/software", "/welcome/plan", "/welcome/subscription-required",
		"/billing/processing",
	} {
		mux.HandleFunc("GET "+p, s.welcomeRedirect)
	}
	for _, p := range []string{
		"/welcome/persona", "/welcome/goals", "/welcome/software", "/welcome/plan",
	} {
		mux.HandleFunc("POST "+p, s.welcomeRedirect)
	}
	mux.HandleFunc("POST /referral-source", s.referralSourceStore)
	mux.HandleFunc("POST /changelog/{changelogEntry}/views", s.changelogView)
	mux.HandleFunc("PUT /changelog/{changelogEntry}/reaction", s.changelogReaction)
	mux.HandleFunc("POST /tours", s.tourStore)

	// Account callbacks are only reachable after an OAuth round-trip we never
	// start on an instance without app credentials; bounce to channel settings.
	mux.HandleFunc("GET /accounts/{platform}/callback", s.channelSettingsRedirect)

	mux.HandleFunc("GET /favicon/{domain}", s.favicon)
	mux.HandleFunc("GET /discord/accounts/{account}/channels", s.discordChannels)
	mux.HandleFunc("GET /discord/accounts/{account}/mentions", s.discordMentions)
	mux.HandleFunc("GET /instagram/accounts/{account}/audio", s.instagramAudio)
	mux.HandleFunc("GET /instagram/accounts/{account}/audio/{audioId}", s.instagramAudio)
	mux.HandleFunc("GET /pinterest/accounts/{account}/boards", s.pinterestBoards)
	mux.HandleFunc("POST /pinterest/accounts/{account}/boards", s.pinterestBoardStore)

	// Workspace logo and channel ordering
	mux.HandleFunc("POST /settings/workspace/logo", s.workspaceLogoUpload)
	mux.HandleFunc("DELETE /settings/workspace/logo", s.workspaceLogoDelete)
	mux.HandleFunc("PUT /settings/workspace/channels/order", s.channelsReorder)
	mux.HandleFunc("POST /workspaces/{workspace}/switch", s.workspaceSwitch)
	mux.HandleFunc("PATCH /settings/preferences", s.preferencesUpdate)
	mux.HandleFunc("PATCH /posts/{post}/recurrence", s.postRecurrenceUpdate)

	// Channel queue ordering and insights exports
	mux.HandleFunc("PUT /channels/{account}/queue/order", s.channelQueueOrder)
	mux.HandleFunc("PUT /channels/{account}/queue/slot", s.channelQueueSlot)
	mux.HandleFunc("GET /channels/{account}/insights/download/{format}", s.insightsDownload)
	mux.HandleFunc("GET /insights/download/{format}", s.insightsDownload)
	mux.HandleFunc("GET /insights/publications/{publication}/details", s.insightsPublication)

	// Composer and post redirects
	mux.HandleFunc("GET /posts/create", s.postCreateRedirect)
	mux.HandleFunc("GET /posts/{post}/edit", s.postEditRedirect)
	mux.HandleFunc("GET /posts/composer/accounts/{account}/taken-slots", s.composerTakenSlots)
	mux.HandleFunc("POST /posts/ai/alt-text", s.aiDisabled)

	// Feeds scope aliases
	mux.HandleFunc("GET /create/feeds/collections/{rssFeedCollection}", s.feedScopeRedirect)
	mux.HandleFunc("GET /create/feeds/{rssFeed}", s.feedScopeRedirect)
	mux.HandleFunc("POST /create/ideas/generate", s.ideaGenerate)

	// Media
	mux.HandleFunc("GET /media/{first}/{second}", s.mediaPathDispatch)
	mux.HandleFunc("GET /media/giphy/search", s.mediaSearch)
	mux.HandleFunc("GET /media/giphy/trending", s.mediaSearch)
	mux.HandleFunc("GET /media/unsplash/search", s.mediaSearch)
	mux.HandleFunc("GET /media/unsplash/trending", s.mediaSearch)
	mux.HandleFunc("GET /media/google-photos/sessions/{session}", s.googlePhotosSessionShow)
	mux.HandleFunc("DELETE /media/google-photos/sessions/{session}", s.googlePhotosSessionDestroy)

	// Integrations without credentials on this instance
	for _, p := range []string{
		"/integrations/google/start", "/integrations/google/callback",
		"/integrations/canva/designs/create", "/integrations/canva/designs/edit",
		"/integrations/canva/callback", "/integrations/canva/return",
	} {
		mux.HandleFunc("GET "+p, s.integrationRedirect)
	}
	mux.HandleFunc("POST /integrations/google/returns/{nonce}", s.integrationReturn)
	mux.HandleFunc("GET /integrations/canva/returns/{nonce}", s.integrationReturn)

	// Billing lives outside the self-hosted finish line.
	mux.HandleFunc("GET /settings/account/billing/portal", s.billingRedirect)
	mux.HandleFunc("POST /settings/account/billing/change-plan", s.billingRedirect)
	mux.HandleFunc("POST /settings/account/billing/checkout", s.billingRedirect)
}

func (s *Server) referralSourceStore(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if v := strings.TrimSpace(formOrJSONValue(r, "referral_source")); v != "" {
		_, _ = s.db.Exec(r.Context(), `UPDATE users SET referral_source = ?, updated_at = ? WHERE id = ?`, v, nowISO(), u.ID)
	}
	redirectBack(w, r, "/schedule/calendar")
}

func (s *Server) channelSettingsRedirect(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/settings/workspace/channels", http.StatusSeeOther)
}

func (s *Server) billingRedirect(w http.ResponseWriter, r *http.Request) {
	flash(sessionFrom(r.Context()), "Billing is not available on this instance.", "danger")
	redirectBack(w, r, "/settings/account/billing")
}

func (s *Server) integrationRedirect(w http.ResponseWriter, r *http.Request) {
	flash(sessionFrom(r.Context()), "This integration is not configured on this instance.", "danger")
	redirectBack(w, r, "/settings/workspace/channels")
}

func (s *Server) integrationReturn(w http.ResponseWriter, r *http.Request) {
	writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{"message": "This integration is not configured on this instance."})
}

// --- favicon ----------------------------------------------------------------

func (s *Server) favicon(w http.ResponseWriter, r *http.Request) {
	domain := strings.ToLower(strings.TrimSpace(r.PathValue("domain")))
	if i := strings.Index(domain, "/"); i >= 0 {
		domain = domain[:i]
	}
	w.Header().Set("Cache-Control", "public, max-age=2592000")
	w.Header().Set("Content-Security-Policy", "script-src 'none'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if domain == "" || !validDomain(domain) {
		writeDefaultFavicon(w)
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, "https://icons.duckduckgo.com/ip3/"+domain+".ico", nil)
	if err != nil {
		writeDefaultFavicon(w)
		return
	}
	res, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		writeDefaultFavicon(w)
		return
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 512<<10))
	if res.StatusCode >= 400 || len(body) <= 100 {
		writeDefaultFavicon(w)
		return
	}
	contentType := res.Header.Get("Content-Type")
	if bytes.HasPrefix(body, []byte("<svg")) || bytes.HasPrefix(body, []byte("<?xml")) {
		contentType = "image/svg+xml"
	}
	if contentType == "" {
		contentType = "image/x-icon"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", "attachment")
	_, _ = w.Write(body)
}

func validDomain(domain string) bool {
	for _, r := range domain {
		if !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9') && r != '.' && r != '-' {
			return false
		}
	}
	return strings.Contains(domain, ".")
}

const defaultFaviconSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="#a1a1aa" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M12 2a14.5 14.5 0 0 0 0 20 14.5 14.5 0 0 0 0-20"/><path d="M2 12h20"/></svg>`

func writeDefaultFavicon(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Content-Disposition", "attachment")
	_, _ = w.Write([]byte(defaultFaviconSVG))
}

// --- social account helpers -------------------------------------------------

func (s *Server) discordChannels(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"channels": []any{}})
}

func (s *Server) discordMentions(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"mentions": []any{}})
}

func (s *Server) instagramAudio(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"data": []any{}})
}

func (s *Server) pinterestBoards(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"boards": []any{}, "truncated": false})
}

func (s *Server) pinterestBoardStore(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(formOrJSONValue(r, "name"))
	if name == "" {
		writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{"errors": map[string]string{"name": "The name field is required."}})
		return
	}
	writeJSONStatus(w, http.StatusCreated, map[string]any{"id": newID(), "name": name, "cover_url": nil})
}

// --- workspace logo ---------------------------------------------------------

func (s *Server) workspaceLogoUpload(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	file, header, err := r.FormFile("photo")
	if err != nil {
		flash(sessionFrom(r.Context()), "The photo field is required.", "danger")
		redirectBack(w, r, "/settings/workspace")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 2<<20+1))
	if err != nil || len(data) > 2<<20 {
		flash(sessionFrom(r.Context()), "The photo may not be greater than 2048 kilobytes.", "danger")
		redirectBack(w, r, "/settings/workspace")
		return
	}
	mimeType := strings.TrimSpace(strings.Split(http.DetectContentType(data), ";")[0])
	if !strings.HasPrefix(mimeType, "image/") {
		flash(sessionFrom(r.Context()), "The photo must be an image.", "danger")
		redirectBack(w, r, "/settings/workspace")
		return
	}
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext == "" {
		ext = ".png"
	}
	id := newID()
	path := "medias/" + id + ext
	dst := filepath.Join(s.cfg.MediaDir, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		s.serverError(w, r, err)
		return
	}
	if err := os.WriteFile(dst, data, 0o644); err != nil {
		s.serverError(w, r, err)
		return
	}
	now := nowISO()
	_, _ = s.db.Exec(r.Context(), `DELETE FROM medias WHERE workspace_id = ? AND collection = 'logo'`, ws.ID)
	_, _ = s.db.Exec(r.Context(),
		`INSERT INTO medias (id, workspace_id, collection, type, path, original_filename, mime_type, size, order_index, meta, created_at, updated_at)
		 VALUES (?,?,?,?,?,?,?,?,0,?,?,?)`,
		id, ws.ID, "logo", "image", path, header.Filename, mimeType, len(data), "{}", now, now)
	flash(sessionFrom(r.Context()), "Workspace logo updated.", "success")
	redirectBack(w, r, "/settings/workspace")
}

func (s *Server) workspaceLogoDelete(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	rows, err := s.db.Query(r.Context(), `SELECT path FROM medias WHERE workspace_id = ? AND collection = 'logo'`, ws.ID)
	if err == nil {
		for rows.Next() {
			var path string
			if rows.Scan(&path) == nil {
				_ = os.Remove(filepath.Join(s.cfg.MediaDir, filepath.FromSlash(path)))
			}
		}
		rows.Close()
	}
	_, _ = s.db.Exec(r.Context(), `DELETE FROM medias WHERE workspace_id = ? AND collection = 'logo'`, ws.ID)
	flash(sessionFrom(r.Context()), "Workspace logo deleted.", "success")
	redirectBack(w, r, "/settings/workspace")
}

func (s *Server) workspaceLogoURL(ctx context.Context, workspaceID string) any {
	m, err := s.logoMedia(ctx, workspaceID)
	if err != nil {
		return nil
	}
	return mediaURL(m.Path)
}

func (s *Server) logoMedia(ctx context.Context, workspaceID string) (*mediaRow, error) {
	var m mediaRow
	err := s.db.QueryRow(ctx,
		`SELECT id, COALESCE(workspace_id,''), COALESCE(collection,'default'), type, path,
		        original_filename, mime_type, size, COALESCE(meta,''), COALESCE(upload_token,''), COALESCE(created_at,'')
		 FROM medias WHERE workspace_id = ? AND collection = 'logo' ORDER BY created_at DESC LIMIT 1`, workspaceID).
		Scan(&m.ID, &m.WorkspaceID, &m.Collection, &m.Type, &m.Path, &m.OriginalFilename, &m.MimeType, &m.Size, &m.Meta, &m.UploadToken, &m.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// --- channel ordering and queue --------------------------------------------

func (s *Server) channelsReorder(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	var in map[string]any
	_ = decodeJSONBody(r, &in)
	ids := []string{}
	for _, raw := range anySlice(in["social_account_ids"]) {
		if id, ok := raw.(string); ok && id != "" {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		r.ParseForm()
		ids = r.PostForm["social_account_ids[]"]
	}
	for i, id := range ids {
		_, _ = s.db.Exec(r.Context(), `UPDATE social_accounts SET position = ?, updated_at = ? WHERE id = ? AND workspace_id = ?`,
			i, nowISO(), id, ws.ID)
	}
	redirectBack(w, r, "/settings/workspace/channels")
}

func anySlice(v any) []any {
	if list, ok := v.([]any); ok {
		return list
	}
	return nil
}

func (s *Server) channelQueueOrder(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	account := r.PathValue("account")
	var in map[string]any
	_ = decodeJSONBody(r, &in)
	ids := []string{}
	for _, raw := range anySlice(in["post_ids"]) {
		if id, ok := raw.(string); ok && id != "" {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{"errors": map[string]string{"post_ids": "The post ids field is required."}})
		return
	}
	rows, err := s.db.Query(r.Context(),
		`SELECT id, COALESCE(scheduled_at,'') FROM posts
		 WHERE workspace_id = ? AND social_account_id = ? AND status = 'scheduled'
		 ORDER BY scheduled_at, id LIMIT ?`, ws.ID, account, len(ids))
	slots := []string{}
	if err == nil {
		for rows.Next() {
			var id, slot string
			if rows.Scan(&id, &slot) == nil {
				slots = append(slots, slot)
			}
		}
		rows.Close()
	}
	if len(slots) != len(ids) {
		writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{"errors": map[string]string{"post_ids": "The queue order is stale."}})
		return
	}
	for i, id := range ids {
		_, _ = s.db.Exec(r.Context(), `UPDATE posts SET scheduled_at = ?, updated_at = ? WHERE id = ? AND workspace_id = ?`,
			slots[i], nowISO(), id, ws.ID)
	}
	redirectBack(w, r, "/channels/"+account+"/publish")
}

func (s *Server) channelQueueSlot(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	postID := formOrJSONValue(r, "post_id")
	slot := formOrJSONValue(r, "slot_at")
	if postID == "" || slot == "" {
		writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{"errors": map[string]string{"slot_at": "The slot at field is required."}})
		return
	}
	_, _ = s.db.Exec(r.Context(),
		`UPDATE posts SET scheduled_at = ?, status = 'scheduled', schedule_mode = 'custom', updated_at = ?
		 WHERE id = ? AND workspace_id = ? AND social_account_id = ?`,
		slot, nowISO(), postID, ws.ID, r.PathValue("account"))
	redirectBack(w, r, "/channels/"+r.PathValue("account")+"/publish")
}

// --- insights ---------------------------------------------------------------

func (s *Server) insightsDownload(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := s.workspaceContext(w, r); !ok {
		return
	}
	format := r.PathValue("format")
	filename := "trypost-insights-" + time.Now().UTC().Format("2006-01-02") + "." + format
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	switch format {
	case "md":
		w.Header().Set("Content-Type", "text/markdown; charset=UTF-8")
		_, _ = w.Write([]byte("# Insights\n\nNo data for this range.\n"))
	default:
		w.Header().Set("Content-Type", "text/csv; charset=UTF-8")
		_, _ = w.Write([]byte("section,metric,value\n"))
	}
}

func (s *Server) insightsPublication(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"data": map[string]any{"publication_id": r.PathValue("publication")}})
}

// --- post redirects ---------------------------------------------------------

func (s *Server) postCreateRedirect(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	_ = u
	if !s.workspaceHasChannels(r, ws.ID) {
		flash(sessionFrom(r.Context()), "Connect a channel before creating a post.", "danger")
		http.Redirect(w, r, "/settings/workspace/channels", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/schedule?compose=1", http.StatusSeeOther)
}

func (s *Server) workspaceHasChannels(r *http.Request, workspaceID string) bool {
	var n int
	_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM social_accounts WHERE workspace_id = ? AND status <> 'disconnected'`, workspaceID).Scan(&n)
	return n > 0
}

func (s *Server) postEditRedirect(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	p, err := s.postByID(r.Context(), r.PathValue("post"))
	if err != nil || p.WorkspaceID != ws.ID {
		http.NotFound(w, r)
		return
	}
	if comment := r.URL.Query().Get("comment"); comment != "" {
		http.Redirect(w, r, "/schedule?notes="+url.QueryEscape(p.ID)+"&note="+url.QueryEscape(comment), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/schedule?edit="+url.QueryEscape(p.ID), http.StatusSeeOther)
}

func (s *Server) composerTakenSlots(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	slots := []any{}
	if from != "" && to != "" {
		rows, err := s.db.Query(r.Context(),
			`SELECT scheduled_at FROM posts WHERE workspace_id = ? AND social_account_id = ?
			 AND scheduled_at >= ? AND scheduled_at < ? ORDER BY scheduled_at`,
			ws.ID, r.PathValue("account"), from, to)
		if err == nil {
			for rows.Next() {
				var slot string
				if rows.Scan(&slot) == nil {
					slots = append(slots, slot)
				}
			}
			rows.Close()
		}
	}
	writeJSON(w, map[string]any{"takenSlots": slots})
}

// --- feeds scope and idea generation ---------------------------------------

func (s *Server) feedScopeRedirect(w http.ResponseWriter, r *http.Request) {
	if id := r.PathValue("rssFeedCollection"); id != "" {
		http.Redirect(w, r, "/create/feeds?collection="+url.QueryEscape(id), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/create/feeds?feed="+url.QueryEscape(r.PathValue("rssFeed")), http.StatusSeeOther)
}

func (s *Server) ideaGenerate(w http.ResponseWriter, r *http.Request) {
	writeJSONStatus(w, http.StatusPaymentRequired, map[string]any{"message": "AI features are disabled on this instance."})
}

// --- media file serving -----------------------------------------------------

func (s *Server) mediaPathDispatch(w http.ResponseWriter, r *http.Request) {
	first, second := r.PathValue("first"), r.PathValue("second")
	if first == "imports" {
		r.SetPathValue("import", second)
		s.mediaImportShow(w, r)
		return
	}
	if second == "file" {
		r.SetPathValue("media", first)
		s.mediaFileServe(w, r)
		return
	}
	http.NotFound(w, r)
}

// mediaFileServe streams an image from this origin so the media editor can
// draw it on a canvas without tainting it.
func (s *Server) mediaFileServe(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	media, err := s.mediaByID(r.Context(), r.PathValue("media"), ws.ID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if !strings.HasPrefix(media.MimeType, "image/") {
		http.NotFound(w, r)
		return
	}
	body, err := os.ReadFile(filepath.Join(s.cfg.MediaDir, filepath.FromSlash(media.Path)))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", media.MimeType)
	w.Header().Set("Cache-Control", "private, max-age=3600")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	_, _ = w.Write(body)
}

var _ = mime.TypeByExtension
