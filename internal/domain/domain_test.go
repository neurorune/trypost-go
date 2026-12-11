package domain

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestValidateContentLimits(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		platform Platform
		content  string
		media    []Media
		wantErr  bool
	}{
		{"x just fits", PlatformX, strings.Repeat("a", 280), nil, false},
		{"x too long", PlatformX, strings.Repeat("a", 281), nil, true},
		{"x counts runes", PlatformX, strings.Repeat("é", 280), nil, false},
		{"x rune too many", PlatformX, strings.Repeat("é", 281), nil, true},
		{"empty post", PlatformX, "   ", nil, true},
		{"empty with media", PlatformX, "", []Media{{URL: "https://example.com/a.jpg"}}, false},
		{"too much media", PlatformX, "hi", []Media{
			{URL: "https://example.com/1.jpg"}, {URL: "https://example.com/2.jpg"},
			{URL: "https://example.com/3.jpg"}, {URL: "https://example.com/4.jpg"},
			{URL: "https://example.com/5.jpg"},
		}, true},
		{"relative media", PlatformX, "hi", []Media{{URL: "/local.jpg"}}, true},
		{"unknown platform", Platform("myspace"), "hi", nil, true},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := ValidateContent(tc.platform, tc.content, tc.media)
			if tc.wantErr && err == nil {
				t.Fatal("expected an error, got nil")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.wantErr {
				if _, ok := err.(*ValidationError); !ok {
					t.Fatalf("want *ValidationError, got %T", err)
				}
			}
		})
	}
}

func TestScheduleModeValidation(t *testing.T) {
	t.Parallel()
	// None of these need a store: this is the pure scheduling rule used by the
	// service after it has loaded the channel.
	p := Post{Status: StatusScheduled, PublishStatus: PublishPending, ScheduledAt: ptrTime(time.Now().Add(-time.Minute)), MaxAttempts: 3}
	if !p.Due(time.Now()) {
		t.Fatal("a due, pending scheduled post should be claimable")
	}
	p.PublishStatus = PublishPublishing
	if p.Due(time.Now()) {
		t.Fatal("a publishing post must not be claimed twice")
	}
	p.PublishStatus = PublishRetrying
	p.RetryAt = ptrTime(time.Now().Add(time.Minute))
	if p.Due(time.Now()) {
		t.Fatal("a post backing off must not be claimed before retry_at")
	}
}

func TestTokenScopes(t *testing.T) {
	t.Parallel()
	tok := APIToken{Scopes: []string{"posts:read", "posts:write"}}
	if !tok.HasScope("posts:read") || !tok.HasScope("posts:write") {
		t.Fatal("expected granted scopes")
	}
	if tok.HasScope("channels:write") {
		t.Fatal("unexpected scope granted")
	}
	wildcard := APIToken{Scopes: []string{"*"}}
	if !wildcard.HasScope("anything") {
		t.Fatal("wildcard must grant every scope")
	}
}

func TestPostJSONShape(t *testing.T) {
	t.Parallel()
	raw, err := json.Marshal(Post{ID: "p1"})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]json.RawMessage
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if string(got["media"]) != "[]" {
		t.Fatalf("media should be [] not null, got %s", got["media"])
	}
	if string(got["meta"]) != "{}" {
		t.Fatalf("meta should be {} not null, got %s", got["meta"])
	}
}

func TestMediaKinds(t *testing.T) {
	t.Parallel()
	img := Media{URL: "https://example.com/a", MIME: "image/png"}
	if !img.IsImage() || img.IsVideo() {
		t.Fatal("mime should identify an image")
	}
	video := Media{URL: "https://example.com/a", Type: "video"}
	if !video.IsVideo() || video.IsImage() {
		t.Fatal("type should identify a video")
	}
}

func TestPostFilterNormalize(t *testing.T) {
	t.Parallel()
	f := PostFilter{Limit: 1000, Offset: -5}
	f.Normalize()
	if f.Limit != 200 || f.Offset != 0 {
		t.Fatalf("normalize clamped incorrectly: %+v", f)
	}
}

func ptrTime(t time.Time) *time.Time { return &t }
