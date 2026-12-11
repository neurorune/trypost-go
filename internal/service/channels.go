package service

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/neurorune/trypost-go/internal/domain"
	"github.com/neurorune/trypost-go/internal/store"
)

// Channels manages connected social accounts.
type Channels struct {
	store store.Store
}

// NewChannels builds the channel service.
func NewChannels(st store.Store) *Channels { return &Channels{store: st} }

// CreateChannelInput connects an account with credentials obtained by the
// self-hosted operator (or by a future OAuth callback).
type CreateChannelInput struct {
	Platform       domain.Platform
	PlatformUserID string
	Username       string
	DisplayName    string
	AvatarURL      string
	AccessToken    string
	RefreshToken   string
	TokenExpiresAt *time.Time
	Scopes         []string
	Meta           map[string]any
}

// Create validates and stores a channel. Tokens are encrypted by the store.
func (s *Channels) Create(ctx context.Context, workspaceID string, in CreateChannelInput) (*domain.Channel, error) {
	if !in.Platform.Valid() {
		return nil, domain.Invalid("platform", "unknown platform")
	}
	if strings.TrimSpace(in.AccessToken) == "" {
		return nil, domain.Invalid("access_token", "access_token is required")
	}
	if strings.TrimSpace(in.PlatformUserID) == "" {
		return nil, domain.Invalid("platform_user_id", "platform_user_id is required")
	}
	ch := &domain.Channel{
		ID:             uuid.NewString(),
		WorkspaceID:    workspaceID,
		Platform:       in.Platform,
		PlatformUserID: in.PlatformUserID,
		Username:       in.Username,
		DisplayName:    in.DisplayName,
		AvatarURL:      in.AvatarURL,
		AccessToken:    in.AccessToken,
		RefreshToken:   in.RefreshToken,
		TokenExpiresAt: in.TokenExpiresAt,
		Scopes:         in.Scopes,
		Meta:           in.Meta,
		Status:         domain.ChannelConnected,
	}
	if ch.Meta == nil {
		ch.Meta = map[string]any{}
	}
	if ch.Scopes == nil {
		ch.Scopes = []string{}
	}
	if err := s.store.CreateChannel(ctx, ch); err != nil {
		return nil, err
	}
	return s.store.GetChannel(ctx, workspaceID, ch.ID)
}

// List returns every channel in a workspace.
func (s *Channels) List(ctx context.Context, workspaceID string) ([]domain.Channel, error) {
	return s.store.ListChannels(ctx, workspaceID)
}

// Get returns one channel.
func (s *Channels) Get(ctx context.Context, workspaceID, id string) (*domain.Channel, error) {
	return s.store.GetChannel(ctx, workspaceID, id)
}

// UpdateChannelInput edits mutable channel fields. Nil means "leave alone";
// empty token strings also mean "leave alone" so a metadata edit cannot wipe
// credentials.
type UpdateChannelInput struct {
	Username       *string        `json:"username"`
	DisplayName    *string        `json:"display_name"`
	AvatarURL      *string        `json:"avatar_url"`
	AccessToken    *string        `json:"access_token"`
	RefreshToken   *string        `json:"refresh_token"`
	TokenExpiresAt *time.Time     `json:"token_expires_at"`
	Scopes         []string       `json:"scopes"`
	Meta           map[string]any `json:"meta"`
	Status         *string        `json:"status"`
	Disabled       *bool          `json:"disabled"`
}

// Update merges the input into the stored channel.
func (s *Channels) Update(ctx context.Context, workspaceID, id string, in UpdateChannelInput) (*domain.Channel, error) {
	ch, err := s.store.GetChannel(ctx, workspaceID, id)
	if err != nil {
		return nil, err
	}
	if in.Username != nil {
		ch.Username = *in.Username
	}
	if in.DisplayName != nil {
		ch.DisplayName = *in.DisplayName
	}
	if in.AvatarURL != nil {
		ch.AvatarURL = *in.AvatarURL
	}
	if in.AccessToken != nil && *in.AccessToken != "" {
		ch.AccessToken = *in.AccessToken
	}
	if in.RefreshToken != nil && *in.RefreshToken != "" {
		ch.RefreshToken = *in.RefreshToken
	}
	if in.TokenExpiresAt != nil {
		ch.TokenExpiresAt = in.TokenExpiresAt
	}
	if in.Scopes != nil {
		ch.Scopes = in.Scopes
	}
	if in.Meta != nil {
		ch.Meta = in.Meta
	}
	if in.Status != nil {
		ch.Status = *in.Status
	}
	if in.Disabled != nil {
		ch.Disabled = *in.Disabled
	}
	if err := s.store.UpdateChannel(ctx, ch); err != nil {
		return nil, err
	}
	return s.store.GetChannel(ctx, workspaceID, id)
}

// Delete disconnects a channel.
func (s *Channels) Delete(ctx context.Context, workspaceID, id string) error {
	return s.store.DeleteChannel(ctx, workspaceID, id)
}
