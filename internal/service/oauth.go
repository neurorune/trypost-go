package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/neurorune/trypost-go/internal/domain"
	"github.com/neurorune/trypost-go/internal/oauth"
	"github.com/neurorune/trypost-go/internal/store"
)

// OAuth connects social accounts through provider authorisation flows and
// refreshes expiring tokens. It is the bridge between the stateless oauth
// package and the encrypted channel store.
type OAuth struct {
	manager  *oauth.Manager
	channels *Channels
	store    store.Store
	now      func() time.Time
}

// NewOAuth builds the connect/refresh service.
func NewOAuth(manager *oauth.Manager, channels *Channels, st store.Store) *OAuth {
	return &OAuth{manager: manager, channels: channels, store: st, now: time.Now}
}

// Providers returns the public provider list for the connect UI.
func (o *OAuth) Providers() []oauth.ProviderInfo {
	return o.manager.Providers()
}

// ConnectURL builds the provider authorisation URL. instance is only used by
// Mastodon; other platforms ignore it.
func (o *OAuth) ConnectURL(platform domain.Platform, instance, workspaceID, returnPath string) (string, error) {
	if strings.TrimSpace(instance) != "" {
		return o.manager.AuthorizeURLInstance(platform, instance, workspaceID, returnPath)
	}
	url, _, err := o.manager.AuthorizeURL(platform, workspaceID, returnPath)
	return url, err
}

// Complete exchanges the callback code, then creates or updates the channel
// for that platform identity. It returns the connected channel and the
// relative path the browser should land on.
func (o *OAuth) Complete(ctx context.Context, platform domain.Platform, code, state string) (*domain.Channel, string, error) {
	result, err := o.manager.Exchange(ctx, platform, code, state)
	if err != nil {
		return nil, "", err
	}
	if result.WorkspaceID == "" {
		return nil, "", domain.Invalid("workspace", "OAuth state did not include a workspace")
	}
	existing, err := o.findChannel(ctx, result.WorkspaceID, result.Platform, result.PlatformUserID)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return nil, "", err
	}
	if existing != nil {
		access, refresh := result.AccessToken, result.RefreshToken
		ch, err := o.channels.Update(ctx, result.WorkspaceID, existing.ID, UpdateChannelInput{
			Username:       &result.Username,
			DisplayName:    &result.DisplayName,
			AvatarURL:      &result.AvatarURL,
			AccessToken:    &access,
			RefreshToken:   &refresh,
			TokenExpiresAt: result.ExpiresAt,
			Scopes:         result.Scopes,
			Meta:           result.Meta,
			Status:         strPtr(domain.ChannelConnected),
			Disabled:       boolPtr(false),
		})
		if err != nil {
			return nil, "", err
		}
		return ch, result.ReturnPath, nil
	}
	ch, err := o.channels.Create(ctx, result.WorkspaceID, CreateChannelInput{
		Platform:       result.Platform,
		PlatformUserID: result.PlatformUserID,
		Username:       result.Username,
		DisplayName:    result.DisplayName,
		AvatarURL:      result.AvatarURL,
		AccessToken:    result.AccessToken,
		RefreshToken:   result.RefreshToken,
		TokenExpiresAt: result.ExpiresAt,
		Scopes:         result.Scopes,
		Meta:           result.Meta,
	})
	if err != nil {
		return nil, result.ReturnPath, err
	}
	return ch, result.ReturnPath, nil
}

func (o *OAuth) findChannel(ctx context.Context, workspaceID string, platform domain.Platform, platformUserID string) (*domain.Channel, error) {
	channels, err := o.store.ListChannels(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	for i := range channels {
		if channels[i].Platform == platform && channels[i].PlatformUserID == platformUserID {
			return &channels[i], nil
		}
	}
	return nil, domain.ErrNotFound
}

// EnsureFresh refreshes a token when it is within five minutes of expiry. A
// refresh failure is tolerated while the current token is still valid so a
// provider outage does not stop publishing.
func (o *OAuth) EnsureFresh(ctx context.Context, ch *domain.Channel) (*domain.Channel, error) {
	if ch.TokenExpiresAt == nil || ch.RefreshToken == "" {
		if ch.TokenExpiresAt != nil && ch.TokenExpiresAt.Before(o.now()) {
			return nil, fmt.Errorf("access token expired and no refresh token is stored")
		}
		return ch, nil
	}
	if ch.TokenExpiresAt.After(o.now().Add(5 * time.Minute)) {
		return ch, nil
	}
	access, refresh, expiresAt, err := o.manager.Refresh(ctx, ch.Platform, ch.RefreshToken)
	if err != nil {
		if ch.TokenExpiresAt.After(o.now()) {
			return ch, nil
		}
		return nil, err
	}
	if access == "" {
		return nil, errors.New("provider returned an empty access token")
	}
	update := UpdateChannelInput{AccessToken: &access, TokenExpiresAt: expiresAt}
	if refresh != "" {
		update.RefreshToken = &refresh
	}
	updated, err := o.channels.Update(ctx, ch.WorkspaceID, ch.ID, update)
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func strPtr(value string) *string { return &value }

func boolPtr(value bool) *bool { return &value }
