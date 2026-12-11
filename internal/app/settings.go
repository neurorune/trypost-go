package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

// --- profile ----------------------------------------------------------------

func (s *Server) profilePage(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	_ = ws
	props := map[string]any{
		"mustVerifyEmail": true,
		"hasPassword":     u.Password != "",
		"passwordRequirements": []any{
			map[string]any{"key": "min", "value": 12},
			map[string]any{"key": "mixed_case"},
			map[string]any{"key": "number"},
			map[string]any{"key": "symbol"},
		},
		"connectedAccounts": []any{
			map[string]any{"provider": "google", "label": "Google", "connected": u.GoogleID != "", "can_disconnect": u.GoogleID != ""},
			map[string]any{"provider": "github", "label": "GitHub", "connected": u.GitHubID != "", "can_disconnect": u.GitHubID != ""},
		},
		"sessions": s.sessionList(r, u),
	}
	s.render(w, r, sessionFrom(r.Context()), u, "settings/profile/Profile", props)
}

func (s *Server) sessionList(r *http.Request, u *User) []any {
	sess := sessionFrom(r.Context())
	rows, err := s.db.Query(r.Context(),
		`SELECT id, COALESCE(ip_address,''), COALESCE(user_agent,''), last_activity FROM sessions WHERE user_id = ? ORDER BY last_activity DESC`, u.ID)
	if err != nil {
		return []any{}
	}
	defer rows.Close()
	out := []any{}
	for rows.Next() {
		var id, ip, agent string
		var last int64
		if rows.Scan(&id, &ip, &agent, &last) != nil {
			continue
		}
		out = append(out, map[string]any{
			"id":          id,
			"user_agent":  agent,
			"last_active": humanAgo(time.Unix(last, 0)),
			"is_current":  sess != nil && sess.ID == id,
		})
	}
	return out
}

func humanAgo(t time.Time) string {
	d := time.Since(t)
	if d < time.Minute {
		return "0 seconds ago"
	}
	if d < time.Hour {
		m := int(d.Minutes())
		if m == 1 {
			return "1 minute ago"
		}
		return fmt.Sprintf("%d minutes ago", m)
	}
	if d < 24*time.Hour {
		h := int(d.Hours())
		if h == 1 {
			return "1 hour ago"
		}
		return fmt.Sprintf("%d hours ago", h)
	}
	days := int(d.Hours() / 24)
	if days == 1 {
		return "1 day ago"
	}
	return fmt.Sprintf("%d days ago", days)
}

func (s *Server) profileUpdate(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var in map[string]any
	_ = decodeJSONBody(r, &in)
	name := stringField(in, "name")
	email := strings.ToLower(stringField(in, "email"))
	timezone := stringField(in, "timezone")
	theme := stringField(in, "theme")
	timeFormat := stringField(in, "time_format")
	weekStartsOn := stringField(in, "week_starts_on")
	locale := stringField(in, "locale")
	fields := map[string]string{}
	if name != "" {
		fields["name"] = name
	}
	if email != "" && email != u.Email {
		var n int
		_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM users WHERE email = ? AND id <> ?`, email, u.ID).Scan(&n)
		if n > 0 {
			sess := sessionFrom(r.Context())
			if sess != nil {
				sess.Errors = map[string]string{"email": "The email has already been taken."}
			}
			redirectBack(w, r, "/settings/profile")
			return
		}
		fields["email"] = email
	}
	if timezone != "" {
		fields["timezone"] = timezone
	}
	if theme != "" {
		fields["theme"] = theme
	}
	if timeFormat != "" {
		fields["time_format"] = timeFormat
	}
	if weekStartsOn != "" {
		fields["week_starts_on"] = weekStartsOn
	}
	if locale != "" {
		fields["locale"] = locale
	}
	if len(fields) > 0 {
		sets := []string{}
		args := []any{}
		for k, v := range fields {
			sets = append(sets, k+" = ?")
			args = append(args, v)
		}
		sets = append(sets, "updated_at = ?")
		args = append(args, nowISO(), u.ID)
		_, _ = s.db.Exec(r.Context(), `UPDATE users SET `+strings.Join(sets, ", ")+` WHERE id = ?`, args...)
	}
	flash(sessionFrom(r.Context()), "Profile updated.", "success")
	redirectBack(w, r, "/settings/profile")
}

func (s *Server) passwordUpdate(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var in map[string]any
	_ = decodeJSONBody(r, &in)
	current := stringField(in, "current_password")
	password := stringField(in, "password")
	confirm := stringField(in, "password_confirmation")
	sess := sessionFrom(r.Context())
	if u.Password != "" && !passwordMatches(u.Password, current) {
		sess.Errors = map[string]string{"current_password": "The password is incorrect."}
		redirectBack(w, r, "/settings/profile")
		return
	}
	if len(password) < 12 || password != confirm {
		sess.Errors = map[string]string{"password": "The password must be at least 12 characters and match the confirmation."}
		redirectBack(w, r, "/settings/profile")
		return
	}
	hash, err := hashPassword(password)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	_, _ = s.db.Exec(r.Context(), `UPDATE users SET password = ?, updated_at = ? WHERE id = ?`, hash, nowISO(), u.ID)
	flash(sess, "Password updated.", "success")
	redirectBack(w, r, "/settings/profile")
}

func (s *Server) preferencesPage(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	s.render(w, r, sessionFrom(r.Context()), u, "settings/profile/Preferences", map[string]any{
		"timezones": s.static["timezones"],
	})
}

func (s *Server) preferencesUpdate(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var in map[string]any
	_ = decodeJSONBody(r, &in)
	updates := map[string]string{}
	for _, key := range []string{"timezone", "theme", "time_format", "week_starts_on", "default_post_action", "locale"} {
		if v := stringField(in, key); v != "" {
			updates[key] = v
		}
	}
	if len(updates) > 0 {
		sets, args := []string{}, []any{}
		for k, v := range updates {
			sets = append(sets, k+" = ?")
			args = append(args, v)
		}
		sets = append(sets, "updated_at = ?")
		args = append(args, nowISO(), u.ID)
		_, _ = s.db.Exec(r.Context(), `UPDATE users SET `+strings.Join(sets, ", ")+` WHERE id = ?`, args...)
	}
	flash(sessionFrom(r.Context()), "Preferences updated.", "success")
	redirectBack(w, r, "/settings/preferences")
}

func (s *Server) notificationsPage(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	var id, created, updated string
	var published, failed, disconnected, noteAdded, collaboration int
	err := s.db.QueryRow(r.Context(),
		`SELECT id, post_published, post_failed, account_disconnected, post_note_added, collaboration,
		        COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM notification_preferences WHERE user_id = ?`, u.ID).
		Scan(&id, &published, &failed, &disconnected, &noteAdded, &collaboration, &created, &updated)
	if err != nil {
		id = newID()
		published, failed, disconnected, noteAdded, collaboration = 1, 1, 1, 1, 1
		created, updated = nowISO(), nowISO()
		_, _ = s.db.Exec(r.Context(),
			`INSERT INTO notification_preferences (id, user_id, post_published, post_failed, account_disconnected, post_note_added, collaboration, created_at, updated_at)
			 VALUES (?,?,?,?,?,?,?,?,?)`,
			id, u.ID, 1, 1, 1, 1, 1, created, updated)
	}
	props := map[string]any{
		"preferences": map[string]any{
			"user_id":              u.ID,
			"post_published":       published != 0,
			"post_failed":          failed != 0,
			"account_disconnected": disconnected != 0,
			"post_note_added":      noteAdded != 0,
			"collaboration":        collaboration != 0,
			"id":                   id,
			"updated_at":           isoOrNil(updated),
			"created_at":           isoOrNil(created),
		},
	}
	s.render(w, r, sessionFrom(r.Context()), u, "settings/profile/Notifications", props)
}

// --- workspace settings -----------------------------------------------------

func (s *Server) workspaceSettingsPage(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	workspaces, _ := s.workspacesForUser(r.Context(), u.ID)
	members := s.workspaceMembers(r.Context(), ws)
	props := map[string]any{
		"workspace":        s.workspaceDetail(r.Context(), ws),
		"isOnlyWorkspace":  len(workspaces) <= 1,
		"otherMemberCount": maxInt(0, len(members)-1),
	}
	s.render(w, r, sessionFrom(r.Context()), u, "settings/workspace/Workspace", props)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func (s *Server) labelsPage(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	search := r.URL.Query().Get("search")
	where, args := "workspace_id = ?", []any{ws.ID}
	if search != "" {
		where += " AND name LIKE ?"
		args = append(args, "%"+search+"%")
	}
	page := queryInt(r, "page", 1)
	if page < 1 {
		page = 1
	}
	var total int
	_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM workspace_labels WHERE `+where, args...).Scan(&total)
	rowArgs := append(append([]any{}, args...), (page-1)*25)
	rows, err := s.db.Query(r.Context(),
		`SELECT id, workspace_id, name, color, COALESCE(created_at,''), COALESCE(updated_at,''),
		        (SELECT COUNT(*) FROM post_workspace_label pl WHERE pl.workspace_label_id = workspace_labels.id)
		 FROM workspace_labels WHERE `+where+` ORDER BY name LIMIT 25 OFFSET ?`, rowArgs...)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	defer rows.Close()
	data := []any{}
	for rows.Next() {
		var id, wid, name, color, created, updated string
		var count int
		if rows.Scan(&id, &wid, &name, &color, &created, &updated, &count) != nil {
			continue
		}
		data = append(data, map[string]any{
			"id": id, "workspace_id": wid, "name": name, "color": color,
			"created_at": isoOrNil(created), "updated_at": isoOrNil(updated),
			"posts_count": count,
		})
	}
	var hasData int
	_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM workspace_labels WHERE workspace_id = ?`, ws.ID).Scan(&hasData)
	props := map[string]any{
		"workspace": s.workspaceDetail(r.Context(), ws),
		"labels":    scrollPage(s.baseURL(r), page, 25, total, data, "page"),
		"hasData":   hasData > 0,
		"filters":   map[string]any{"search": search},
	}
	s.renderWith(w, r, sessionFrom(r.Context()), u, "labels/Index", props, renderOptions{
		Merge:  []string{"labels.data"},
		Scroll: map[string]any{"labels": scrollPagination("page", page, lastPage(total, 25))},
	})
}

func (s *Server) labelCreate(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	name, color := formOrJSON(r, "name", "color")
	if name == "" {
		redirectBack(w, r, "/settings/workspace/labels")
		return
	}
	if color == "" {
		color = "#6366f1"
	}
	id := newID()
	now := nowISO()
	_, _ = s.db.Exec(r.Context(),
		`INSERT INTO workspace_labels (id, workspace_id, name, color, created_at, updated_at) VALUES (?,?,?,?,?,?)`,
		id, ws.ID, name, color, now, now)
	flash(sessionFrom(r.Context()), "Label created.", "success")
	redirectBack(w, r, "/settings/workspace/labels")
}

func (s *Server) labelUpdate(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	name, color := formOrJSON(r, "name", "color")
	id := r.PathValue("label")
	sets, args := []string{}, []any{}
	if name != "" {
		sets = append(sets, "name = ?")
		args = append(args, name)
	}
	if color != "" {
		sets = append(sets, "color = ?")
		args = append(args, color)
	}
	if len(sets) > 0 {
		sets = append(sets, "updated_at = ?")
		args = append(args, nowISO(), id, ws.ID)
		_, _ = s.db.Exec(r.Context(), `UPDATE workspace_labels SET `+strings.Join(sets, ", ")+` WHERE id = ? AND workspace_id = ?`, args...)
	}
	flash(sessionFrom(r.Context()), "Label updated.", "success")
	redirectBack(w, r, "/settings/workspace/labels")
}

func (s *Server) labelDelete(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	id := r.PathValue("label")
	_, _ = s.db.Exec(r.Context(), `DELETE FROM post_workspace_label WHERE workspace_label_id = ?`, id)
	_, _ = s.db.Exec(r.Context(), `DELETE FROM workspace_labels WHERE id = ? AND workspace_id = ?`, id, ws.ID)
	flash(sessionFrom(r.Context()), "Label deleted.", "success")
	redirectBack(w, r, "/settings/workspace/labels")
}

func (s *Server) signaturesPage(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	search := r.URL.Query().Get("search")
	where, args := "workspace_id = ?", []any{ws.ID}
	if search != "" {
		where += " AND name LIKE ?"
		args = append(args, "%"+search+"%")
	}
	page := queryInt(r, "page", 1)
	if page < 1 {
		page = 1
	}
	var total int
	_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM workspace_signatures WHERE `+where, args...).Scan(&total)
	rowArgs := append(append([]any{}, args...), (page-1)*25)
	rows, err := s.db.Query(r.Context(),
		`SELECT id, workspace_id, name, content, COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM workspace_signatures WHERE `+where+` ORDER BY created_at LIMIT 25 OFFSET ?`, rowArgs...)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	defer rows.Close()
	data := []any{}
	for rows.Next() {
		var id, wid, name, content, created, updated string
		if rows.Scan(&id, &wid, &name, &content, &created, &updated) != nil {
			continue
		}
		data = append(data, map[string]any{
			"id": id, "workspace_id": wid, "name": name, "content": content,
			"created_at": isoOrNil(created), "updated_at": isoOrNil(updated),
		})
	}
	var hasData int
	_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM workspace_signatures WHERE workspace_id = ?`, ws.ID).Scan(&hasData)
	props := map[string]any{
		"workspace":  s.workspaceDetail(r.Context(), ws),
		"signatures": scrollPage(s.baseURL(r), page, 25, total, data, "page"),
		"hasData":    hasData > 0,
		"filters":    map[string]any{"search": search},
	}
	s.renderWith(w, r, sessionFrom(r.Context()), u, "signatures/Index", props, renderOptions{
		Merge:  []string{"signatures.data"},
		Scroll: map[string]any{"signatures": scrollPagination("page", page, lastPage(total, 25))},
	})
}

func (s *Server) signatureCreate(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	name, content := formOrJSON(r, "name", "content")
	id := newID()
	now := nowISO()
	_, _ = s.db.Exec(r.Context(),
		`INSERT INTO workspace_signatures (id, workspace_id, name, content, created_at, updated_at) VALUES (?,?,?,?,?,?)`,
		id, ws.ID, name, content, now, now)
	if wantsJSON(r) && !isInertia(r) {
		writeJSONStatus(w, http.StatusCreated, map[string]any{"id": id, "name": name, "content": content})
		return
	}
	flash(sessionFrom(r.Context()), "Signature created.", "success")
	redirectBack(w, r, "/settings/workspace/signatures")
}

func (s *Server) signatureUpdate(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	id := r.PathValue("signature")
	name, content := formOrJSON(r, "name", "content")
	sets, args := []string{}, []any{}
	if name != "" {
		sets = append(sets, "name = ?")
		args = append(args, name)
	}
	if content != "" {
		sets = append(sets, "content = ?")
		args = append(args, content)
	}
	if len(sets) > 0 {
		sets = append(sets, "updated_at = ?")
		args = append(args, nowISO(), id, ws.ID)
		_, _ = s.db.Exec(r.Context(), `UPDATE workspace_signatures SET `+strings.Join(sets, ", ")+` WHERE id = ? AND workspace_id = ?`, args...)
	}
	if wantsJSON(r) && !isInertia(r) {
		writeJSON(w, map[string]any{"id": id, "name": name, "content": content})
		return
	}
	flash(sessionFrom(r.Context()), "Signature updated.", "success")
	redirectBack(w, r, "/settings/workspace/signatures")
}

func (s *Server) signatureDelete(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	_, _ = s.db.Exec(r.Context(), `DELETE FROM workspace_signatures WHERE id = ? AND workspace_id = ?`, r.PathValue("signature"), ws.ID)
	flash(sessionFrom(r.Context()), "Signature deleted.", "success")
	redirectBack(w, r, "/settings/workspace/signatures")
}

func wantsJSON(r *http.Request) bool {
	return strings.Contains(strings.ToLower(r.Header.Get("Accept")), "application/json") || isInertia(r)
}

type memberRow struct {
	ID               string
	Name             string
	Email            string
	IsAdmin          bool
	RequiresApproval bool
}

func (s *Server) workspaceMembers(ctx context.Context, ws *Workspace) []memberRow {
	rows, err := s.db.Query(ctx,
		`SELECT u.id, u.name, u.email, uw.is_admin, uw.requires_approval
		 FROM users u JOIN user_workspace uw ON uw.user_id = u.id
		 WHERE uw.workspace_id = ? ORDER BY u.name`, ws.ID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := []memberRow{}
	for rows.Next() {
		var m memberRow
		var admin, approval int
		if rows.Scan(&m.ID, &m.Name, &m.Email, &admin, &approval) != nil {
			continue
		}
		m.IsAdmin, m.RequiresApproval = admin != 0, approval != 0
		out = append(out, m)
	}
	return out
}

func (s *Server) membersPage(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	members := s.workspaceMembers(r.Context(), ws)
	memberProps := []any{}
	for _, m := range members {
		memberProps = append(memberProps, map[string]any{
			"id": m.ID, "name": m.Name, "email": m.Email, "photo_url": nil,
			"is_admin": m.IsAdmin, "requires_approval": m.RequiresApproval,
		})
	}
	owner := map[string]any{}
	fullOwner := map[string]any{}
	for _, m := range members {
		if m.ID == ws.UserID {
			owner = map[string]any{"id": m.ID, "name": m.Name, "email": m.Email}
			if user, err := s.userByID(r.Context(), m.ID); err == nil {
				fullOwner = fullUserResource(user)
			}
			break
		}
	}
	detail := s.workspaceDetail(r.Context(), ws)
	if acc, ok := detail["account"].(map[string]any); ok && fullOwner != nil {
		acc["owner"] = fullOwner
	}
	props := map[string]any{
		"workspace": detail,
		"invites":   []any{},
		"members":   memberProps,
		"owner":     owner,
	}
	s.render(w, r, sessionFrom(r.Context()), u, "settings/workspace/Members", props)
}

func (s *Server) inviteCreate(w http.ResponseWriter, r *http.Request) {
	_, _, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	flash(sessionFrom(r.Context()), "Invitations are not available on this self-hosted instance.", "danger")
	redirectBack(w, r, "/settings/workspace/members")
}

func (s *Server) webhooksPage(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	rows, err := s.db.Query(r.Context(),
		`SELECT id, workspace_id, endpoint, events, status, COALESCE(consecutive_failures,0),
		        COALESCE(paused_at,''), COALESCE(last_sent_at,''), COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM webhooks WHERE workspace_id = ? ORDER BY created_at DESC`, ws.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	defer rows.Close()
	webhooks := []any{}
	for rows.Next() {
		var id, wid, endpoint, events, status, paused, lastSent, created, updated string
		var failures int
		if rows.Scan(&id, &wid, &endpoint, &events, &status, &failures, &paused, &lastSent, &created, &updated) != nil {
			continue
		}
		webhooks = append(webhooks, webhookJSON(id, wid, endpoint, events, status, failures, paused, lastSent, created, updated, ""))
	}
	s.render(w, r, sessionFrom(r.Context()), u, "webhooks/Index", map[string]any{"webhooks": webhooks})
}

func webhookJSON(id, wid, endpoint, events, status string, failures int, paused, lastSent, created, updated, secret string) map[string]any {
	out := map[string]any{
		"id": id, "workspace_id": wid, "endpoint": endpoint, "events": jsonStringArray(events),
		"status": status, "consecutive_failures": failures,
		"paused_at": isoOrNil(paused), "last_sent_at": isoOrNil(lastSent),
		"created_at": isoOrNil(created), "updated_at": isoOrNil(updated),
	}
	if secret != "" {
		out["signing_secret"] = secret
	}
	return out
}

func (s *Server) webhookShow(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	id := r.PathValue("webhook")
	var wid, endpoint, events, status, paused, lastSent, created, updated, secret string
	var failures int
	err := s.db.QueryRow(r.Context(),
		`SELECT workspace_id, endpoint, events, status, COALESCE(consecutive_failures,0),
		        COALESCE(paused_at,''), COALESCE(last_sent_at,''), COALESCE(created_at,''), COALESCE(updated_at,''),
		        COALESCE(signing_secret,'')
		 FROM webhooks WHERE id = ? AND workspace_id = ?`, id, ws.ID).
		Scan(&wid, &endpoint, &events, &status, &failures, &paused, &lastSent, &created, &updated, &secret)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	page := queryInt(r, "page", 1)
	if page < 1 {
		page = 1
	}
	var total int
	_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM webhook_logs WHERE webhook_id = ?`, id).Scan(&total)
	rows, _ := s.db.Query(r.Context(),
		`SELECT id, webhook_id, event, status, status_code, COALESCE(error,''), COALESCE(created_at,'')
		 FROM webhook_logs WHERE webhook_id = ? ORDER BY created_at DESC LIMIT 25 OFFSET ?`, id, (page-1)*25)
	logs := []any{}
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var lid, wid2, event, lstatus, lerr, lcreated string
			var code int
			if rows.Scan(&lid, &wid2, &event, &lstatus, &code, &lerr, &lcreated) != nil {
				continue
			}
			var responseStatus any
			if code > 0 {
				responseStatus = code
			}
			var deliveredAt, failedAt any
			switch {
			case lstatus == "delivered" || lstatus == "success" || (code >= 200 && code < 300):
				deliveredAt = isoOrNil(lcreated)
			case lerr != "" || code >= 400:
				failedAt = isoOrNil(lcreated)
			}
			attempts := 0
			if responseStatus != nil || lerr != "" {
				attempts = 1
			}
			logs = append(logs, map[string]any{
				"id": lid, "webhook_id": wid2, "event_type": event,
				"payload": nil, "response_status": responseStatus,
				"response_body": nullableString(lerr), "delivered_at": deliveredAt,
				"failed_at": failedAt, "attempts": attempts,
				"created_at": isoOrNil(lcreated),
			})
		}
	}
	props := map[string]any{
		"webhook": webhookJSON(id, wid, endpoint, events, status, failures, paused, lastSent, created, updated, secret),
		"logs":    scrollPage(s.baseURL(r), page, 25, total, logs, "page"),
	}
	s.renderWith(w, r, sessionFrom(r.Context()), u, "webhooks/Show", props, renderOptions{
		Merge:  []string{"logs.data"},
		Scroll: map[string]any{"logs": scrollPagination("page", page, lastPage(total, 25))},
	})
}

func (s *Server) webhookCreate(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	endpoint := formValue(r, "endpoint")
	eventList := webhookEvents(r)
	if endpoint == "" {
		flash(sessionFrom(r.Context()), "The endpoint field is required.", "danger")
		redirectBack(w, r, "/settings/workspace/webhooks")
		return
	}
	if len(eventList) == 0 {
		eventList = []string{"post.published", "post.failed"}
	}
	events := jsonString(eventList)
	id := newID()
	now := nowISO()
	secret := "whsec_" + newToken()
	_, _ = s.db.Exec(r.Context(),
		`INSERT INTO webhooks (id, workspace_id, endpoint, events, status, signing_secret, consecutive_failures, created_at, updated_at)
		 VALUES (?,?,?,?,?,?,?,?,?)`,
		id, ws.ID, endpoint, events, "enabled", secret, 0, now, now)
	flash(sessionFrom(r.Context()), "Webhook created.", "success")
	http.Redirect(w, r, "/settings/workspace/webhooks/"+id, http.StatusSeeOther)
}

func (s *Server) webhookDelete(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	id := r.PathValue("webhook")
	_, _ = s.db.Exec(r.Context(), `DELETE FROM webhook_logs WHERE webhook_id = ?`, id)
	_, _ = s.db.Exec(r.Context(), `DELETE FROM webhooks WHERE id = ? AND workspace_id = ?`, id, ws.ID)
	flash(sessionFrom(r.Context()), "Webhook deleted.", "success")
	// Deleting from the show page would otherwise redirect back to a page that
	// no longer exists; upstream always returns to the index.
	http.Redirect(w, r, "/settings/workspace/webhooks", http.StatusSeeOther)
}

func (s *Server) apiKeysPage(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	rows, err := s.db.Query(r.Context(),
		`SELECT id, name, COALESCE(last_used_at,''), COALESCE(expires_at,''), COALESCE(created_at,'')
		 FROM api_tokens WHERE user_id = ? AND workspace_id = ? ORDER BY created_at DESC`, u.ID, ws.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	defer rows.Close()
	tokens := []any{}
	for rows.Next() {
		var id, name, lastUsed, expires, created string
		if rows.Scan(&id, &name, &lastUsed, &expires, &created) != nil {
			continue
		}
		status := "active"
		if expires != "" {
			if t, ok := parseTime(expires); ok && t.Before(time.Now()) {
				status = "expired"
			}
		}
		tokens = append(tokens, map[string]any{
			"id": id, "name": name, "last_used_at": isoOrNil(lastUsed),
			"expires_at": isoOrNil(expires), "created_at": isoOrNil(created),
			"status": status,
		})
	}
	props := map[string]any{
		"workspace": s.workspaceDetail(r.Context(), ws),
		"apiTokens": tokens,
	}
	s.render(w, r, sessionFrom(r.Context()), u, "settings/workspace/ApiKeys", props)
}

func (s *Server) apiKeyCreate(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	name := formValue(r, "name")
	if name == "" {
		name = "API key"
	}
	plain := "tp_" + newToken()
	id := newID()
	now := nowISO()
	_, _ = s.db.Exec(r.Context(),
		`INSERT INTO api_tokens (id, workspace_id, user_id, name, token_hash, abilities, created_at, updated_at)
		 VALUES (?,?,?,?,?,?,?,?)`,
		id, ws.ID, u.ID, name, hashToken(plain), `["*"]`, now, now)
	sess := sessionFrom(r.Context())
	if sess != nil {
		if sess.Flash == nil {
			sess.Flash = map[string]any{}
		}
		sess.Flash["plainToken"] = plain
		sess.dirty = true
	}
	redirectBack(w, r, "/settings/workspace/api-keys")
}

func (s *Server) apiKeyDelete(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	_, _ = s.db.Exec(r.Context(), `DELETE FROM api_tokens WHERE id = ? AND user_id = ? AND workspace_id = ?`,
		r.PathValue("token"), u.ID, ws.ID)
	flash(sessionFrom(r.Context()), "API key revoked.", "success")
	redirectBack(w, r, "/settings/workspace/api-keys")
}

func (s *Server) mcpPage(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	ws, err := s.currentWorkspace(r.Context(), u)
	if err != nil {
		http.Redirect(w, r, "/workspaces", http.StatusFound)
		return
	}
	props := map[string]any{
		"mcpUrl":           s.oauthOrigin(r) + "/mcp/trypost",
		"connectedClients": s.connectedMCPClients(r, u.ID, ws.ID),
	}
	s.render(w, r, sessionFrom(r.Context()), u, "settings/workspace/Mcp", props)
}

// connectedMCPClients groups the caller's MCP access tokens by OAuth client,
// newest use first, matching the shape the settings page renders.
func (s *Server) connectedMCPClients(r *http.Request, userID, workspaceID string) []any {
	rows, err := s.db.Query(r.Context(),
		`SELECT client_id, name, COALESCE(last_used_at,'') FROM api_tokens
		 WHERE user_id = ? AND workspace_id = ? AND COALESCE(client_id,'') <> ''
		 ORDER BY COALESCE(last_used_at, created_at) DESC`, userID, workspaceID)
	if err != nil {
		return []any{}
	}
	defer rows.Close()
	seen := map[string]int{}
	out := []any{}
	for rows.Next() {
		var clientID, name, lastUsed string
		if rows.Scan(&clientID, &name, &lastUsed) != nil {
			continue
		}
		if idx, ok := seen[clientID]; ok {
			if lastUsed > out[idx].(map[string]any)["last_used_at"].(string) {
				out[idx].(map[string]any)["last_used_at"] = lastUsed
			}
			continue
		}
		seen[clientID] = len(out)
		out = append(out, map[string]any{
			"client_id":      clientID,
			"name":           name,
			"can_disconnect": true,
			"last_used_at":   lastUsed,
		})
	}
	return out
}

func (s *Server) mcpDisconnect(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	clientID := r.PathValue("client")
	_, _ = s.db.Exec(r.Context(),
		`DELETE FROM api_tokens WHERE user_id = ? AND workspace_id = ? AND client_id = ?`,
		u.ID, ws.ID, clientID)
	flash(sessionFrom(r.Context()), "MCP client disconnected.", "success")
	redirectBack(w, r, "/settings/workspace/mcp")
}

func (s *Server) mcpPromptShow(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	var count int
	_ = s.db.QueryRow(r.Context(),
		`SELECT COUNT(*) FROM api_tokens WHERE user_id = ? AND workspace_id = ?
		 AND COALESCE(client_id,'') <> '' AND COALESCE(last_used_at,'') <> ''`,
		u.ID, ws.ID).Scan(&count)
	writeJSON(w, map[string]any{"connected": count > 0})
}

func (s *Server) mcpPromptStore(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := s.workspaceContext(w, r); !ok {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) billingPage(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := s.workspaceContext(w, r); !ok {
		return
	}
	// Billing is disabled on self-hosted instances, like upstream.
	http.Redirect(w, r, "/schedule/calendar", http.StatusFound)
}

// --- form helpers -----------------------------------------------------------

func formOrJSON(r *http.Request, keys ...string) (string, string) {
	var in map[string]any
	_ = decodeJSONBody(r, &in)
	out := make([]string, len(keys))
	for i, k := range keys {
		out[i] = stringField(in, k)
		if out[i] == "" {
			out[i] = r.PostFormValue(k)
		}
	}
	if len(out) == 1 {
		return out[0], ""
	}
	return out[0], out[1]
}

func formValue(r *http.Request, key string) string {
	if v := r.PostFormValue(key); v != "" {
		return v
	}
	var in map[string]any
	_ = decodeJSONBody(r, &in)
	return stringField(in, key)
}

func stringField(in map[string]any, key string) string {
	if in == nil {
		return ""
	}
	switch v := in[key].(type) {
	case string:
		return strings.TrimSpace(v)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	case bool:
		if v {
			return "1"
		}
		return "0"
	case []any:
		if len(v) > 0 {
			if s, ok := v[0].(string); ok {
				return s
			}
		}
	}
	return ""
}

func writeJSONStatus(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func sortStrings(v []string) {
	sort.Strings(v)
}
