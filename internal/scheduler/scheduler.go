// Package scheduler runs the publishing loop. It uses the database as the
// queue (conditional UPDATE claiming), so a deployment needs neither Redis nor
// a separate worker daemon: the same binary serves HTTP and drains the queue.
package scheduler

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/neurorune/trypost-go/internal/domain"
	"github.com/neurorune/trypost-go/internal/publish"
	"github.com/neurorune/trypost-go/internal/store"
)

// TokenRefresher refreshes an expiring channel token before publishing.
// Implementations must persist the new credentials and return the updated
// channel.
type TokenRefresher interface {
	EnsureFresh(ctx context.Context, channel *domain.Channel) (*domain.Channel, error)
}

// Scheduler claims due posts and publishes them with bounded concurrency.
type Scheduler struct {
	store    store.Store
	registry *publish.Registry
	log      *slog.Logger

	// Tokens is optional. When set, expiring OAuth tokens are refreshed before
	// each publish attempt.
	Tokens TokenRefresher

	Interval    time.Duration
	Workers     int
	Now         func() time.Time
	BaseBackoff time.Duration
	MaxBackoff  time.Duration
}

// New builds a scheduler with sane defaults.
func New(st store.Store, registry *publish.Registry, log *slog.Logger, workers int, interval time.Duration) *Scheduler {
	if workers < 1 {
		workers = 1
	}
	if interval <= 0 {
		interval = 2 * time.Second
	}
	return &Scheduler{
		store: st, registry: registry, log: log,
		Interval: interval, Workers: workers, Now: time.Now,
		BaseBackoff: 30 * time.Second, MaxBackoff: time.Hour,
	}
}

// Run blocks until ctx is cancelled, ticking at Interval. Ticks never overlap.
func (s *Scheduler) Run(ctx context.Context) {
	ticker := time.NewTicker(s.Interval)
	defer ticker.Stop()

	// Recover rows a previous process claimed but never finished.
	// A post is only ever legitimately "publishing" while one network call is
	// in flight; publishers are capped at five minutes. Anything older than
	// six minutes belongs to a dead process and is safe to requeue.
	s.releaseStale(ctx, s.Now().Add(-6*time.Minute))

	lastRelease := s.Now()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if now := s.Now(); now.Sub(lastRelease) >= time.Minute {
				s.releaseStale(ctx, now.Add(-6*time.Minute))
				lastRelease = now
			}
			if n, err := s.Tick(ctx); err != nil && !errors.Is(err, context.Canceled) {
				s.log.Error("scheduler tick failed", "error", err)
			} else if n > 0 {
				s.log.Debug("publish tick", "claimed", n)
			}
		}
	}
}

func (s *Scheduler) releaseStale(ctx context.Context, before time.Time) {
	n, err := s.store.ReleaseStalePosts(ctx, before)
	if err != nil {
		s.log.Warn("could not release stale posts", "error", err)
		return
	}
	if n > 0 {
		s.log.Info("released stale posts", "count", n)
	}
}

// Tick claims and processes one batch. It returns how many posts were claimed.
func (s *Scheduler) Tick(ctx context.Context) (int, error) {
	posts, err := s.store.ClaimDuePosts(ctx, s.Now().UTC(), s.Workers)
	if err != nil {
		return 0, err
	}
	if len(posts) == 0 {
		return 0, nil
	}
	sem := make(chan struct{}, s.Workers)
	var wg sync.WaitGroup
	for i := range posts {
		post := posts[i]
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			s.processSafe(ctx, &post)
		}()
	}
	wg.Wait()
	return len(posts), nil
}

func (s *Scheduler) processSafe(ctx context.Context, post *domain.Post) {
	defer func() {
		if r := recover(); r != nil {
			s.log.Error("publisher panicked", "post_id", post.ID, "panic", r)
			s.fail(ctx, post, publish.Fail(domain.CategoryUnknown, true, "publisher panicked: %v", r))
		}
	}()
	s.process(ctx, post)
}

func (s *Scheduler) process(ctx context.Context, post *domain.Post) {
	log := s.log.With("post_id", post.ID, "platform", post.Platform)
	if post.SocialAccountID == nil {
		s.fail(ctx, post, publish.Fail(domain.CategoryAuth, false, "post has no channel"))
		return
	}
	account, err := s.store.GetChannel(ctx, post.WorkspaceID, *post.SocialAccountID)
	if err != nil {
		s.fail(ctx, post, publish.Fail(domain.CategoryAuth, false, "channel is unavailable: %v", err))
		return
	}
	if account.Disabled || account.Status == domain.ChannelDisconnected || account.Status == domain.ChannelTokenExpired {
		s.fail(ctx, post, publish.Fail(domain.CategoryAuth, false, "channel is disconnected"))
		return
	}
	if s.Tokens != nil {
		refreshed, err := s.Tokens.EnsureFresh(ctx, account)
		if err != nil {
			s.fail(ctx, post, publish.Fail(domain.CategoryAuth, false, "could not refresh channel token: %v", err))
			return
		}
		if refreshed != nil {
			account = refreshed
		}
	}

	publishCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	result, err := s.registry.Publish(publishCtx, post, account)
	if err != nil {
		log.Warn("publish failed", "error", err)
		// A cancelled process must not consume an attempt permanently; put the
		// post back so the next process retries it.
		if errors.Is(ctx.Err(), context.Canceled) {
			s.requeue(context.Background(), post)
			return
		}
		s.fail(ctx, post, err)
		return
	}

	now := s.Now().UTC()
	post.Status = domain.StatusPublished
	post.PublishStatus = domain.PublishPublished
	post.PublishedAt = &now
	post.PlatformPostID = result.PlatformPostID
	post.PlatformURL = result.URL
	post.ErrorMessage = ""
	post.ErrorCategory = ""
	post.RetryAt = nil
	if result.Meta != nil {
		if post.Meta == nil {
			post.Meta = map[string]any{}
		}
		for k, v := range result.Meta {
			post.Meta[k] = v
		}
	}
	if err := s.store.UpdatePost(ctx, post); err != nil {
		log.Error("could not record published post", "error", err)
		return
	}
	log.Info("published", "url", result.URL)
}

func (s *Scheduler) fail(ctx context.Context, post *domain.Post, err error) {
	var pubErr *domain.PublishError
	if !errors.As(err, &pubErr) {
		pubErr = &domain.PublishError{
			Category: domain.CategoryUnknown, Message: err.Error(), Retryable: false, Cause: err,
		}
	}
	post.ErrorMessage = pubErr.Message
	post.ErrorCategory = string(pubErr.Category)
	now := s.Now().UTC()
	if pubErr.Retryable && post.Attempts < post.MaxAttempts {
		backoff := s.backoff(post.Attempts)
		if pubErr.RetryAfter > backoff {
			backoff = pubErr.RetryAfter
		}
		retryAt := now.Add(backoff)
		post.Status = domain.StatusScheduled
		post.PublishStatus = domain.PublishRetrying
		post.RetryAt = &retryAt
	} else {
		post.Status = domain.StatusFailed
		post.PublishStatus = domain.PublishFailed
		post.RetryAt = nil
	}
	// Use a fresh context: the publishing context may already be cancelled.
	updateCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err := s.store.UpdatePost(updateCtx, post); err != nil {
		s.log.Error("could not record publish failure", "post_id", post.ID, "error", err)
		return
	}
	if post.RetryAt != nil {
		s.log.Warn("post will retry", "post_id", post.ID, "attempts", post.Attempts,
			"category", post.ErrorCategory, "retry_at", post.RetryAt)
		return
	}
	s.log.Warn("post failed permanently", "post_id", post.ID, "attempts", post.Attempts,
		"category", post.ErrorCategory)
}

func (s *Scheduler) requeue(ctx context.Context, post *domain.Post) {
	post.Status = domain.StatusScheduled
	post.PublishStatus = domain.PublishRetrying
	post.RetryAt = nil
	updateCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := s.store.UpdatePost(updateCtx, post); err != nil {
		s.log.Error("could not requeue post", "post_id", post.ID, "error", err)
	}
}

func (s *Scheduler) backoff(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	delay := s.BaseBackoff
	for i := 1; i < attempt && delay < s.MaxBackoff; i++ {
		delay *= 2
	}
	if delay > s.MaxBackoff {
		delay = s.MaxBackoff
	}
	return delay
}
