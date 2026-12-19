package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// graphServer mimics the small slice of the Instagram Graph API the publisher
// uses and records every container it is asked to create.
type graphCall struct {
	path string
	form map[string][]string
}

func newInstagramGraphServer(t *testing.T, statuses []string) (*httptest.Server, *[]graphCall) {
	t.Helper()
	var calls []graphCall
	nextStatus := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/ig1/media":
			_ = r.ParseForm()
			calls = append(calls, graphCall{path: r.URL.Path, form: r.PostForm})
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "container-" + itoa(len(calls))})
		case r.Method == http.MethodPost && r.URL.Path == "/ig1/media_publish":
			_ = r.ParseForm()
			calls = append(calls, graphCall{path: r.URL.Path, form: r.PostForm})
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "media1"})
		case r.Method == http.MethodGet:
			// Container status polls and the final permalink lookup.
			if r.URL.Query().Get("fields") == "permalink" {
				_ = json.NewEncoder(w).Encode(map[string]any{"permalink": "https://www.instagram.com/p/abc/"})
				return
			}
			code := "FINISHED"
			if nextStatus < len(statuses) {
				code = statuses[nextStatus]
				nextStatus++
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"status_code": code, "status": code})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &calls
}

func useInstagramGraph(t *testing.T, target string) {
	t.Helper()
	old := facebookGraphBase
	facebookGraphBase = target
	t.Cleanup(func() { facebookGraphBase = old })
}

func instagramTestAccount(t *testing.T, s *Server) {
	t.Helper()
	_, err := s.db.Exec(context.Background(),
		`INSERT INTO social_accounts (id, workspace_id, platform, platform_user_id, username, access_token, status, meta, timezone)
		 VALUES (?,?,?,?,?,?,?,?,?)`,
		"acc1", "ws1", "instagram-facebook", "ig1", "alice", "page-token", "connected", "{}", "UTC")
	if err != nil {
		t.Fatalf("insert account: %v", err)
	}
}

func instagramTestPost(t *testing.T, s *Server, contentType, media string) {
	t.Helper()
	_, err := s.db.Exec(context.Background(),
		`INSERT INTO posts (id, workspace_id, content, media, status, scheduled_at, publish_status, social_account_id, content_type)
		 VALUES (?,?,?,?,?,?,?,?,?)`,
		"post1", "ws1", "hello instagram", media, "scheduled",
		time.Now().Add(-time.Minute).UTC().Format(time.RFC3339), "pending", "acc1", contentType)
	if err != nil {
		t.Fatalf("insert post: %v", err)
	}
}

func TestPublishToInstagramFacebookFeedImage(t *testing.T) {
	srv, calls := newInstagramGraphServer(t, nil)
	useInstagramGraph(t, srv.URL+"/")

	s := testServer(t)
	s.cfg.PublicURL = "https://posts.example"
	instagramTestAccount(t, s)
	instagramTestPost(t, s, "instagram_feed",
		jsonString([]map[string]any{{"path": "medias/pic.jpg", "type": "image", "mime_type": "image/jpeg"}}))

	acc, _ := s.socialAccountByID(context.Background(), "acc1")
	p, _ := s.postByID(context.Background(), "post1")
	result, err := s.publishToInstagramFacebook(context.Background(), p, acc)
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	if result.ID != "media1" || result.URL != "https://www.instagram.com/p/abc/" {
		t.Fatalf("result = %+v", result)
	}
	if len(*calls) != 2 {
		t.Fatalf("calls = %d, want container + publish", len(*calls))
	}
	container := (*calls)[0].form
	if container["image_url"][0] != "https://posts.example/storage/medias/pic.jpg" {
		t.Errorf("image_url = %v", container["image_url"])
	}
	if container["caption"][0] != "hello instagram" {
		t.Errorf("caption = %v", container["caption"])
	}
	if container["access_token"][0] != "page-token" {
		t.Errorf("access_token = %v", container["access_token"])
	}
	if (*calls)[1].form["creation_id"][0] != "container-1" {
		t.Errorf("creation_id = %v", (*calls)[1].form["creation_id"])
	}
}

func TestPublishToInstagramFacebookStoryHasNoCaption(t *testing.T) {
	srv, calls := newInstagramGraphServer(t, nil)
	useInstagramGraph(t, srv.URL+"/")

	s := testServer(t)
	s.cfg.PublicURL = "https://posts.example"
	instagramTestAccount(t, s)
	instagramTestPost(t, s, "instagram_story",
		jsonString([]map[string]any{{"path": "medias/pic.jpg", "type": "image", "mime_type": "image/jpeg"}}))

	acc, _ := s.socialAccountByID(context.Background(), "acc1")
	p, _ := s.postByID(context.Background(), "post1")
	if _, err := s.publishToInstagramFacebook(context.Background(), p, acc); err != nil {
		t.Fatalf("publish: %v", err)
	}
	container := (*calls)[0].form
	if container["media_type"][0] != "STORIES" {
		t.Errorf("media_type = %v", container["media_type"])
	}
	if _, ok := container["caption"]; ok {
		t.Errorf("story sent a caption: %v", container["caption"])
	}
}

func TestPublishToInstagramFacebookReelWaitsForProcessing(t *testing.T) {
	srv, calls := newInstagramGraphServer(t, []string{"IN_PROGRESS", "FINISHED"})
	useInstagramGraph(t, srv.URL+"/")

	oldInterval := instagramPollInterval
	instagramPollInterval = time.Millisecond
	t.Cleanup(func() { instagramPollInterval = oldInterval })

	s := testServer(t)
	s.cfg.PublicURL = "https://posts.example"
	instagramTestAccount(t, s)
	instagramTestPost(t, s, "instagram_reel",
		jsonString([]map[string]any{{"path": "medias/clip.mp4", "type": "video", "mime_type": "video/mp4"}}))

	acc, _ := s.socialAccountByID(context.Background(), "acc1")
	p, _ := s.postByID(context.Background(), "post1")
	if _, err := s.publishToInstagramFacebook(context.Background(), p, acc); err != nil {
		t.Fatalf("publish: %v", err)
	}
	container := (*calls)[0].form
	if container["media_type"][0] != "REELS" {
		t.Errorf("media_type = %v", container["media_type"])
	}
	if container["video_url"][0] != "https://posts.example/storage/medias/clip.mp4" {
		t.Errorf("video_url = %v", container["video_url"])
	}
	if container["share_to_feed"][0] != "true" {
		t.Errorf("share_to_feed = %v", container["share_to_feed"])
	}
}

func TestPublishToInstagramFacebookCarousel(t *testing.T) {
	srv, calls := newInstagramGraphServer(t, nil)
	useInstagramGraph(t, srv.URL+"/")

	s := testServer(t)
	s.cfg.PublicURL = "https://posts.example"
	instagramTestAccount(t, s)
	instagramTestPost(t, s, "instagram_feed",
		jsonString([]map[string]any{
			{"path": "medias/a.jpg", "type": "image", "mime_type": "image/jpeg"},
			{"path": "medias/b.jpg", "type": "image", "mime_type": "image/jpeg"},
		}))

	acc, _ := s.socialAccountByID(context.Background(), "acc1")
	p, _ := s.postByID(context.Background(), "post1")
	if _, err := s.publishToInstagramFacebook(context.Background(), p, acc); err != nil {
		t.Fatalf("publish: %v", err)
	}
	// Two children, one parent and the publish call.
	if len(*calls) != 4 {
		t.Fatalf("calls = %d, want 4", len(*calls))
	}
	for i := 0; i < 2; i++ {
		if (*calls)[i].form["is_carousel_item"][0] != "true" {
			t.Errorf("child %d not marked as carousel item", i)
		}
	}
	parent := (*calls)[2].form
	if parent["media_type"][0] != "CAROUSEL" {
		t.Errorf("parent media_type = %v", parent["media_type"])
	}
	if parent["children"][0] != "container-1,container-2" {
		t.Errorf("children = %v", parent["children"])
	}
}

func TestUpsertInstagramFacebookAccount(t *testing.T) {
	s := testServer(t)
	ch := instagramChannel{
		ID: "ig1", Username: "alice", Name: "Alice", Avatar: "https://example.com/ig.png",
		AccessToken: "page-token", Scopes: "instagram_basic instagram_content_publish",
		Meta: map[string]any{"page_id": "page1", "instagram_business_id": "ig1"},
	}

	id, created, err := s.upsertInstagramFacebookAccount(context.Background(), "ws1", "Europe/Paris", ch)
	if err != nil || !created {
		t.Fatalf("create: id=%q created=%v err=%v", id, created, err)
	}
	acc, err := s.socialAccountByID(context.Background(), id)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if acc.Platform != "instagram-facebook" || acc.PlatformUserID != "ig1" {
		t.Fatalf("platform = %s / %s", acc.Platform, acc.PlatformUserID)
	}
	if acc.Username != "alice" || acc.DisplayName != "Alice" || acc.AvatarURL != "https://example.com/ig.png" {
		t.Fatalf("profile = %q %q %q", acc.Username, acc.DisplayName, acc.AvatarURL)
	}
	if acc.AccessToken != "page-token" || acc.Timezone != "Europe/Paris" {
		t.Fatalf("token/timezone = %q %q", acc.AccessToken, acc.Timezone)
	}
	var meta map[string]any
	if err := json.Unmarshal([]byte(acc.Meta), &meta); err != nil {
		t.Fatalf("meta: %v", err)
	}
	if meta["page_id"] != "page1" || meta["instagram_business_id"] != "ig1" {
		t.Fatalf("meta = %v", meta)
	}

	ch.AccessToken = "page-token-2"
	ch.Username = "alice.renamed"
	id2, created, err := s.upsertInstagramFacebookAccount(context.Background(), "ws1", "Europe/Paris", ch)
	if err != nil || created || id2 != id {
		t.Fatalf("update: id=%q created=%v err=%v", id2, created, err)
	}
	acc, _ = s.socialAccountByID(context.Background(), id)
	if acc.AccessToken != "page-token-2" || acc.Username != "alice.renamed" {
		t.Fatalf("updated = %q %q", acc.AccessToken, acc.Username)
	}
}

func TestInstagramFacebookAuthorizeURLUsesConfigID(t *testing.T) {
	s := testServer(t)
	s.cfg.FacebookClientID = "app1"
	s.cfg.PublicURL = "https://kiwi.example"
	s.cfg.InstagramFacebookConfigID = "1172184685459232"

	raw := s.instagramFacebookAuthorizeURL("state1")
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	q := u.Query()
	if q.Get("config_id") != "1172184685459232" {
		t.Errorf("config_id = %q", q.Get("config_id"))
	}
	if q.Get("scope") != "" {
		t.Errorf("scope should be omitted with config_id, got %q", q.Get("scope"))
	}
	if q.Get("override_default_response_type") != "true" {
		t.Errorf("override_default_response_type = %q", q.Get("override_default_response_type"))
	}
	if q.Get("redirect_uri") != "https://kiwi.example/accounts/instagram-facebook/callback" {
		t.Errorf("redirect_uri = %q", q.Get("redirect_uri"))
	}
}

func TestInstagramFacebookAuthorizeURLFallsBackToScope(t *testing.T) {
	s := testServer(t)
	s.cfg.FacebookClientID = "app1"
	s.cfg.PublicURL = "https://kiwi.example"

	raw := s.instagramFacebookAuthorizeURL("state1")
	u, _ := url.Parse(raw)
	q := u.Query()
	if q.Get("config_id") != "" {
		t.Errorf("config_id should be omitted, got %q", q.Get("config_id"))
	}
	if !strings.Contains(q.Get("scope"), "instagram_content_publish") {
		t.Errorf("scope = %q", q.Get("scope"))
	}
}

func TestInstagramFacebookChannelsUsesAssignedAccounts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/me/assigned_instagram_accounts":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{{"id": "ig1", "username": "alice"}},
			})
		case "/ig1":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": "ig1", "username": "alice", "name": "Alice",
				"profile_picture_url": "https://example.com/ig.png",
			})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	useInstagramGraph(t, srv.URL+"/")

	s := testServer(t)
	s.cfg.InstagramFacebookConfigID = "1172184685459232"
	channels, err := s.instagramFacebookChannels(context.Background(), "system-token")
	if err != nil {
		t.Fatalf("channels: %v", err)
	}
	if len(channels) != 1 {
		t.Fatalf("channels = %d, want 1", len(channels))
	}
	ch := channels[0]
	if ch.ID != "ig1" || ch.Username != "alice" || ch.Name != "Alice" || ch.Avatar != "https://example.com/ig.png" {
		t.Fatalf("channel = %+v", ch)
	}
	if ch.AccessToken != "system-token" {
		t.Fatalf("token = %q", ch.AccessToken)
	}
	if ch.Meta["login"] != "unified" {
		t.Fatalf("meta = %v", ch.Meta)
	}
}

func TestInstagramMediaSourceRejectsMissingFile(t *testing.T) {
	s := testServer(t)
	s.cfg.PublicURL = "https://posts.example"
	if _, _, err := s.instagramMediaSource(postMedia{Type: "image"}); err == nil {
		t.Fatal("expected an error for media without a path")
	}
}
