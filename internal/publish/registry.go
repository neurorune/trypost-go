package publish

import (
	"context"
	"fmt"
	"sync"

	"github.com/neurorune/trypost-go/internal/domain"
)

// Publisher sends one post to one network.
type Publisher interface {
	Publish(ctx context.Context, post *domain.Post, account *domain.Channel) (domain.PublishResult, error)
}

// Registry maps platforms to adapters. Platforms without an adapter return a
// clear, permanent error instead of silently doing nothing.
type Registry struct {
	mu         sync.RWMutex
	publishers map[domain.Platform]Publisher
}

// NewRegistry builds a registry with every publisher implemented by this
// build.
func NewRegistry(client *Client) *Registry {
	return &Registry{publishers: map[domain.Platform]Publisher{
		domain.PlatformMastodon:       NewMastodon(client),
		domain.PlatformBluesky:        NewBluesky(client),
		domain.PlatformTelegram:       NewTelegram(client),
		domain.PlatformDiscord:        NewDiscord(client),
		domain.PlatformX:              NewX(client),
		domain.PlatformLinkedIn:       NewLinkedIn(client),
		domain.PlatformLinkedInPage:   NewLinkedIn(client),
		domain.PlatformFacebook:       NewFacebook(client),
		domain.PlatformInstagram:      NewInstagram(client),
		domain.PlatformInstagramFB:    NewInstagram(client),
		domain.PlatformThreads:        NewThreads(client),
		domain.PlatformPinterest:      NewPinterest(client),
		domain.PlatformYouTube:        NewYouTube(client),
		domain.PlatformTikTok:         NewTikTok(client),
		domain.PlatformGoogleBusiness: NewGoogleBusiness(client),
	}}
}

// Register adds or replaces a publisher. Useful for tests and future networks.
func (r *Registry) Register(platform domain.Platform, p Publisher) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.publishers[platform] = p
}

// Publish dispatches to the platform adapter.
func (r *Registry) Publish(ctx context.Context, post *domain.Post, account *domain.Channel) (domain.PublishResult, error) {
	r.mu.RLock()
	p, ok := r.publishers[post.Platform]
	r.mu.RUnlock()
	if !ok {
		return domain.PublishResult{}, Fail(domain.CategoryUnsupported, false,
			"%s publishing is not implemented in this build yet", post.Platform.Spec().Label)
	}
	if account == nil {
		return domain.PublishResult{}, Fail(domain.CategoryUnknown, false, "post has no connected channel")
	}
	result, err := p.Publish(ctx, post, account)
	if err != nil {
		if _, ok := err.(*domain.PublishError); ok {
			return domain.PublishResult{}, err
		}
		return domain.PublishResult{}, &domain.PublishError{
			Category: domain.CategoryUnknown, Message: fmt.Sprintf("%s: %v", post.Platform, err), Retryable: false, Cause: err,
		}
	}
	return result, nil
}

// Implemented reports whether a platform has an adapter.
func (r *Registry) Implemented(p domain.Platform) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.publishers[p]
	return ok
}
