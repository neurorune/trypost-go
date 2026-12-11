package publish

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/neurorune/trypost-go/internal/domain"
)

func localClient() *Client {
	return &Client{HTTP: &http.Client{Timeout: 5 * time.Second}, AllowPrivate: true, MaxMedia: 1 << 20}
}

// rewriteTransport sends requests for third-party hosts to a local test
// server. The publishers hard-code production endpoints, so this is the only
// way to exercise them without hitting the network.
type rewriteTransport struct {
	base   *url.URL
	baseRT http.RoundTripper
}

func (t *rewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.URL.Scheme = t.base.Scheme
	clone.URL.Host = t.base.Host
	clone.Host = t.base.Host
	return t.baseRT.RoundTrip(clone)
}

func redirectClient(t *testing.T, srv *httptest.Server) *Client {
	t.Helper()
	base, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	c := localClient()
	c.HTTP.Transport = &rewriteTransport{base: base, baseRT: http.DefaultTransport}
	return c
}

func TestMastodonPublish(t *testing.T) {
	t.Parallel()
	var gotAuth, gotStatus string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/statuses" {
			http.NotFound(w, r)
			return
		}
		gotAuth = r.Header.Get("Authorization")
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		gotStatus, _ = body["status"].(string)
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "m-1", "url": "https://social.example/@a/1"})
	}))
	defer srv.Close()

	account := &domain.Channel{ID: "c1", Platform: domain.PlatformMastodon, AccessToken: "tok", Meta: map[string]any{"instance": srv.URL}}
	post := &domain.Post{ID: "p1", Platform: domain.PlatformMastodon, Content: "hello mastodon"}
	result, err := NewMastodon(localClient()).Publish(context.Background(), post, account)
	if err != nil {
		t.Fatal(err)
	}
	if gotAuth != "Bearer tok" || gotStatus != "hello mastodon" {
		t.Fatalf("unexpected request: auth=%q status=%q", gotAuth, gotStatus)
	}
	if result.PlatformPostID != "m-1" || result.URL == "" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestMastodonUploadsMedia(t *testing.T) {
	t.Parallel()
	var description string
	instance := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/media":
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Errorf("parse multipart: %v", err)
			}
			description = r.FormValue("description")
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "media-1"})
		case "/api/v1/statuses":
			var body struct {
				MediaIDs []string `json:"media_ids"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if len(body.MediaIDs) != 1 || body.MediaIDs[0] != "media-1" {
				t.Errorf("media ids not attached: %+v", body)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "m-2", "url": "https://social/@a/2"})
		default:
			http.NotFound(w, r)
		}
	}))
	defer instance.Close()
	media := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write([]byte("fake-png"))
	}))
	defer media.Close()

	account := &domain.Channel{ID: "c1", Platform: domain.PlatformMastodon, AccessToken: "tok", Meta: map[string]any{"instance": instance.URL}}
	post := &domain.Post{
		ID: "p1", Platform: domain.PlatformMastodon, Content: "with media",
		Media: []domain.Media{{URL: media.URL + "/a.png", Alt: "alt text"}},
	}
	if _, err := NewMastodon(localClient()).Publish(context.Background(), post, account); err != nil {
		t.Fatal(err)
	}
	if description != "alt text" {
		t.Fatalf("alt text was not sent: %q", description)
	}
}

func TestTelegramPublish(t *testing.T) {
	t.Parallel()
	var path, chatID, text string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		chatID, _ = body["chat_id"].(string)
		text, _ = body["text"].(string)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok": true, "result": map[string]any{"message_id": 42},
		})
	}))
	defer srv.Close()
	account := &domain.Channel{
		ID: "c1", Platform: domain.PlatformTelegram, AccessToken: "123:abc",
		PlatformUserID: "-1001", Username: "mychannel",
		Meta: map[string]any{"api_base": srv.URL},
	}
	post := &domain.Post{ID: "p1", Platform: domain.PlatformTelegram, Content: "hi tg"}
	result, err := NewTelegram(localClient()).Publish(context.Background(), post, account)
	if err != nil {
		t.Fatal(err)
	}
	if path != "/bot123:abc/sendMessage" || chatID != "-1001" || text != "hi tg" {
		t.Fatalf("unexpected request: path=%q chat=%q text=%q", path, chatID, text)
	}
	if result.PlatformPostID != "42" || result.URL != "https://t.me/mychannel/42" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestDiscordPublish(t *testing.T) {
	t.Parallel()
	var auth, content string
	var embeds int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v10/channels/chan-1/messages" {
			http.NotFound(w, r)
			return
		}
		auth = r.Header.Get("Authorization")
		var body struct {
			Content string           `json:"content"`
			Embeds  []map[string]any `json:"embeds"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		content, embeds = body.Content, len(body.Embeds)
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "msg-1"})
	}))
	defer srv.Close()

	account := &domain.Channel{ID: "c1", Platform: domain.PlatformDiscord, PlatformUserID: "guild-1", AccessToken: "bot-token"}
	post := &domain.Post{
		ID: "p1", Platform: domain.PlatformDiscord, Content: "hi discord",
		Meta:  map[string]any{"channel_id": "chan-1"},
		Media: []domain.Media{{URL: "https://example.com/a.png", Type: "image"}},
	}
	result, err := NewDiscord(redirectClient(t, srv)).Publish(context.Background(), post, account)
	if err != nil {
		t.Fatal(err)
	}
	if auth != "Bot bot-token" || content != "hi discord" || embeds != 1 {
		t.Fatalf("unexpected request: auth=%q content=%q embeds=%d", auth, content, embeds)
	}
	if result.PlatformPostID != "msg-1" || !strings.Contains(result.URL, "guild-1/chan-1/msg-1") {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestDiscordRequiresChannel(t *testing.T) {
	t.Parallel()
	_, err := NewDiscord(localClient()).Publish(context.Background(),
		&domain.Post{Platform: domain.PlatformDiscord, Content: "hi"},
		&domain.Channel{ID: "c1"})
	if err == nil {
		t.Fatal("a post without meta.channel_id must fail")
	}
}

func TestXPublish(t *testing.T) {
	t.Parallel()
	var auth, text string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/2/tweets" {
			http.NotFound(w, r)
			return
		}
		auth = r.Header.Get("Authorization")
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		text, _ = body["text"].(string)
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": "tweet-1"}})
	}))
	defer srv.Close()

	_, err := NewX(redirectClient(t, srv)).Publish(context.Background(),
		&domain.Post{ID: "p1", Platform: domain.PlatformX, Content: "hi x"},
		&domain.Channel{ID: "c1", AccessToken: "user-token"})
	if err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer user-token" || text != "hi x" {
		t.Fatalf("unexpected request: auth=%q text=%q", auth, text)
	}
}

func TestXRejectsVideoMedia(t *testing.T) {
	t.Parallel()
	_, err := NewX(localClient()).Publish(context.Background(),
		&domain.Post{Platform: domain.PlatformX, Content: "hi", Media: []domain.Media{{URL: "https://example.com/x.mp4", Type: "video", MIME: "video/mp4"}}},
		&domain.Channel{ID: "c1"})
	var pubErr *domain.PublishError
	if err == nil || !asPublishError(err, &pubErr) || pubErr.Category != domain.CategoryUnsupported {
		t.Fatalf("want an unsupported error, got %v", err)
	}
}

func TestXPublishesImage(t *testing.T) {
	t.Parallel()
	var uploaded []byte
	var mediaIDs []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/2/media/upload":
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Errorf("parse media: %v", err)
			}
			file, _, err := r.FormFile("media")
			if err != nil {
				t.Errorf("media field: %v", err)
			} else {
				uploaded, _ = io.ReadAll(file)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": "media-9"}})
		case "/2/tweets":
			var body struct {
				Media struct {
					IDs []string `json:"media_ids"`
				} `json:"media"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			mediaIDs = body.Media.IDs
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": "tweet-9"}})
		case "/media.png":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("png-bytes"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	result, err := NewX(redirectClient(t, srv)).Publish(context.Background(),
		&domain.Post{Platform: domain.PlatformX, Content: "with a picture",
			Media: []domain.Media{{URL: "https://api.x.com/media.png", Type: "image", MIME: "image/png", OriginalFilename: "a.png"}}},
		&domain.Channel{ID: "c1", AccessToken: "tok"})
	if err != nil {
		t.Fatal(err)
	}
	if string(uploaded) != "png-bytes" || len(mediaIDs) != 1 || mediaIDs[0] != "media-9" {
		t.Fatalf("media was not attached: bytes=%q ids=%+v", uploaded, mediaIDs)
	}
	if result.PlatformPostID != "tweet-9" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestLinkedInPublish(t *testing.T) {
	t.Parallel()
	var gotAuthor, gotCommentary string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/posts" {
			http.NotFound(w, r)
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		gotAuthor, _ = body["author"].(string)
		gotCommentary, _ = body["commentary"].(string)
		w.Header().Set("x-restli-id", "urn:li:share:1")
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()

	result, err := NewLinkedIn(redirectClient(t, srv)).Publish(context.Background(),
		&domain.Post{ID: "p1", Platform: domain.PlatformLinkedInPage, Content: "hi li #go"},
		&domain.Channel{ID: "c1", PlatformUserID: "org-1", AccessToken: "li-token"})
	if err != nil {
		t.Fatal(err)
	}
	if gotAuthor != "urn:li:organization:org-1" {
		t.Fatalf("wrong author: %q", gotAuthor)
	}
	if gotCommentary != `hi li \#go` {
		t.Fatalf("commentary was not escaped for little text: %q", gotCommentary)
	}
	if result.PlatformPostID != "urn:li:share:1" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestLinkedInPublishesImage(t *testing.T) {
	t.Parallel()
	var uploaded []byte
	var content map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/rest/images" && r.URL.Query().Get("action") == "initializeUpload":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"value": map[string]any{
					"uploadUrl": "https://api.linkedin.com/upload/1",
					"image":     "urn:li:image:1",
				},
			})
		case r.URL.Path == "/upload/1":
			uploaded, _ = io.ReadAll(r.Body)
			w.WriteHeader(http.StatusCreated)
		case r.URL.Path == "/media.jpg":
			w.Header().Set("Content-Type", "image/jpeg")
			_, _ = w.Write([]byte("jpg-bytes"))
		case r.URL.Path == "/rest/posts":
			var body struct {
				Content map[string]any `json:"content"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			content = body.Content
			w.Header().Set("x-restli-id", "urn:li:share:2")
			w.WriteHeader(http.StatusCreated)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	result, err := NewLinkedIn(redirectClient(t, srv)).Publish(context.Background(),
		&domain.Post{Platform: domain.PlatformLinkedIn, Content: "with a picture",
			Media: []domain.Media{{URL: "https://api.linkedin.com/media.jpg", Type: "image", MIME: "image/jpeg", Alt: "a picture"}}},
		&domain.Channel{ID: "c1", PlatformUserID: "person-1", AccessToken: "li-token"})
	if err != nil {
		t.Fatal(err)
	}
	if string(uploaded) != "jpg-bytes" {
		t.Fatalf("wrong upload bytes: %q", uploaded)
	}
	media, _ := content["media"].(map[string]any)
	if media["id"] != "urn:li:image:1" || media["altText"] != "a picture" {
		t.Fatalf("image was not attached: %+v", content)
	}
	if result.PlatformPostID != "urn:li:share:2" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestBlueskySessionIsCached(t *testing.T) {
	t.Parallel()
	var logins int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/xrpc/com.atproto.server.createSession":
			atomic.AddInt32(&logins, 1)
			_ = json.NewEncoder(w).Encode(map[string]any{"accessJwt": "jwt", "did": "did:plc:1"})
		case "/xrpc/com.atproto.repo.createRecord":
			if r.Header.Get("Authorization") != "Bearer jwt" {
				t.Errorf("missing JWT")
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"uri": "at://did:plc:1/app.bsky.feed.post/abc", "cid": "cid1"})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := NewBluesky(localClient())
	account := &domain.Channel{
		ID: "c1", Platform: domain.PlatformBluesky, Username: "alice.bsky.social",
		AccessToken: "app-password", Meta: map[string]any{"service": srv.URL},
	}
	post := &domain.Post{ID: "p1", Platform: domain.PlatformBluesky, Content: "hello bsky https://example.com"}
	for i := 0; i < 2; i++ {
		result, err := client.Publish(context.Background(), post, account)
		if err != nil {
			t.Fatal(err)
		}
		if result.PlatformPostID != "abc" {
			t.Fatalf("unexpected result: %+v", result)
		}
	}
	if logins != 1 {
		t.Fatalf("session was not cached: %d logins", logins)
	}
}

func TestLinkFacets(t *testing.T) {
	t.Parallel()
	text := "read https://example.com/a, then https://x.com/b"
	facets := linkFacets(text)
	if len(facets) != 2 {
		t.Fatalf("want 2 facets, got %d: %+v", len(facets), facets)
	}
	index := facets[0]["index"].(map[string]any)
	start, end := index["byteStart"].(int), index["byteEnd"].(int)
	if text[start:end] != "https://example.com/a" {
		t.Fatalf("facet offsets are wrong: %q", text[start:end])
	}
}

func TestFailHTTPCategories(t *testing.T) {
	t.Parallel()
	tests := []struct {
		status    int
		category  domain.ErrorCategory
		retryable bool
	}{
		{429, domain.CategoryRateLimit, true},
		{401, domain.CategoryAuth, false},
		{403, domain.CategoryPermission, false},
		{500, domain.CategoryServer, true},
		{503, domain.CategoryServer, true},
		{422, domain.CategoryContent, false},
	}
	for _, tc := range tests {
		err := FailHTTP("test", &HTTPError{Status: tc.status, Body: "body"})
		if err.Category != tc.category || err.Retryable != tc.retryable {
			t.Fatalf("status %d: got %+v", tc.status, err)
		}
	}
	if err := FailHTTP("test", io.ErrUnexpectedEOF); err.Category != domain.CategoryServer || !err.Retryable {
		t.Fatalf("transport errors should be retryable server errors: %+v", err)
	}
}

func TestRetryAfterParsing(t *testing.T) {
	t.Parallel()
	if got := parseRetryAfter("30"); got != 30*time.Second {
		t.Fatalf("got %v", got)
	}
	if got := parseRetryAfter("garbage"); got != 0 {
		t.Fatalf("got %v", got)
	}
	future := time.Now().Add(2 * time.Second).UTC().Format(http.TimeFormat)
	if got := parseRetryAfter(future); got <= 0 || got > 3*time.Second {
		t.Fatalf("got %v", got)
	}
}

func TestPublicIPGuard(t *testing.T) {
	t.Parallel()
	blocked := []string{"127.0.0.1", "10.1.2.3", "192.168.1.0", "169.254.169.254", "100.64.0.1", "::1"}
	for _, raw := range blocked {
		if isPublicIP(net.ParseIP(raw)) {
			t.Fatalf("%s should be blocked", raw)
		}
	}
	if !isPublicIP(net.ParseIP("8.8.8.8")) {
		t.Fatal("8.8.8.8 should be allowed")
	}
}

func TestDownloadRefusesPrivateByDefault(t *testing.T) {
	t.Parallel()
	client := NewClient(2 * time.Second)
	client.AllowPrivate = false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("data"))
	}))
	defer srv.Close()
	if _, _, err := client.Download(context.Background(), srv.URL); err == nil {
		t.Fatal("download from a private address must be refused")
	}
}

func asPublishError(err error, target **domain.PublishError) bool { return errors.As(err, target) }
