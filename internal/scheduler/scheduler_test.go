package scheduler

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/neurorune/trypost-go/internal/domain"
	"github.com/neurorune/trypost-go/internal/publish"
	"github.com/neurorune/trypost-go/internal/service"
	"github.com/neurorune/trypost-go/internal/store/memory"
)

type fakePublisher struct {
	calls int
	err   error
	panic bool
}

func (f *fakePublisher) Publish(_ context.Context, _ *domain.Post, _ *domain.Channel) (domain.PublishResult, error) {
	f.calls++
	if f.panic {
		panic("boom")
	}
	if f.err != nil {
		return domain.PublishResult{}, f.err
	}
	return domain.PublishResult{PlatformPostID: "remote-1", URL: "https://x.com/i/web/status/remote-1"}, nil
}

type env struct {
	store *memory.Store
	posts *service.Posts
	sched *Scheduler
	fake  *fakePublisher
	wsID  string
	chID  string
	now   time.Time
}

func newEnv(t *testing.T, maxAttempts int) *env {
	t.Helper()
	now := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	st := memory.New()
	ws, err := st.EnsureWorkspace(context.Background(), "Queue")
	if err != nil {
		t.Fatal(err)
	}
	ch := &domain.Channel{
		ID: "11111111-1111-4111-8111-111111111111", WorkspaceID: ws.ID,
		Platform: domain.PlatformX, PlatformUserID: "u1", Username: "queue",
		AccessToken: "token", Status: domain.ChannelConnected,
	}
	if err := st.CreateChannel(context.Background(), ch); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	fake := &fakePublisher{}
	registry := publish.NewRegistry(publish.NewClient(5 * time.Second))
	registry.Register(domain.PlatformX, fake)
	sched := New(st, registry, log, 1, time.Second)
	sched.Now = func() time.Time { return now }
	return &env{
		store: st, posts: service.NewPosts(st, maxAttempts, func() time.Time { return now }),
		sched: sched, fake: fake, wsID: ws.ID, chID: ch.ID, now: now,
	}
}

func (e *env) duePost(t *testing.T) *domain.Post {
	t.Helper()
	post, err := e.posts.Create(context.Background(), e.wsID, service.CreateInput{
		ChannelID: e.chID, Content: "hello", Mode: "now",
	})
	if err != nil {
		t.Fatal(err)
	}
	return post
}

func TestTickPublishesSuccessfully(t *testing.T) {
	t.Parallel()
	e := newEnv(t, 3)
	post := e.duePost(t)

	claimed, err := e.sched.Tick(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if claimed != 1 {
		t.Fatalf("want 1 claimed post, got %d", claimed)
	}
	got, err := e.store.GetPost(context.Background(), e.wsID, post.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.StatusPublished || got.PublishStatus != domain.PublishPublished {
		t.Fatalf("post was not published: %+v", got)
	}
	if got.PlatformPostID != "remote-1" || got.PlatformURL == "" || got.PublishedAt == nil {
		t.Fatalf("publish result was not recorded: %+v", got)
	}
	if got.Attempts != 1 {
		t.Fatalf("want 1 attempt, got %d", got.Attempts)
	}
	if e.fake.calls != 1 {
		t.Fatalf("publisher called %d times", e.fake.calls)
	}
}

func TestRetryableFailureBacksOffThenSucceeds(t *testing.T) {
	t.Parallel()
	e := newEnv(t, 3)
	post := e.duePost(t)
	e.fake.err = &domain.PublishError{Category: domain.CategoryRateLimit, Message: "slow down", Retryable: true}

	if _, err := e.sched.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, _ := e.store.GetPost(context.Background(), e.wsID, post.ID)
	if got.Status != domain.StatusScheduled || got.PublishStatus != domain.PublishRetrying {
		t.Fatalf("retryable failure should requeue: %+v", got)
	}
	if got.RetryAt == nil || !got.RetryAt.Equal(e.now.Add(30*time.Second)) {
		t.Fatalf("backoff is wrong: %v", got.RetryAt)
	}
	if got.ErrorCategory != string(domain.CategoryRateLimit) || got.ErrorMessage == "" {
		t.Fatalf("failure was not recorded: %+v", got)
	}

	// Before the backoff expires the worker must leave the post alone.
	e.sched.Now = func() time.Time { return e.now.Add(10 * time.Second) }
	if n, err := e.sched.Tick(context.Background()); err != nil || n != 0 {
		t.Fatalf("post was claimed during backoff: n=%d err=%v", n, err)
	}

	e.fake.err = nil
	e.sched.Now = func() time.Time { return e.now.Add(31 * time.Second) }
	if n, err := e.sched.Tick(context.Background()); err != nil || n != 1 {
		t.Fatalf("post was not retried after backoff: n=%d err=%v", n, err)
	}
	got, _ = e.store.GetPost(context.Background(), e.wsID, post.ID)
	if got.Status != domain.StatusPublished || got.Attempts != 2 {
		t.Fatalf("retry did not publish: %+v", got)
	}
}

func TestPermanentFailureStops(t *testing.T) {
	t.Parallel()
	e := newEnv(t, 3)
	post := e.duePost(t)
	e.fake.err = &domain.PublishError{Category: domain.CategoryAuth, Message: "bad token"}

	if _, err := e.sched.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, _ := e.store.GetPost(context.Background(), e.wsID, post.ID)
	if got.Status != domain.StatusFailed || got.PublishStatus != domain.PublishFailed {
		t.Fatalf("permanent failure should fail the post: %+v", got)
	}
	if got.RetryAt != nil {
		t.Fatalf("failed post must not have retry_at: %+v", got.RetryAt)
	}
	if n, _ := e.sched.Tick(context.Background()); n != 0 {
		t.Fatal("a failed post must not be claimed again")
	}
}

func TestRetryBudgetExhausted(t *testing.T) {
	t.Parallel()
	e := newEnv(t, 1)
	post := e.duePost(t)
	e.fake.err = &domain.PublishError{Category: domain.CategoryServer, Message: "upstream", Retryable: true}
	if _, err := e.sched.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, _ := e.store.GetPost(context.Background(), e.wsID, post.ID)
	if got.Status != domain.StatusFailed {
		t.Fatalf("a single-attempt post should fail after one error: %+v", got)
	}
}

func TestPublisherPanicIsContained(t *testing.T) {
	t.Parallel()
	e := newEnv(t, 3)
	post := e.duePost(t)
	e.fake.panic = true
	if _, err := e.sched.Tick(context.Background()); err != nil {
		t.Fatalf("a publisher panic must not crash the worker: %v", err)
	}
	got, _ := e.store.GetPost(context.Background(), e.wsID, post.ID)
	if got.Status == domain.StatusPublishing {
		t.Fatal("post was left stuck in publishing after a panic")
	}
	if got.ErrorMessage == "" {
		t.Fatal("panic should be recorded on the post")
	}
}

func TestTickWithoutWork(t *testing.T) {
	t.Parallel()
	e := newEnv(t, 3)
	n, err := e.sched.Tick(context.Background())
	if err != nil || n != 0 {
		t.Fatalf("empty queue: n=%d err=%v", n, err)
	}
}
