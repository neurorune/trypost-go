package app

import (
	"net/http"
	"strings"
)

func (s *Server) insightsPage(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	accounts, _ := s.socialAccounts(r.Context(), ws.ID)
	channelOptions := []any{}
	included := []*SocialAccount{}
	ids := []string{}
	for i := range accounts {
		a := &accounts[i]
		if !platformIncludedInAnalytics(a.Platform) {
			continue
		}
		ids = append(ids, a.ID)
		included = append(included, a)
		channelOptions = append(channelOptions, map[string]any{
			"id":            a.ID,
			"platform":      a.Platform,
			"display_label": a.displayLabel(),
			"username":      nullableString(a.Username),
			"avatar_url":    nullableString(a.AvatarURL),
			"status":        a.Status,
			"analytics_key": a.ID,
		})
	}
	requested := queryIDs(r, "channels")
	var available any
	if len(requested) == 1 {
		for _, a := range included {
			if a.ID == requested[0] {
				available = availableChannelMetrics(a.Platform)
			}
		}
	}
	report := analyticsReport(r, ids)
	report["filters"] = map[string]any{
		"range":    queryDefault(r, "range", "30d"),
		"start":    report["range"].(map[string]any)["start"],
		"end":      report["range"].(map[string]any)["end"],
		"channels": requested,
		"labels":   queryIDs(r, "labels"),
		"untagged": queryBool(r, "untagged"),
	}
	props := map[string]any{
		"channelOptions":   channelOptions,
		"labels":           s.labelsBrief(r.Context(), ws.ID),
		"availableMetrics": available,
		"sync":             map[string]any{"metrics_days": 30},
		"report":           report,
	}
	s.render(w, r, sessionFrom(r.Context()), u, "insights/Index", props)
}

func platformIncludedInAnalytics(platform string) bool {
	switch platform {
	case "linkedin", "linkedin-page", "telegram", "discord", "google_business":
		return false
	}
	return true
}

func (s *Server) repurposesPage(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	accounts, _ := s.socialAccounts(r.Context(), ws.ID)
	source := []any{}
	destination := []any{}
	for i := range accounts {
		a := &accounts[i]
		res := s.socialAccountResource(r.Context(), a)
		if strings.Contains(a.Platform, "instagram") || strings.Contains(a.Platform, "tiktok") || strings.Contains(a.Platform, "youtube") {
			source = append(source, res)
		}
		destination = append(destination, res)
	}
	rows, err := s.db.Query(r.Context(),
		`SELECT id, COALESCE(source_social_account_id,''), source_format, publish_mode, destinations, status,
		        COALESCE(paused_reason,''), COALESCE(activated_at,''), COALESCE(last_polled_at,''),
		        COALESCE(next_poll_at,''), COALESCE(last_error,''), COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM repurposes WHERE workspace_id = ? ORDER BY created_at DESC`, ws.ID)
	data := []any{}
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var id, sourceID, sourceFormat, mode, destinations, status, paused, activated, polled, nextPoll, lastErr, created, updated string
			if rows.Scan(&id, &sourceID, &sourceFormat, &mode, &destinations, &status, &paused, &activated, &polled, &nextPoll, &lastErr, &created, &updated) != nil {
				continue
			}
			data = append(data, repurposeJSON(id, sourceID, sourceFormat, mode, destinations, status, paused, activated, polled, nextPoll, lastErr, created, updated))
		}
	}
	page := queryInt(r, "page", 1)
	props := map[string]any{
		"repurposes":          scrollPage(s.baseURL(r), page, 25, len(data), pageSlice(data, page, 25), "page"),
		"sourceAccounts":      source,
		"destinationAccounts": destination,
	}
	s.renderWith(w, r, sessionFrom(r.Context()), u, "repurposes/Index", props, renderOptions{
		Merge:  []string{"repurposes.data"},
		Scroll: map[string]any{"repurposes": scrollPagination("page", page, lastPage(len(data), 25))},
	})
}

func repurposeJSON(id, sourceID, sourceFormat, mode, destinations, status, paused, activated, polled, nextPoll, lastErr, created, updated string) map[string]any {
	return map[string]any{
		"id": id, "source_social_account_id": nullableString(sourceID), "source_account": nil,
		"source_format": sourceFormat, "publish_mode": mode,
		"destinations": jsonText(destinations), "status": status,
		"paused_reason": nullableString(paused), "activated_at": isoOrNil(activated),
		"last_polled_at": isoOrNil(polled), "next_poll_at": isoOrNil(nextPoll),
		"last_error": nullableString(lastErr), "published_items_count": 0,
		"created_at": isoOrNil(created), "updated_at": isoOrNil(updated),
	}
}

func (s *Server) repurposeShow(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	id := r.PathValue("repurpose")
	var sourceID, sourceFormat, mode, destinations, status, paused, activated, polled, nextPoll, lastErr, created, updated string
	err := s.db.QueryRow(r.Context(),
		`SELECT COALESCE(source_social_account_id,''), source_format, publish_mode, destinations, status,
		        COALESCE(paused_reason,''), COALESCE(activated_at,''), COALESCE(last_polled_at,''),
		        COALESCE(next_poll_at,''), COALESCE(last_error,''), COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM repurposes WHERE id = ? AND workspace_id = ?`, id, ws.ID).
		Scan(&sourceID, &sourceFormat, &mode, &destinations, &status, &paused, &activated, &polled, &nextPoll, &lastErr, &created, &updated)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	rep := repurposeJSON(id, sourceID, sourceFormat, mode, destinations, status, paused, activated, polled, nextPoll, lastErr, created, updated)
	if sourceID != "" {
		if a, err := s.socialAccountByID(r.Context(), sourceID); err == nil {
			rep["source_account"] = s.socialAccountResource(r.Context(), a)
		}
	}
	items := []any{}
	rows, err := s.db.Query(r.Context(),
		`SELECT id, repurpose_id, source_media_id, COALESCE(source_permalink,''), COALESCE(source_created_at,''),
		        status, COALESCE(reason,''), COALESCE(error,''), COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM repurpose_items WHERE repurpose_id = ? ORDER BY created_at DESC`, id)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var iid, rid, media, permalink, srcCreated, istatus, reason, ierr, icreated, iupdated string
			if rows.Scan(&iid, &rid, &media, &permalink, &srcCreated, &istatus, &reason, &ierr, &icreated, &iupdated) != nil {
				continue
			}
			items = append(items, map[string]any{
				"id": iid, "repurpose_id": rid, "source_media_id": media,
				"source_permalink": nullableString(permalink), "source_created_at": isoOrNil(srcCreated),
				"status": istatus, "reason": nullableString(reason), "error": nullableString(ierr),
				"posts": []any{}, "created_at": isoOrNil(icreated), "updated_at": isoOrNil(iupdated),
			})
		}
	}
	accounts, _ := s.socialAccounts(r.Context(), ws.ID)
	accountList := []any{}
	for i := range accounts {
		accountList = append(accountList, s.socialAccountResource(r.Context(), &accounts[i]))
	}
	page := queryInt(r, "page", 1)
	props := map[string]any{
		"repurpose":           rep,
		"sourceAccounts":      accountList,
		"destinationAccounts": accountList,
		"items":               scrollPage(s.baseURL(r), page, 25, len(items), pageSlice(items, page, 25), "page"),
		"sourceFormats":       []any{},
		"publishModes":        []any{},
		"recommendedFormats":  []any{},
	}
	s.renderWith(w, r, sessionFrom(r.Context()), u, "repurposes/Show", props, renderOptions{
		Merge:  []string{"items.data"},
		Scroll: map[string]any{"items": scrollPagination("page", page, lastPage(len(items), 25))},
	})
}

// --- workspaces -------------------------------------------------------------

func (s *Server) workspacesPage(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	list, err := s.workspacesForUser(r.Context(), u.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	out := []any{}
	for i := range list {
		wks := &list[i]
		var socialCount, postCount int
		_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM social_accounts WHERE workspace_id = ?`, wks.ID).Scan(&socialCount)
		_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM posts WHERE workspace_id = ?`, wks.ID).Scan(&postCount)
		var pivotCreated, pivotUpdated string
		_ = s.db.QueryRow(r.Context(), `SELECT COALESCE(created_at,''), COALESCE(updated_at,'') FROM user_workspace WHERE user_id = ? AND workspace_id = ?`, u.ID, wks.ID).Scan(&pivotCreated, &pivotUpdated)
		out = append(out, map[string]any{
			"id": wks.ID, "account_id": wks.AccountID, "user_id": nullableString(wks.UserID), "name": wks.Name,
			"created_at": isoOrNil(wks.CreatedAt), "updated_at": isoOrNil(wks.UpdatedAt),
			"social_accounts_count": socialCount, "posts_count": postCount,
			"has_logo": false, "logo_url": nil,
			"pivot": map[string]any{
				"user_id": u.ID, "workspace_id": wks.ID,
				"created_at": isoOrNil(pivotCreated), "updated_at": isoOrNil(pivotUpdated),
			},
			"media": []any{},
		})
	}
	props := map[string]any{
		"workspaces":         out,
		"currentWorkspaceId": nullableString(u.CurrentWorkspaceID),
	}
	s.render(w, r, sessionFrom(r.Context()), u, "workspaces/Index", props)
}

func (s *Server) workspaceCreatePage(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	s.render(w, r, sessionFrom(r.Context()), u, "workspaces/Create", map[string]any{})
}

func (s *Server) workspaceStore(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	name := formValue(r, "name")
	if name == "" {
		name = "New Workspace"
	}
	id := newID()
	now := nowISO()
	_, err := s.db.Exec(r.Context(),
		`INSERT INTO workspaces (id, account_id, user_id, name, created_at, updated_at) VALUES (?,?,?,?,?,?)`,
		id, u.AccountID, u.ID, name, now, now)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	_, _ = s.db.Exec(r.Context(),
		`INSERT INTO user_workspace (user_id, workspace_id, is_admin, requires_approval, created_at, updated_at) VALUES (?,?,1,0,?,?)`,
		u.ID, id, now, now)
	_, _ = s.db.Exec(r.Context(), `UPDATE users SET current_workspace_id = ?, updated_at = ? WHERE id = ?`, id, now, u.ID)
	http.Redirect(w, r, "/schedule/calendar", http.StatusSeeOther)
}

func (s *Server) workspaceSwitch(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	id := r.PathValue("workspace")
	wks, err := s.workspaceByID(r.Context(), id)
	if err != nil || wks.AccountID != u.AccountID {
		http.NotFound(w, r)
		return
	}
	if _, _, err := s.workspaceMembership(r.Context(), u.ID, id); err != nil {
		http.NotFound(w, r)
		return
	}
	_, _ = s.db.Exec(r.Context(), `UPDATE users SET current_workspace_id = ?, updated_at = ? WHERE id = ?`, id, nowISO(), u.ID)
	http.Redirect(w, r, "/schedule/calendar", http.StatusSeeOther)
}

func (s *Server) workspaceUpdate(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	name := formValue(r, "name")
	if name != "" {
		_, _ = s.db.Exec(r.Context(), `UPDATE workspaces SET name = ?, updated_at = ? WHERE id = ?`, name, nowISO(), ws.ID)
	}
	flash(sessionFrom(r.Context()), "Workspace updated.", "success")
	redirectBack(w, r, "/settings/workspace")
}

// --- composer data ----------------------------------------------------------

func (s *Server) composerLive(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	_ = u
	composer, key := s.composerBundle(r, ws.ID)
	if r.URL.Query().Get("key") == key {
		writeJSON(w, map[string]any{})
		return
	}
	writeJSON(w, map[string]any{"composer": composer, "composerKey": key})
}

func (s *Server) composerBundle(r *http.Request, workspaceID string) (map[string]any, string) {
	accounts := map[string]any{}
	list, _ := s.socialAccounts(r.Context(), workspaceID)
	for i := range list {
		a := &list[i]
		accounts[a.ID] = map[string]any{
			"timezone":             timezoneOrUTC(a.Timezone),
			"posting_schedule":     jsonText(a.PostingSchedule),
			"has_posting_schedule": a.hasPostingSchedule(),
			"platform_config":      s.platformConfig(a),
		}
	}
	signatures := []any{}
	rows, err := s.db.Query(r.Context(),
		`SELECT id, name, content FROM workspace_signatures WHERE workspace_id = ? ORDER BY created_at DESC`, workspaceID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var id, name, content string
			if rows.Scan(&id, &name, &content) == nil {
				signatures = append(signatures, map[string]any{"id": id, "name": name, "content": content})
			}
		}
	}
	composer := map[string]any{
		"accounts":   accounts,
		"signatures": signatures,
		"labels":     s.labelsBrief(r.Context(), workspaceID),
	}
	key := "composer:" + workspaceID + ":en:" + hashToken(jsonString(composer))
	return composer, key
}

func (s *Server) platformConfig(a *SocialAccount) map[string]any {
	cfg, ok := platformConfigs[a.Platform]
	if !ok {
		cfg = platformConfigs["bluesky"]
	}
	return platformConfigMap(a.ID, a.Platform, cfg)
}

func platformConfigMap(id, platform string, cfg platformConfig) map[string]any {
	return map[string]any{
		"id":                id,
		"platform":          platform,
		"maxContentLength":  cfg.maxContentLength,
		"maxHashtags":       cfg.maxHashtags,
		"maxImages":         cfg.maxImages,
		"allowedMediaTypes": cfg.allowedMediaTypes,
		"supportsTextOnly":  cfg.supportsTextOnly,
		"requiresContent":   cfg.requiresContent,
		"publishConfig":     cfg.publishConfig,
	}
}

type platformConfig struct {
	maxContentLength  any
	maxHashtags       any
	maxImages         any
	allowedMediaTypes []any
	supportsTextOnly  bool
	requiresContent   bool
	publishConfig     []any
}

var platformConfigs = map[string]platformConfig{
	"bluesky":            {300, nil, 4, []any{"image", "video"}, true, false, []any{}},
	"x":                  {280, nil, 4, []any{"image", "video"}, true, false, []any{}},
	"instagram":          {2200, 5, 10, []any{"image", "video"}, false, false, []any{}},
	"instagram-facebook": {2200, 5, 10, []any{"image", "video"}, false, false, []any{}},
	"facebook":           {10000, nil, 10, []any{"image", "video"}, true, false, []any{}},
	"linkedin":           {3000, nil, 10, []any{"image", "video", "document"}, true, false, []any{}},
	"linkedin-page":      {3000, nil, 10, []any{"image", "video", "document"}, true, false, []any{}},
	"threads":            {500, nil, 10, []any{"image", "video"}, true, false, []any{}},
	"pinterest":          {800, nil, 5, []any{"image", "video"}, false, false, []any{}},
	"tiktok":             {2200, nil, 0, []any{"image", "video"}, false, false, []any{}},
	"youtube":            {5000, nil, 0, []any{"video"}, false, true, []any{}},
	"mastodon":           {500, nil, 4, []any{"image", "video"}, true, false, []any{}},
	"telegram":           {4096, nil, 10, []any{"image", "video"}, true, false, []any{}},
	"discord":            {2000, nil, 10, []any{"image", "video"}, true, false, []any{}},
	"google_business":    {1500, nil, 1, []any{"image"}, true, false, []any{}},
}

func (s *Server) composerAccount(w http.ResponseWriter, r *http.Request) {
	a, ws, ok := s.channelAction(w, r)
	if !ok {
		return
	}
	_ = ws
	out := map[string]any{
		"platform_config": s.platformConfig(a),
		"timezone":        timezoneOrUTC(a.Timezone),
	}
	if a.Platform == "pinterest" {
		out["boards"] = []any{}
	}
	if a.Platform == "tiktok" {
		out["creator_info"] = nil
	}
	// Taken slots are computed per selected day by the composer.
	out["taken_slots"] = []any{}
	writeJSON(w, out)
}

func (s *Server) linkPreview(w http.ResponseWriter, r *http.Request) {
	var in map[string]any
	_ = decodeJSONBody(r, &in)
	writeJSON(w, map[string]any{"url": stringField(in, "url"), "title": nil, "description": nil, "image": nil, "site_name": nil})
}

func (s *Server) aiDisabled(w http.ResponseWriter, r *http.Request) {
	writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{"message": "AI features are disabled."})
}
