package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// apiPrincipal is the user, workspace and token a bearer-authenticated request
// acts as. It replaces the browser session for /api/v1 and /mcp/trypost.
type apiPrincipal struct {
	User      *User
	Workspace *Workspace
	TokenID   string
}

var errUnauthenticated = errors.New("unauthenticated")

// resolveAPIToken turns an "Authorization: Bearer tp_..." header into the
// principal it was issued for. Workspace tokens are scoped to one workspace,
// exactly like Laravel's auth:api + workspace.token pair.
func (s *Server) resolveAPIToken(ctx context.Context, r *http.Request) (*apiPrincipal, error) {
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	token := ""
	if len(header) > 7 && strings.EqualFold(header[:7], "bearer ") {
		token = strings.TrimSpace(header[7:])
	}
	if token == "" {
		return nil, errUnauthenticated
	}

	var id, userID, workspaceID, expires string
	err := s.db.QueryRow(ctx,
		`SELECT id, user_id, workspace_id, COALESCE(expires_at,'') FROM api_tokens WHERE token_hash = ?`,
		hashToken(token)).Scan(&id, &userID, &workspaceID, &expires)
	if err != nil {
		return nil, errUnauthenticated
	}
	if expires != "" {
		if when, valid := parseTime(expires); valid && when.Before(time.Now()) {
			return nil, errUnauthenticated
		}
	}
	u, err := s.userByID(ctx, userID)
	if err != nil {
		return nil, errUnauthenticated
	}
	ws, err := s.workspaceByID(ctx, workspaceID)
	if err != nil {
		return nil, errUnauthenticated
	}
	_, _ = s.db.Exec(ctx, `UPDATE api_tokens SET last_used_at = ? WHERE id = ?`, nowISO(), id)
	return &apiPrincipal{User: u, Workspace: ws, TokenID: id}, nil
}

func (s *Server) requireAPI(w http.ResponseWriter, r *http.Request) (*apiPrincipal, bool) {
	p, err := s.resolveAPIToken(r.Context(), r)
	if err != nil {
		w.Header().Set("WWW-Authenticate", `Bearer realm="TryPost"`)
		apiError(w, http.StatusUnauthorized, "Unauthenticated.")
		return nil, false
	}
	return p, true
}

func apiJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func apiError(w http.ResponseWriter, status int, message string) {
	apiJSON(w, status, map[string]any{"message": message})
}

func apiResource(w http.ResponseWriter, status int, key string, v any) {
	apiJSON(w, status, map[string]any{key: v})
}

func apiPaginated(r *http.Request, data []any, total int) map[string]any {
	perPage := 25
	if raw := r.URL.Query().Get("per_page"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 200 {
			perPage = n
		}
	}
	page := 1
	if raw := r.URL.Query().Get("page"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			page = n
		}
	}
	last := (total + perPage - 1) / perPage
	if last == 0 {
		last = 1
	}
	return map[string]any{
		"data": data,
		"meta": map[string]any{
			"current_page": page, "last_page": last, "per_page": perPage, "total": total,
		},
		"links": map[string]any{"first": nil, "last": nil, "prev": nil, "next": nil},
	}
}

func (s *Server) apiWorkspaceShow(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	detail := s.workspaceDetail(r.Context(), p.Workspace)
	isAdmin, requiresApproval, _ := s.workspaceMembership(r.Context(), p.User.ID, p.Workspace.ID)
	detail["me"] = map[string]any{
		"id": p.User.ID, "name": p.User.Name, "email": p.User.Email,
		"is_admin": isAdmin, "requires_approval": requiresApproval,
		"publishes_directly": !requiresApproval,
	}
	apiResource(w, http.StatusOK, "data", detail)
}

func (s *Server) apiSocialAccountsIndex(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	accounts, err := s.socialAccounts(r.Context(), p.Workspace.ID)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "The channels could not be loaded.")
		return
	}
	data := make([]any, 0, len(accounts))
	for i := range accounts {
		data = append(data, s.socialAccountResource(r.Context(), &accounts[i]))
	}
	apiPaginatedWith(w, r, data, len(data))
}

func apiPaginatedWith(w http.ResponseWriter, r *http.Request, data []any, total int) {
	apiJSON(w, http.StatusOK, apiPaginated(r, data, total))
}

func (s *Server) apiPostsIndex(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	where := []string{"workspace_id = ?"}
	args := []any{p.Workspace.ID}
	if status := strings.TrimSpace(r.URL.Query().Get("status")); status != "" {
		where = append(where, "status = ?")
		args = append(args, status)
	}
	if search := strings.TrimSpace(r.URL.Query().Get("search")); search != "" {
		where = append(where, "content LIKE ?")
		args = append(args, "%"+search+"%")
	}
	if channels := queryIDs(r, "channels"); len(channels) > 0 {
		placeholders := strings.TrimRight(strings.Repeat("?,", len(channels)), ",")
		where = append(where, "social_account_id IN ("+placeholders+")")
		for _, id := range channels {
			args = append(args, id)
		}
	}
	clause := strings.Join(where, " AND ")
	var total int
	_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM posts WHERE `+clause, args...).Scan(&total)
	page, perPage := apiPage(r)
	posts, err := s.loadPosts(r.Context(),
		`SELECT `+postColumns+` FROM posts WHERE `+clause+` ORDER BY COALESCE(scheduled_at, created_at) DESC LIMIT ? OFFSET ?`,
		append(args, perPage, (page-1)*perPage)...)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "The posts could not be loaded.")
		return
	}
	apiJSON(w, http.StatusOK, apiPaginated(r, s.postCards(r.Context(), posts), total))
}

func apiPage(r *http.Request) (int, int) {
	page, perPage := 1, 25
	if n, err := strconv.Atoi(r.URL.Query().Get("page")); err == nil && n > 0 {
		page = n
	}
	if n, err := strconv.Atoi(r.URL.Query().Get("per_page")); err == nil && n > 0 && n <= 200 {
		perPage = n
	}
	return page, perPage
}

func (s *Server) apiPostShow(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	post, err := s.postByID(r.Context(), r.PathValue("post"))
	if err != nil || post.WorkspaceID != p.Workspace.ID {
		apiError(w, http.StatusNotFound, "Post not found.")
		return
	}
	apiResource(w, http.StatusOK, "data", s.postCard(r.Context(), post, nil))
}

func (s *Server) apiPostCreate(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	in, err := decodePostPayload(r)
	if err != nil {
		apiError(w, http.StatusUnprocessableEntity, "Invalid post.")
		return
	}
	if len(in.Destinations) == 0 {
		apiError(w, http.StatusUnprocessableEntity, "Select at least one channel.")
		return
	}
	ids, err := s.createPosts(r.Context(), p.User, p.Workspace, in, "api")
	if err != nil {
		apiError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	posts := make([]any, 0, len(ids))
	for _, id := range ids {
		if post, err := s.postByID(r.Context(), id); err == nil {
			posts = append(posts, s.postCard(r.Context(), post, nil))
		}
	}
	if len(posts) == 1 {
		apiResource(w, http.StatusCreated, "data", posts[0])
		return
	}
	apiJSON(w, http.StatusCreated, map[string]any{"data": posts})
}

func (s *Server) apiPostUpdate(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	post, err := s.postByID(r.Context(), r.PathValue("post"))
	if err != nil || post.WorkspaceID != p.Workspace.ID {
		apiError(w, http.StatusNotFound, "Post not found.")
		return
	}
	if blocksDeletion(post.Status) {
		apiError(w, http.StatusUnprocessableEntity, "This post can no longer be edited.")
		return
	}
	in, err := decodePostPayload(r)
	if err != nil {
		apiError(w, http.StatusUnprocessableEntity, "Invalid post.")
		return
	}
	status := in.Status
	if status != "draft" && status != "scheduled" && status != "publishing" {
		status = post.Status
	}
	content := in.Content
	if content == "" && len(in.Destinations) == 0 {
		content = post.Content
	}
	scheduledAt := post.ScheduledAt
	scheduleMode := post.ScheduleMode
	if status == "draft" {
		scheduledAt, scheduleMode = "", "custom"
	} else if status == "scheduled" {
		if in.QueueSlot != "" {
			scheduledAt, scheduleMode = in.QueueSlot, "queue"
		} else if in.ScheduledAt != "" {
			scheduledAt, scheduleMode = in.ScheduledAt, "custom"
		} else if in.Queue != "" {
			scheduleMode = "queue"
			if account, err := s.socialAccountByID(r.Context(), post.SocialAccountID); err == nil {
				if slot, ok := s.nextSlot(*account, time.Now()); ok {
					scheduledAt = iso(slot)
				}
			}
		}
	}
	meta := post.Meta
	if in.Meta != nil {
		meta = jsonString(in.Meta)
	}
	contentType := post.ContentType
	if in.ContentType != "" {
		contentType = in.ContentType
	}
	_, err = s.db.Exec(r.Context(),
		`UPDATE posts SET content = ?, media = ?, status = ?, scheduled_at = ?, updated_at = ?,
		 schedule_mode = ?, meta = ?, content_type = ? WHERE id = ? AND workspace_id = ?`,
		content, jsonString(in.Media), status, strOrNil(scheduledAt), nowISO(),
		scheduleMode, strOrNil(meta), strOrNil(contentType), post.ID, p.Workspace.ID)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "The post could not be saved.")
		return
	}
	s.syncPostLabels(r.Context(), post.ID, in.LabelIDs, p.Workspace.ID)
	updated, _ := s.postByID(r.Context(), post.ID)
	apiResource(w, http.StatusOK, "data", s.postCard(r.Context(), updated, nil))
}

func (s *Server) apiPostDelete(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	post, err := s.postByID(r.Context(), r.PathValue("post"))
	if err != nil || post.WorkspaceID != p.Workspace.ID {
		apiError(w, http.StatusNotFound, "Post not found.")
		return
	}
	if blocksDeletion(post.Status) {
		apiError(w, http.StatusUnprocessableEntity, "This post can no longer be deleted.")
		return
	}
	_, _ = s.db.Exec(r.Context(), `DELETE FROM post_workspace_label WHERE post_id = ?`, post.ID)
	_, _ = s.db.Exec(r.Context(), `DELETE FROM post_notes WHERE post_id = ?`, post.ID)
	_, _ = s.db.Exec(r.Context(), `DELETE FROM posts WHERE id = ? AND workspace_id = ?`, post.ID, p.Workspace.ID)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) apiPostPublish(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	post, err := s.postByID(r.Context(), r.PathValue("post"))
	if err != nil || post.WorkspaceID != p.Workspace.ID {
		apiError(w, http.StatusNotFound, "Post not found.")
		return
	}
	if post.Status != "draft" && post.Status != "scheduled" && post.Status != "pending_approval" {
		apiError(w, http.StatusUnprocessableEntity, "This post cannot be published.")
		return
	}
	status := "publishing"
	if _, requiresApproval, _ := s.workspaceMembership(r.Context(), p.User.ID, p.Workspace.ID); requiresApproval {
		status = "pending_approval"
	}
	_, err = s.db.Exec(r.Context(),
		`UPDATE posts SET status = ?, scheduled_at = NULL, publish_status = 'pending', updated_at = ? WHERE id = ? AND workspace_id = ?`,
		status, nowISO(), post.ID, p.Workspace.ID)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "The post could not be published.")
		return
	}
	updated, _ := s.postByID(r.Context(), post.ID)
	apiResource(w, http.StatusOK, "data", s.postCard(r.Context(), updated, nil))
}

// --- ideas -------------------------------------------------------------------

func (s *Server) apiIdeaResource(ctx context.Context, id string) (map[string]any, error) {
	var workspaceID, stageID, title, body, media, created, updated string
	err := s.db.QueryRow(ctx,
		`SELECT workspace_id, COALESCE(idea_stage_id,''), COALESCE(title,''), COALESCE(body,''),
		        COALESCE(media,''), COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM ideas WHERE id = ?`, id).
		Scan(&workspaceID, &stageID, &title, &body, &media, &created, &updated)
	if err != nil {
		return nil, err
	}
	labels := []any{}
	rows, err := s.db.Query(ctx, `SELECT workspace_label_id FROM idea_workspace_label WHERE idea_id = ?`, id)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var labelID string
			if rows.Scan(&labelID) == nil {
				labels = append(labels, labelID)
			}
		}
	}
	return map[string]any{
		"id": id, "workspace_id": workspaceID, "idea_stage_id": nullableString(stageID),
		"title": nullableString(title), "body": nullableString(body), "media": jsonText(media),
		"label_ids": labels, "created_at": isoOrNil(created), "updated_at": isoOrNil(updated),
	}, nil
}

func (s *Server) apiIdeasIndex(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	page, perPage := apiPage(r)
	var total int
	_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM ideas WHERE workspace_id = ?`, p.Workspace.ID).Scan(&total)
	rows, err := s.db.Query(r.Context(),
		`SELECT id FROM ideas WHERE workspace_id = ? ORDER BY sort_position, created_at DESC LIMIT ? OFFSET ?`,
		p.Workspace.ID, perPage, (page-1)*perPage)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "The ideas could not be loaded.")
		return
	}
	ids := []string{}
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()
	data := make([]any, 0, len(ids))
	for _, id := range ids {
		if idea, err := s.apiIdeaResource(r.Context(), id); err == nil {
			data = append(data, idea)
		}
	}
	apiJSON(w, http.StatusOK, apiPaginated(r, data, total))
}

func (s *Server) apiIdeaShow(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	idea, err := s.apiIdeaResource(r.Context(), r.PathValue("idea"))
	if err != nil || stringField(idea, "workspace_id") != p.Workspace.ID {
		apiError(w, http.StatusNotFound, "Idea not found.")
		return
	}
	apiResource(w, http.StatusOK, "data", idea)
}

func (s *Server) apiIdeaCreate(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	var in map[string]any
	_ = decodeJSONBody(r, &in)
	title := strings.TrimSpace(stringField(in, "title"))
	body := stringField(in, "body")
	if title == "" && body == "" {
		apiError(w, http.StatusUnprocessableEntity, "The title or body field is required.")
		return
	}
	id := newID()
	now := nowISO()
	_, err := s.db.Exec(r.Context(),
		`INSERT INTO ideas (id, workspace_id, user_id, idea_stage_id, title, body, media, sort_position, created_at, updated_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?)`,
		id, p.Workspace.ID, p.User.ID, strOrNil(stringField(in, "idea_stage_id")),
		strOrNil(title), body, jsonString(in["media"]), 0, now, now)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "The idea could not be created.")
		return
	}
	s.syncIdeaLabelsContext(r.Context(), id, in, p.Workspace.ID)
	idea, _ := s.apiIdeaResource(r.Context(), id)
	apiResource(w, http.StatusCreated, "data", idea)
}

func (s *Server) syncIdeaLabelsContext(ctx context.Context, ideaID string, in map[string]any, workspaceID string) {
	raw, ok := in["label_ids"]
	if !ok {
		return
	}
	list, _ := raw.([]any)
	_, _ = s.db.Exec(ctx, `DELETE FROM idea_workspace_label WHERE idea_id = ?`, ideaID)
	for _, item := range list {
		id, _ := item.(string)
		if id == "" {
			continue
		}
		var exists int
		if err := s.db.QueryRow(ctx, `SELECT COUNT(*) FROM workspace_labels WHERE id = ? AND workspace_id = ?`, id, workspaceID).Scan(&exists); err != nil || exists == 0 {
			continue
		}
		_, _ = s.db.Exec(ctx, `INSERT INTO idea_workspace_label (idea_id, workspace_label_id) VALUES (?,?)`, ideaID, id)
	}
}

func (s *Server) apiIdeaUpdate(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	idea, err := s.apiIdeaResource(r.Context(), r.PathValue("idea"))
	if err != nil || stringField(idea, "workspace_id") != p.Workspace.ID {
		apiError(w, http.StatusNotFound, "Idea not found.")
		return
	}
	var in map[string]any
	_ = decodeJSONBody(r, &in)
	sets, args := []string{}, []any{}
	if v, exists := in["title"]; exists {
		sets = append(sets, "title = ?")
		args = append(args, strOrNil(stringify(v)))
	}
	if v, exists := in["body"]; exists {
		sets = append(sets, "body = ?")
		args = append(args, stringify(v))
	}
	if v, exists := in["idea_stage_id"]; exists {
		sets = append(sets, "idea_stage_id = ?")
		args = append(args, strOrNil(stringify(v)))
	}
	if v, exists := in["media"]; exists {
		sets = append(sets, "media = ?")
		args = append(args, jsonString(v))
	}
	if len(sets) > 0 {
		sets = append(sets, "updated_at = ?")
		args = append(args, nowISO(), r.PathValue("idea"), p.Workspace.ID)
		if _, err := s.db.Exec(r.Context(), `UPDATE ideas SET `+strings.Join(sets, ", ")+` WHERE id = ? AND workspace_id = ?`, args...); err != nil {
			apiError(w, http.StatusInternalServerError, "The idea could not be saved.")
			return
		}
	}
	s.syncIdeaLabelsContext(r.Context(), r.PathValue("idea"), in, p.Workspace.ID)
	updated, _ := s.apiIdeaResource(r.Context(), r.PathValue("idea"))
	apiResource(w, http.StatusOK, "data", updated)
}

func (s *Server) apiIdeaDelete(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	idea, err := s.apiIdeaResource(r.Context(), r.PathValue("idea"))
	if err != nil || stringField(idea, "workspace_id") != p.Workspace.ID {
		apiError(w, http.StatusNotFound, "Idea not found.")
		return
	}
	_, _ = s.db.Exec(r.Context(), `DELETE FROM idea_workspace_label WHERE idea_id = ?`, r.PathValue("idea"))
	_, _ = s.db.Exec(r.Context(), `DELETE FROM ideas WHERE id = ? AND workspace_id = ?`, r.PathValue("idea"), p.Workspace.ID)
	w.WriteHeader(http.StatusNoContent)
}

// --- labels, signatures, content types, analytics ----------------------------

func (s *Server) apiLabelsIndex(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	rows, err := s.db.Query(r.Context(),
		`SELECT id, workspace_id, name, color, COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM workspace_labels WHERE workspace_id = ? ORDER BY name`, p.Workspace.ID)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "The labels could not be loaded.")
		return
	}
	defer rows.Close()
	data := []any{}
	for rows.Next() {
		var id, wid, name, color, created, updated string
		if rows.Scan(&id, &wid, &name, &color, &created, &updated) == nil {
			data = append(data, map[string]any{
				"id": id, "workspace_id": wid, "name": name, "color": color,
				"created_at": isoOrNil(created), "updated_at": isoOrNil(updated),
			})
		}
	}
	apiPaginatedWith(w, r, data, len(data))
}

func (s *Server) apiLabelCreate(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	name := strings.TrimSpace(formOrJSONValue(r, "name"))
	color := formOrJSONValue(r, "color")
	if name == "" {
		apiError(w, http.StatusUnprocessableEntity, "The name field is required.")
		return
	}
	if color == "" {
		color = "#64748b"
	}
	id, now := newID(), nowISO()
	if _, err := s.db.Exec(r.Context(),
		`INSERT INTO workspace_labels (id, workspace_id, name, color, created_at, updated_at) VALUES (?,?,?,?,?,?)`,
		id, p.Workspace.ID, name, color, now, now); err != nil {
		apiError(w, http.StatusInternalServerError, "The label could not be created.")
		return
	}
	apiResource(w, http.StatusCreated, "data", map[string]any{
		"id": id, "workspace_id": p.Workspace.ID, "name": name, "color": color,
		"created_at": now, "updated_at": now,
	})
}

func (s *Server) apiLabelUpdate(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	id := r.PathValue("label")
	name := strings.TrimSpace(formOrJSONValue(r, "name"))
	color := formOrJSONValue(r, "color")
	sets, args := []string{}, []any{}
	if name != "" {
		sets = append(sets, "name = ?")
		args = append(args, name)
	}
	if color != "" {
		sets = append(sets, "color = ?")
		args = append(args, color)
	}
	if len(sets) == 0 {
		apiError(w, http.StatusUnprocessableEntity, "Nothing to update.")
		return
	}
	sets = append(sets, "updated_at = ?")
	args = append(args, nowISO(), id, p.Workspace.ID)
	res, err := s.db.Exec(r.Context(), `UPDATE workspace_labels SET `+strings.Join(sets, ", ")+` WHERE id = ? AND workspace_id = ?`, args...)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "The label could not be saved.")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		apiError(w, http.StatusNotFound, "Label not found.")
		return
	}
	apiJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"id": id, "name": name, "color": color}})
}

func (s *Server) apiLabelDelete(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	id := r.PathValue("label")
	_, _ = s.db.Exec(r.Context(), `DELETE FROM post_workspace_label WHERE workspace_label_id = ?`, id)
	_, _ = s.db.Exec(r.Context(), `DELETE FROM idea_workspace_label WHERE workspace_label_id = ?`, id)
	res, _ := s.db.Exec(r.Context(), `DELETE FROM workspace_labels WHERE id = ? AND workspace_id = ?`, id, p.Workspace.ID)
	if n, _ := res.RowsAffected(); n == 0 {
		apiError(w, http.StatusNotFound, "Label not found.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) apiSignaturesIndex(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	rows, err := s.db.Query(r.Context(),
		`SELECT id, workspace_id, name, content, COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM workspace_signatures WHERE workspace_id = ? ORDER BY name`, p.Workspace.ID)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "The signatures could not be loaded.")
		return
	}
	defer rows.Close()
	data := []any{}
	for rows.Next() {
		var id, wid, name, content, created, updated string
		if rows.Scan(&id, &wid, &name, &content, &created, &updated) == nil {
			data = append(data, map[string]any{
				"id": id, "workspace_id": wid, "name": name, "content": content,
				"created_at": isoOrNil(created), "updated_at": isoOrNil(updated),
			})
		}
	}
	apiPaginatedWith(w, r, data, len(data))
}

func (s *Server) apiSignatureCreate(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	name := strings.TrimSpace(formOrJSONValue(r, "name"))
	content := formOrJSONValue(r, "content")
	if name == "" || content == "" {
		apiError(w, http.StatusUnprocessableEntity, "The name and content fields are required.")
		return
	}
	id, now := newID(), nowISO()
	if _, err := s.db.Exec(r.Context(),
		`INSERT INTO workspace_signatures (id, workspace_id, name, content, created_at, updated_at) VALUES (?,?,?,?,?,?)`,
		id, p.Workspace.ID, name, content, now, now); err != nil {
		apiError(w, http.StatusInternalServerError, "The signature could not be created.")
		return
	}
	apiResource(w, http.StatusCreated, "data", map[string]any{
		"id": id, "workspace_id": p.Workspace.ID, "name": name, "content": content,
		"created_at": now, "updated_at": now,
	})
}

func (s *Server) apiSignatureUpdate(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	id := r.PathValue("signature")
	name := strings.TrimSpace(formOrJSONValue(r, "name"))
	content := formOrJSONValue(r, "content")
	sets, args := []string{}, []any{}
	if name != "" {
		sets = append(sets, "name = ?")
		args = append(args, name)
	}
	if content != "" {
		sets = append(sets, "content = ?")
		args = append(args, content)
	}
	if len(sets) == 0 {
		apiError(w, http.StatusUnprocessableEntity, "Nothing to update.")
		return
	}
	sets = append(sets, "updated_at = ?")
	args = append(args, nowISO(), id, p.Workspace.ID)
	res, err := s.db.Exec(r.Context(), `UPDATE workspace_signatures SET `+strings.Join(sets, ", ")+` WHERE id = ? AND workspace_id = ?`, args...)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "The signature could not be saved.")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		apiError(w, http.StatusNotFound, "Signature not found.")
		return
	}
	apiJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"id": id, "name": name, "content": content}})
}

func (s *Server) apiSignatureDelete(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	res, _ := s.db.Exec(r.Context(), `DELETE FROM workspace_signatures WHERE id = ? AND workspace_id = ?`,
		r.PathValue("signature"), p.Workspace.ID)
	if n, _ := res.RowsAffected(); n == 0 {
		apiError(w, http.StatusNotFound, "Signature not found.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) apiContentTypes(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAPI(w, r); !ok {
		return
	}
	platforms := []string{"bluesky", "mastodon", "x", "linkedin", "facebook", "instagram", "threads", "pinterest", "tiktok", "youtube", "telegram", "discord", "google-business"}
	data := make([]any, 0, len(platforms))
	for _, platform := range platforms {
		cfg := platformConfigs[platform]
		data = append(data, map[string]any{
			"platform": platform, "content_types": contentTypeOptions(platform),
			"max_content_length": cfg.maxContentLength, "max_hashtags": cfg.maxHashtags,
			"max_media": cfg.maxImages, "allowed_media": cfg.allowedMediaTypes,
			"supports_text_only": cfg.supportsTextOnly,
		})
	}
	apiJSON(w, http.StatusOK, map[string]any{"data": data})
}

func (s *Server) apiAnalyticsReport(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	var total, scheduled, published, failed, drafts int
	_ = s.db.QueryRow(r.Context(),
		`SELECT COUNT(*),
		        COALESCE(SUM(CASE WHEN status = 'scheduled' THEN 1 ELSE 0 END),0),
		        COALESCE(SUM(CASE WHEN status = 'published' THEN 1 ELSE 0 END),0),
		        COALESCE(SUM(CASE WHEN status = 'failed' THEN 1 ELSE 0 END),0),
		        COALESCE(SUM(CASE WHEN status = 'draft' THEN 1 ELSE 0 END),0)
		 FROM posts WHERE workspace_id = ?`, p.Workspace.ID).
		Scan(&total, &scheduled, &published, &failed, &drafts)
	var accounts int
	_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM social_accounts WHERE workspace_id = ?`, p.Workspace.ID).Scan(&accounts)
	apiJSON(w, http.StatusOK, map[string]any{"data": map[string]any{
		"posts_total": total, "posts_scheduled": scheduled, "posts_published": published,
		"posts_failed": failed, "posts_draft": drafts, "social_accounts": accounts,
	}})
}

// apiUploadCreate is retained for callers that expect the named handler; the
// chunked upload lives in mediaUpload and is shared with the composer.
func (s *Server) apiUploadCreate(w http.ResponseWriter, r *http.Request) {
	s.mediaUpload(w, r)
}

var _ = sql.ErrNoRows
var _ = fmt.Sprintf
