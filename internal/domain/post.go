package domain

import (
	"encoding/json"
	"strings"
	"time"
)

// PostStatus is the editorial status shown in the calendar and composer.
type PostStatus string

const (
	StatusDraft           PostStatus = "draft"
	StatusPendingApproval PostStatus = "pending_approval"
	StatusScheduled       PostStatus = "scheduled"
	StatusPublishing      PostStatus = "publishing"
	StatusPublished       PostStatus = "published"
	StatusFailed          PostStatus = "failed"
)

// Settled reports whether the post reached a final editorial state.
func (s PostStatus) Settled() bool {
	return s == StatusPublished || s == StatusFailed
}

// PublishStatus tracks the network side of a post independently from the
// editorial status, exactly like the original `publish_status` column.
type PublishStatus string

const (
	PublishPending    PublishStatus = "pending"
	PublishPublishing PublishStatus = "publishing"
	PublishRetrying   PublishStatus = "retrying"
	PublishPublished  PublishStatus = "published"
	PublishFailed     PublishStatus = "failed"
	PublishRejected   PublishStatus = "rejected"
	PublishDeleted    PublishStatus = "deleted"
)

// InFlight reports whether the worker may still pick the post up.
func (s PublishStatus) InFlight() bool {
	return s == PublishPending || s == PublishRetrying || s == PublishPublishing
}

// ScheduleMode explains how the scheduled time was chosen.
type ScheduleMode string

const (
	ScheduleCustom ScheduleMode = "custom"
	ScheduleQueue  ScheduleMode = "queue"
)

// CreatedVia records how a post entered the system.
type CreatedVia string

const (
	CreatedViaWeb       CreatedVia = "web"
	CreatedViaAPI       CreatedVia = "api"
	CreatedViaMCP       CreatedVia = "mcp"
	CreatedViaRepurpose CreatedVia = "repurpose"
)

// Media is the portable, provider-agnostic media reference stored on a post.
// Only the remote URL and display metadata are needed to publish; the binary
// is fetched by the publisher at send time and never buffered in memory.
type Media struct {
	ID               string         `json:"id,omitempty"`
	URL              string         `json:"url"`
	Path             string         `json:"path,omitempty"`
	Type             string         `json:"type,omitempty"` // image, video, document
	MIME             string         `json:"mime_type,omitempty"`
	OriginalFilename string         `json:"original_filename,omitempty"`
	Alt              string         `json:"alt,omitempty"`
	Size             int64          `json:"size,omitempty"`
	Meta             map[string]any `json:"meta,omitempty"`
}

// IsImage reports whether the media should be treated as an image.
func (m Media) IsImage() bool {
	if m.Type != "" {
		return m.Type == "image"
	}
	return strings.HasPrefix(m.MIME, "image/")
}

// IsVideo reports whether the media should be treated as a video.
func (m Media) IsVideo() bool {
	if m.Type != "" {
		return m.Type == "video"
	}
	return strings.HasPrefix(m.MIME, "video/")
}

// Post is one scheduled message targeting exactly one channel. The original
// application started with a posts table plus a post_platforms table and later
// collapsed them into this shape; the Go port starts from the final model.
type Post struct {
	ID               string         `json:"id"`
	WorkspaceID      string         `json:"workspace_id"`
	SocialAccountID  *string        `json:"channel_id,omitempty"`
	Platform         Platform       `json:"platform"`
	PlatformName     string         `json:"platform_name,omitempty"`
	PlatformUsername string         `json:"platform_username,omitempty"`
	Content          string         `json:"content"`
	Media            []Media        `json:"media"`
	Status           PostStatus     `json:"status"`
	PublishStatus    PublishStatus  `json:"publish_status"`
	ScheduleMode     ScheduleMode   `json:"schedule_mode"`
	ContentType      string         `json:"content_type,omitempty"`
	Meta             map[string]any `json:"meta"`
	ScheduledAt      *time.Time     `json:"scheduled_at,omitempty"`
	PublishedAt      *time.Time     `json:"published_at,omitempty"`
	PlatformPostID   string         `json:"platform_post_id,omitempty"`
	PlatformURL      string         `json:"platform_url,omitempty"`
	ErrorMessage     string         `json:"error_message,omitempty"`
	ErrorCategory    string         `json:"error_category,omitempty"`
	Attempts         int            `json:"attempts"`
	MaxAttempts      int            `json:"max_attempts"`
	RetryAt          *time.Time     `json:"retry_at,omitempty"`
	CreatedVia       CreatedVia     `json:"created_via"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
}

// Editable reports whether the post may still be changed or rescheduled.
func (p *Post) Editable() bool {
	return p.PublishStatus != PublishPublished && p.Status != StatusPublished && p.Status != StatusPublishing
}

// Due reports whether the worker should attempt this post at now.
func (p *Post) Due(now time.Time) bool {
	if p.Status != StatusScheduled {
		return false
	}
	if p.PublishStatus != PublishPending && p.PublishStatus != PublishRetrying {
		return false
	}
	if p.ScheduledAt == nil || p.ScheduledAt.After(now) {
		return false
	}
	return p.RetryAt == nil || !p.RetryAt.After(now)
}

// Channel is a connected social account.
type Channel struct {
	ID             string         `json:"id"`
	WorkspaceID    string         `json:"workspace_id"`
	Platform       Platform       `json:"platform"`
	PlatformUserID string         `json:"platform_user_id"`
	Username       string         `json:"username"`
	DisplayName    string         `json:"display_name"`
	AvatarURL      string         `json:"avatar_url,omitempty"`
	Status         string         `json:"status"`
	ErrorMessage   string         `json:"error_message,omitempty"`
	Disabled       bool           `json:"disabled"`
	Meta           map[string]any `json:"meta"`
	Scopes         []string       `json:"scopes,omitempty"`
	TokenExpiresAt *time.Time     `json:"token_expires_at,omitempty"`
	LastUsedAt     *time.Time     `json:"last_used_at,omitempty"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`

	// AccessToken and RefreshToken are decrypted by the store and never
	// serialized to API clients or logs.
	AccessToken  string `json:"-"`
	RefreshToken string `json:"-"`
}

// Channel status values.
const (
	ChannelConnected    = "connected"
	ChannelDisconnected = "disconnected"
	ChannelTokenExpired = "token_expired"
)

// Workspace groups channels, posts and members.
type Workspace struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Timezone  string    `json:"timezone"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// APIToken is a hashed bearer token scoped to one workspace.
type APIToken struct {
	ID          string     `json:"id"`
	WorkspaceID string     `json:"workspace_id"`
	Name        string     `json:"name"`
	Scopes      []string   `json:"scopes"`
	LastUsedAt  *time.Time `json:"last_used_at,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

// HasScope reports whether the token grants scope. The wildcard "*" grants
// everything.
func (t *APIToken) HasScope(scope string) bool {
	for _, s := range t.Scopes {
		if s == "*" || s == scope {
			return true
		}
	}
	return false
}

// PostFilter narrows a post listing.
type PostFilter struct {
	Status          []PostStatus
	PublishStatus   []PublishStatus
	SocialAccountID string
	Limit           int
	Offset          int
}

// Normalize clamps pagination to safe bounds.
func (f *PostFilter) Normalize() {
	if f.Limit <= 0 {
		f.Limit = 50
	}
	if f.Limit > 200 {
		f.Limit = 200
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
}

// PostPage is a page of posts with the unpaginated total.
type PostPage struct {
	Posts []Post `json:"posts"`
	Total int    `json:"total"`
}

// MarshalJSON keeps a nil media slice encoded as [] instead of null.
func (p Post) MarshalJSON() ([]byte, error) {
	type alias Post
	copy := alias(p)
	if copy.Media == nil {
		copy.Media = []Media{}
	}
	if copy.Meta == nil {
		copy.Meta = map[string]any{}
	}
	return json.Marshal(copy)
}
