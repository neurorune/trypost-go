// Package storetest holds the contract tests every Store implementation must
// pass. Running the same suite against memory, SQLite, Postgres and MariaDB is
// what keeps the three database modes honest.
package storetest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/neurorune/trypost-go/internal/domain"
	"github.com/neurorune/trypost-go/internal/store"
)

// Run executes the shared contract against st. The store must be empty.
func Run(t *testing.T, st store.Store) {
	t.Helper()
	ctx := context.Background()

	ws, err := st.EnsureWorkspace(ctx, "Test")
	if err != nil {
		t.Fatalf("EnsureWorkspace: %v", err)
	}
	same, err := st.EnsureWorkspace(ctx, "Test")
	if err != nil {
		t.Fatalf("EnsureWorkspace again: %v", err)
	}
	if same.ID != ws.ID {
		t.Fatalf("EnsureWorkspace is not idempotent: %s vs %s", same.ID, ws.ID)
	}
	if _, err := st.GetWorkspace(ctx, "missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("GetWorkspace missing: want ErrNotFound, got %v", err)
	}

	t.Run("tokens", func(t *testing.T) { runTokens(t, ctx, st, ws.ID) })
	t.Run("channels", func(t *testing.T) { runChannels(t, ctx, st, ws.ID) })
	t.Run("media", func(t *testing.T) { runMedia(t, ctx, st, ws.ID) })
	t.Run("posts", func(t *testing.T) { runPosts(t, ctx, st, ws.ID) })
}

func runTokens(t *testing.T, ctx context.Context, st store.Store, wsID string) {
	t.Helper()
	plaintext, tok, err := st.CreateToken(ctx, wsID, "ci", []string{"posts:read"}, nil)
	if err != nil {
		t.Fatalf("CreateToken: %v", err)
	}
	if plaintext == "" || tok.ID == "" {
		t.Fatal("CreateToken returned an empty token")
	}
	resolved, err := st.ResolveToken(ctx, plaintext)
	if err != nil {
		t.Fatalf("ResolveToken: %v", err)
	}
	if resolved.WorkspaceID != wsID || !resolved.HasScope("posts:read") {
		t.Fatalf("resolved token is wrong: %+v", resolved)
	}
	if _, err := st.ResolveToken(ctx, "tp_wrong"); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("wrong token: want ErrUnauthorized, got %v", err)
	}
	if err := st.TouchToken(ctx, tok.ID); err != nil {
		t.Fatalf("TouchToken: %v", err)
	}

	fixed := "tp_fixed_bootstrap_token_123456"
	if _, err := st.EnsureToken(ctx, wsID, "bootstrap", fixed, []string{"*"}); err != nil {
		t.Fatalf("EnsureToken: %v", err)
	}
	first, err := st.EnsureToken(ctx, wsID, "bootstrap", fixed, []string{"*"})
	if err != nil {
		t.Fatalf("EnsureToken second call: %v", err)
	}
	second, err := st.EnsureToken(ctx, wsID, "bootstrap", fixed, []string{"*"})
	if err != nil {
		t.Fatalf("EnsureToken third call: %v", err)
	}
	if first.ID != second.ID {
		t.Fatal("EnsureToken must be idempotent by token hash")
	}

	past := time.Now().Add(-time.Minute)
	expired, _, err := st.CreateToken(ctx, wsID, "expired", []string{"*"}, &past)
	if err != nil {
		t.Fatalf("CreateToken expired: %v", err)
	}
	if _, err := st.ResolveToken(ctx, expired); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("expired token: want ErrUnauthorized, got %v", err)
	}
}

func runChannels(t *testing.T, ctx context.Context, st store.Store, wsID string) {
	t.Helper()
	ch := &domain.Channel{
		ID: "11111111-1111-4111-8111-111111111111", WorkspaceID: wsID,
		Platform: domain.PlatformX, PlatformUserID: "u1", Username: "alice",
		DisplayName: "Alice", AccessToken: "secret-access", RefreshToken: "secret-refresh",
		Meta: map[string]any{"region": "eu"}, Scopes: []string{"tweet.write"},
	}
	if err := st.CreateChannel(ctx, ch); err != nil {
		t.Fatalf("CreateChannel: %v", err)
	}
	dup := *ch
	dup.ID = "22222222-2222-4222-8222-222222222222"
	if err := st.CreateChannel(ctx, &dup); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("duplicate channel: want ErrConflict, got %v", err)
	}

	got, err := st.GetChannel(ctx, wsID, ch.ID)
	if err != nil {
		t.Fatalf("GetChannel: %v", err)
	}
	if got.AccessToken != "secret-access" || got.RefreshToken != "secret-refresh" {
		t.Fatalf("tokens did not round-trip: %+v", got)
	}
	if got.Meta["region"] != "eu" {
		t.Fatalf("metadata did not round-trip: %+v", got.Meta)
	}

	if _, err := st.GetChannel(ctx, "other-workspace", ch.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("cross-workspace read: want ErrNotFound, got %v", err)
	}

	got.DisplayName = "Alice Updated"
	got.AccessToken = "rotated-access"
	if err := st.UpdateChannel(ctx, got); err != nil {
		t.Fatalf("UpdateChannel: %v", err)
	}
	updated, _ := st.GetChannel(ctx, wsID, ch.ID)
	if updated.DisplayName != "Alice Updated" || updated.AccessToken != "rotated-access" {
		t.Fatalf("update was not persisted: %+v", updated)
	}

	list, err := st.ListChannels(ctx, wsID)
	if err != nil {
		t.Fatalf("ListChannels: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("want 1 channel, got %d", len(list))
	}

	if err := st.DeleteChannel(ctx, wsID, ch.ID); err != nil {
		t.Fatalf("DeleteChannel: %v", err)
	}
	if _, err := st.GetChannel(ctx, wsID, ch.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("deleted channel still readable: %v", err)
	}
}

func runMedia(t *testing.T, ctx context.Context, st store.Store, wsID string) {
	t.Helper()
	now := time.Now().UTC().Truncate(time.Microsecond)
	first := &domain.MediaAsset{
		ID: "dddddddd-dddd-4ddd-8ddd-dddddddddddd", WorkspaceID: wsID,
		Filename: "one.png", MIME: "image/png", Size: 123, Width: 10, Height: 20,
		Alt: "first", URL: "https://example.com/media/one", StorageKey: wsID + "/one.png",
		CreatedAt: now.Add(-time.Minute),
	}
	second := &domain.MediaAsset{
		ID: "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee", WorkspaceID: wsID,
		Filename: "two.jpg", MIME: "image/jpeg", Size: 456, Width: 30, Height: 40,
		Alt: "second", URL: "https://example.com/media/two", StorageKey: wsID + "/two.jpg",
		CreatedAt: now,
	}
	for _, asset := range []*domain.MediaAsset{first, second} {
		if err := st.CreateMedia(ctx, asset); err != nil {
			t.Fatalf("CreateMedia: %v", err)
		}
	}

	page, err := st.ListMedia(ctx, wsID, 1, 0)
	if err != nil {
		t.Fatalf("ListMedia: %v", err)
	}
	if page.Total != 2 || len(page.Assets) != 1 || page.Assets[0].ID != second.ID {
		t.Fatalf("media listing is wrong: %+v", page)
	}

	got, err := st.GetMedia(ctx, wsID, first.ID)
	if err != nil {
		t.Fatalf("GetMedia: %v", err)
	}
	if got.Alt != "first" || got.Width != 10 || got.StorageKey != first.StorageKey {
		t.Fatalf("media did not round-trip: %+v", got)
	}
	if _, err := st.GetMedia(ctx, "other-workspace", first.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("cross-workspace media read: want ErrNotFound, got %v", err)
	}

	if err := st.DeleteMedia(ctx, wsID, first.ID); err != nil {
		t.Fatalf("DeleteMedia: %v", err)
	}
	if _, err := st.GetMedia(ctx, wsID, first.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("deleted media still readable: %v", err)
	}
}

func runPosts(t *testing.T, ctx context.Context, st store.Store, wsID string) {
	t.Helper()
	ch := &domain.Channel{
		ID: "33333333-3333-4333-8333-333333333333", WorkspaceID: wsID,
		Platform: domain.PlatformMastodon, PlatformUserID: "m1", Username: "bob",
		AccessToken: "secret",
	}
	if err := st.CreateChannel(ctx, ch); err != nil {
		t.Fatalf("CreateChannel: %v", err)
	}

	now := time.Now().UTC().Truncate(time.Microsecond)
	due := now.Add(-time.Minute)
	future := now.Add(time.Hour)
	accountID := ch.ID
	posts := []domain.Post{
		{
			ID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", WorkspaceID: wsID,
			SocialAccountID: &accountID, Platform: domain.PlatformMastodon,
			Content: "due post", Status: domain.StatusScheduled,
			PublishStatus: domain.PublishPending, ScheduleMode: domain.ScheduleCustom,
			ScheduledAt: &due, MaxAttempts: 3, CreatedVia: domain.CreatedViaAPI,
		},
		{
			ID: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", WorkspaceID: wsID,
			SocialAccountID: &accountID, Platform: domain.PlatformMastodon,
			Content: "future post", Status: domain.StatusScheduled,
			PublishStatus: domain.PublishPending, ScheduleMode: domain.ScheduleCustom,
			ScheduledAt: &future, MaxAttempts: 3, CreatedVia: domain.CreatedViaAPI,
		},
		{
			ID: "cccccccc-cccc-4ccc-8ccc-cccccccccccc", WorkspaceID: wsID,
			SocialAccountID: &accountID, Platform: domain.PlatformMastodon,
			Content: "draft post", Status: domain.StatusDraft,
			PublishStatus: domain.PublishPending, MaxAttempts: 3, CreatedVia: domain.CreatedViaAPI,
		},
	}
	if err := st.CreatePosts(ctx, posts); err != nil {
		t.Fatalf("CreatePosts: %v", err)
	}

	page, err := st.ListPosts(ctx, wsID, domain.PostFilter{})
	if err != nil {
		t.Fatalf("ListPosts: %v", err)
	}
	if page.Total != 3 {
		t.Fatalf("want total 3, got %d", page.Total)
	}
	drafts, err := st.ListPosts(ctx, wsID, domain.PostFilter{Status: []domain.PostStatus{domain.StatusDraft}})
	if err != nil {
		t.Fatalf("ListPosts filtered: %v", err)
	}
	if drafts.Total != 1 || drafts.Posts[0].Content != "draft post" {
		t.Fatalf("status filter did not work: %+v", drafts)
	}

	claimed, err := st.ClaimDuePosts(ctx, now, 10)
	if err != nil {
		t.Fatalf("ClaimDuePosts: %v", err)
	}
	if len(claimed) != 1 || claimed[0].Content != "due post" {
		t.Fatalf("want only the due post, got %+v", claimed)
	}
	if claimed[0].Attempts != 1 {
		t.Fatalf("claim must increment attempts, got %d", claimed[0].Attempts)
	}
	again, err := st.ClaimDuePosts(ctx, now, 10)
	if err != nil {
		t.Fatalf("ClaimDuePosts second: %v", err)
	}
	if len(again) != 0 {
		t.Fatalf("a claimed post must not be claimed twice, got %d", len(again))
	}

	p, err := st.GetPost(ctx, wsID, claimed[0].ID)
	if err != nil {
		t.Fatalf("GetPost: %v", err)
	}
	if p.Status != domain.StatusPublishing || p.PublishStatus != domain.PublishPublishing {
		t.Fatalf("claim did not mark the post publishing: %+v", p)
	}

	stale, err := st.ReleaseStalePosts(ctx, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("ReleaseStalePosts: %v", err)
	}
	if stale != 1 {
		t.Fatalf("want 1 released post, got %d", stale)
	}
	reclaimed, err := st.ClaimDuePosts(ctx, now, 10)
	if err != nil || len(reclaimed) != 1 {
		t.Fatalf("released post should be claimable again: n=%d err=%v", len(reclaimed), err)
	}

	post, _ := st.GetPost(ctx, wsID, reclaimed[0].ID)
	post.Status = domain.StatusPublished
	post.PublishStatus = domain.PublishPublished
	post.PlatformPostID = "remote-1"
	post.PlatformURL = "https://example.com/p/1"
	if err := st.UpdatePost(ctx, post); err != nil {
		t.Fatalf("UpdatePost: %v", err)
	}
	if err := st.DeletePost(ctx, wsID, post.ID); err != nil {
		t.Fatalf("DeletePost: %v", err)
	}
	if _, err := st.GetPost(ctx, wsID, post.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("deleted post still readable: %v", err)
	}
}
