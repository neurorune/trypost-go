package app

import (
	"context"
	"database/sql"
	"net/http"
	"strings"
)

// sharedKeys is advertised to Inertia with the response. Keeping the order
// stable matters only for debugging; the client treats it as a set.
var sharedKeys = []string{
	"errors", "name", "auth", "channels", "referralSources", "mcpPrompt",
	"usage", "features", "changelog", "changelogEntries", "flash", "applicationUrl", "env",
	"locale", "selfHosted", "connectablePlatforms", "contentTypeMediaRules",
	"defaultCropPresets", "plans", "legal", "languages", "aiEnabled",
	"googleAuthEnabled", "githubAuthEnabled", "toursEnabled", "mediaSources",
	"mediaUploadLimits", "composer",
}

func (s *Server) sharedProps(r *http.Request, sess *Session, u *User) map[string]any {
	flash := any([]any{})
	errorsProp := map[string]string{}
	if sess != nil {
		if len(sess.Flash) > 0 {
			flash = sess.Flash
		}
		if len(sess.Errors) > 0 {
			errorsProp = sess.Errors
		}
	}

	auth := map[string]any{
		"user":                  nil,
		"currentWorkspace":      nil,
		"workspaces":            []any{},
		"account":               nil,
		"plan":                  nil,
		"hasActiveSubscription": false,
		"subscriptionPastDue":   false,
	}
	channels := any([]any{})
	var changelog any

	if u != nil {
		auth["user"] = authUser(u)
		auth["hasActiveSubscription"] = true
		if w, err := s.currentWorkspace(r.Context(), u); err == nil {
			auth["currentWorkspace"] = s.authWorkspace(r.Context(), w, u)
			channels = s.sidebarChannels(r.Context(), w.ID)
		}
		if list, err := s.workspacesForUser(r.Context(), u.ID); err == nil && len(list) > 0 {
			items := make([]any, 0, len(list))
			for i := range list {
				items = append(items, s.workspaceSummary(r.Context(), &list[i]))
			}
			auth["workspaces"] = items
		}
		if a, err := s.accountByID(r.Context(), u.AccountID); err == nil {
			auth["account"] = map[string]any{"id": a.ID, "name": a.Name, "created_at": a.CreatedAt}
		}
		changelog = map[string]any{"latest": nil}
	}

	props := map[string]any{
		"errors":                errorsProp,
		"name":                  "TryPost.it",
		"auth":                  auth,
		"channels":              channels,
		"referralSources":       nil,
		"mcpPrompt":             map[string]any{"mcp_url": s.cfg.PublicURL + "/mcp/trypost"},
		"usage":                 nil,
		"features":              nil,
		"changelogEntries":      scrollPage(s.baseURL(r), 1, 25, 0, []any{}, "page"),
		"flash":                 flash,
		"applicationUrl":        s.cfg.PublicURL,
		"env":                   "production",
		"locale":                localeOf(u),
		"selfHosted":            true,
		"connectablePlatforms":  s.static["connectablePlatforms"],
		"contentTypeMediaRules": s.static["contentTypeMediaRules"],
		"defaultCropPresets":    s.static["defaultCropPresets"],
		"plans":                 []any{},
		"legal":                 s.static["legal"],
		"languages":             s.languages(),
		"aiEnabled":             false,
		"googleAuthEnabled":     false,
		"githubAuthEnabled":     false,
		"toursEnabled":          true,
	}
	if changelog != nil {
		props["changelog"] = changelog
	}
	if u != nil {
		props["mediaSources"] = s.static["mediaSources"]
		props["mediaUploadLimits"] = s.static["mediaUploadLimits"]
		if w, err := s.currentWorkspace(r.Context(), u); err == nil {
			props["composer"] = s.composerResource(r.Context(), w.ID)
		}
	}
	return props
}

// languages rewrites the captured flag URLs to the configured public origin.
func (s *Server) languages() any {
	raw, ok := s.static["languages"].([]any)
	if !ok {
		return []any{}
	}
	out := make([]any, 0, len(raw))
	for _, item := range raw {
		m, ok := item.(map[string]any)
		if !ok {
			out = append(out, item)
			continue
		}
		cp := make(map[string]any, len(m))
		for k, v := range m {
			if k == "flag" {
				if flag, ok := v.(string); ok {
					flag = strings.Replace(flag, "http://127.0.0.1:18080", s.cfg.PublicURL, 1)
					cp[k] = flag
					continue
				}
			}
			cp[k] = v
		}
		out = append(out, cp)
	}
	return out
}

// requireUser resolves the session user. Unauthenticated browser requests are
// redirected to the login page; Inertia requests receive a 409 so the client
// performs a full visit instead of swapping a page component.
func (s *Server) requireUser(w http.ResponseWriter, r *http.Request) (*User, bool) {
	sess := sessionFrom(r.Context())
	if sess == nil || sess.UserID == "" {
		// Inertia can follow a redirect for a GET visit, but not for an
		// XHR-style write, so those get 409 plus the location, matching the
		// Inertia middleware upstream uses.
		if isInertia(r) && r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("X-Inertia-Location", "/login")
			w.WriteHeader(http.StatusConflict)
			return nil, false
		}
		http.Redirect(w, r, "/login", http.StatusFound)
		return nil, false
	}
	u, err := s.userByID(r.Context(), sess.UserID)
	if err != nil {
		if err == sql.ErrNoRows {
			sess.UserID = ""
			sess.dirty = true
		}
		http.Redirect(w, r, "/login", http.StatusFound)
		return nil, false
	}
	return u, true
}

// composerResource carries the workspace data every composer open needs.
func (s *Server) composerResource(ctx context.Context, workspaceID string) map[string]any {
	accounts := map[string]any{}
	rows, err := s.db.Query(ctx,
		`SELECT id, platform, COALESCE(timezone,''), COALESCE(posting_schedule,'') FROM social_accounts WHERE workspace_id = ?`, workspaceID)
	if err == nil {
		for rows.Next() {
			var id, platform, tz, schedule string
			if rows.Scan(&id, &platform, &tz, &schedule) != nil {
				continue
			}
			var scheduleProp any
			if parsed := jsonText(schedule); parsed != nil {
				scheduleProp = parsed
			}
			accounts[id] = map[string]any{
				"timezone":             nullableString(tz),
				"posting_schedule":     scheduleProp,
				"has_posting_schedule": strings.TrimSpace(schedule) != "" && strings.TrimSpace(schedule) != "null",
				"platform_config":      platformConfigFor(id, platform),
			}
		}
		rows.Close()
	}

	signatures := []any{}
	if rows, err := s.db.Query(ctx, `SELECT id, name, content FROM workspace_signatures WHERE workspace_id = ? ORDER BY created_at`, workspaceID); err == nil {
		for rows.Next() {
			var id, name, content string
			if rows.Scan(&id, &name, &content) == nil {
				signatures = append(signatures, map[string]any{"id": id, "name": name, "content": content})
			}
		}
		rows.Close()
	}

	labels := []any{}
	if rows, err := s.db.Query(ctx, `SELECT id, name, color FROM workspace_labels WHERE workspace_id = ? ORDER BY name`, workspaceID); err == nil {
		for rows.Next() {
			var id, name, color string
			if rows.Scan(&id, &name, &color) == nil {
				labels = append(labels, map[string]any{"id": id, "name": name, "color": color})
			}
		}
		rows.Close()
	}

	return map[string]any{"accounts": accounts, "signatures": signatures, "labels": labels}
}

// platformConfigFor builds the composer platform config for a bare account row.
func platformConfigFor(id, platform string) map[string]any {
	cfg, ok := platformConfigs[platform]
	if !ok {
		cfg = platformConfigs["bluesky"]
	}
	return platformConfigMap(id, platform, cfg)
}
