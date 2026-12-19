package app

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func testServer(t *testing.T) *Server {
	t.Helper()
	dir := t.TempDir()
	cfg := Config{
		DBDriver:    "sqlite",
		DatabaseURL: filepath.Join(dir, "test.db"),
		MediaDir:    filepath.Join(dir, "media"),
		SessionTTL:  120 * time.Minute,
	}
	db, err := Open(cfg.DBDriver, cfg.DatabaseURL)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.migrate(context.Background()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return &Server{
		cfg: cfg,
		db:  db,
		log: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
}

func TestPublishDueSchedulesNextOccurrence(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"uri": "at://did:plc:abc/app.bsky.feed.post/rkey1",
			"cid": "cid1",
		})
	}))
	defer srv.Close()

	s := testServer(t)
	ctx := context.Background()
	_, _ = s.db.Exec(ctx,
		`INSERT INTO social_accounts (id, workspace_id, platform, platform_user_id, username, access_token, status, meta, timezone)
		 VALUES (?,?,?,?,?,?,?,?,?)`,
		"acc1", "ws1", "bluesky", "did:plc:abc", "alice.bsky.social", "token", "connected",
		jsonString(map[string]any{"service": srv.URL}), "UTC")
	first := time.Now().Add(-time.Minute).UTC().Truncate(time.Second)
	_, err := s.db.Exec(ctx,
		`INSERT INTO posts (id, workspace_id, content, status, scheduled_at, publish_status, social_account_id,
		        recurrence_interval, recurrence_frequency, recurrence_remaining)
		 VALUES (?,?,?,?,?,?,?,?,?,?)`,
		"post1", "ws1", "hello", "scheduled", first.Format(time.RFC3339), "pending", "acc1", 1, "week", 2)
	if err != nil {
		t.Fatalf("insert post: %v", err)
	}

	s.publishDue(ctx)

	var nextID string
	if err := s.db.QueryRow(ctx, `SELECT id FROM posts WHERE id <> 'post1'`).Scan(&nextID); err != nil {
		t.Fatalf("next occurrence: %v", err)
	}
	next, err := s.postByID(ctx, nextID)
	if err != nil {
		t.Fatalf("load next: %v", err)
	}
	if next.Status != "scheduled" {
		t.Fatalf("next status = %s", next.Status)
	}
	nextAt, ok := parsePostTime(next.ScheduledAt)
	if !ok || !nextAt.Equal(first.AddDate(0, 0, 7)) {
		t.Fatalf("next scheduled_at = %s, want %s", next.ScheduledAt, first.AddDate(0, 0, 7))
	}
	if !next.RecurrenceRemaining.Valid || next.RecurrenceRemaining.Int64 != 1 {
		t.Fatalf("next remaining = %v", next.RecurrenceRemaining)
	}
	if next.RecurrenceOriginAt == "" {
		t.Fatal("next occurrence has no series origin")
	}
	original, _ := s.postByID(ctx, "post1")
	if original.RecurrenceInterval.Valid || original.RecurrenceFrequency != "" {
		t.Fatalf("original still recurring: %v %q", original.RecurrenceInterval, original.RecurrenceFrequency)
	}
}

func TestPublishDueMastodon(t *testing.T) {
	var uploaded, posted bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v2/media":
			uploaded = true
			if got := r.Header.Get("Authorization"); got != "Bearer token" {
				t.Errorf("media auth = %q", got)
			}
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Errorf("parse multipart: %v", err)
			}
			if _, _, err := r.FormFile("file"); err != nil {
				t.Errorf("file part: %v", err)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "media1"})
		case "/api/v1/statuses":
			posted = true
			_ = r.ParseForm()
			if r.Form.Get("status") != "hello mastodon" {
				t.Errorf("status = %q", r.Form.Get("status"))
			}
			if got := r.Form["media_ids[]"]; len(got) != 1 || got[0] != "media1" {
				t.Errorf("media_ids = %v", got)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "status1", "url": "https://social.example/@u/1"})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	s := testServer(t)
	ctx := context.Background()
	if err := os.MkdirAll(filepath.Join(s.cfg.MediaDir, "medias"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.cfg.MediaDir, "medias", "pic.png"), []byte("png-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _ = s.db.Exec(ctx,
		`INSERT INTO social_accounts (id, workspace_id, platform, platform_user_id, username, access_token, status, meta, timezone)
		 VALUES (?,?,?,?,?,?,?,?,?)`,
		"acc1", "ws1", "mastodon", "42", "alice", "token", "connected",
		jsonString(map[string]any{"instance": srv.URL}), "UTC")
	media := jsonString([]map[string]any{{
		"id": "media1", "path": "medias/pic.png", "type": "image", "mime_type": "image/png",
	}})
	_, err := s.db.Exec(ctx,
		`INSERT INTO posts (id, workspace_id, content, media, status, scheduled_at, publish_status, social_account_id)
		 VALUES (?,?,?,?,?,?,?,?)`,
		"post1", "ws1", "hello mastodon", media, "scheduled",
		time.Now().Add(-time.Minute).UTC().Format(time.RFC3339), "pending", "acc1")
	if err != nil {
		t.Fatalf("insert post: %v", err)
	}

	s.publishDue(ctx)

	if !uploaded || !posted {
		t.Fatalf("uploaded = %v, posted = %v", uploaded, posted)
	}
	p, _ := s.postByID(ctx, "post1")
	if p.Status != "published" || p.PlatformURL != "https://social.example/@u/1" {
		t.Fatalf("status = %s, url = %q", p.Status, p.PlatformURL)
	}
}

func TestAddMonthsNoOverflow(t *testing.T) {
	jan31 := time.Date(2027, 1, 31, 9, 30, 0, 0, time.UTC)
	if got := addMonthsNoOverflow(jan31, 1).Format("2006-01-02 15:04"); got != "2027-02-28 09:30" {
		t.Fatalf("jan 31 + 1 month = %s", got)
	}
}

func TestLinkFacets(t *testing.T) {
	facets := linkFacets("hello https://example.com, world")
	if len(facets) != 1 {
		t.Fatalf("facets = %d, want 1", len(facets))
	}
	index := facets[0]["index"].(map[string]any)
	if index["byteStart"] != 6 || index["byteEnd"] != 25 {
		t.Fatalf("index = %v", index)
	}
}

func TestPublishDueBluesky(t *testing.T) {
	var records int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/xrpc/com.atproto.repo.createRecord" {
			http.NotFound(w, r)
			return
		}
		records++
		var in map[string]any
		_ = json.NewDecoder(r.Body).Decode(&in)
		if in["repo"] != "did:plc:abc" {
			t.Errorf("repo = %v", in["repo"])
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"uri": "at://did:plc:abc/app.bsky.feed.post/rkey1",
			"cid": "cid1",
		})
	}))
	defer srv.Close()

	s := testServer(t)
	ctx := context.Background()
	_, err := s.db.Exec(ctx,
		`INSERT INTO social_accounts (id, workspace_id, platform, platform_user_id, username, access_token, status, meta)
		 VALUES (?,?,?,?,?,?,?,?)`,
		"acc1", "ws1", "bluesky", "did:plc:abc", "alice.bsky.social", "token", "connected",
		jsonString(map[string]any{"service": srv.URL}))
	if err != nil {
		t.Fatalf("insert account: %v", err)
	}
	_, err = s.db.Exec(ctx,
		`INSERT INTO posts (id, workspace_id, content, status, scheduled_at, publish_status, social_account_id)
		 VALUES (?,?,?,?,?,?,?)`,
		"post1", "ws1", "hello https://example.com", "scheduled",
		time.Now().Add(-time.Minute).UTC().Format("2006-01-02T15:04:05.000Z"), "pending", "acc1")
	if err != nil {
		t.Fatalf("insert post: %v", err)
	}

	s.publishDue(ctx)

	if records != 1 {
		t.Fatalf("records = %d, want 1", records)
	}
	p, err := s.postByID(ctx, "post1")
	if err != nil {
		t.Fatalf("reload post: %v", err)
	}
	if p.Status != "published" || p.PublishStatus != "published" {
		t.Fatalf("status = %s/%s, want published/published", p.Status, p.PublishStatus)
	}
	if p.PlatformURL != "https://bsky.app/profile/alice.bsky.social/post/rkey1" {
		t.Fatalf("platform_url = %q", p.PlatformURL)
	}
}

func TestReadPostMediaFetchesRemoteURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/jpeg")
		_, _ = w.Write([]byte("remote-bytes"))
	}))
	defer srv.Close()

	s := testServer(t)
	data, contentType, err := s.readPostMedia(context.Background(), postMedia{
		Type: "image",
		URL:  srv.URL + "/photo.jpg",
	})
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(data) != "remote-bytes" || contentType != "image/jpeg" {
		t.Fatalf("data/type = %q/%q", data, contentType)
	}
}

func TestReadPostMediaResolvesLocalStorageURL(t *testing.T) {
	s := testServer(t)
	path := filepath.Join(s.cfg.MediaDir, "medias", "local.jpg")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("local-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}

	data, contentType, err := s.readPostMedia(context.Background(), postMedia{
		Type:     "image",
		URL:      "/storage/medias/local.jpg",
		MIMEType: "image/jpeg",
	})
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(data) != "local-bytes" || contentType != "image/jpeg" {
		t.Fatalf("data/type = %q/%q", data, contentType)
	}
}

func TestReadPostMediaRejectsEmptyMedia(t *testing.T) {
	s := testServer(t)
	if _, _, err := s.readPostMedia(context.Background(), postMedia{Type: "image"}); err == nil {
		t.Fatal("expected an error for media without a path or URL")
	}
}
