package app

import (
	"encoding/json"
	"net/http"
	"strings"
)

// --- ideas ------------------------------------------------------------------

func (s *Server) ideasPage(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	view := "board"
	if r.URL.Query().Get("view") == "gallery" {
		view = "gallery"
	}
	filters := map[string]any{
		"stages":     queryIDs(r, "stages"),
		"labels":     queryIDs(r, "labels"),
		"untagged":   queryBool(r, "untagged"),
		"unassigned": queryBool(r, "unassigned"),
	}
	labelIDs := queryIDs(r, "labels")
	untagged := queryBool(r, "untagged")
	stageFilter := queryIDs(r, "stages")

	// stages with filtered counts
	rows, err := s.db.Query(r.Context(),
		`SELECT id, name, sort_position FROM idea_stages WHERE workspace_id = ? ORDER BY sort_position, name`, ws.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	type stage struct {
		ID, Name string
	}
	stages := []stage{}
	for rows.Next() {
		var st stage
		var pos int
		if rows.Scan(&st.ID, &st.Name, &pos) == nil {
			stages = append(stages, st)
		}
	}
	rows.Close()

	stageProps := []any{}
	for _, st := range stages {
		var count int
		where, args := ideaFilterSQL(ws.ID, st.ID, labelIDs, untagged)
		_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM ideas i WHERE `+where, args...).Scan(&count)
		stageProps = append(stageProps, map[string]any{"id": st.ID, "name": st.Name, "ideas_count": count})
	}
	var unassigned int
	where, args := ideaFilterSQL(ws.ID, "", labelIDs, untagged)
	_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM ideas i WHERE `+where, args...).Scan(&unassigned)
	var hasData int
	_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM ideas WHERE workspace_id = ?`, ws.ID).Scan(&hasData)

	props := map[string]any{
		"view":             view,
		"stages":           stageProps,
		"unassigned_count": unassigned,
		"hasData":          hasData > 0,
		"labels":           s.labelsBrief(r.Context(), ws.ID),
		"filters":          filters,
		"editor":           s.ideaEditor(r, ws.ID),
	}

	if view == "gallery" {
		page := queryInt(r, "page", 1)
		items, total := s.ideaCards(r, ws.ID, "", labelIDs, untagged, stageFilter, "page", page)
		props["ideas"] = scrollPage(s.baseURL(r), page, 25, total, items, "page")
		s.renderWith(w, r, sessionFrom(r.Context()), u, "create/Ideas", props, renderOptions{
			Merge:  []string{"ideas.data"},
			Scroll: map[string]any{"ideas": scrollPagination("page", page, lastPage(total, 25))},
			Match:  []string{"data.id"},
		})
		return
	}

	columns := map[string]any{}
	merge := []string{}
	scroll := map[string]any{}
	keys := []string{"unassigned"}
	for _, st := range stages {
		keys = append(keys, st.ID)
	}
	for _, key := range keys {
		stageID := key
		if key == "unassigned" {
			stageID = ""
		}
		pageName := "page_" + key
		page := queryInt(r, pageName, 1)
		items, total := s.ideaCards(r, ws.ID, stageID, labelIDs, untagged, stageFilter, pageName, page)
		columns[key] = scrollPage(s.baseURL(r), page, 10, total, items, pageName)
		merge = append(merge, "columns."+key+".data")
		scroll["columns."+key] = scrollPagination(pageName, page, lastPage(total, 10))
	}
	props["columns"] = columns
	s.renderWith(w, r, sessionFrom(r.Context()), u, "create/Ideas", props, renderOptions{
		Merge:  merge,
		Scroll: scroll,
		Match:  []string{"data.id"},
	})
}

func lastPage(total, perPage int) int {
	if total <= 0 {
		return 1
	}
	return (total + perPage - 1) / perPage
}

func ideaFilterSQL(workspaceID, stageID string, labelIDs []string, untagged bool) (string, []any) {
	parts := []string{"i.workspace_id = ?"}
	args := []any{workspaceID}
	if stageID == "" {
		parts = append(parts, "i.idea_stage_id IS NULL")
	} else {
		parts = append(parts, "i.idea_stage_id = ?")
		args = append(args, stageID)
	}
	if len(labelIDs) > 0 {
		ph := make([]string, len(labelIDs))
		for i, id := range labelIDs {
			ph[i] = "?"
			args = append(args, id)
		}
		parts = append(parts, "EXISTS (SELECT 1 FROM idea_workspace_label il WHERE il.idea_id = i.id AND il.workspace_label_id IN ("+strings.Join(ph, ",")+"))")
	}
	if untagged {
		parts = append(parts, "NOT EXISTS (SELECT 1 FROM idea_workspace_label il2 WHERE il2.idea_id = i.id)")
	}
	return strings.Join(parts, " AND "), args
}

func (s *Server) ideaCards(r *http.Request, workspaceID, stageID string, labelIDs []string, untagged bool, stageFilter []string, pageName string, page int) ([]any, int) {
	if len(stageFilter) > 0 && stageID != "" && !containsString(stageFilter, stageID) {
		return []any{}, 0
	}
	where, args := ideaFilterSQL(workspaceID, stageID, labelIDs, untagged)
	var total int
	_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM ideas i WHERE `+where, args...).Scan(&total)
	q := `SELECT i.id, COALESCE(i.idea_stage_id,''), COALESCE(i.title,''), COALESCE(i.body,''), COALESCE(i.media,''),
	             i.sort_position
	      FROM ideas i WHERE ` + where + ` ORDER BY i.sort_position, i.created_at DESC`
	if page > 0 {
		q += " LIMIT 10 OFFSET " + itoa((page-1)*10)
	}
	rows, err := s.db.Query(r.Context(), q, args...)
	if err != nil {
		return []any{}, total
	}
	defer rows.Close()
	out := []any{}
	for rows.Next() {
		var id, sid, title, body, media string
		var pos int
		if rows.Scan(&id, &sid, &title, &body, &media, &pos) != nil {
			continue
		}
		excerpt := body
		if len([]rune(excerpt)) > 300 {
			excerpt = string([]rune(excerpt)[:300])
		}
		var mediaList []any
		_ = json.Unmarshal([]byte(media), &mediaList)
		var cover any
		if len(mediaList) > 0 {
			cover = mediaList[0]
		}
		out = append(out, map[string]any{
			"id":            id,
			"idea_stage_id": nullableString(sid),
			"title":         nullableString(title),
			"excerpt":       excerpt,
			"cover":         cover,
			"label_ids":     s.ideaLabelIDs(r, id),
		})
	}
	return out, total
}

func (s *Server) ideaLabelIDs(r *http.Request, ideaID string) []any {
	rows, err := s.db.Query(r.Context(), `SELECT workspace_label_id FROM idea_workspace_label WHERE idea_id = ?`, ideaID)
	if err != nil {
		return []any{}
	}
	defer rows.Close()
	out := []any{}
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			out = append(out, id)
		}
	}
	return out
}

func (s *Server) ideaEditor(r *http.Request, workspaceID string) any {
	if r.URL.Query().Get("edit") != "" || strings.HasSuffix(r.URL.Path, "/new") {
		stageID := r.URL.Query().Get("stage")
		return map[string]any{"mode": "create", "idea_stage_id": nullableString(stageID)}
	}
	id := r.PathValue("idea")
	if id == "" {
		return nil
	}
	var sid, title, body, media string
	err := s.db.QueryRow(r.Context(),
		`SELECT COALESCE(idea_stage_id,''), COALESCE(title,''), COALESCE(body,''), COALESCE(media,'')
		 FROM ideas WHERE id = ? AND workspace_id = ?`, id, workspaceID).
		Scan(&sid, &title, &body, &media)
	if err != nil {
		return nil
	}
	return map[string]any{
		"mode": "edit",
		"idea": map[string]any{
			"id": id, "idea_stage_id": nullableString(sid), "title": nullableString(title),
			"body": nullableString(body), "media": jsonText(media), "label_ids": s.ideaLabelIDs(r, id),
		},
	}
}

func (s *Server) ideaCreate(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	var in map[string]any
	_ = decodeJSONBody(r, &in)
	title := stringField(in, "title")
	body := stringField(in, "body")
	if title == "" && body == "" {
		title = r.PostFormValue("title")
		body = r.PostFormValue("body")
	}
	stageID := stringField(in, "idea_stage_id")
	if stageID == "" {
		stageID = r.PostFormValue("idea_stage_id")
	}
	id := newID()
	now := nowISO()
	_, _ = s.db.Exec(r.Context(),
		`INSERT INTO ideas (id, workspace_id, user_id, idea_stage_id, title, body, media, sort_position, created_at, updated_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?)`,
		id, ws.ID, u.ID, strOrNil(stageID), strOrNil(title), body, "[]", 0, now, now)
	s.syncIdeaLabels(r, id, in, ws.ID)
	flash(sessionFrom(r.Context()), "Idea created.", "success")
	redirectBack(w, r, "/create/ideas")
}

func (s *Server) ideaUpdate(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	id := r.PathValue("idea")
	var in map[string]any
	_ = decodeJSONBody(r, &in)
	sets, args := []string{}, []any{}
	if v := stringField(in, "title"); v != "" {
		sets = append(sets, "title = ?")
		args = append(args, v)
	}
	if v, ok := in["body"]; ok {
		sets = append(sets, "body = ?")
		args = append(args, stringify(v))
	}
	if _, ok := in["idea_stage_id"]; ok {
		sets = append(sets, "idea_stage_id = ?")
		args = append(args, strOrNil(stringField(in, "idea_stage_id")))
	}
	if len(sets) > 0 {
		sets = append(sets, "updated_at = ?")
		args = append(args, nowISO(), id, ws.ID)
		_, _ = s.db.Exec(r.Context(), `UPDATE ideas SET `+strings.Join(sets, ", ")+` WHERE id = ? AND workspace_id = ?`, args...)
	}
	s.syncIdeaLabels(r, id, in, ws.ID)
	flash(sessionFrom(r.Context()), "Idea updated.", "success")
	redirectBack(w, r, "/create/ideas")
}

func (s *Server) ideaDelete(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	id := r.PathValue("idea")
	_, _ = s.db.Exec(r.Context(), `DELETE FROM idea_workspace_label WHERE idea_id = ?`, id)
	_, _ = s.db.Exec(r.Context(), `DELETE FROM ideas WHERE id = ? AND workspace_id = ?`, id, ws.ID)
	flash(sessionFrom(r.Context()), "Idea deleted.", "success")
	redirectBack(w, r, "/create/ideas")
}

func (s *Server) syncIdeaLabels(r *http.Request, ideaID string, in map[string]any, workspaceID string) {
	raw, ok := in["label_ids"]
	if !ok {
		return
	}
	list, _ := raw.([]any)
	_, _ = s.db.Exec(r.Context(), `DELETE FROM idea_workspace_label WHERE idea_id = ?`, ideaID)
	for _, item := range list {
		id, _ := item.(string)
		if id == "" {
			continue
		}
		_, _ = s.db.Exec(r.Context(), `INSERT INTO idea_workspace_label (idea_id, workspace_label_id) VALUES (?,?)`, ideaID, id)
	}
}

func stringify(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	b, _ := json.Marshal(v)
	return string(b)
}

// --- templates --------------------------------------------------------------

func (s *Server) templatesPage(w http.ResponseWriter, r *http.Request) {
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
		"library": library,
	}
	s.render(w, r, sessionFrom(r.Context()), u, "create/Templates", props)
}

func templateCount(library map[string]any) int {
	total := 0
	if list, ok := library["featured"].([]any); ok {
		total += len(list)
	}
	if rows, ok := library["rows"].([]any); ok {
		for _, item := range rows {
			if m, ok := item.(map[string]any); ok {
				if n, ok := m["total"].(float64); ok {
					total += int(n)
					continue
				}
				if n, ok := m["total"].(int); ok {
					total += n
					continue
				}
				if tpls, ok := m["templates"].([]any); ok {
					total += len(tpls)
				}
			}
		}
	}
	return total
}

// --- feeds ------------------------------------------------------------------

func (s *Server) feedsPage(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	scope := s.feedScope(r, ws)
	feeds := []any{}
	feedByID := map[string]map[string]any{}
	rows, err := s.db.Query(r.Context(),
		`SELECT id, COALESCE(rss_feed_collection_id,''), url, format, title, COALESCE(custom_title,''),
		        COALESCE(site_url,''), COALESCE(icon_url,''), COALESCE(last_fetched_at,''),
		        COALESCE(last_succeeded_at,''), COALESCE(last_error,''), consecutive_failures,
		        COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM rss_feeds WHERE workspace_id = ? ORDER BY created_at DESC`, ws.ID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var id, cid, feedURL, format, title, custom, site, icon, fetched, succeeded, lastErr, created, updated string
			var failures int
			if rows.Scan(&id, &cid, &feedURL, &format, &title, &custom, &site, &icon, &fetched, &succeeded, &lastErr, &failures, &created, &updated) != nil {
				continue
			}
			item := map[string]any{
				"id": id, "display_title": firstNonEmpty(custom, title),
				"rss_feed_collection_id": nullableString(cid), "url": feedURL, "format": format,
				"title": title, "custom_title": nullableString(custom),
				"site_url": nullableString(site), "icon_url": nullableString(icon),
				"last_fetched_at": isoOrNil(fetched), "last_succeeded_at": isoOrNil(succeeded),
				"last_error": nullableString(lastErr), "consecutive_failures": failures,
				"created_at": isoOrNil(created), "updated_at": isoOrNil(updated),
			}
			feeds = append(feeds, item)
			feedByID[id] = item
		}
	}
	collections := []any{}
	crows, err := s.db.Query(r.Context(),
		`SELECT c.id, c.name, (SELECT COUNT(*) FROM rss_feeds f WHERE f.rss_feed_collection_id = c.id)
		 FROM rss_feed_collections c WHERE c.workspace_id = ? ORDER BY c.sort_position, c.name`, ws.ID)
	if err == nil {
		defer crows.Close()
		for crows.Next() {
			var id, name string
			var count int
			if crows.Scan(&id, &name, &count) == nil {
				collections = append(collections, map[string]any{"id": id, "name": name, "feeds_count": count})
			}
		}
	}
	where := `f.workspace_id = ?`
	args := []any{ws.ID}
	if scope["kind"] == "feed" {
		if f, ok := scope["feed"].(map[string]any); ok {
			where += ` AND f.id = ?`
			args = append(args, f["id"])
		}
	} else if scope["kind"] == "collection" {
		if c, ok := scope["collection"].(map[string]any); ok {
			where += ` AND f.rss_feed_collection_id = ?`
			args = append(args, c["id"])
		}
	}
	var total int
	_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM rss_feed_items i JOIN rss_feeds f ON f.id = i.rss_feed_id WHERE `+where, args...).Scan(&total)
	items := []any{}
	irows, err := s.db.Query(r.Context(),
		`SELECT i.id, i.rss_feed_id, i.title, COALESCE(i.url,''), COALESCE(i.excerpt,''),
		        COALESCE(i.image_url,''), COALESCE(i.author,''), i.published_at
		 FROM rss_feed_items i JOIN rss_feeds f ON f.id = i.rss_feed_id
		 WHERE `+where+` ORDER BY i.published_at DESC LIMIT 25`, args...)
	if err == nil {
		defer irows.Close()
		for irows.Next() {
			var id, fid, title, itemURL, excerpt, image, author, published string
			if irows.Scan(&id, &fid, &title, &itemURL, &excerpt, &image, &author, &published) != nil {
				continue
			}
			nested := map[string]any{"id": fid, "display_title": fid, "icon_url": nil}
			if f, ok := feedByID[fid]; ok {
				nested["display_title"] = f["display_title"]
				nested["icon_url"] = f["icon_url"]
			}
			items = append(items, map[string]any{
				"id": id, "rss_feed_id": fid, "title": title, "url": nullableString(itemURL),
				"excerpt": nullableString(excerpt), "image_url": nullableString(image),
				"author": nullableString(author), "published_at": isoOrNil(published), "feed": nested,
			})
		}
	}
	page := queryInt(r, "page", 1)
	props := map[string]any{
		"scope":             scope,
		"feeds":             feeds,
		"collections":       collections,
		"items":             scrollPage(s.baseURL(r), page, 25, total, pageSlice(items, page, 25), "page"),
		"last_refreshed_at": nil,
		"refreshing":        false,
		"limits":            map[string]any{"max_feeds": 50, "feeds_count": len(feeds)},
	}
	s.renderWith(w, r, sessionFrom(r.Context()), u, "create/Feeds", props, renderOptions{
		Merge:  []string{"items.data"},
		Scroll: map[string]any{"items": scrollPagination("page", page, lastPage(total, 25))},
		Match:  []string{"data.id"},
	})
}
