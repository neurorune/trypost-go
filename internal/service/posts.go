// Package service contains the application rules shared by the HTTP API and
// the MCP server. Handlers stay thin; the worker uses the same store but its
// own retry policy.
package service

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/neurorune/trypost-go/internal/domain"
	"github.com/neurorune/trypost-go/internal/store"
)

// Posts implements post creation, editing and scheduling.
type Posts struct {
	store       store.Store
	now         func() time.Time
	maxAttempts int
}

// NewPosts builds the post service. now is injectable so scheduling tests do
// not sleep.
func NewPosts(st store.Store, maxAttempts int, now func() time.Time) *Posts {
	if now == nil {
		now = time.Now
	}
	if maxAttempts < 1 {
		maxAttempts = 5
	}
	return &Posts{store: st, now: now, maxAttempts: maxAttempts}
}

// CreateInput is one post to create.
type CreateInput struct {
	ChannelID   string
	Content     string
	Media       []domain.Media
	ScheduledAt *time.Time
	Mode        string // draft, schedule, now
	ContentType string
	Meta        map[string]any
	CreatedVia  domain.CreatedVia
}

// UpdateInput uses pointers to distinguish "not provided" from "set to zero".
type UpdateInput struct {
	Content     *string
	Media       *[]domain.Media
	ScheduledAt *time.Time
	Mode        *string
	ContentType *string
	Meta        map[string]any
}

// Create validates and persists one post.
func (s *Posts) Create(ctx context.Context, workspaceID string, in CreateInput) (*domain.Post, error) {
	post, err := s.build(ctx, workspaceID, in)
	if err != nil {
		return nil, err
	}
	if err := s.store.CreatePosts(ctx, []domain.Post{*post}); err != nil {
		return nil, err
	}
	return s.store.GetPost(ctx, workspaceID, post.ID)
}

// build validates an input and returns the post to persist.
func (s *Posts) build(ctx context.Context, workspaceID string, in CreateInput) (*domain.Post, error) {
	if strings.TrimSpace(in.ChannelID) == "" {
		return nil, domain.Invalid("channel_id", "channel_id is required")
	}
	channel, err := s.store.GetChannel(ctx, workspaceID, in.ChannelID)
	if err != nil {
		return nil, err
	}
	if channel.Disabled || channel.Status == domain.ChannelDisconnected || channel.Status == domain.ChannelTokenExpired {
		return nil, domain.Invalid("channel_id", "channel is not connected")
	}
	if err := domain.ValidateContent(channel.Platform, in.Content, in.Media); err != nil {
		return nil, err
	}

	now := s.now().UTC()
	post := domain.Post{
		ID:               uuid.NewString(),
		WorkspaceID:      workspaceID,
		SocialAccountID:  &channel.ID,
		Platform:         channel.Platform,
		PlatformName:     displayName(channel),
		PlatformUsername: channel.Username,
		Content:          in.Content,
		Media:            in.Media,
		Status:           domain.StatusDraft,
		PublishStatus:    domain.PublishPending,
		ScheduleMode:     domain.ScheduleCustom,
		ContentType:      in.ContentType,
		Meta:             in.Meta,
		MaxAttempts:      s.maxAttempts,
		CreatedVia:       in.CreatedVia,
	}
	if post.CreatedVia == "" {
		post.CreatedVia = domain.CreatedViaAPI
	}
	if post.Meta == nil {
		post.Meta = map[string]any{}
	}
	if post.Media == nil {
		post.Media = []domain.Media{}
	}
	if post.ContentType == "" {
		post.ContentType = defaultContentType(channel.Platform)
	}

	mode := strings.ToLower(strings.TrimSpace(in.Mode))
	if mode == "" && in.ScheduledAt != nil {
		// Sending only a time is the common API/MCP shape; treat it as a
		// schedule instead of silently creating a draft.
		mode = "schedule"
	}
	switch mode {
	case "", "draft":
		// stays a draft
	case "schedule":
		if in.ScheduledAt == nil {
			return nil, domain.Invalid("scheduled_at", "scheduled_at is required when mode is schedule")
		}
		post.Status = domain.StatusScheduled
		at := in.ScheduledAt.UTC()
		post.ScheduledAt = &at
	case "now":
		post.Status = domain.StatusScheduled
		at := now
		post.ScheduledAt = &at
	case "queue":
		return nil, domain.Invalid("mode", "queue mode is not implemented yet; send scheduled_at instead")
	default:
		return nil, domain.Invalid("mode", "mode must be draft, schedule or now")
	}

	return &post, nil
}

// CreateBatch validates every post before writing any of them, then inserts
// the batch atomically.
func (s *Posts) CreateBatch(ctx context.Context, workspaceID string, inputs []CreateInput) ([]domain.Post, error) {
	if len(inputs) == 0 {
		return nil, domain.Invalid("posts", "posts must not be empty")
	}
	if len(inputs) > 100 {
		return nil, domain.Invalid("posts", "at most 100 posts per batch")
	}
	posts := make([]domain.Post, 0, len(inputs))
	for i, in := range inputs {
		post, err := s.build(ctx, workspaceID, in)
		if err != nil {
			if v, ok := err.(*domain.ValidationError); ok {
				v.Field = "posts[" + itoa(i) + "]." + v.Field
			}
			return nil, err
		}
		posts = append(posts, *post)
	}
	if err := s.store.CreatePosts(ctx, posts); err != nil {
		return nil, err
	}
	return posts, nil
}

// Get returns one post from the workspace.
func (s *Posts) Get(ctx context.Context, workspaceID, id string) (*domain.Post, error) {
	return s.store.GetPost(ctx, workspaceID, id)
}

// List returns a filtered page.
func (s *Posts) List(ctx context.Context, workspaceID string, filter domain.PostFilter) (domain.PostPage, error) {
	filter.Normalize()
	return s.store.ListPosts(ctx, workspaceID, filter)
}

// Update edits a draft, scheduled or failed post.
func (s *Posts) Update(ctx context.Context, workspaceID, id string, in UpdateInput) (*domain.Post, error) {
	post, err := s.store.GetPost(ctx, workspaceID, id)
	if err != nil {
		return nil, err
	}
	if !post.Editable() {
		return nil, domain.ErrConflict
	}

	content := post.Content
	if in.Content != nil {
		content = *in.Content
	}
	media := post.Media
	if in.Media != nil {
		media = *in.Media
	}
	if err := domain.ValidateContent(post.Platform, content, media); err != nil {
		return nil, err
	}
	post.Content = content
	post.Media = media
	if post.Media == nil {
		post.Media = []domain.Media{}
	}
	if in.ContentType != nil {
		post.ContentType = *in.ContentType
	}
	if in.Meta != nil {
		post.Meta = in.Meta
	}

	if in.Mode != nil {
		switch strings.ToLower(strings.TrimSpace(*in.Mode)) {
		case "draft":
			post.Status = domain.StatusDraft
			post.PublishStatus = domain.PublishPending
			post.ScheduledAt = nil
			post.RetryAt = nil
		case "schedule":
			if in.ScheduledAt == nil && post.ScheduledAt == nil {
				return nil, domain.Invalid("scheduled_at", "scheduled_at is required when mode is schedule")
			}
			post.Status = domain.StatusScheduled
			post.PublishStatus = domain.PublishPending
			post.RetryAt = nil
			post.Attempts = 0
			post.ErrorMessage = ""
			post.ErrorCategory = ""
		case "now":
			at := s.now().UTC()
			post.Status = domain.StatusScheduled
			post.PublishStatus = domain.PublishPending
			post.ScheduledAt = &at
			post.RetryAt = nil
			post.Attempts = 0
			post.ErrorMessage = ""
			post.ErrorCategory = ""
		default:
			return nil, domain.Invalid("mode", "mode must be draft, schedule or now")
		}
	}
	if in.ScheduledAt != nil {
		at := in.ScheduledAt.UTC()
		post.ScheduledAt = &at
		if post.Status == domain.StatusDraft {
			post.Status = domain.StatusScheduled
		}
	}
	if post.Status == domain.StatusScheduled && post.ScheduledAt == nil {
		return nil, domain.Invalid("scheduled_at", "scheduled_at is required for a scheduled post")
	}

	if err := s.store.UpdatePost(ctx, post); err != nil {
		return nil, err
	}
	return s.store.GetPost(ctx, workspaceID, id)
}

// PublishNow makes a post due immediately. The worker still does the network
// call, so the HTTP request stays fast and failures keep the same retry rules
// as scheduled posts.
func (s *Posts) PublishNow(ctx context.Context, workspaceID, id string) (*domain.Post, error) {
	post, err := s.store.GetPost(ctx, workspaceID, id)
	if err != nil {
		return nil, err
	}
	if post.SocialAccountID == nil {
		return nil, domain.ErrConflict
	}
	if post.PublishStatus == domain.PublishPublished || post.Status == domain.StatusPublished {
		return nil, domain.ErrConflict
	}
	if post.Status == domain.StatusPublishing || post.PublishStatus == domain.PublishPublishing {
		return nil, domain.ErrConflict
	}
	now := s.now().UTC()
	post.Status = domain.StatusScheduled
	post.PublishStatus = domain.PublishPending
	post.ScheduledAt = &now
	post.RetryAt = nil
	post.Attempts = 0
	post.ErrorMessage = ""
	post.ErrorCategory = ""
	if err := s.store.UpdatePost(ctx, post); err != nil {
		return nil, err
	}
	return s.store.GetPost(ctx, workspaceID, id)
}

// Delete removes a post. Published posts are kept as history.
func (s *Posts) Delete(ctx context.Context, workspaceID, id string) error {
	post, err := s.store.GetPost(ctx, workspaceID, id)
	if err != nil {
		return err
	}
	if post.PublishStatus == domain.PublishPublished {
		return domain.ErrConflict
	}
	return s.store.DeletePost(ctx, workspaceID, id)
}

func displayName(ch *domain.Channel) string {
	if ch.DisplayName != "" {
		return ch.DisplayName
	}
	return ch.Username
}

func defaultContentType(p domain.Platform) string {
	switch p {
	case domain.PlatformX:
		return "x_post"
	case domain.PlatformLinkedIn:
		return "linkedin_post"
	case domain.PlatformLinkedInPage:
		return "linkedin_page_post"
	case domain.PlatformFacebook:
		return "facebook_post"
	case domain.PlatformThreads:
		return "threads_post"
	case domain.PlatformBluesky:
		return "bluesky_post"
	case domain.PlatformMastodon:
		return "mastodon_post"
	case domain.PlatformTelegram:
		return "telegram_post"
	case domain.PlatformDiscord:
		return "discord_message"
	case domain.PlatformPinterest:
		return "pinterest_pin"
	case domain.PlatformInstagram, domain.PlatformInstagramFB:
		return "instagram_feed"
	case domain.PlatformTikTok:
		return "tiktok_video"
	case domain.PlatformYouTube:
		return "youtube_short"
	case domain.PlatformGoogleBusiness:
		return "google_business_post"
	}
	return ""
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var buf [20]byte
	pos := len(buf)
	for i > 0 {
		pos--
		buf[pos] = byte('0' + i%10)
		i /= 10
	}
	return string(buf[pos:])
}
