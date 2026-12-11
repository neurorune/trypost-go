package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// jsonWrite reports whether the caller asked for a JSON body instead of an
// Inertia redirect. Template, feed and idea dialogs use `useHttp`, which sends
// Accept: application/json without the X-Inertia header.
func jsonWrite(r *http.Request) bool {
	return !isInertia(r) && strings.Contains(strings.ToLower(r.Header.Get("Accept")), "application/json")
}

func formOrJSONValue(r *http.Request, key string) string {
	if v := r.PostFormValue(key); v != "" {
		return v
	}
	var in map[string]any
	_ = decodeJSONBody(r, &in)
	return stringField(in, key)
}

// --- idea stages ------------------------------------------------------------

func (s *Server) ideaStageCreate(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	name := strings.TrimSpace(formOrJSONValue(r, "name"))
	if name == "" {
		if jsonWrite(r) {
			writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{"errors": map[string]string{"name": "The name field is required."}})
			return
		}
		redirectBack(w, r, "/create/ideas")
		return
	}
	var pos int
	_ = s.db.QueryRow(r.Context(), `SELECT COALESCE(MAX(sort_position),0)+1 FROM idea_stages WHERE workspace_id = ?`, ws.ID).Scan(&pos)
	now := nowISO()
	_, _ = s.db.Exec(r.Context(), `INSERT INTO idea_stages (id, workspace_id, name, sort_position, created_at, updated_at) VALUES (?,?,?,?,?,?)`,
		newID(), ws.ID, name, pos, now, now)
	if jsonWrite(r) {
		writeJSON(w, map[string]any{"ok": true})
		return
	}
	redirectBack(w, r, "/create/ideas")
}

func (s *Server) ideaStageReorder(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	var in map[string]any
	_ = decodeJSONBody(r, &in)
	ids, _ := in["stage_ids"].([]any)
	for i, raw := range ids {
		id, _ := raw.(string)
		if id == "" {
			continue
		}
		_, _ = s.db.Exec(r.Context(), `UPDATE idea_stages SET sort_position = ?, updated_at = ? WHERE id = ? AND workspace_id = ?`, i, nowISO(), id, ws.ID)
	}
	if jsonWrite(r) {
		writeJSON(w, map[string]any{"ok": true})
		return
	}
	redirectBack(w, r, "/create/ideas")
}

func (s *Server) ideaStageUpdate(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	name := strings.TrimSpace(formOrJSONValue(r, "name"))
	if name != "" {
		_, _ = s.db.Exec(r.Context(), `UPDATE idea_stages SET name = ?, updated_at = ? WHERE id = ? AND workspace_id = ?`,
			name, nowISO(), r.PathValue("ideaStage"), ws.ID)
	}
	if jsonWrite(r) {
		writeJSON(w, map[string]any{"ok": true})
		return
	}
	redirectBack(w, r, "/create/ideas")
}

func (s *Server) ideaStageDelete(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	id := r.PathValue("ideaStage")
	_, _ = s.db.Exec(r.Context(), `UPDATE ideas SET idea_stage_id = NULL, updated_at = ? WHERE idea_stage_id = ? AND workspace_id = ?`, nowISO(), id, ws.ID)
	_, _ = s.db.Exec(r.Context(), `DELETE FROM idea_stages WHERE id = ? AND workspace_id = ?`, id, ws.ID)
	if jsonWrite(r) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	redirectBack(w, r, "/create/ideas")
}

// --- ideas ------------------------------------------------------------------

func (s *Server) ideaBulkDelete(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	var in map[string]any
	_ = decodeJSONBody(r, &in)
	ids, _ := in["idea_ids"].([]any)
	for _, raw := range ids {
		id, _ := raw.(string)
		if id == "" {
			continue
		}
		_, _ = s.db.Exec(r.Context(), `DELETE FROM idea_workspace_label WHERE idea_id = ?`, id)
		_, _ = s.db.Exec(r.Context(), `DELETE FROM ideas WHERE id = ? AND workspace_id = ?`, id, ws.ID)
	}
	if jsonWrite(r) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	redirectBack(w, r, "/create/ideas")
}

func (s *Server) ideaDuplicate(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	src := r.PathValue("idea")
	var sid, title, body, media string
	var pos int
	err := s.db.QueryRow(r.Context(),
		`SELECT COALESCE(idea_stage_id,''), COALESCE(title,''), COALESCE(body,''), COALESCE(media,''), sort_position
		 FROM ideas WHERE id = ? AND workspace_id = ?`, src, ws.ID).Scan(&sid, &title, &body, &media, &pos)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	id := newID()
	now := nowISO()
	_, _ = s.db.Exec(r.Context(),
		`INSERT INTO ideas (id, workspace_id, user_id, idea_stage_id, title, body, media, sort_position, created_at, updated_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?)`,
		id, ws.ID, u.ID, strOrNil(sid), title, body, media, pos+1, now, now)
	for _, label := range s.ideaLabelIDs(r, src) {
		if lid, ok := label.(string); ok {
			_, _ = s.db.Exec(r.Context(), `INSERT INTO idea_workspace_label (idea_id, workspace_label_id) VALUES (?,?)`, id, lid)
		}
	}
	if jsonWrite(r) {
		writeJSONStatus(w, http.StatusCreated, map[string]any{"id": id})
		return
	}
	redirectBack(w, r, "/create/ideas")
}

func (s *Server) ideaMove(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	id := r.PathValue("idea")
	var in map[string]any
	_ = decodeJSONBody(r, &in)
	stageID := stringField(in, "idea_stage_id")
	if _, exists := in["idea_stage_id"]; exists {
		_, _ = s.db.Exec(r.Context(), `UPDATE ideas SET idea_stage_id = ?, updated_at = ? WHERE id = ? AND workspace_id = ?`,
			strOrNil(stageID), nowISO(), id, ws.ID)
	}
	if after := stringField(in, "after_idea_id"); after != "" {
		var afterPos int
		if err := s.db.QueryRow(r.Context(), `SELECT sort_position FROM ideas WHERE id = ? AND workspace_id = ?`, after, ws.ID).Scan(&afterPos); err == nil {
			_, _ = s.db.Exec(r.Context(), `UPDATE ideas SET sort_position = ?, updated_at = ? WHERE id = ? AND workspace_id = ?`, afterPos+1, nowISO(), id, ws.ID)
		}
	} else if ids, ok := in["idea_ids"].([]any); ok {
		for i, raw := range ids {
			other, _ := raw.(string)
			if other != "" {
				_, _ = s.db.Exec(r.Context(), `UPDATE ideas SET idea_stage_id = ?, sort_position = ?, updated_at = ? WHERE id = ? AND workspace_id = ?`,
					strOrNil(stageID), i, nowISO(), other, ws.ID)
			}
		}
	}
	if jsonWrite(r) {
		writeJSON(w, map[string]any{"ok": true})
		return
	}
	redirectBack(w, r, "/create/ideas")
}

// --- templates --------------------------------------------------------------

func (s *Server) templateResource(id, emoji, title, description, body, visibility, userID, currentUserID, createdAt string) map[string]any {
	canEdit := userID != "" && (userID == currentUserID || visibility == "team")
	return map[string]any{
		"id": id, "emoji": nullableString(emoji), "title": title, "description": nullableString(description),
		"body": body, "visibility": visibility, "author": nil, "can_edit": canEdit,
		"can_change_visibility": canEdit, "created_at": isoOrNil(createdAt),
	}
}

func (s *Server) templateCreate(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	title := strings.TrimSpace(formOrJSONValue(r, "title"))
	body := formOrJSONValue(r, "body")
	visibility := formOrJSONValue(r, "visibility")
	if visibility != "team" {
		visibility = "personal"
	}
	if title == "" || body == "" {
		if jsonWrite(r) {
			writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{"errors": map[string]string{"title": "The title field is required."}})
			return
		}
		redirectBack(w, r, "/create/templates")
		return
	}
	id := newID()
	now := nowISO()
	_, err := s.db.Exec(r.Context(),
		`INSERT INTO post_templates (id, workspace_id, user_id, visibility, emoji, title, description, body, created_at, updated_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?)`,
		id, ws.ID, u.ID, visibility, formOrJSONValue(r, "emoji"), title, formOrJSONValue(r, "description"), body, now, now)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	res := s.templateResource(id, formOrJSONValue(r, "emoji"), title, formOrJSONValue(r, "description"), body, visibility, u.ID, u.ID, now)
	if jsonWrite(r) {
		writeJSONStatus(w, http.StatusCreated, res)
		return
	}
	http.Redirect(w, r, "/create/templates?view="+visibility, http.StatusSeeOther)
}

func (s *Server) templateUpdate(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	id := r.PathValue("postTemplate")
	var ownerID, visibility, createdAt string
	if err := s.db.QueryRow(r.Context(), `SELECT COALESCE(user_id,''), visibility, COALESCE(created_at,'') FROM post_templates WHERE id = ? AND workspace_id = ?`, id, ws.ID).Scan(&ownerID, &visibility, &createdAt); err != nil {
		http.NotFound(w, r)
		return
	}
	if v := formOrJSONValue(r, "visibility"); v == "team" || v == "personal" {
		visibility = v
	}
	emoji := formOrJSONValue(r, "emoji")
	title := strings.TrimSpace(formOrJSONValue(r, "title"))
	description := formOrJSONValue(r, "description")
	body := formOrJSONValue(r, "body")
	if title == "" || body == "" {
		if jsonWrite(r) {
			writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{"errors": map[string]string{"title": "The title field is required."}})
			return
		}
		redirectBack(w, r, "/create/templates")
		return
	}
	_, _ = s.db.Exec(r.Context(),
		`UPDATE post_templates SET emoji = ?, title = ?, description = ?, body = ?, visibility = ?, updated_at = ? WHERE id = ? AND workspace_id = ?`,
		emoji, title, description, body, visibility, nowISO(), id, ws.ID)
	res := s.templateResource(id, emoji, title, description, body, visibility, ownerID, u.ID, createdAt)
	if jsonWrite(r) {
		writeJSON(w, res)
		return
	}
	http.Redirect(w, r, "/create/templates?view="+visibility, http.StatusSeeOther)
	_ = u
}

func (s *Server) templateDelete(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	_, _ = s.db.Exec(r.Context(), `DELETE FROM post_templates WHERE id = ? AND workspace_id = ?`, r.PathValue("postTemplate"), ws.ID)
	if jsonWrite(r) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	redirectBack(w, r, "/create/templates")
}

func (s *Server) templateDuplicate(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	src := r.PathValue("postTemplate")
	var emoji, title, description, body, visibility string
	if err := s.db.QueryRow(r.Context(),
		`SELECT COALESCE(emoji,''), title, COALESCE(description,''), body, visibility
		 FROM post_templates WHERE id = ? AND workspace_id = ?`, src, ws.ID).Scan(&emoji, &title, &description, &body, &visibility); err != nil {
		http.NotFound(w, r)
		return
	}
	if v := formOrJSONValue(r, "visibility"); v == "team" || v == "personal" {
		visibility = v
	}
	id := newID()
	now := nowISO()
	_, _ = s.db.Exec(r.Context(),
		`INSERT INTO post_templates (id, workspace_id, user_id, visibility, emoji, title, description, body, created_at, updated_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?)`,
		id, ws.ID, u.ID, visibility, emoji, title, description, body, now, now)
	if jsonWrite(r) {
		writeJSONStatus(w, http.StatusCreated, s.templateResource(id, emoji, title, description, body, visibility, u.ID, u.ID, now))
		return
	}
	http.Redirect(w, r, "/create/templates?view="+visibility, http.StatusSeeOther)
}

func (s *Server) templateLibraryDuplicate(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	key := r.PathValue("key")
	lib := s.templateByKey(key)
	if lib == nil {
		http.NotFound(w, r)
		return
	}
	visibility := formOrJSONValue(r, "visibility")
	if visibility != "team" {
		visibility = "personal"
	}
	emoji := firstNonEmpty(stringField(lib, "emoji"), "📝")
	title := firstNonEmpty(stringField(lib, "title"), "Template")
	description := stringField(lib, "description")
	body := stringField(lib, "body")
	id := newID()
	now := nowISO()
	_, _ = s.db.Exec(r.Context(),
		`INSERT INTO post_templates (id, workspace_id, user_id, visibility, emoji, title, description, body, created_at, updated_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?)`,
		id, ws.ID, u.ID, visibility, emoji, title, description, body, now, now)
	if jsonWrite(r) {
		writeJSONStatus(w, http.StatusCreated, s.templateResource(id, emoji, title, description, body, visibility, u.ID, u.ID, now))
		return
	}
	http.Redirect(w, r, "/create/templates?view="+visibility, http.StatusSeeOther)
}

func (s *Server) templateByKey(key string) map[string]any {
	lib, _ := s.static["templateLibrary"].(map[string]any)
	if lib == nil {
		return nil
	}
	library, _ := lib["library"].(map[string]any)
	if library == nil {
		return nil
	}
	for _, listKey := range []string{"featured", "rows"} {
		list, _ := library[listKey].([]any)
		for _, raw := range list {
			row, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			if tpls, ok := row["templates"].([]any); ok {
				for _, t := range tpls {
					if m, ok := t.(map[string]any); ok && stringField(m, "key") == key {
						return m
					}
				}
				continue
			}
			if stringField(row, "key") == key {
				return row
			}
		}
	}
	return nil
}

func (s *Server) templatePicker(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	search := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("search")))
	lib := []any{}
	library, _ := s.static["templateLibrary"].(map[string]any)
	if library != nil {
		if l, ok := library["library"].(map[string]any); ok {
			for _, listKey := range []string{"featured", "rows"} {
				list, _ := l[listKey].([]any)
				for _, raw := range list {
					row, ok := raw.(map[string]any)
					if !ok {
						continue
					}
					if tpls, ok := row["templates"].([]any); ok {
						lib = append(lib, tpls...)
					} else if _, ok := row["key"]; ok {
						lib = append(lib, row)
					}
				}
			}
		}
	}
	team := []any{}
	personal := []any{}
	rows, err := s.db.Query(r.Context(),
		`SELECT id, COALESCE(emoji,''), title, COALESCE(description,''), body, visibility,
		        COALESCE(user_id,''), COALESCE(created_at,'')
		 FROM post_templates WHERE workspace_id = ? ORDER BY created_at DESC`, ws.ID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var id, emoji, title, description, body, visibility, userID, created string
			if rows.Scan(&id, &emoji, &title, &description, &body, &visibility, &userID, &created) != nil {
				continue
			}
			if visibility == "personal" && userID != u.ID {
				continue
			}
			if search != "" && !strings.Contains(strings.ToLower(title), search) && !strings.Contains(strings.ToLower(body), search) {
				continue
			}
			res := s.templateResource(id, emoji, title, description, body, visibility, userID, u.ID, created)
			if visibility == "team" {
				team = append(team, res)
			} else {
				personal = append(personal, res)
			}
		}
	}
	if search != "" {
		filtered := []any{}
		for _, raw := range lib {
			m, _ := raw.(map[string]any)
			if m == nil {
				continue
			}
			if strings.Contains(strings.ToLower(stringField(m, "title")), search) || strings.Contains(strings.ToLower(stringField(m, "body")), search) {
				filtered = append(filtered, m)
			}
		}
		lib = filtered
	}
	writeJSON(w, map[string]any{
		"library":  lib,
		"team":     team,
		"personal": personal,
		"has_more": map[string]any{"library": false, "team": false, "personal": false},
	})
}

// templatePage builds the discover/team/personal props for create/Templates.
func (s *Server) templatePage(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	lib, _ := s.static["templateLibrary"].(map[string]any)
	library := map[string]any{"featured": []any{}, "rows": []any{}}
	facets := map[string]any{}
	if lib != nil {
		if v, ok := lib["library"]; ok {
			library = v.(map[string]any)
		}
		if v, ok := lib["facets"]; ok {
			facets = v.(map[string]any)
		}
	}
	view := r.URL.Query().Get("view")
	if view != "team" && view != "personal" {
		view = "discover"
	}
	var team, personal int
	_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM post_templates WHERE workspace_id = ? AND visibility = 'team'`, ws.ID).Scan(&team)
	_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM post_templates WHERE user_id = ? AND visibility = 'personal'`, u.ID).Scan(&personal)
	filters := map[string]any{
		"search":    nullableString(r.URL.Query().Get("search")),
		"types":     queryIDs(r, "types"),
		"audiences": queryIDs(r, "audiences"),
		"formats":   queryIDs(r, "formats"),
		"goals":     queryIDs(r, "goals"),
	}
	props := map[string]any{
		"view":    view,
		"counts":  map[string]any{"discover": templateCount(library), "team": team, "personal": personal},
		"filters": filters,
		"facets":  facets,
	}
	opts := renderOptions{Match: []string{"data.id"}}
	search := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("search")))
	types := queryIDs(r, "types")
	audiences := queryIDs(r, "audiences")
	formats := queryIDs(r, "formats")
	goals := queryIDs(r, "goals")
	activeFilters := search != "" || len(types) > 0 || len(audiences) > 0 || len(formats) > 0 || len(goals) > 0
	if view == "discover" {
		if activeFilters {
			props["library"] = map[string]any{"results": filterLibraryTemplates(library, search, types, audiences, formats, goals)}
		} else {
			props["library"] = library
		}
		props["templates"] = nil
	} else {
		search := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("search")))
		rows, err := s.db.Query(r.Context(),
			`SELECT id, COALESCE(emoji,''), title, COALESCE(description,''), body, visibility,
			        COALESCE(user_id,''), COALESCE(created_at,'')
			 FROM post_templates WHERE workspace_id = ? AND visibility = ? ORDER BY created_at DESC`, ws.ID, view)
		data := []any{}
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var id, emoji, title, description, body, visibility, userID, created string
				if rows.Scan(&id, &emoji, &title, &description, &body, &visibility, &userID, &created) != nil {
					continue
				}
				if view == "personal" && userID != u.ID {
					continue
				}
				if search != "" && !strings.Contains(strings.ToLower(title), search) && !strings.Contains(strings.ToLower(body), search) {
					continue
				}
				data = append(data, s.templateResource(id, emoji, title, description, body, visibility, userID, u.ID, created))
			}
		}
		page := queryInt(r, "page", 1)
		props["templates"] = scrollPage(s.baseURL(r), page, 25, len(data), pageSlice(data, page, 25), "page")
		opts = renderOptions{
			Merge:  []string{"templates.data"},
			Scroll: map[string]any{"templates": scrollPagination("page", page, lastPage(len(data), 25))},
			Match:  []string{"data.id"},
		}
	}
	s.renderWith(w, r, sessionFrom(r.Context()), u, "create/Templates", props, opts)
}

func filterLibraryTemplates(library map[string]any, search string, types, audiences, formats, goals []string) []any {
	all := []any{}
	for _, listKey := range []string{"featured", "rows"} {
		list, _ := library[listKey].([]any)
		for _, raw := range list {
			row, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			if tpls, ok := row["templates"].([]any); ok {
				all = append(all, tpls...)
			} else if _, ok := row["key"]; ok {
				all = append(all, row)
			}
		}
	}
	out := []any{}
	for _, raw := range all {
		tpl, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(stringField(tpl, "title")), search) && !strings.Contains(strings.ToLower(stringField(tpl, "body")), search) {
			continue
		}
		if len(types) > 0 && !containsString(types, stringField(tpl, "type")) {
			continue
		}
		if len(formats) > 0 && !containsString(formats, stringField(tpl, "format")) {
			continue
		}
		if len(goals) > 0 && !containsString(goals, stringField(tpl, "goal")) {
			continue
		}
		if len(audiences) > 0 {
			found := false
			if list, ok := tpl["audiences"].([]any); ok {
				for _, a := range list {
					if s, ok := a.(string); ok && containsString(audiences, s) {
						found = true
						break
					}
				}
			}
			if !found {
				continue
			}
		}
		out = append(out, tpl)
	}
	return out
}

// --- feeds ------------------------------------------------------------------

func (s *Server) feedStore(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	raw := strings.TrimSpace(formOrJSONValue(r, "url"))
	if raw == "" {
		if jsonWrite(r) {
			writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{"errors": map[string]string{"url": "The url field is required."}})
			return
		}
		redirectBack(w, r, "/create/feeds")
		return
	}
	if _, err := url.ParseRequestURI(raw); err != nil {
		if jsonWrite(r) {
			writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{"errors": map[string]string{"url": "The url must be a valid URL."}})
			return
		}
		redirectBack(w, r, "/create/feeds")
		return
	}
	var count int
	_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM rss_feeds WHERE workspace_id = ?`, ws.ID).Scan(&count)
	if count >= 50 {
		if jsonWrite(r) {
			writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{"errors": map[string]string{"url": "You have reached the maximum number of feeds."}})
			return
		}
		flash(sessionFrom(r.Context()), "You have reached the maximum number of feeds.", "danger")
		redirectBack(w, r, "/create/feeds")
		return
	}
	feed := fetchRemoteFeed(r.Context(), raw)
	id := newID()
	now := nowISO()
	collection := formOrJSONValue(r, "rss_feed_collection_id")
	_, err := s.db.Exec(r.Context(),
		`INSERT INTO rss_feeds (id, workspace_id, rss_feed_collection_id, url, url_hash, format, title, site_url, icon_url,
		        last_fetched_at, last_succeeded_at, consecutive_failures, created_at, updated_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,0,?,?)`,
		id, ws.ID, strOrNil(collection), raw, hashToken(raw), feed.Format, firstNonEmpty(feed.Title, raw),
		strOrNil(feed.SiteURL), strOrNil(feed.IconURL), now, now, now, now)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	s.storeFeedItems(r.Context(), id, feed.Items)
	_ = u
	if jsonWrite(r) {
		writeJSONStatus(w, http.StatusCreated, map[string]any{"id": id})
		return
	}
	redirectBack(w, r, "/create/feeds")
}

func (s *Server) feedUpdate(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	id := r.PathValue("rssFeed")
	sets, args := []string{}, []any{}
	if _, exists := r.PostForm["custom_title"]; exists {
		sets = append(sets, "custom_title = ?")
		args = append(args, strOrNil(strings.TrimSpace(r.PostFormValue("custom_title"))))
	} else if v := formOrJSONValue(r, "custom_title"); v != "" {
		sets = append(sets, "custom_title = ?")
		args = append(args, v)
	}
	if _, exists := r.PostForm["rss_feed_collection_id"]; exists {
		sets = append(sets, "rss_feed_collection_id = ?")
		args = append(args, strOrNil(r.PostFormValue("rss_feed_collection_id")))
	} else if v := formOrJSONValue(r, "rss_feed_collection_id"); v != "" {
		sets = append(sets, "rss_feed_collection_id = ?")
		args = append(args, v)
	}
	if len(sets) > 0 {
		sets = append(sets, "updated_at = ?")
		args = append(args, nowISO(), id, ws.ID)
		_, _ = s.db.Exec(r.Context(), `UPDATE rss_feeds SET `+strings.Join(sets, ", ")+` WHERE id = ? AND workspace_id = ?`, args...)
	}
	if jsonWrite(r) {
		writeJSON(w, map[string]any{"ok": true})
		return
	}
	redirectBack(w, r, "/create/feeds")
}

func (s *Server) feedDelete(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	id := r.PathValue("rssFeed")
	var exists int
	_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM rss_feeds WHERE id = ? AND workspace_id = ?`, id, ws.ID).Scan(&exists)
	if exists == 0 {
		http.NotFound(w, r)
		return
	}
	_, _ = s.db.Exec(r.Context(), `DELETE FROM rss_feed_items WHERE rss_feed_id = ?`, id)
	_, _ = s.db.Exec(r.Context(), `DELETE FROM rss_feeds WHERE id = ? AND workspace_id = ?`, id, ws.ID)
	if jsonWrite(r) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	http.Redirect(w, r, "/create/feeds", http.StatusSeeOther)
}

func (s *Server) feedRefresh(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	rows, err := s.db.Query(r.Context(), `SELECT id, url FROM rss_feeds WHERE workspace_id = ?`, ws.ID)
	if err == nil {
		type pair struct{ id, url string }
		list := []pair{}
		for rows.Next() {
			var p pair
			if rows.Scan(&p.id, &p.url) == nil {
				list = append(list, p)
			}
		}
		rows.Close()
		for _, p := range list {
			feed := fetchRemoteFeed(r.Context(), p.url)
			if feed.Title != "" {
				_, _ = s.db.Exec(r.Context(), `UPDATE rss_feeds SET title = ?, site_url = ?, icon_url = ?, last_fetched_at = ?, last_succeeded_at = ?, consecutive_failures = 0, updated_at = ? WHERE id = ?`,
					feed.Title, strOrNil(feed.SiteURL), strOrNil(feed.IconURL), nowISO(), nowISO(), nowISO(), p.id)
			}
			s.storeFeedItems(r.Context(), p.id, feed.Items)
		}
	}
	if jsonWrite(r) {
		writeJSON(w, map[string]any{"ok": true})
		return
	}
	redirectBack(w, r, "/create/feeds")
}

func (s *Server) feedCollectionStore(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	name := strings.TrimSpace(formOrJSONValue(r, "name"))
	if name == "" {
		if jsonWrite(r) {
			writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{"errors": map[string]string{"name": "The name field is required."}})
			return
		}
		redirectBack(w, r, "/create/feeds")
		return
	}
	var pos int
	_ = s.db.QueryRow(r.Context(), `SELECT COALESCE(MAX(sort_position),0)+1 FROM rss_feed_collections WHERE workspace_id = ?`, ws.ID).Scan(&pos)
	now := nowISO()
	_, _ = s.db.Exec(r.Context(), `INSERT INTO rss_feed_collections (id, workspace_id, name, sort_position, created_at, updated_at) VALUES (?,?,?,?,?,?)`,
		newID(), ws.ID, name, pos, now, now)
	redirectBack(w, r, "/create/feeds")
}

func (s *Server) feedCollectionUpdate(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	name := strings.TrimSpace(formOrJSONValue(r, "name"))
	if name != "" {
		_, _ = s.db.Exec(r.Context(), `UPDATE rss_feed_collections SET name = ?, updated_at = ? WHERE id = ? AND workspace_id = ?`,
			name, nowISO(), r.PathValue("rssFeedCollection"), ws.ID)
	}
	if jsonWrite(r) {
		writeJSON(w, map[string]any{"ok": true})
		return
	}
	redirectBack(w, r, "/create/feeds")
}

func (s *Server) feedCollectionDelete(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	id := r.PathValue("rssFeedCollection")
	_, _ = s.db.Exec(r.Context(), `UPDATE rss_feeds SET rss_feed_collection_id = NULL WHERE rss_feed_collection_id = ?`, id)
	_, _ = s.db.Exec(r.Context(), `DELETE FROM rss_feed_collections WHERE id = ? AND workspace_id = ?`, id, ws.ID)
	if jsonWrite(r) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	http.Redirect(w, r, "/create/feeds", http.StatusSeeOther)
}

func (s *Server) feedItemIdea(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	id := r.PathValue("rssFeedItem")
	var title, excerpt, itemURL string
	err := s.db.QueryRow(r.Context(),
		`SELECT i.title, COALESCE(i.excerpt,''), COALESCE(i.url,'')
		 FROM rss_feed_items i JOIN rss_feeds f ON f.id = i.rss_feed_id
		 WHERE i.id = ? AND f.workspace_id = ?`, id, ws.ID).Scan(&title, &excerpt, &itemURL)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	body := excerpt
	if itemURL != "" {
		body = strings.TrimSpace(body + "\n\n" + itemURL)
	}
	now := nowISO()
	_, _ = s.db.Exec(r.Context(),
		`INSERT INTO ideas (id, workspace_id, user_id, title, body, media, sort_position, created_at, updated_at)
		 VALUES (?,?,?,?,?,?,0,?,?)`,
		newID(), ws.ID, u.ID, title, body, "[]", now, now)
	if jsonWrite(r) {
		writeJSONStatus(w, http.StatusCreated, map[string]any{"ok": true})
		return
	}
	redirectBack(w, r, "/create/feeds")
}

func (s *Server) feedItemImportImage(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	id := r.PathValue("rssFeedItem")
	var imageURL string
	err := s.db.QueryRow(r.Context(),
		`SELECT COALESCE(i.image_url,'') FROM rss_feed_items i JOIN rss_feeds f ON f.id = i.rss_feed_id
		 WHERE i.id = ? AND f.workspace_id = ?`, id, ws.ID).Scan(&imageURL)
	if err != nil || imageURL == "" {
		writeJSON(w, map[string]any{"data": nil})
		return
	}
	media, reason := s.downloadRemoteMedia(r, ws.ID, imageURL)
	if media == nil {
		writeJSON(w, map[string]any{"data": nil})
		_ = reason
		return
	}
	writeJSON(w, map[string]any{"data": s.mediaJSON(media)})
}

func (s *Server) storeFeedItems(ctx context.Context, feedID string, items []remoteFeedItem) {
	for _, it := range items {
		if it.GUID == "" || it.Title == "" {
			continue
		}
		now := nowISO()
		var exists int
		_ = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM rss_feed_items WHERE rss_feed_id = ? AND guid_hash = ?`, feedID, hashToken(it.GUID)).Scan(&exists)
		if exists > 0 {
			continue
		}
		published := it.Published
		if published == "" {
			published = now
		}
		_, _ = s.db.Exec(ctx,
			`INSERT INTO rss_feed_items (id, rss_feed_id, guid_hash, title, url, excerpt, image_url, author, published_at, created_at, updated_at)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
			newID(), feedID, hashToken(it.GUID), it.Title, strOrNil(it.URL), strOrNil(it.Excerpt), strOrNil(it.ImageURL), strOrNil(it.Author), published, now, now)
	}
}

type remoteFeed struct {
	Title, SiteURL, IconURL, Format string
	Items                           []remoteFeedItem
}

type remoteFeedItem struct {
	GUID, Title, URL, Excerpt, ImageURL, Author, Published string
}

type rssDocument struct {
	Channel struct {
		Title string `xml:"title"`
		Link  string `xml:"link"`
		Items []struct {
			GUID        string `xml:"guid"`
			Title       string `xml:"title"`
			Link        string `xml:"link"`
			Description string `xml:"description"`
			Author      string `xml:"author"`
			PubDate     string `xml:"pubDate"`
			Enclosure   struct {
				URL  string `xml:"url"`
				Type string `xml:"type"`
			} `xml:"enclosure"`
		} `xml:"item"`
	} `xml:"channel"`
}

type atomDocument struct {
	Title string `xml:"title"`
	Links []struct {
		Href string `xml:"href,attr"`
		Rel  string `xml:"rel,attr"`
	} `xml:"link"`
	Entries []struct {
		ID    string `xml:"id"`
		Title string `xml:"title"`
		Link  struct {
			Href string `xml:"href,attr"`
		} `xml:"link"`
		Summary   string `xml:"summary"`
		Content   string `xml:"content"`
		Published string `xml:"published"`
		Updated   string `xml:"updated"`
		Author    struct {
			Name string `xml:"name"`
		} `xml:"author"`
	} `xml:"entry"`
}

func fetchRemoteFeed(ctx context.Context, rawURL string) remoteFeed {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return remoteFeed{}
	}
	req.Header.Set("User-Agent", "TryPost/1.0 (+https://trypost.it)")
	client := &http.Client{Timeout: 15 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return remoteFeed{}
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		return remoteFeed{}
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return remoteFeed{}
	}
	var rss rssDocument
	if xml.Unmarshal(body, &rss) == nil && (len(rss.Channel.Items) > 0 || rss.Channel.Title != "") {
		out := remoteFeed{Title: strings.TrimSpace(rss.Channel.Title), SiteURL: rss.Channel.Link, Format: "rss"}
		for _, it := range rss.Channel.Items {
			if len(out.Items) >= 50 {
				break
			}
			guid := it.GUID
			if guid == "" {
				guid = it.Link
			}
			out.Items = append(out.Items, remoteFeedItem{
				GUID: guid, Title: strings.TrimSpace(it.Title), URL: it.Link,
				Excerpt: stripHTML(it.Description), ImageURL: it.Enclosure.URL,
				Author: strings.TrimSpace(it.Author), Published: rssTime(it.PubDate),
			})
		}
		return out
	}
	var atom atomDocument
	if xml.Unmarshal(body, &atom) == nil && (len(atom.Entries) > 0 || atom.Title != "") {
		out := remoteFeed{Title: strings.TrimSpace(atom.Title), Format: "atom"}
		for _, l := range atom.Links {
			if l.Rel == "alternate" || l.Rel == "" {
				out.SiteURL = l.Href
				break
			}
		}
		for _, e := range atom.Entries {
			if len(out.Items) >= 50 {
				break
			}
			summary := e.Summary
			if summary == "" {
				summary = e.Content
			}
			out.Items = append(out.Items, remoteFeedItem{
				GUID: firstNonEmpty(e.ID, e.Link.Href), Title: strings.TrimSpace(e.Title), URL: e.Link.Href,
				Excerpt: stripHTML(summary), Author: e.Author.Name,
				Published: rssTime(firstNonEmpty(e.Published, e.Updated)),
			})
		}
		return out
	}
	return remoteFeed{}
}

func rssTime(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	for _, layout := range []string{time.RFC1123Z, time.RFC1123, time.RFC822Z, time.RFC822, time.RFC3339} {
		if t, err := time.Parse(layout, raw); err == nil {
			return iso(t)
		}
	}
	return ""
}

func stripHTML(raw string) string {
	out := make([]rune, 0, len(raw))
	inTag := false
	for _, r := range raw {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			out = append(out, r)
		}
	}
	text := strings.Join(strings.Fields(string(out)), " ")
	if len([]rune(text)) > 500 {
		text = string([]rune(text)[:500])
	}
	return text
}

func (s *Server) feedScope(r *http.Request, ws *Workspace) map[string]any {
	if id := r.URL.Query().Get("feed"); id != "" {
		var feedID, display, feedURL, site, icon, collection, lastOK, lastErr string
		var failures int
		if err := s.db.QueryRow(r.Context(),
			`SELECT id, COALESCE(custom_title, title), url, COALESCE(site_url,''), COALESCE(icon_url,''),
			        COALESCE(rss_feed_collection_id,''), COALESCE(last_succeeded_at,''), COALESCE(last_error,''), consecutive_failures
			 FROM rss_feeds WHERE id = ? AND workspace_id = ?`, id, ws.ID).
			Scan(&feedID, &display, &feedURL, &site, &icon, &collection, &lastOK, &lastErr, &failures); err == nil {
			return map[string]any{"kind": "feed", "feed": map[string]any{
				"id": feedID, "display_title": display, "url": feedURL,
				"site_url": nullableString(site), "icon_url": nullableString(icon),
				"rss_feed_collection_id": nullableString(collection),
				"last_succeeded_at":      isoOrNil(lastOK), "last_error": nullableString(lastErr),
				"consecutive_failures": failures,
			}}
		}
	}
	if id := r.URL.Query().Get("collection"); id != "" {
		var name string
		var count int
		if err := s.db.QueryRow(r.Context(), `SELECT name FROM rss_feed_collections WHERE id = ? AND workspace_id = ?`, id, ws.ID).Scan(&name); err == nil {
			_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM rss_feeds WHERE rss_feed_collection_id = ?`, id).Scan(&count)
			return map[string]any{"kind": "collection", "collection": map[string]any{"id": id, "name": name, "feeds_count": count}}
		}
	}
	return map[string]any{"kind": "all"}
}

// --- repurposes -------------------------------------------------------------

func (s *Server) repurposeCreate(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	sourceID := formOrJSONValue(r, "source_social_account_id")
	if sourceID == "" {
		if jsonWrite(r) {
			writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{"errors": map[string]string{"source_social_account_id": "The source social account id field is required."}})
			return
		}
		redirectBack(w, r, "/repurposes")
		return
	}
	accounts, _ := s.socialAccounts(r.Context(), ws.ID)
	destinations := []any{}
	format := "reel"
	for i := range accounts {
		a := &accounts[i]
		if a.ID == sourceID {
			if strings.Contains(a.Platform, "instagram") {
				format = "reel"
			} else if strings.Contains(a.Platform, "tiktok") {
				format = "video"
			} else if strings.Contains(a.Platform, "youtube") {
				format = "short"
			}
			continue
		}
		destinations = append(destinations, map[string]any{
			"social_account_id": a.ID, "publish_mode": "publish", "content_type": nil,
		})
	}
	now := nowISO()
	id := newID()
	destJSON, _ := json.Marshal(destinations)
	_, err := s.db.Exec(r.Context(),
		`INSERT INTO repurposes (id, workspace_id, user_id, source_social_account_id, source_format, publish_mode,
		        destinations, status, activated_at, created_at, updated_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
		id, ws.ID, u.ID, sourceID, format, "publish", string(destJSON), "active", now, now, now)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/repurposes/"+id, http.StatusSeeOther)
}

func (s *Server) repurposeUpdate(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	id := r.PathValue("repurpose")
	sets, args := []string{}, []any{}
	for _, field := range []string{"source_format", "publish_mode"} {
		if v := formOrJSONValue(r, field); v != "" {
			sets = append(sets, field+" = ?")
			args = append(args, v)
		}
	}
	if v := formOrJSONValue(r, "source_social_account_id"); v != "" {
		sets = append(sets, "source_social_account_id = ?")
		args = append(args, v)
	}
	if len(sets) > 0 {
		sets = append(sets, "updated_at = ?")
		args = append(args, nowISO(), id, ws.ID)
		_, _ = s.db.Exec(r.Context(), `UPDATE repurposes SET `+strings.Join(sets, ", ")+` WHERE id = ? AND workspace_id = ?`, args...)
	}
	redirectBack(w, r, "/repurposes/"+id)
}

func (s *Server) repurposeStatus(w http.ResponseWriter, r *http.Request, status, reason string) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	id := r.PathValue("repurpose")
	_, _ = s.db.Exec(r.Context(), `UPDATE repurposes SET status = ?, paused_reason = ?, updated_at = ? WHERE id = ? AND workspace_id = ?`,
		status, strOrNil(reason), nowISO(), id, ws.ID)
	redirectBack(w, r, "/repurposes/"+id)
}

func (s *Server) repurposeActivate(w http.ResponseWriter, r *http.Request) {
	s.repurposeStatus(w, r, "active", "")
}

func (s *Server) repurposePause(w http.ResponseWriter, r *http.Request) {
	s.repurposeStatus(w, r, "paused", "manual")
}

func (s *Server) repurposeResume(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	_, _ = s.db.Exec(r.Context(), `UPDATE repurposes SET status = 'active', paused_reason = NULL, updated_at = ? WHERE id = ? AND workspace_id = ?`,
		nowISO(), r.PathValue("repurpose"), ws.ID)
	redirectBack(w, r, "/repurposes/"+r.PathValue("repurpose"))
}

func (s *Server) repurposeDisable(w http.ResponseWriter, r *http.Request) {
	s.repurposeStatus(w, r, "disabled", "")
}

func (s *Server) repurposeDelete(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	id := r.PathValue("repurpose")
	_, _ = s.db.Exec(r.Context(), `DELETE FROM repurpose_items WHERE repurpose_id = ?`, id)
	_, _ = s.db.Exec(r.Context(), `DELETE FROM repurposes WHERE id = ? AND workspace_id = ?`, id, ws.ID)
	http.Redirect(w, r, "/repurposes", http.StatusSeeOther)
}

// --- workspaces -------------------------------------------------------------

func (s *Server) workspaceCreationCheck(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"ok": true})
}

func (s *Server) workspaceDestroy(w http.ResponseWriter, r *http.Request) {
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
	var total int
	_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM workspaces WHERE account_id = ?`, u.AccountID).Scan(&total)
	if total <= 1 {
		flash(sessionFrom(r.Context()), "You cannot delete your only workspace.", "danger")
		redirectBack(w, r, "/workspaces")
		return
	}
	_, _ = s.db.Exec(r.Context(), `DELETE FROM user_workspace WHERE workspace_id = ?`, id)
	_, _ = s.db.Exec(r.Context(), `DELETE FROM workspaces WHERE id = ?`, id)
	if u.CurrentWorkspaceID == id {
		var next string
		_ = s.db.QueryRow(r.Context(), `SELECT id FROM workspaces WHERE account_id = ? ORDER BY created_at LIMIT 1`, u.AccountID).Scan(&next)
		_, _ = s.db.Exec(r.Context(), `UPDATE users SET current_workspace_id = ? WHERE id = ?`, next, u.ID)
	}
	http.Redirect(w, r, "/workspaces", http.StatusSeeOther)
}

var _ = errors.New
var _ = sql.ErrNoRows
