package app

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// This file completes the public API surface that the upstream Laravel routes
// exposed alongside the core post, idea and label endpoints in api.go.

func (s *Server) apiPostBatch(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	in, err := decodePostPayload(r)
	if err != nil || len(in.Destinations) == 0 {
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
	apiJSON(w, http.StatusCreated, map[string]any{"posts": posts})
}

func (s *Server) apiPostRecurrenceUpdate(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	post, err := s.postByID(r.Context(), r.PathValue("post"))
	if err != nil || post.WorkspaceID != p.Workspace.ID {
		apiError(w, http.StatusNotFound, "Post not found.")
		return
	}
	var in map[string]any
	_ = decodeJSONBody(r, &in)
	interval := argInt(in, "interval")
	frequency := argString(in, "frequency")
	times := argInt(in, "times")
	if interval < 1 || interval > 365 || times < 1 || times > 100 {
		apiError(w, http.StatusUnprocessableEntity, "The interval must be 1-365 and times 1-100.")
		return
	}
	if !containsString([]string{"day", "week", "month", "year"}, frequency) {
		apiError(w, http.StatusUnprocessableEntity, "The selected frequency is invalid.")
		return
	}
	if post.Status != "scheduled" || post.ScheduledAt == "" {
		apiError(w, http.StatusUnprocessableEntity, "Only scheduled posts can repeat.")
		return
	}
	_, err = s.db.Exec(r.Context(),
		`UPDATE posts SET recurrence_interval = ?, recurrence_frequency = ?, recurrence_remaining = ?,
		        recurrence_anchor_at = NULL, recurrence_origin_at = NULL, updated_at = ?
		 WHERE id = ? AND workspace_id = ?`,
		interval, frequency, times, nowISO(), post.ID, p.Workspace.ID)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "The recurrence could not be saved.")
		return
	}
	updated, _ := s.postByID(r.Context(), post.ID)
	apiResource(w, http.StatusOK, "data", s.postCard(r.Context(), updated, nil))
}

func (s *Server) apiPostRecurrenceDelete(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	post, err := s.postByID(r.Context(), r.PathValue("post"))
	if err != nil || post.WorkspaceID != p.Workspace.ID {
		apiError(w, http.StatusNotFound, "Post not found.")
		return
	}
	_, _ = s.db.Exec(r.Context(),
		`UPDATE posts SET recurrence_interval = NULL, recurrence_frequency = NULL, recurrence_remaining = NULL,
		        recurrence_anchor_at = NULL, recurrence_origin_at = NULL, updated_at = ?
		 WHERE id = ? AND workspace_id = ?`, nowISO(), post.ID, p.Workspace.ID)
	updated, _ := s.postByID(r.Context(), post.ID)
	apiResource(w, http.StatusOK, "data", s.postCard(r.Context(), updated, nil))
}

// --- notes -------------------------------------------------------------------

func (s *Server) apiNoteResource(ctx context.Context, post *Post, id string) (map[string]any, error) {
	var body, userID, created, updated string
	err := s.db.QueryRow(ctx,
		`SELECT body, COALESCE(user_id,''), COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM post_notes WHERE id = ? AND post_id = ?`, id, post.ID).
		Scan(&body, &userID, &created, &updated)
	if err != nil {
		return nil, err
	}
	var name string
	_ = s.db.QueryRow(ctx, `SELECT COALESCE(name,'') FROM users WHERE id = ?`, userID).Scan(&name)
	return map[string]any{
		"id": id, "post_id": post.ID, "body": body, "user_id": nullableString(userID),
		"user":       map[string]any{"id": nullableString(userID), "name": name},
		"created_at": isoOrNil(created), "updated_at": isoOrNil(updated),
	}, nil
}

func (s *Server) apiNotesIndex(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	post, err := s.postByID(r.Context(), r.PathValue("post"))
	if err != nil || post.WorkspaceID != p.Workspace.ID {
		apiError(w, http.StatusNotFound, "Post not found.")
		return
	}
	rows, err := s.db.Query(r.Context(),
		`SELECT id FROM post_notes WHERE post_id = ? ORDER BY created_at`, post.ID)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "The notes could not be loaded.")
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
		if note, err := s.apiNoteResource(r.Context(), post, id); err == nil {
			data = append(data, note)
		}
	}
	apiJSON(w, http.StatusOK, map[string]any{"data": data})
}

func (s *Server) apiNoteCreate(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	post, err := s.postByID(r.Context(), r.PathValue("post"))
	if err != nil || post.WorkspaceID != p.Workspace.ID {
		apiError(w, http.StatusNotFound, "Post not found.")
		return
	}
	body := strings.TrimSpace(formOrJSONValue(r, "body"))
	if body == "" {
		apiError(w, http.StatusUnprocessableEntity, "The body field is required.")
		return
	}
	id, now := newID(), nowISO()
	if _, err := s.db.Exec(r.Context(),
		`INSERT INTO post_notes (id, post_id, user_id, body, created_at, updated_at) VALUES (?,?,?,?,?,?)`,
		id, post.ID, p.User.ID, body, now, now); err != nil {
		apiError(w, http.StatusInternalServerError, "The note could not be created.")
		return
	}
	note, _ := s.apiNoteResource(r.Context(), post, id)
	apiResource(w, http.StatusCreated, "data", note)
}

func (s *Server) apiNoteShow(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	post, err := s.postByID(r.Context(), r.PathValue("post"))
	if err != nil || post.WorkspaceID != p.Workspace.ID {
		apiError(w, http.StatusNotFound, "Post not found.")
		return
	}
	note, err := s.apiNoteResource(r.Context(), post, r.PathValue("note"))
	if err != nil {
		apiError(w, http.StatusNotFound, "Note not found.")
		return
	}
	apiResource(w, http.StatusOK, "data", note)
}

func (s *Server) apiNoteUpdate(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	post, err := s.postByID(r.Context(), r.PathValue("post"))
	if err != nil || post.WorkspaceID != p.Workspace.ID {
		apiError(w, http.StatusNotFound, "Post not found.")
		return
	}
	body := strings.TrimSpace(formOrJSONValue(r, "body"))
	if body == "" {
		apiError(w, http.StatusUnprocessableEntity, "The body field is required.")
		return
	}
	res, err := s.db.Exec(r.Context(),
		`UPDATE post_notes SET body = ?, updated_at = ? WHERE id = ? AND post_id = ?`,
		body, nowISO(), r.PathValue("note"), post.ID)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "The note could not be saved.")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		apiError(w, http.StatusNotFound, "Note not found.")
		return
	}
	note, _ := s.apiNoteResource(r.Context(), post, r.PathValue("note"))
	apiResource(w, http.StatusOK, "data", note)
}

func (s *Server) apiNoteDelete(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	post, err := s.postByID(r.Context(), r.PathValue("post"))
	if err != nil || post.WorkspaceID != p.Workspace.ID {
		apiError(w, http.StatusNotFound, "Post not found.")
		return
	}
	_, _ = s.db.Exec(r.Context(), `DELETE FROM post_note_reactions WHERE post_note_id = ?`, r.PathValue("note"))
	res, _ := s.db.Exec(r.Context(), `DELETE FROM post_notes WHERE id = ? AND post_id = ?`, r.PathValue("note"), post.ID)
	if n, _ := res.RowsAffected(); n == 0 {
		apiError(w, http.StatusNotFound, "Note not found.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- approvals ---------------------------------------------------------------

func (s *Server) apiPostApprove(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	isAdmin, _, _ := s.workspaceMembership(r.Context(), p.User.ID, p.Workspace.ID)
	if !isAdmin && p.Workspace.UserID != p.User.ID {
		apiError(w, http.StatusForbidden, "You are not allowed to approve this post.")
		return
	}
	post, err := s.postByID(r.Context(), r.PathValue("post"))
	if err != nil || post.WorkspaceID != p.Workspace.ID {
		apiError(w, http.StatusNotFound, "Post not found.")
		return
	}
	if post.Status != "pending_approval" {
		apiError(w, http.StatusUnprocessableEntity, "This post is not waiting for approval.")
		return
	}
	status, scheduledAt := "scheduled", post.ScheduledAt
	if v := formOrJSONValue(r, "scheduled_at"); v != "" {
		scheduledAt = v
	}
	if truthy(formOrJSONValue(r, "publish_now")) {
		status, scheduledAt = "publishing", ""
	}
	now := nowISO()
	_, err = s.db.Exec(r.Context(),
		`UPDATE posts SET status = ?, scheduled_at = ?, approved_at = ?, approved_by = ?,
		        approval_queue_position = NULL, updated_at = ?
		 WHERE id = ? AND workspace_id = ?`,
		status, strOrNil(scheduledAt), now, p.User.ID, now, post.ID, p.Workspace.ID)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "The post could not be approved.")
		return
	}
	updated, _ := s.postByID(r.Context(), post.ID)
	apiResource(w, http.StatusOK, "data", s.postCard(r.Context(), updated, nil))
}

func (s *Server) apiPostReject(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	isAdmin, _, _ := s.workspaceMembership(r.Context(), p.User.ID, p.Workspace.ID)
	if !isAdmin && p.Workspace.UserID != p.User.ID {
		apiError(w, http.StatusForbidden, "You are not allowed to review this post.")
		return
	}
	post, err := s.postByID(r.Context(), r.PathValue("post"))
	if err != nil || post.WorkspaceID != p.Workspace.ID {
		apiError(w, http.StatusNotFound, "Post not found.")
		return
	}
	_, err = s.db.Exec(r.Context(),
		`UPDATE posts SET status = 'draft', schedule_mode = NULL, approval_requested_at = NULL,
		        approval_requested_by = NULL, approved_by = NULL, approved_at = NULL,
		        approval_queue_position = NULL, updated_at = ?
		 WHERE id = ? AND workspace_id = ?`, nowISO(), post.ID, p.Workspace.ID)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "The post could not be rejected.")
		return
	}
	updated, _ := s.postByID(r.Context(), post.ID)
	apiResource(w, http.StatusOK, "data", s.postCard(r.Context(), updated, nil))
}

// --- idea stages -------------------------------------------------------------

func (s *Server) apiIdeaStagesIndex(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	rows, err := s.db.Query(r.Context(),
		`SELECT id, workspace_id, name, sort_position, COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM idea_stages WHERE workspace_id = ? ORDER BY sort_position, name`, p.Workspace.ID)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "The stages could not be loaded.")
		return
	}
	defer rows.Close()
	data := []any{}
	for rows.Next() {
		var id, wid, name, created, updated string
		var pos int
		if rows.Scan(&id, &wid, &name, &pos, &created, &updated) == nil {
			data = append(data, map[string]any{
				"id": id, "workspace_id": wid, "name": name, "sort_position": pos,
				"created_at": isoOrNil(created), "updated_at": isoOrNil(updated),
			})
		}
	}
	apiJSON(w, http.StatusOK, map[string]any{"data": data})
}

func (s *Server) apiIdeaStageCreate(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	name := strings.TrimSpace(formOrJSONValue(r, "name"))
	if name == "" {
		apiError(w, http.StatusUnprocessableEntity, "The name field is required.")
		return
	}
	var pos int
	_ = s.db.QueryRow(r.Context(), `SELECT COALESCE(MAX(sort_position),0)+1 FROM idea_stages WHERE workspace_id = ?`, p.Workspace.ID).Scan(&pos)
	id, now := newID(), nowISO()
	if _, err := s.db.Exec(r.Context(),
		`INSERT INTO idea_stages (id, workspace_id, name, sort_position, created_at, updated_at) VALUES (?,?,?,?,?,?)`,
		id, p.Workspace.ID, name, pos, now, now); err != nil {
		apiError(w, http.StatusInternalServerError, "The stage could not be created.")
		return
	}
	apiResource(w, http.StatusCreated, "data", map[string]any{
		"id": id, "workspace_id": p.Workspace.ID, "name": name, "sort_position": pos,
		"created_at": now, "updated_at": now,
	})
}

func (s *Server) apiIdeaStageReorder(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	var in map[string]any
	_ = decodeJSONBody(r, &in)
	for i, raw := range argStrings(in, "stage_ids") {
		_, _ = s.db.Exec(r.Context(),
			`UPDATE idea_stages SET sort_position = ?, updated_at = ? WHERE id = ? AND workspace_id = ?`,
			i, nowISO(), raw, p.Workspace.ID)
	}
	apiJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) apiIdeaStageUpdate(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	name := strings.TrimSpace(formOrJSONValue(r, "name"))
	if name == "" {
		apiError(w, http.StatusUnprocessableEntity, "The name field is required.")
		return
	}
	res, err := s.db.Exec(r.Context(),
		`UPDATE idea_stages SET name = ?, updated_at = ? WHERE id = ? AND workspace_id = ?`,
		name, nowISO(), r.PathValue("ideaStage"), p.Workspace.ID)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "The stage could not be saved.")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		apiError(w, http.StatusNotFound, "Stage not found.")
		return
	}
	apiJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"id": r.PathValue("ideaStage"), "name": name}})
}

func (s *Server) apiIdeaStageDelete(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	_, _ = s.db.Exec(r.Context(), `UPDATE ideas SET idea_stage_id = NULL WHERE idea_stage_id = ? AND workspace_id = ?`,
		r.PathValue("ideaStage"), p.Workspace.ID)
	res, _ := s.db.Exec(r.Context(), `DELETE FROM idea_stages WHERE id = ? AND workspace_id = ?`,
		r.PathValue("ideaStage"), p.Workspace.ID)
	if n, _ := res.RowsAffected(); n == 0 {
		apiError(w, http.StatusNotFound, "Stage not found.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- idea bulk actions -------------------------------------------------------

func (s *Server) apiIdeasBulkDelete(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	var in map[string]any
	_ = decodeJSONBody(r, &in)
	ids := argStrings(in, "idea_ids")
	if len(ids) == 0 {
		ids = argStrings(in, "ids")
	}
	deleted := 0
	for _, id := range ids {
		idea, err := s.apiIdeaResource(r.Context(), id)
		if err != nil || stringField(idea, "workspace_id") != p.Workspace.ID {
			continue
		}
		_, _ = s.db.Exec(r.Context(), `DELETE FROM idea_workspace_label WHERE idea_id = ?`, id)
		if res, err := s.db.Exec(r.Context(), `DELETE FROM ideas WHERE id = ? AND workspace_id = ?`, id, p.Workspace.ID); err == nil {
			if n, _ := res.RowsAffected(); n > 0 {
				deleted++
			}
		}
	}
	apiJSON(w, http.StatusOK, map[string]any{"deleted": deleted})
}

func (s *Server) apiIdeaDuplicate(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	idea, err := s.apiIdeaResource(r.Context(), r.PathValue("idea"))
	if err != nil || stringField(idea, "workspace_id") != p.Workspace.ID {
		apiError(w, http.StatusNotFound, "Idea not found.")
		return
	}
	id, now := newID(), nowISO()
	if _, err := s.db.Exec(r.Context(),
		`INSERT INTO ideas (id, workspace_id, user_id, idea_stage_id, title, body, media, sort_position, created_at, updated_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?)`,
		id, p.Workspace.ID, p.User.ID, nullableString(stringField(idea, "idea_stage_id")),
		stringField(idea, "title"), stringField(idea, "body"), jsonString(idea["media"]), 0, now, now); err != nil {
		apiError(w, http.StatusInternalServerError, "The idea could not be duplicated.")
		return
	}
	for _, label := range argStrings(idea, "label_ids") {
		_, _ = s.db.Exec(r.Context(), `INSERT INTO idea_workspace_label (idea_id, workspace_label_id) VALUES (?,?)`, id, label)
	}
	copy, _ := s.apiIdeaResource(r.Context(), id)
	apiResource(w, http.StatusCreated, "data", copy)
}

func (s *Server) apiIdeaMove(w http.ResponseWriter, r *http.Request) {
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
	stageID := strings.TrimSpace(argString(in, "idea_stage_id"))
	if stageID == "" {
		apiError(w, http.StatusUnprocessableEntity, "The idea_stage_id field is required.")
		return
	}
	_, _ = s.db.Exec(r.Context(),
		`UPDATE ideas SET idea_stage_id = ?, sort_position = ?, updated_at = ? WHERE id = ? AND workspace_id = ?`,
		stageID, argInt(in, "sort_position"), nowISO(), r.PathValue("idea"), p.Workspace.ID)
	updated, _ := s.apiIdeaResource(r.Context(), r.PathValue("idea"))
	apiResource(w, http.StatusOK, "data", updated)
}

// --- webhooks ----------------------------------------------------------------

func (s *Server) apiWebhooksIndex(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	rows, err := s.db.Query(r.Context(),
		`SELECT id, workspace_id, endpoint, events, status, COALESCE(consecutive_failures,0),
		        COALESCE(last_sent_at,''), COALESCE(created_at,'')
		 FROM webhooks WHERE workspace_id = ? ORDER BY created_at DESC`, p.Workspace.ID)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "The webhooks could not be loaded.")
		return
	}
	defer rows.Close()
	data := []any{}
	for rows.Next() {
		var id, endpoint, events, status, last, created string
		var failures int
		if rows.Scan(&id, &endpoint, &events, &status, &failures, &last, &created) == nil {
			data = append(data, map[string]any{
				"id": id, "endpoint": endpoint, "events": jsonStringArray(events), "status": status,
				"consecutive_failures": failures, "last_sent_at": isoOrNil(last), "created_at": isoOrNil(created),
			})
		}
	}
	apiJSON(w, http.StatusOK, map[string]any{"data": data})
}

func (s *Server) apiWebhookCreate(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	endpoint := strings.TrimSpace(formOrJSONValue(r, "endpoint"))
	if endpoint == "" {
		apiError(w, http.StatusUnprocessableEntity, "The endpoint field is required.")
		return
	}
	var events any
	var in map[string]any
	_ = decodeJSONBody(r, &in)
	if v, exists := in["events"]; exists {
		events = v
	} else if raw := formOrJSONValue(r, "events"); raw != "" {
		_ = json.Unmarshal([]byte(raw), &events)
	}
	if events == nil {
		events = []string{"post.published", "post.failed"}
	}
	id, now := newID(), nowISO()
	secret := "whsec_" + newToken()
	if _, err := s.db.Exec(r.Context(),
		`INSERT INTO webhooks (id, workspace_id, endpoint, events, status, signing_secret, consecutive_failures, created_at, updated_at)
		 VALUES (?,?,?,?,?,?,?,?,?)`,
		id, p.Workspace.ID, endpoint, jsonString(events), "enabled", secret, 0, now, now); err != nil {
		apiError(w, http.StatusInternalServerError, "The webhook could not be created.")
		return
	}
	apiJSON(w, http.StatusCreated, map[string]any{"data": map[string]any{
		"id": id, "endpoint": endpoint, "events": events, "status": "enabled",
		"signing_secret": secret, "created_at": now,
	}})
}

func (s *Server) apiWebhookShow(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	var endpoint, events, status, last, created, updated string
	var failures int
	err := s.db.QueryRow(r.Context(),
		`SELECT endpoint, events, status, COALESCE(consecutive_failures,0),
		        COALESCE(last_sent_at,''), COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM webhooks WHERE id = ? AND workspace_id = ?`, r.PathValue("webhook"), p.Workspace.ID).
		Scan(&endpoint, &events, &status, &failures, &last, &created, &updated)
	if err != nil {
		apiError(w, http.StatusNotFound, "Webhook not found.")
		return
	}
	apiJSON(w, http.StatusOK, map[string]any{"data": map[string]any{
		"id": r.PathValue("webhook"), "endpoint": endpoint, "events": jsonStringArray(events),
		"status": status, "consecutive_failures": failures, "last_sent_at": isoOrNil(last),
		"created_at": isoOrNil(created), "updated_at": isoOrNil(updated),
	}})
}

func (s *Server) apiWebhookUpdate(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	set, args := []string{}, []any{}
	if v := strings.TrimSpace(formOrJSONValue(r, "endpoint")); v != "" {
		set = append(set, "endpoint = ?")
		args = append(args, v)
	}
	if v := formOrJSONValue(r, "status"); v != "" {
		set = append(set, "status = ?")
		args = append(args, v)
	}
	var in map[string]any
	_ = decodeJSONBody(r, &in)
	if v, exists := in["events"]; exists {
		set = append(set, "events = ?")
		args = append(args, jsonString(v))
	}
	if len(set) == 0 {
		apiError(w, http.StatusUnprocessableEntity, "Nothing to update.")
		return
	}
	set = append(set, "updated_at = ?")
	args = append(args, nowISO(), r.PathValue("webhook"), p.Workspace.ID)
	res, err := s.db.Exec(r.Context(), `UPDATE webhooks SET `+strings.Join(set, ", ")+` WHERE id = ? AND workspace_id = ?`, args...)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "The webhook could not be saved.")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		apiError(w, http.StatusNotFound, "Webhook not found.")
		return
	}
	s.apiWebhookShow(w, r)
}

func (s *Server) apiWebhookDelete(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	id := r.PathValue("webhook")
	var owned int
	_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM webhooks WHERE id = ? AND workspace_id = ?`, id, p.Workspace.ID).Scan(&owned)
	if owned == 0 {
		apiError(w, http.StatusNotFound, "Webhook not found.")
		return
	}
	_, _ = s.db.Exec(r.Context(), `DELETE FROM webhook_logs WHERE webhook_id = ?`, id)
	_, _ = s.db.Exec(r.Context(), `DELETE FROM webhooks WHERE id = ? AND workspace_id = ?`, id, p.Workspace.ID)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) apiWebhookRotateSecret(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	secret := "whsec_" + newToken()
	res, err := s.db.Exec(r.Context(),
		`UPDATE webhooks SET signing_secret = ?, updated_at = ? WHERE id = ? AND workspace_id = ?`,
		secret, nowISO(), r.PathValue("webhook"), p.Workspace.ID)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "The secret could not be rotated.")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		apiError(w, http.StatusNotFound, "Webhook not found.")
		return
	}
	apiJSON(w, http.StatusOK, map[string]any{"signing_secret": secret})
}

func (s *Server) apiWebhookLogs(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	var owned int
	_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM webhooks WHERE id = ? AND workspace_id = ?`, r.PathValue("webhook"), p.Workspace.ID).Scan(&owned)
	if owned == 0 {
		apiError(w, http.StatusNotFound, "Webhook not found.")
		return
	}
	rows, err := s.db.Query(r.Context(),
		`SELECT id, event, status, COALESCE(status_code,0), COALESCE(error,''), COALESCE(created_at,'')
		 FROM webhook_logs WHERE webhook_id = ? ORDER BY created_at DESC LIMIT 100`, r.PathValue("webhook"))
	if err != nil {
		apiError(w, http.StatusInternalServerError, "The logs could not be loaded.")
		return
	}
	defer rows.Close()
	data := []any{}
	for rows.Next() {
		var id, event, status, lerr, created string
		var code int
		if rows.Scan(&id, &event, &status, &code, &lerr, &created) == nil {
			data = append(data, map[string]any{
				"id": id, "event": event, "status": status, "status_code": code,
				"error": nullableString(lerr), "created_at": isoOrNil(created),
			})
		}
	}
	apiJSON(w, http.StatusOK, map[string]any{"data": data})
}

// --- api keys ----------------------------------------------------------------

func (s *Server) apiKeysIndex(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	rows, err := s.db.Query(r.Context(),
		`SELECT id, name, COALESCE(last_used_at,''), COALESCE(expires_at,''), COALESCE(created_at,'')
		 FROM api_tokens WHERE user_id = ? AND workspace_id = ? AND COALESCE(client_id,'') = ''
		 ORDER BY created_at DESC`, p.User.ID, p.Workspace.ID)
	if err != nil {
		apiError(w, http.StatusInternalServerError, "The API keys could not be loaded.")
		return
	}
	defer rows.Close()
	data := []any{}
	for rows.Next() {
		var id, name, last, expires, created string
		if rows.Scan(&id, &name, &last, &expires, &created) == nil {
			data = append(data, map[string]any{
				"id": id, "name": name, "last_used_at": isoOrNil(last),
				"expires_at": isoOrNil(expires), "created_at": isoOrNil(created),
			})
		}
	}
	apiJSON(w, http.StatusOK, map[string]any{"data": data})
}

func (s *Server) apiTokenCreate(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	name := strings.TrimSpace(formOrJSONValue(r, "name"))
	if name == "" {
		apiError(w, http.StatusUnprocessableEntity, "The name field is required.")
		return
	}
	plain := "tp_" + newToken()
	id, now := newID(), nowISO()
	if _, err := s.db.Exec(r.Context(),
		`INSERT INTO api_tokens (id, workspace_id, user_id, name, token_hash, abilities, created_at, updated_at, last_used_at)
		 VALUES (?,?,?,?,?,?,?,?,?)`,
		id, p.Workspace.ID, p.User.ID, name, hashToken(plain), `["*"]`, now, now, now); err != nil {
		apiError(w, http.StatusInternalServerError, "The API key could not be created.")
		return
	}
	apiJSON(w, http.StatusCreated, map[string]any{"data": map[string]any{
		"id": id, "name": name, "token": plain, "created_at": now,
	}})
}

func (s *Server) apiTokenDelete(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	if r.PathValue("apiToken") == p.TokenID {
		apiError(w, http.StatusUnprocessableEntity, "You cannot delete the key you are using.")
		return
	}
	res, _ := s.db.Exec(r.Context(),
		`DELETE FROM api_tokens WHERE id = ? AND user_id = ? AND workspace_id = ?`,
		r.PathValue("apiToken"), p.User.ID, p.Workspace.ID)
	if n, _ := res.RowsAffected(); n == 0 {
		apiError(w, http.StatusNotFound, "API key not found.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- channel schedule and queue ---------------------------------------------

func (s *Server) apiChannelPostingScheduleShow(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	account, err := s.socialAccountByID(r.Context(), r.PathValue("account"))
	if err != nil || account.WorkspaceID != p.Workspace.ID {
		apiError(w, http.StatusNotFound, "Channel not found.")
		return
	}
	apiJSON(w, http.StatusOK, map[string]any{"data": map[string]any{
		"social_account_id": account.ID,
		"timezone":          timezoneOrUTC(account.Timezone),
		"posting_schedule":  jsonText(account.PostingSchedule),
	}})
}

func (s *Server) apiChannelPostingScheduleUpdate(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	account, err := s.socialAccountByID(r.Context(), r.PathValue("account"))
	if err != nil || account.WorkspaceID != p.Workspace.ID {
		apiError(w, http.StatusNotFound, "Channel not found.")
		return
	}
	var in map[string]any
	_ = decodeJSONBody(r, &in)
	schedule, exists := in["posting_schedule"]
	if !exists {
		apiError(w, http.StatusUnprocessableEntity, "The posting_schedule field is required.")
		return
	}
	if _, err := s.db.Exec(r.Context(),
		`UPDATE social_accounts SET posting_schedule = ?, updated_at = ? WHERE id = ?`,
		jsonString(schedule), nowISO(), account.ID); err != nil {
		apiError(w, http.StatusInternalServerError, "The schedule could not be saved.")
		return
	}
	apiJSON(w, http.StatusOK, map[string]any{"data": map[string]any{
		"social_account_id": account.ID, "posting_schedule": schedule,
	}})
}

func (s *Server) apiChannelQueueSlots(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requireAPI(w, r)
	if !ok {
		return
	}
	account, err := s.socialAccountByID(r.Context(), r.PathValue("account"))
	if err != nil || account.WorkspaceID != p.Workspace.ID {
		apiError(w, http.StatusNotFound, "Channel not found.")
		return
	}
	count := 20
	if n, err := strconv.Atoi(r.URL.Query().Get("count")); err == nil && n > 0 && n <= 100 {
		count = n
	}
	slots := s.slotsBetween(*account, time.Now(), time.Now().AddDate(1, 0, 0))
	data := make([]any, 0, count)
	for _, slot := range slots {
		if len(data) == count {
			break
		}
		data = append(data, iso(slot))
	}
	apiJSON(w, http.StatusOK, map[string]any{"data": data})
}
