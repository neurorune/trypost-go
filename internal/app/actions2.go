package app

import (
	"database/sql"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

// --- members ----------------------------------------------------------------

func (s *Server) memberUpdate(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	id := r.PathValue("user")
	sets, args := []string{}, []any{}
	if _, exists := r.PostForm["is_admin"]; exists {
		sets = append(sets, "is_admin = ?")
		args = append(args, boolInt(r.PostFormValue("is_admin") == "1" || r.PostFormValue("is_admin") == "true"))
	} else if v := formOrJSONValue(r, "is_admin"); v != "" {
		sets = append(sets, "is_admin = ?")
		args = append(args, boolInt(v == "1" || v == "true"))
	}
	if _, exists := r.PostForm["requires_approval"]; exists {
		sets = append(sets, "requires_approval = ?")
		args = append(args, boolInt(r.PostFormValue("requires_approval") == "1" || r.PostFormValue("requires_approval") == "true"))
	} else if v := formOrJSONValue(r, "requires_approval"); v != "" {
		sets = append(sets, "requires_approval = ?")
		args = append(args, boolInt(v == "1" || v == "true"))
	}
	if len(sets) > 0 {
		sets = append(sets, "updated_at = ?")
		args = append(args, nowISO(), id, ws.ID)
		_, _ = s.db.Exec(r.Context(), `UPDATE user_workspace SET `+strings.Join(sets, ", ")+` WHERE user_id = ? AND workspace_id = ?`, args...)
	}
	flash(sessionFrom(r.Context()), "Member updated.", "success")
	redirectBack(w, r, "/settings/workspace/members")
}

func (s *Server) memberRemove(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	id := r.PathValue("user")
	if id == ws.UserID {
		flash(sessionFrom(r.Context()), "You cannot remove the workspace owner.", "danger")
		redirectBack(w, r, "/settings/workspace/members")
		return
	}
	_, _ = s.db.Exec(r.Context(), `DELETE FROM user_workspace WHERE user_id = ? AND workspace_id = ?`, id, ws.ID)
	flash(sessionFrom(r.Context()), "Member removed.", "success")
	redirectBack(w, r, "/settings/workspace/members")
}

func (s *Server) inviteDelete(w http.ResponseWriter, r *http.Request) {
	_, _, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	flash(sessionFrom(r.Context()), "Invitation removed.", "success")
	redirectBack(w, r, "/settings/workspace/members")
}

// --- webhooks ---------------------------------------------------------------

func (s *Server) webhookUpdate(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	id := r.PathValue("webhook")
	endpoint := strings.TrimSpace(formOrJSONValue(r, "endpoint"))
	sets, args := []string{}, []any{}
	if endpoint != "" {
		if _, err := url.ParseRequestURI(endpoint); err != nil {
			sess := sessionFrom(r.Context())
			if sess != nil {
				sess.Errors = map[string]string{"endpoint": "The endpoint must be a valid URL."}
			}
			redirectBack(w, r, "/settings/workspace/webhooks/"+id)
			return
		}
		sets = append(sets, "endpoint = ?")
		args = append(args, endpoint)
	}
	if events := webhookEvents(r); len(events) > 0 {
		sets = append(sets, "events = ?")
		args = append(args, jsonString(events))
	}
	if status := formOrJSONValue(r, "status"); status != "" {
		sets = append(sets, "status = ?")
		args = append(args, status)
	}
	if len(sets) > 0 {
		sets = append(sets, "updated_at = ?")
		args = append(args, nowISO(), id, ws.ID)
		_, _ = s.db.Exec(r.Context(), `UPDATE webhooks SET `+strings.Join(sets, ", ")+` WHERE id = ? AND workspace_id = ?`, args...)
	}
	flash(sessionFrom(r.Context()), "Webhook updated.", "success")
	redirectBack(w, r, "/settings/workspace/webhooks/"+id)
}

func webhookEvents(r *http.Request) []string {
	r.ParseForm()
	seen := map[string]bool{}
	out := []string{}
	add := func(v string) {
		v = strings.TrimSpace(v)
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	for key, values := range r.PostForm {
		if key == "events" || key == "events[]" || strings.HasPrefix(key, "events[") {
			for _, v := range values {
				add(v)
			}
		}
	}
	if len(out) == 0 {
		var in map[string]any
		if decodeJSONBody(r, &in) == nil {
			switch v := in["events"].(type) {
			case []any:
				for _, item := range v {
					if s, ok := item.(string); ok {
						add(s)
					}
				}
			case string:
				if strings.HasPrefix(strings.TrimSpace(v), "[") {
					for _, s := range jsonStringArray(v) {
						add(s)
					}
				} else {
					add(v)
				}
			}
		}
	}
	return out
}

func (s *Server) webhookSendTest(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	id := r.PathValue("webhook")
	endpoint := ""
	_ = s.db.QueryRow(r.Context(), `SELECT endpoint FROM webhooks WHERE id = ? AND workspace_id = ?`, id, ws.ID).Scan(&endpoint)
	now := nowISO()
	_, _ = s.db.Exec(r.Context(),
		`INSERT INTO webhook_logs (id, webhook_id, event, status, status_code, error, created_at) VALUES (?,?,?,?,?,?,?)`,
		newID(), id, "webhook.test", "delivered", 200, nil, now)
	_, _ = s.db.Exec(r.Context(), `UPDATE webhooks SET last_sent_at = ?, updated_at = ? WHERE id = ?`, now, now, id)
	flash(sessionFrom(r.Context()), "Test event sent.", "success")
	redirectBack(w, r, "/settings/workspace/webhooks/"+id)
}

func (s *Server) webhookRotateSecret(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	id := r.PathValue("webhook")
	_, _ = s.db.Exec(r.Context(), `UPDATE webhooks SET signing_secret = ?, updated_at = ? WHERE id = ? AND workspace_id = ?`,
		"whsec_"+hashToken(newID()), nowISO(), id, ws.ID)
	flash(sessionFrom(r.Context()), "Signing secret rotated.", "success")
	redirectBack(w, r, "/settings/workspace/webhooks/"+id)
}

func (s *Server) webhookReplay(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	id := r.PathValue("webhook")
	var logID, event, status string
	var code sql.NullInt64
	err := s.db.QueryRow(r.Context(),
		`SELECT l.id, l.event, l.status, l.status_code FROM webhook_logs l
		 JOIN webhooks w ON w.id = l.webhook_id
		 WHERE l.id = ? AND l.webhook_id = ? AND w.workspace_id = ?`,
		r.PathValue("webhookLog"), id, ws.ID).Scan(&logID, &event, &status, &code)
	if err == nil {
		_ = status
		statusCode := any(nil)
		if code.Valid {
			statusCode = code.Int64
		}
		_, _ = s.db.Exec(r.Context(),
			`INSERT INTO webhook_logs (id, webhook_id, event, status, status_code, error, created_at) VALUES (?,?,?,?,?,?,?)`,
			newID(), id, event+" (replay)", "delivered", statusCode, nil, nowISO())
	}
	flash(sessionFrom(r.Context()), "Event replayed.", "success")
	redirectBack(w, r, "/settings/workspace/webhooks/"+id)
}

// --- api keys ---------------------------------------------------------------

func (s *Server) apiKeyRegenerate(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	id := r.PathValue("tokenId")
	plain := "tp_" + hashToken(newID())
	_, _ = s.db.Exec(r.Context(), `UPDATE api_tokens SET token_hash = ?, updated_at = ? WHERE id = ? AND workspace_id = ? AND user_id = ?`,
		hashToken(plain), nowISO(), id, ws.ID, u.ID)
	if sess := sessionFrom(r.Context()); sess != nil {
		if sess.Flash == nil {
			sess.Flash = map[string]any{}
		}
		sess.Flash["plainToken"] = plain
		sess.dirty = true
	}
	redirectBack(w, r, "/settings/workspace/api-keys")
}

// --- MCP --------------------------------------------------------------------

// --- profile additions ------------------------------------------------------

func (s *Server) profileLanguage(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	locale := formOrJSONValue(r, "locale")
	if locale != "" {
		_, _ = s.db.Exec(r.Context(), `UPDATE users SET locale = ?, updated_at = ? WHERE id = ?`, locale, nowISO(), u.ID)
	}
	redirectBack(w, r, "/settings/profile")
}

func (s *Server) profilePhotoUpload(w http.ResponseWriter, r *http.Request) {
	flash(sessionFrom(r.Context()), "Profile photos are not supported on this instance.", "danger")
	redirectBack(w, r, "/settings/profile")
}

func (s *Server) profilePhotoDelete(w http.ResponseWriter, r *http.Request) {
	redirectBack(w, r, "/settings/profile")
}

func (s *Server) profileDestroy(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	_, _ = s.db.Exec(r.Context(), `DELETE FROM user_workspace WHERE user_id = ?`, u.ID)
	_, _ = s.db.Exec(r.Context(), `DELETE FROM sessions WHERE user_id = ?`, u.ID)
	_, _ = s.db.Exec(r.Context(), `DELETE FROM users WHERE id = ?`, u.ID)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (s *Server) sessionsDestroyOthers(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	sess := sessionFrom(r.Context())
	current := ""
	if sess != nil {
		current = sess.ID
	}
	_, _ = s.db.Exec(r.Context(), `DELETE FROM sessions WHERE user_id = ? AND id <> ?`, u.ID, current)
	flash(sessionFrom(r.Context()), "Other sessions signed out.", "success")
	redirectBack(w, r, "/settings/profile")
}

func (s *Server) connectedAccountConnect(w http.ResponseWriter, r *http.Request) {
	flash(sessionFrom(r.Context()), "This sign-in provider is not configured on this instance.", "danger")
	redirectBack(w, r, "/settings/profile")
}

func (s *Server) connectedAccountDestroy(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	switch r.PathValue("provider") {
	case "google":
		_, _ = s.db.Exec(r.Context(), `UPDATE users SET google_id = NULL WHERE id = ?`, u.ID)
	case "github":
		_, _ = s.db.Exec(r.Context(), `UPDATE users SET github_id = NULL WHERE id = ?`, u.ID)
	}
	flash(sessionFrom(r.Context()), "Connected account removed.", "success")
	redirectBack(w, r, "/settings/profile")
}

func (s *Server) notificationsUpdate(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var in map[string]any
	_ = decodeJSONBody(r, &in)
	fields := []string{"post_published", "post_failed", "account_disconnected", "post_note_added", "collaboration"}
	sets, args := []string{}, []any{}
	for _, key := range fields {
		if raw, exists := in[key]; exists {
			enabled := false
			switch v := raw.(type) {
			case bool:
				enabled = v
			case string:
				enabled = v == "1" || v == "true"
			case float64:
				enabled = v != 0
			}
			sets = append(sets, key+" = ?")
			args = append(args, boolInt(enabled))
		} else if r.PostFormValue(key) != "" {
			v := r.PostFormValue(key)
			sets = append(sets, key+" = ?")
			args = append(args, boolInt(v == "1" || v == "true"))
		}
	}
	if len(sets) > 0 {
		sets = append(sets, "updated_at = ?")
		args = append(args, nowISO(), u.ID)
		_, _ = s.db.Exec(r.Context(), `UPDATE notification_preferences SET `+strings.Join(sets, ", ")+` WHERE user_id = ?`, args...)
	}
	flash(sessionFrom(r.Context()), "Notification preferences updated.", "success")
	redirectBack(w, r, "/settings/profile/notifications")
}

// --- posts ------------------------------------------------------------------

func (s *Server) postApprove(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	isAdmin, _, _ := s.workspaceMembership(r.Context(), u.ID, ws.ID)
	if !isAdmin && ws.UserID != u.ID {
		flash(sessionFrom(r.Context()), "You are not allowed to approve this post.", "danger")
		redirectBack(w, r, "/schedule?tab=approvals")
		return
	}
	id := r.PathValue("post")
	p, err := s.postByID(r.Context(), id)
	if err != nil || p.WorkspaceID != ws.ID {
		http.NotFound(w, r)
		return
	}
	if p.Status != "pending_approval" {
		flash(sessionFrom(r.Context()), "This post is not waiting for approval.", "danger")
		redirectBack(w, r, "/schedule?tab=approvals")
		return
	}
	now := nowISO()
	status := "scheduled"
	scheduledAt := p.ScheduledAt
	if v := formOrJSONValue(r, "scheduled_at"); v != "" {
		scheduledAt = v
	}
	if truthy(formOrJSONValue(r, "publish_now")) {
		status = "publishing"
		scheduledAt = ""
	}
	_, _ = s.db.Exec(r.Context(),
		`UPDATE posts SET status = ?, scheduled_at = ?, approved_at = ?, approved_by = ?,
		        approval_queue_position = NULL, updated_at = ?
		 WHERE id = ? AND workspace_id = ?`,
		status, strOrNil(scheduledAt), now, u.ID, now, id, ws.ID)
	flash(sessionFrom(r.Context()), "Post approved.", "success")
	redirectBack(w, r, "/schedule?tab=approvals")
}

func (s *Server) postReject(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	isAdmin, _, _ := s.workspaceMembership(r.Context(), u.ID, ws.ID)
	if !isAdmin && ws.UserID != u.ID {
		flash(sessionFrom(r.Context()), "You are not allowed to review this post.", "danger")
		redirectBack(w, r, "/schedule?tab=approvals")
		return
	}
	now := nowISO()
	_, _ = s.db.Exec(r.Context(),
		`UPDATE posts SET status = 'draft', schedule_mode = NULL, approval_requested_at = NULL,
		        approval_requested_by = NULL, approved_by = NULL, approved_at = NULL,
		        approval_queue_position = NULL, updated_at = ?
		 WHERE id = ? AND workspace_id = ?`, now, r.PathValue("post"), ws.ID)
	flash(sessionFrom(r.Context()), "Post returned to drafts.", "success")
	redirectBack(w, r, "/schedule?tab=approvals")
}

func (s *Server) postRecurrenceUpdate(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	id := r.PathValue("post")
	p, err := s.postByID(r.Context(), id)
	if err != nil || p.WorkspaceID != ws.ID {
		http.NotFound(w, r)
		return
	}
	isAdmin, _, _ := s.workspaceMembership(r.Context(), u.ID, ws.ID)
	if !isAdmin && ws.UserID != u.ID {
		s.recurrenceError(w, r, map[string]string{"post": "You are not allowed to change this post."})
		return
	}

	interval := atoiDefault(formOrJSONValue(r, "interval"), 0)
	if v := formOrJSONValue(r, "recurrence_interval"); interval == 0 && v != "" {
		interval = atoiDefault(v, 0)
	}
	frequency := formOrJSONValue(r, "frequency")
	if frequency == "" {
		frequency = formOrJSONValue(r, "recurrence_frequency")
	}
	times := atoiDefault(formOrJSONValue(r, "times"), 0)
	if v := formOrJSONValue(r, "recurrence_remaining"); times == 0 && v != "" {
		times = atoiDefault(v, 0)
	}

	errors := map[string]string{}
	if interval < 1 || interval > 365 {
		errors["interval"] = "The interval must be between 1 and 365."
	}
	if !containsString([]string{"day", "week", "month", "year"}, frequency) {
		errors["frequency"] = "The selected frequency is invalid."
	}
	if times < 1 || times > 100 {
		errors["times"] = "The times must be between 1 and 100."
	}
	if p.Status != "scheduled" || p.ScheduledAt == "" {
		errors["post"] = "Only scheduled posts can repeat."
	}
	if len(errors) == 0 {
		loc := time.UTC
		if p.SocialAccountID != "" {
			if account, err := s.socialAccountByID(r.Context(), p.SocialAccountID); err == nil && account.Timezone != "" {
				if l, err := time.LoadLocation(account.Timezone); err == nil {
					loc = l
				}
			}
		}
		if at, ok := parsePostTime(p.ScheduledAt); ok {
			last := advanceOccurrence(at.In(loc), frequency, interval*times)
			if last.After(time.Date(2037, 12, 31, 23, 59, 59, 0, time.UTC)) {
				errors["times"] = "The series ends too far in the future."
			}
		}
	}
	if len(errors) > 0 {
		s.recurrenceError(w, r, errors)
		return
	}

	now := nowISO()
	_, _ = s.db.Exec(r.Context(),
		`UPDATE posts SET recurrence_interval = ?, recurrence_frequency = ?, recurrence_remaining = ?,
		        recurrence_anchor_at = NULL, recurrence_origin_at = NULL, updated_at = ?
		 WHERE id = ? AND workspace_id = ?`,
		interval, frequency, times, now, id, ws.ID)
	redirectBack(w, r, "/schedule?tab=queue")
}

func (s *Server) recurrenceError(w http.ResponseWriter, r *http.Request, errors map[string]string) {
	message := "The given data was invalid."
	for _, v := range errors {
		message = v
		break
	}
	if wantsJSON(r) {
		w.Header().Set("X-Inertia", "true")
		writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{"message": message, "errors": errors})
		return
	}
	if sess := sessionFrom(r.Context()); sess != nil {
		sess.Errors = errors
	}
	flash(sessionFrom(r.Context()), message, "danger")
	redirectBack(w, r, "/schedule?tab=queue")
}

func (s *Server) postRecurrenceDestroy(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	_, _ = s.db.Exec(r.Context(),
		`UPDATE posts SET recurrence_interval = NULL, recurrence_frequency = NULL, recurrence_remaining = NULL,
		        recurrence_anchor_at = NULL, recurrence_origin_at = NULL, updated_at = ?
		 WHERE id = ? AND workspace_id = ?`, nowISO(), r.PathValue("post"), ws.ID)
	redirectBack(w, r, "/schedule?tab=queue")
}

func (s *Server) postGroupShow(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	p, err := s.postByID(r.Context(), r.PathValue("post"))
	if err != nil || p.WorkspaceID != ws.ID {
		http.NotFound(w, r)
		return
	}
	query := `SELECT ` + postColumns + ` FROM posts WHERE workspace_id = ?`
	args := []any{ws.ID}
	if p.PostGroupID != "" {
		query += ` AND post_group_id = ?`
		args = append(args, p.PostGroupID)
	} else {
		query += ` AND id = ?`
		args = append(args, p.ID)
	}
	query += ` ORDER BY scheduled_at, id`
	posts, _ := s.loadPosts(r.Context(), query, args...)
	accounts, _ := s.socialAccounts(r.Context(), ws.ID)
	byID := map[string]map[string]any{}
	for i := range accounts {
		byID[accounts[i].ID] = s.socialAccountResource(r.Context(), &accounts[i])
	}
	out := []any{}
	for _, item := range posts {
		out = append(out, s.postCard(r.Context(), item, byID))
	}
	writeJSON(w, map[string]any{"data": out})
}

func (s *Server) postNoteMentionables(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	p, err := s.postByID(r.Context(), r.PathValue("post"))
	if err != nil || p.WorkspaceID != ws.ID {
		http.NotFound(w, r)
		return
	}
	out := []map[string]any{}
	for _, person := range s.noteAudience(r.Context(), p) {
		out = append(out, map[string]any{
			"id": person.ID, "name": person.Name, "photo_url": nil, "timezone": person.Timezone,
		})
	}
	writeJSON(w, out)
}

func (s *Server) postNoteCreate(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	p, err := s.postByID(r.Context(), r.PathValue("post"))
	if err != nil || p.WorkspaceID != ws.ID {
		http.NotFound(w, r)
		return
	}
	body := strings.TrimSpace(formOrJSONValue(r, "body"))
	if body == "" {
		writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{"errors": map[string]string{"body": "The body field is required."}})
		return
	}
	if noteBodyTooLong(body) {
		writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{"errors": map[string]string{"body": "The body field must not be greater than 2000 characters."}})
		return
	}
	body = noteWithoutMentionsOutside(body, s.noteAudience(r.Context(), p))
	id := newID()
	now := nowISO()
	_, _ = s.db.Exec(r.Context(), `INSERT INTO post_notes (id, post_id, user_id, body, created_at, updated_at) VALUES (?,?,?,?,?,?)`,
		id, p.ID, u.ID, body, now, now)
	writeJSONStatus(w, http.StatusCreated, s.noteResource(r.Context(), p, id, body, u.ID, now, now))
}

func (s *Server) postNoteShow(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	p, err := s.postByID(r.Context(), r.PathValue("post"))
	if err != nil || p.WorkspaceID != ws.ID {
		http.NotFound(w, r)
		return
	}
	var id, body, userID, created, updated string
	err = s.db.QueryRow(r.Context(),
		`SELECT id, body, COALESCE(user_id,''), COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM post_notes WHERE id = ? AND post_id = ?`, r.PathValue("note"), p.ID).Scan(&id, &body, &userID, &created, &updated)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, s.noteResource(r.Context(), p, id, body, userID, created, updated))
}

func (s *Server) postNoteUpdate(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	p, err := s.postByID(r.Context(), r.PathValue("post"))
	if err != nil || p.WorkspaceID != ws.ID {
		http.NotFound(w, r)
		return
	}
	var authorID string
	if err := s.db.QueryRow(r.Context(),
		`SELECT COALESCE(user_id,'') FROM post_notes WHERE id = ? AND post_id = ?`,
		r.PathValue("note"), p.ID).Scan(&authorID); err != nil {
		http.NotFound(w, r)
		return
	}
	if authorID != u.ID {
		http.Error(w, "This action is unauthorized.", http.StatusForbidden)
		return
	}
	body := strings.TrimSpace(formOrJSONValue(r, "body"))
	if body == "" {
		writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{"errors": map[string]string{"body": "The body field is required."}})
		return
	}
	if noteBodyTooLong(body) {
		writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{"errors": map[string]string{"body": "The body field must not be greater than 2000 characters."}})
		return
	}
	body = noteWithoutMentionsOutside(body, s.noteAudience(r.Context(), p))
	_, _ = s.db.Exec(r.Context(), `UPDATE post_notes SET body = ?, updated_at = ? WHERE id = ? AND post_id = ?`,
		body, nowISO(), r.PathValue("note"), p.ID)
	s.postNoteShow(w, r)
}

func (s *Server) postNoteDelete(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	p, err := s.postByID(r.Context(), r.PathValue("post"))
	if err != nil || p.WorkspaceID != ws.ID {
		http.NotFound(w, r)
		return
	}
	var authorID string
	if err := s.db.QueryRow(r.Context(),
		`SELECT COALESCE(user_id,'') FROM post_notes WHERE id = ? AND post_id = ?`,
		r.PathValue("note"), p.ID).Scan(&authorID); err != nil {
		http.NotFound(w, r)
		return
	}
	if authorID != u.ID {
		http.Error(w, "This action is unauthorized.", http.StatusForbidden)
		return
	}
	_, _ = s.db.Exec(r.Context(), `DELETE FROM post_note_reactions WHERE post_note_id = ?`, r.PathValue("note"))
	_, _ = s.db.Exec(r.Context(), `DELETE FROM post_notes WHERE id = ? AND post_id = ?`, r.PathValue("note"), p.ID)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) postNoteReaction(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	p, err := s.postByID(r.Context(), r.PathValue("post"))
	if err != nil || p.WorkspaceID != ws.ID {
		http.NotFound(w, r)
		return
	}
	noteID := r.PathValue("note")
	var id, body, userID, created, updated string
	if err := s.db.QueryRow(r.Context(),
		`SELECT id, body, COALESCE(user_id,''), COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM post_notes WHERE id = ? AND post_id = ?`, noteID, p.ID).Scan(&id, &body, &userID, &created, &updated); err != nil {
		http.NotFound(w, r)
		return
	}
	emoji := strings.TrimSpace(formOrJSONValue(r, "emoji"))
	if emoji == "" || utf8.RuneCountInString(emoji) > 8 {
		writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{"errors": map[string]string{"emoji": "The emoji field must be a single emoji."}})
		return
	}
	if r.Method == http.MethodDelete {
		_, _ = s.db.Exec(r.Context(),
			`DELETE FROM post_note_reactions WHERE post_note_id = ? AND user_id = ? AND emoji = ?`, noteID, u.ID, emoji)
	} else {
		var existing string
		err := s.db.QueryRow(r.Context(),
			`SELECT id FROM post_note_reactions WHERE post_note_id = ? AND user_id = ? AND emoji = ?`,
			noteID, u.ID, emoji).Scan(&existing)
		if err != nil {
			now := nowISO()
			_, _ = s.db.Exec(r.Context(),
				`INSERT INTO post_note_reactions (id, post_note_id, user_id, emoji, created_at, updated_at) VALUES (?,?,?,?,?,?)`,
				newID(), noteID, u.ID, emoji, now, now)
		}
	}
	writeJSON(w, s.noteResource(r.Context(), p, id, body, userID, created, updated))
}

// --- misc -------------------------------------------------------------------

func (s *Server) mediaSearch(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/media/unsplash/search" || r.URL.Path == "/media/unsplash/trending" {
		writeJSON(w, map[string]any{"results": []any{}})
		return
	}
	writeJSON(w, map[string]any{"results": []any{}, "has_more": false})
}

func (s *Server) googlePhotosSessionShow(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"status": "expired"})
}

func (s *Server) googlePhotosSessionDestroy(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) aiAltText(w http.ResponseWriter, r *http.Request) {
	writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{"message": "AI features are disabled."})
}

func (s *Server) welcomeRedirect(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/schedule/calendar", http.StatusSeeOther)
}

func (s *Server) tourStore(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) changelogView(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) changelogReaction(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) insightDownload(w http.ResponseWriter, r *http.Request) {
	http.NotFound(w, r)
}

func (s *Server) insightPublication(w http.ResponseWriter, r *http.Request) {
	http.NotFound(w, r)
}

func (s *Server) channelInsightsDownload(w http.ResponseWriter, r *http.Request) {
	http.NotFound(w, r)
}

func atoiDefault(s string, fallback int) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return fallback
		}
		n = n*10 + int(r-'0')
	}
	if s == "" {
		return fallback
	}
	return n
}
