package app

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID                 string
	Name               string
	Email              string
	EmailVerifiedAt    string
	Password           string
	GoogleID           string
	GitHubID           string
	AccountID          string
	CurrentWorkspaceID string
	Locale             string
	Timezone           string
	Theme              string
	TimeFormat         string
	WeekStartsOn       string
	DefaultPostAction  string
	CreatedAt          string
	UpdatedAt          string
}

type Account struct {
	ID        string
	OwnerID   string
	Name      string
	PlanID    string
	CreatedAt string
	UpdatedAt string
}

type Workspace struct {
	ID        string
	AccountID string
	UserID    string
	Name      string
	CreatedAt string
	UpdatedAt string
}

type SocialAccount struct {
	ID              string
	WorkspaceID     string
	Platform        string
	PlatformUserID  string
	Username        string
	DisplayName     string
	AvatarURL       string
	Status          string
	AccessToken     string
	RefreshToken    string
	TokenExpiresAt  string
	Scopes          string
	Meta            string
	ErrorMessage    string
	DisconnectedAt  string
	LastUsedAt      string
	LastVerifiedAt  string
	Timezone        string
	PostingGoal     string
	PostingSchedule string
	Position        int
	CreatedAt       string
	UpdatedAt       string
}

func newID() string {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.NewString()
	}
	return id.String()
}

func nowISO() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}

func dbISO(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

func nullString(s sql.NullString) string {
	if s.Valid {
		return s.String
	}
	return ""
}

func (s *Server) userByID(ctx context.Context, id string) (*User, error) {
	if id == "" {
		return nil, sql.ErrNoRows
	}
	var u User
	err := s.db.QueryRow(ctx,
		`SELECT id, name, email, COALESCE(email_verified_at,''), COALESCE(password,''),
		        COALESCE(google_id,''), COALESCE(github_id,''), COALESCE(account_id,''),
		        COALESCE(current_workspace_id,''), locale, timezone, theme, time_format,
		        week_starts_on, default_post_action, COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM users WHERE id = ?`, id).
		Scan(&u.ID, &u.Name, &u.Email, &u.EmailVerifiedAt, &u.Password, &u.GoogleID, &u.GitHubID,
			&u.AccountID, &u.CurrentWorkspaceID, &u.Locale, &u.Timezone, &u.Theme, &u.TimeFormat,
			&u.WeekStartsOn, &u.DefaultPostAction, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *Server) userByEmail(ctx context.Context, email string) (*User, error) {
	if email == "" {
		return nil, sql.ErrNoRows
	}
	var id string
	err := s.db.QueryRow(ctx, `SELECT id FROM users WHERE email = ?`, strings.ToLower(email)).Scan(&id)
	if err != nil {
		return nil, err
	}
	return s.userByID(ctx, id)
}

func (s *Server) accountByID(ctx context.Context, id string) (*Account, error) {
	var a Account
	err := s.db.QueryRow(ctx,
		`SELECT id, COALESCE(owner_id,''), name, COALESCE(plan_id,''), COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM accounts WHERE id = ?`, id).
		Scan(&a.ID, &a.OwnerID, &a.Name, &a.PlanID, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *Server) workspaceByID(ctx context.Context, id string) (*Workspace, error) {
	var w Workspace
	err := s.db.QueryRow(ctx,
		`SELECT id, account_id, COALESCE(user_id,''), name, COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM workspaces WHERE id = ?`, id).
		Scan(&w.ID, &w.AccountID, &w.UserID, &w.Name, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &w, nil
}

func (s *Server) currentWorkspace(ctx context.Context, u *User) (*Workspace, error) {
	if u == nil || u.CurrentWorkspaceID == "" {
		return nil, sql.ErrNoRows
	}
	return s.workspaceByID(ctx, u.CurrentWorkspaceID)
}

func (s *Server) workspacesForUser(ctx context.Context, userID string) ([]Workspace, error) {
	rows, err := s.db.Query(ctx,
		`SELECT w.id, w.account_id, COALESCE(w.user_id,''), w.name, COALESCE(w.created_at,''), COALESCE(w.updated_at,'')
		 FROM workspaces w JOIN user_workspace uw ON uw.workspace_id = w.id
		 WHERE uw.user_id = ? ORDER BY w.created_at`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Workspace
	for rows.Next() {
		var w Workspace
		if err := rows.Scan(&w.ID, &w.AccountID, &w.UserID, &w.Name, &w.CreatedAt, &w.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

func (s *Server) workspaceMembership(ctx context.Context, userID, workspaceID string) (isAdmin, requiresApproval bool, err error) {
	var admin, approval int
	err = s.db.QueryRow(ctx,
		`SELECT is_admin, requires_approval FROM user_workspace WHERE user_id = ? AND workspace_id = ?`,
		userID, workspaceID).Scan(&admin, &approval)
	return admin != 0, approval != 0, err
}

func (s *Server) socialAccounts(ctx context.Context, workspaceID string) ([]SocialAccount, error) {
	rows, err := s.db.Query(ctx,
		`SELECT id, workspace_id, platform, platform_user_id, COALESCE(username,''),
		        COALESCE(display_name,''), COALESCE(avatar_url,''), status,
		        COALESCE(token_expires_at,''), COALESCE(scopes,''), COALESCE(meta,''),
		        COALESCE(error_message,''), COALESCE(disconnected_at,''), COALESCE(last_used_at,''),
		        COALESCE(last_verified_at,''), COALESCE(timezone,'UTC'), COALESCE(posting_goal,''),
		        COALESCE(posting_schedule,''), position,
		        COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM social_accounts WHERE workspace_id = ? ORDER BY position, created_at`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SocialAccount
	for rows.Next() {
		var a SocialAccount
		if err := rows.Scan(&a.ID, &a.WorkspaceID, &a.Platform, &a.PlatformUserID, &a.Username,
			&a.DisplayName, &a.AvatarURL, &a.Status, &a.TokenExpiresAt, &a.Scopes, &a.Meta,
			&a.ErrorMessage, &a.DisconnectedAt, &a.LastUsedAt, &a.LastVerifiedAt, &a.Timezone,
			&a.PostingGoal, &a.PostingSchedule, &a.Position, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Server) socialAccountByID(ctx context.Context, id string) (*SocialAccount, error) {
	var a SocialAccount
	err := s.db.QueryRow(ctx,
		`SELECT id, workspace_id, platform, platform_user_id, COALESCE(username,''),
		        COALESCE(display_name,''), COALESCE(avatar_url,''), status,
		        COALESCE(access_token,''), COALESCE(refresh_token,''),
		        COALESCE(token_expires_at,''), COALESCE(scopes,''), COALESCE(meta,''),
		        COALESCE(error_message,''), COALESCE(disconnected_at,''), COALESCE(last_used_at,''),
		        COALESCE(last_verified_at,''), COALESCE(timezone,'UTC'), COALESCE(posting_goal,''),
		        COALESCE(posting_schedule,''), position,
		        COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM social_accounts WHERE id = ?`, id).
		Scan(&a.ID, &a.WorkspaceID, &a.Platform, &a.PlatformUserID, &a.Username,
			&a.DisplayName, &a.AvatarURL, &a.Status, &a.AccessToken, &a.RefreshToken,
			&a.TokenExpiresAt, &a.Scopes, &a.Meta,
			&a.ErrorMessage, &a.DisconnectedAt, &a.LastUsedAt, &a.LastVerifiedAt, &a.Timezone,
			&a.PostingGoal, &a.PostingSchedule, &a.Position, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// authUser builds the AuthUserResource payload shared with every Inertia page.
func authUser(u *User) map[string]any {
	firstName := u.Name
	if i := strings.IndexAny(firstName, " \t"); i > 0 {
		firstName = firstName[:i]
	}
	return map[string]any{
		"id":                   u.ID,
		"name":                 u.Name,
		"first_name":           firstName,
		"email":                u.Email,
		"has_photo":            false,
		"photo_url":            nil,
		"timezone":             u.Timezone,
		"theme":                u.Theme,
		"time_format":          u.TimeFormat,
		"week_starts_on":       u.WeekStartsOn,
		"default_post_action":  u.DefaultPostAction,
		"email_verified_at":    nullableString(u.EmailVerifiedAt),
		"current_workspace_id": nullableString(u.CurrentWorkspaceID),
		"created_at":           u.CreatedAt,
		"updated_at":           u.UpdatedAt,
	}
}

func nullableString(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// authWorkspace matches AuthWorkspaceResource::make().
func (s *Server) authWorkspace(ctx context.Context, w *Workspace, u *User) map[string]any {
	isOwner := w.UserID == u.ID
	isAdmin, requiresApproval, _ := s.workspaceMembership(ctx, u.ID, w.ID)
	return map[string]any{
		"id":                w.ID,
		"name":              w.Name,
		"logo_url":          s.workspaceLogoURL(ctx, w.ID),
		"created_at":        w.CreatedAt,
		"is_owner":          isOwner,
		"is_admin":          isAdmin || isOwner,
		"requires_approval": requiresApproval,
	}
}

func (s *Server) workspaceSummary(ctx context.Context, w *Workspace) map[string]any {
	return map[string]any{"id": w.ID, "name": w.Name, "logo_url": s.workspaceLogoURL(ctx, w.ID)}
}

// workspaceDetail matches the Eloquent model serialization the settings pages
// receive, including the nested account.
func (s *Server) workspaceDetail(ctx context.Context, w *Workspace) map[string]any {
	out := map[string]any{
		"id":         w.ID,
		"account_id": w.AccountID,
		"user_id":    nullableString(w.UserID),
		"name":       w.Name,
		"created_at": w.CreatedAt,
		"updated_at": w.UpdatedAt,
		"has_logo":   s.workspaceLogoURL(ctx, w.ID) != nil,
		"logo_url":   s.workspaceLogoURL(ctx, w.ID),
		"media":      []any{},
	}
	if a, err := s.accountByID(ctx, w.AccountID); err == nil {
		account := map[string]any{
			"id":                         a.ID,
			"owner_id":                   nullableString(a.OwnerID),
			"name":                       a.Name,
			"plan_id":                    nullableString(a.PlanID),
			"stripe_id":                  nil,
			"pm_type":                    nil,
			"pm_last_four":               nil,
			"trial_ends_at":              nil,
			"created_at":                 a.CreatedAt,
			"updated_at":                 a.UpdatedAt,
			"onboarding_completed_at":    nil,
			"onboarding_dismissed_at":    nil,
			"onboarding_skipped_steps":   nil,
			"lifecycle_stage":            nil,
			"lifecycle_stage_changed_at": nil,
			"activated_at":               nil,
			"first_paid_at":              nil,
		}
		out["account"] = account
	}
	return out
}

// fullUserResource serializes every column the workspace owner block exposes.
func fullUserResource(u *User) map[string]any {
	return map[string]any{
		"id":                      u.ID,
		"name":                    u.Name,
		"email":                   u.Email,
		"email_verified_at":       nullableString(u.EmailVerifiedAt),
		"google_id":               nullableString(u.GoogleID),
		"two_factor_confirmed_at": nil,
		"account_id":              nullableString(u.AccountID),
		"current_workspace_id":    nullableString(u.CurrentWorkspaceID),
		"created_at":              u.CreatedAt,
		"updated_at":              u.UpdatedAt,
		"utm_source":              nil,
		"utm_medium":              nil,
		"utm_campaign":            nil,
		"utm_term":                nil,
		"utm_content":             nil,
		"github_id":               nullableString(u.GitHubID),
		"registration_ip":         nil,
		"persona":                 nil,
		"goals":                   nil,
		"referral_source":         nil,
		"gclid":                   nil,
		"fbclid":                  nil,
		"li_fat_id":               nil,
		"ttclid":                  nil,
		"rdt_cid":                 nil,
		"epik":                    nil,
		"locale":                  u.Locale,
		"timezone":                u.Timezone,
		"theme":                   u.Theme,
		"time_format":             u.TimeFormat,
		"week_starts_on":          u.WeekStartsOn,
		"default_post_action":     u.DefaultPostAction,
		"previous_software":       nil,
		"has_photo":               false,
		"photo_url":               nil,
	}
}

// sidebarChannel is the compact shape the sidebar expects for a connected
// social account. The full resource is added when channels are implemented.
func (s *Server) sidebarChannels(ctx context.Context, workspaceID string) []any {
	accounts, err := s.socialAccounts(ctx, workspaceID)
	if err != nil {
		return []any{}
	}
	out := make([]any, 0, len(accounts))
	for _, a := range accounts {
		var scheduled int
		_ = s.db.QueryRow(ctx,
			`SELECT COUNT(*) FROM posts WHERE workspace_id = ? AND social_account_id = ? AND status = 'scheduled'`,
			workspaceID, a.ID).Scan(&scheduled)
		out = append(out, map[string]any{
			"id":                    a.ID,
			"platform":              a.Platform,
			"network":               platformNetwork(a.Platform),
			"username":              a.Username,
			"display_name":          nullableString(a.DisplayName),
			"display_label":         a.displayLabel(),
			"handle_label":          a.handleLabel(),
			"avatar_url":            nullableString(a.AvatarURL),
			"verified_badge":        a.verifiedBadge(),
			"status":                a.Status,
			"timezone":              timezoneOrUTC(a.Timezone),
			"scheduled_posts_count": scheduled,
		})
	}
	return out
}
