package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/neurorune/trypost-go/internal/domain"
	"github.com/neurorune/trypost-go/internal/store/memory"
)

func fixture(t *testing.T) (*Posts, *memory.Store, string, string) {
	t.Helper()
	st := memory.New()
	ws, err := st.EnsureWorkspace(context.Background(), "Acme")
	if err != nil {
		t.Fatal(err)
	}
	ch := &domain.Channel{
		ID: "11111111-1111-4111-8111-111111111111", WorkspaceID: ws.ID,
		Platform: domain.PlatformX, PlatformUserID: "u1", Username: "acme",
		DisplayName: "Acme", AccessToken: "token", Status: domain.ChannelConnected,
	}
	if err := st.CreateChannel(context.Background(), ch); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 1, 2, 15, 4, 5, 0, time.UTC)
	return NewPosts(st, 3, func() time.Time { return now }), st, ws.ID, ch.ID
}

func TestCreateDraft(t *testing.T) {
	t.Parallel()
	posts, st, wsID, chID := fixture(t)
	post, err := posts.Create(context.Background(), wsID, CreateInput{
		ChannelID: chID, Content: "hello", CreatedVia: domain.CreatedViaAPI,
	})
	if err != nil {
		t.Fatal(err)
	}
	if post.Status != domain.StatusDraft || post.PublishStatus != domain.PublishPending {
		t.Fatalf("unexpected state: %+v", post)
	}
	if post.ContentType != "x_post" || post.MaxAttempts != 3 {
		t.Fatalf("defaults not applied: %+v", post)
	}
	if post.Media == nil || post.Meta == nil {
		t.Fatal("media and meta must never be nil")
	}
	if _, err := st.GetPost(context.Background(), wsID, post.ID); err != nil {
		t.Fatalf("post was not stored: %v", err)
	}
}

func TestCreateScheduleRules(t *testing.T) {
	t.Parallel()
	posts, _, wsID, chID := fixture(t)
	ctx := context.Background()

	if _, err := posts.Create(ctx, wsID, CreateInput{ChannelID: chID, Content: "hi", Mode: "schedule"}); err == nil {
		t.Fatal("schedule without a time must fail")
	}
	if _, err := posts.Create(ctx, wsID, CreateInput{ChannelID: chID, Content: "hi", Mode: "later"}); err == nil {
		t.Fatal("unknown mode must fail")
	}
	if _, err := posts.Create(ctx, wsID, CreateInput{ChannelID: "missing", Content: "hi"}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown channel: want ErrNotFound, got %v", err)
	}
	if _, err := posts.Create(ctx, wsID, CreateInput{ChannelID: chID, Content: strings.Repeat("a", 281)}); err == nil {
		t.Fatal("content over the platform limit must fail")
	}

	at := time.Date(2026, 2, 1, 9, 0, 0, 0, time.UTC)
	post, err := posts.Create(ctx, wsID, CreateInput{ChannelID: chID, Content: "later", Mode: "schedule", ScheduledAt: &at})
	if err != nil {
		t.Fatal(err)
	}
	if post.Status != domain.StatusScheduled || post.ScheduledAt == nil || !post.ScheduledAt.Equal(at) {
		t.Fatalf("scheduled state is wrong: %+v", post)
	}
}

func TestCreateNowIsDue(t *testing.T) {
	t.Parallel()
	posts, st, wsID, chID := fixture(t)
	post, err := posts.Create(context.Background(), wsID, CreateInput{ChannelID: chID, Content: "now", Mode: "now"})
	if err != nil {
		t.Fatal(err)
	}
	if post.Status != domain.StatusScheduled || post.ScheduledAt == nil {
		t.Fatalf("now mode must be scheduled immediately: %+v", post)
	}
	fixtureNow := time.Date(2026, 1, 2, 15, 4, 5, 0, time.UTC)
	claimed, err := st.ClaimDuePosts(context.Background(), fixtureNow, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(claimed) != 1 || claimed[0].ID != post.ID {
		t.Fatalf("immediate post was not due: %+v", claimed)
	}
}

func TestCreateBatchIsAtomic(t *testing.T) {
	t.Parallel()
	posts, st, wsID, chID := fixture(t)
	ctx := context.Background()
	_, err := posts.CreateBatch(ctx, wsID, []CreateInput{
		{ChannelID: chID, Content: "valid"},
		{ChannelID: chID, Content: strings.Repeat("x", 300)},
	})
	if err == nil {
		t.Fatal("batch with an invalid post must fail")
	}
	var validation *domain.ValidationError
	if !errors.As(err, &validation) || !strings.HasPrefix(validation.Field, "posts[1]") {
		t.Fatalf("error should identify the failing item: %#v", err)
	}
	page, _ := st.ListPosts(ctx, wsID, domain.PostFilter{})
	if page.Total != 0 {
		t.Fatalf("batch was not atomic, %d posts written", page.Total)
	}

	created, err := posts.CreateBatch(ctx, wsID, []CreateInput{
		{ChannelID: chID, Content: "one"},
		{ChannelID: chID, Content: "two", Mode: "now"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(created) != 2 || created[1].Status != domain.StatusScheduled {
		t.Fatalf("batch result is wrong: %+v", created)
	}
	if _, err := posts.CreateBatch(ctx, wsID, nil); err == nil {
		t.Fatal("empty batch must fail")
	}
}

func TestUpdatePostRules(t *testing.T) {
	t.Parallel()
	posts, _, wsID, chID := fixture(t)
	ctx := context.Background()
	post, err := posts.Create(ctx, wsID, CreateInput{ChannelID: chID, Content: "draft"})
	if err != nil {
		t.Fatal(err)
	}

	content := "edited"
	updated, err := posts.Update(ctx, wsID, post.ID, UpdateInput{Content: &content})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Content != "edited" {
		t.Fatalf("content not updated: %+v", updated)
	}

	at := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	updated, err = posts.Update(ctx, wsID, post.ID, UpdateInput{ScheduledAt: &at})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != domain.StatusScheduled || !updated.ScheduledAt.Equal(at) {
		t.Fatalf("scheduling via update failed: %+v", updated)
	}

	mode := "draft"
	updated, err = posts.Update(ctx, wsID, post.ID, UpdateInput{Mode: &mode})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != domain.StatusDraft || updated.ScheduledAt != nil {
		t.Fatalf("moving back to draft failed: %+v", updated)
	}

	if _, err := posts.Update(ctx, wsID, post.ID, UpdateInput{Content: ptr(strings.Repeat("a", 281))}); err == nil {
		t.Fatal("update must enforce content limits")
	}

	published := *updated
	published.Status = domain.StatusPublished
	published.PublishStatus = domain.PublishPublished
	if err := posts.store.UpdatePost(ctx, &published); err != nil {
		t.Fatal(err)
	}
	if _, err := posts.Update(ctx, wsID, post.ID, UpdateInput{Content: ptr("nope")}); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("published post: want ErrConflict, got %v", err)
	}
	if err := posts.Delete(ctx, wsID, post.ID); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("published post delete: want ErrConflict, got %v", err)
	}
}

func TestPublishNowResetsAttempts(t *testing.T) {
	t.Parallel()
	posts, st, wsID, chID := fixture(t)
	ctx := context.Background()
	post, err := posts.Create(ctx, wsID, CreateInput{ChannelID: chID, Content: "send"})
	if err != nil {
		t.Fatal(err)
	}
	claimed, err := st.ClaimDuePosts(ctx, time.Now().Add(time.Hour), 1)
	if err == nil && len(claimed) != 0 {
		t.Fatal("a draft must never be claimed")
	}

	due, err := posts.PublishNow(ctx, wsID, post.ID)
	if err != nil {
		t.Fatal(err)
	}
	if due.Status != domain.StatusScheduled || due.PublishStatus != domain.PublishPending || due.Attempts != 0 {
		t.Fatalf("publish-now state is wrong: %+v", due)
	}
	if due.ScheduledAt == nil || !due.ScheduledAt.Equal(time.Date(2026, 1, 2, 15, 4, 5, 0, time.UTC)) {
		t.Fatal("publish-now must use the clock immediately")
	}

	due.Status = domain.StatusPublished
	due.PublishStatus = domain.PublishPublished
	if err := st.UpdatePost(ctx, due); err != nil {
		t.Fatal(err)
	}
	if _, err := posts.PublishNow(ctx, wsID, post.ID); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("publishing twice: want ErrConflict, got %v", err)
	}
}

func TestDisabledChannelRejected(t *testing.T) {
	t.Parallel()
	posts, st, wsID, chID := fixture(t)
	ctx := context.Background()
	ch, _ := st.GetChannel(ctx, wsID, chID)
	ch.Disabled = true
	if err := st.UpdateChannel(ctx, ch); err != nil {
		t.Fatal(err)
	}
	if _, err := posts.Create(ctx, wsID, CreateInput{ChannelID: chID, Content: "hi"}); err == nil {
		t.Fatal("a disabled channel must not accept posts")
	}
}

func ptr[T any](v T) *T { return &v }
