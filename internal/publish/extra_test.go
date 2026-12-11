package publish

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/neurorune/trypost-go/internal/domain"
)

// extraRewriteTransport sends requests for third-party hosts to a local test
// server. The publishers hard-code production endpoints, so this is the only
// way to exercise them without hitting the network. It duplicates
// rewriteTransport from publish_test.go with unique names because Go does not
// allow two functions with the same name in one package.
type extraRewriteTransport struct {
	base   *url.URL
	baseRT http.RoundTripper
}

func (t *extraRewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.URL.Scheme = t.base.Scheme
	clone.URL.Host = t.base.Host
	clone.Host = t.base.Host
	return t.baseRT.RoundTrip(clone)
}

func newExtraClient(t *testing.T, srv *httptest.Server) *Client {
	t.Helper()
	base, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	return &Client{
		HTTP:         &http.Client{Timeout: 5 * time.Second, Transport: &extraRewriteTransport{base: base, baseRT: http.DefaultTransport}},
		AllowPrivate: true,
		MaxMedia:     1 << 20,
	}
}

func wantExtraPublishError(t *testing.T, err error, category domain.ErrorCategory) *domain.PublishError {
	t.Helper()
	var pubErr *domain.PublishError
	if !errors.As(err, &pubErr) {
		t.Fatalf("want a *domain.PublishError, got %T: %v", err, err)
	}
	if pubErr.Category != category {
		t.Fatalf("want category %q, got %q (%v)", category, pubErr.Category, pubErr)
	}
	return pubErr
}

func TestFacebookPublishText(t *testing.T) {
	t.Parallel()
	var auth, message string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v21.0/page-1/feed" {
			http.NotFound(w, r)
			return
		}
		auth = r.Header.Get("Authorization")
		var body struct {
			Message string `json:"message"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		message = body.Message
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "page-1_100"})
	}))
	defer srv.Close()

	result, err := NewFacebook(newExtraClient(t, srv)).Publish(context.Background(),
		&domain.Post{ID: "p1", Platform: domain.PlatformFacebook, Content: "hello facebook"},
		&domain.Channel{ID: "c1", PlatformUserID: "page-1", AccessToken: "fb-token"})
	if err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer fb-token" || message != "hello facebook" {
		t.Fatalf("unexpected request: auth=%q message=%q", auth, message)
	}
	if result.PlatformPostID != "page-1_100" || result.URL != "https://www.facebook.com/page-1_100" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestFacebookPublishPhoto(t *testing.T) {
	t.Parallel()
	var payload struct {
		URL       string `json:"url"`
		Caption   string `json:"caption"`
		Published bool   `json:"published"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v20.0/page-1/photos" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewDecoder(r.Body).Decode(&payload)
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "photo-1", "post_id": "page-1_200"})
	}))
	defer srv.Close()

	result, err := NewFacebook(newExtraClient(t, srv)).Publish(context.Background(),
		&domain.Post{
			ID: "p1", Platform: domain.PlatformFacebook, Content: "a photo",
			Media: []domain.Media{{URL: "https://media.example/a.png", Type: "image"}},
		},
		&domain.Channel{ID: "c1", PlatformUserID: "page-1", AccessToken: "fb-token",
			Meta: map[string]any{"graph_version": "v20.0"}})
	if err != nil {
		t.Fatal(err)
	}
	if payload.URL != "https://media.example/a.png" || payload.Caption != "a photo" || !payload.Published {
		t.Fatalf("unexpected photo payload: %+v", payload)
	}
	if result.PlatformPostID != "page-1_200" || result.URL != "https://www.facebook.com/page-1_200" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestFacebookPublishVideo(t *testing.T) {
	t.Parallel()
	var fileURL, description string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v21.0/page-1/videos" {
			http.NotFound(w, r)
			return
		}
		var body struct {
			FileURL     string `json:"file_url"`
			Description string `json:"description"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		fileURL, description = body.FileURL, body.Description
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "video-1"})
	}))
	defer srv.Close()

	result, err := NewFacebook(newExtraClient(t, srv)).Publish(context.Background(),
		&domain.Post{
			ID: "p1", Platform: domain.PlatformFacebook, Content: "a video",
			Media: []domain.Media{{URL: "https://media.example/a.mp4", Type: "video"}},
		},
		&domain.Channel{ID: "c1", PlatformUserID: "page-1", AccessToken: "fb-token"})
	if err != nil {
		t.Fatal(err)
	}
	if fileURL != "https://media.example/a.mp4" || description != "a video" {
		t.Fatalf("unexpected video payload: url=%q description=%q", fileURL, description)
	}
	if result.PlatformPostID != "video-1" || result.URL != "https://www.facebook.com/video-1" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestInstagramRequiresMedia(t *testing.T) {
	t.Parallel()
	_, err := NewInstagram(&Client{}).Publish(context.Background(),
		&domain.Post{ID: "p1", Platform: domain.PlatformInstagram, Content: "text only"},
		&domain.Channel{ID: "c1", PlatformUserID: "ig-1", AccessToken: "tok"})
	wantExtraPublishError(t, err, domain.CategoryUnsupported)
}

func TestInstagramCarousel(t *testing.T) {
	t.Parallel()
	var childCount int
	var children []string
	var parentChildren, parentCaption string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v21.0/ig-1/media":
			var body struct {
				MediaType      string `json:"media_type"`
				ImageURL       string `json:"image_url"`
				IsCarouselItem bool   `json:"is_carousel_item"`
				Children       string `json:"children"`
				Caption        string `json:"caption"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode container: %v", err)
			}
			if body.MediaType == "CAROUSEL" {
				parentChildren, parentCaption = body.Children, body.Caption
				_ = json.NewEncoder(w).Encode(map[string]any{"id": "parent-1"})
				return
			}
			if !body.IsCarouselItem {
				t.Errorf("child container must set is_carousel_item")
			}
			childCount++
			children = append(children, body.ImageURL)
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "child-" + strconv.Itoa(childCount)})
		case "/v21.0/ig-1/media_publish":
			var body struct {
				CreationID string `json:"creation_id"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body.CreationID != "parent-1" {
				t.Errorf("unexpected creation id: %q", body.CreationID)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "ig-media-9"})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	result, err := NewInstagram(newExtraClient(t, srv)).Publish(context.Background(),
		&domain.Post{
			ID: "p1", Platform: domain.PlatformInstagram, Content: "hello ig",
			Media: []domain.Media{
				{URL: "https://media.example/a.png", Type: "image"},
				{URL: "https://media.example/b.png", Type: "image"},
			},
		},
		&domain.Channel{ID: "c1", PlatformUserID: "ig-1", AccessToken: "ig-token"})
	if err != nil {
		t.Fatal(err)
	}
	if childCount != 2 || len(children) != 2 {
		t.Fatalf("want 2 carousel children, got %d", childCount)
	}
	if parentChildren != "child-1,child-2" || parentCaption != "hello ig" {
		t.Fatalf("unexpected carousel parent: children=%q caption=%q", parentChildren, parentCaption)
	}
	if result.PlatformPostID != "ig-media-9" || result.URL != "https://www.instagram.com/p/ig-media-9/" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestInstagramSingleImage(t *testing.T) {
	t.Parallel()
	var imageURL, caption string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v21.0/ig-1/media":
			var body struct {
				ImageURL string `json:"image_url"`
				Caption  string `json:"caption"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			imageURL, caption = body.ImageURL, body.Caption
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "container-1"})
		case "/v21.0/ig-1/media_publish":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "ig-media-1"})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	_, err := NewInstagram(newExtraClient(t, srv)).Publish(context.Background(),
		&domain.Post{
			ID: "p1", Platform: domain.PlatformInstagram, Content: "one image",
			Media: []domain.Media{{URL: "https://media.example/a.png", Type: "image"}},
		},
		&domain.Channel{ID: "c1", PlatformUserID: "ig-1", AccessToken: "ig-token"})
	if err != nil {
		t.Fatal(err)
	}
	if imageURL != "https://media.example/a.png" || caption != "one image" {
		t.Fatalf("unexpected container: url=%q caption=%q", imageURL, caption)
	}
}

func TestThreadsPublishText(t *testing.T) {
	t.Parallel()
	var mediaType, text string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1.0/th-1/threads":
			var body struct {
				MediaType string `json:"media_type"`
				Text      string `json:"text"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			mediaType, text = body.MediaType, body.Text
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "container-1"})
		case "/v1.0/th-1/threads_publish":
			var body struct {
				CreationID string `json:"creation_id"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body.CreationID != "container-1" {
				t.Errorf("unexpected creation id: %q", body.CreationID)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":        "thread-9",
				"permalink": "https://www.threads.net/@alice/post/thread-9",
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	result, err := NewThreads(newExtraClient(t, srv)).Publish(context.Background(),
		&domain.Post{ID: "p1", Platform: domain.PlatformThreads, Content: "hello threads"},
		&domain.Channel{ID: "c1", PlatformUserID: "th-1", AccessToken: "th-token"})
	if err != nil {
		t.Fatal(err)
	}
	if mediaType != "TEXT" || text != "hello threads" {
		t.Fatalf("unexpected request: media_type=%q text=%q", mediaType, text)
	}
	if result.PlatformPostID != "thread-9" || result.URL != "https://www.threads.net/@alice/post/thread-9" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestPinterestPublish(t *testing.T) {
	t.Parallel()
	var auth string
	var body struct {
		BoardID     string `json:"board_id"`
		Title       string `json:"title"`
		Description string `json:"description"`
		MediaSource struct {
			SourceType string `json:"source_type"`
			URL        string `json:"url"`
		} `json:"media_source"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v5/pins" {
			http.NotFound(w, r)
			return
		}
		auth = r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&body)
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "pin-1"})
	}))
	defer srv.Close()

	result, err := NewPinterest(newExtraClient(t, srv)).Publish(context.Background(),
		&domain.Post{
			ID: "p1", Platform: domain.PlatformPinterest, Content: "Pin title\nlonger description",
			Media: []domain.Media{{URL: "https://media.example/a.png", Type: "image"}},
		},
		&domain.Channel{ID: "c1", AccessToken: "pin-token", Meta: map[string]any{"board_id": "board-1"}})
	if err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer pin-token" {
		t.Fatalf("unexpected auth: %q", auth)
	}
	if body.BoardID != "board-1" || body.Title != "Pin title" || body.Description != "Pin title\nlonger description" {
		t.Fatalf("unexpected pin payload: %+v", body)
	}
	if body.MediaSource.SourceType != "image_url" || body.MediaSource.URL != "https://media.example/a.png" {
		t.Fatalf("unexpected media source: %+v", body.MediaSource)
	}
	if result.PlatformPostID != "pin-1" || result.URL != "https://www.pinterest.com/pin/pin-1/" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestPinterestRequiresBoard(t *testing.T) {
	t.Parallel()
	_, err := NewPinterest(&Client{}).Publish(context.Background(),
		&domain.Post{
			ID: "p1", Platform: domain.PlatformPinterest, Content: "pin",
			Media: []domain.Media{{URL: "https://media.example/a.png", Type: "image"}},
		},
		&domain.Channel{ID: "c1", AccessToken: "pin-token"})
	wantExtraPublishError(t, err, domain.CategoryContent)
}

func TestYouTubeResumableUpload(t *testing.T) {
	t.Parallel()
	videoBytes := []byte("fake-video-bytes")
	var initTitle, initDescription, initPrivacy, initType, initLength string
	var uploaded []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/video.mp4":
			w.Header().Set("Content-Type", "video/mp4")
			_, _ = w.Write(videoBytes)
		case r.Method == http.MethodPost && r.URL.Path == "/upload/youtube/v3/videos":
			if r.URL.Query().Get("uploadType") != "resumable" || r.URL.Query().Get("part") != "snippet,status" {
				t.Errorf("unexpected query: %s", r.URL.RawQuery)
			}
			initType = r.Header.Get("X-Upload-Content-Type")
			initLength = r.Header.Get("X-Upload-Content-Length")
			var body struct {
				Snippet struct {
					Title       string `json:"title"`
					Description string `json:"description"`
				} `json:"snippet"`
				Status struct {
					PrivacyStatus string `json:"privacyStatus"`
				} `json:"status"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			initTitle, initDescription, initPrivacy = body.Snippet.Title, body.Snippet.Description, body.Status.PrivacyStatus
			w.Header().Set("Location", "http://"+r.Host+"/upload/session")
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPut && r.URL.Path == "/upload/session":
			uploaded, _ = io.ReadAll(r.Body)
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "yt-1"})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	result, err := NewYouTube(newExtraClient(t, srv)).Publish(context.Background(),
		&domain.Post{
			ID: "p1", Platform: domain.PlatformYouTube, Content: "My video title\nmore details",
			Media: []domain.Media{{URL: srv.URL + "/video.mp4", Type: "video", MIME: "video/mp4"}},
		},
		&domain.Channel{ID: "c1", AccessToken: "yt-token"})
	if err != nil {
		t.Fatal(err)
	}
	if initTitle != "My video title" || initDescription != "My video title\nmore details" || initPrivacy != "public" {
		t.Fatalf("unexpected init payload: title=%q description=%q privacy=%q", initTitle, initDescription, initPrivacy)
	}
	if initType != "video/mp4" || initLength != "16" {
		t.Fatalf("unexpected upload headers: type=%q length=%q", initType, initLength)
	}
	if string(uploaded) != string(videoBytes) {
		t.Fatalf("uploaded bytes differ: %q", uploaded)
	}
	if result.PlatformPostID != "yt-1" || result.URL != "https://youtu.be/yt-1" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestYouTubeRequiresVideo(t *testing.T) {
	t.Parallel()
	_, err := NewYouTube(&Client{}).Publish(context.Background(),
		&domain.Post{ID: "p1", Platform: domain.PlatformYouTube, Content: "text only"},
		&domain.Channel{ID: "c1", AccessToken: "yt-token"})
	wantExtraPublishError(t, err, domain.CategoryUnsupported)
}

func TestTikTokPublish(t *testing.T) {
	t.Parallel()
	var auth, title, privacy, source, videoURL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/post/publish/video/init/" {
			http.NotFound(w, r)
			return
		}
		auth = r.Header.Get("Authorization")
		var body struct {
			PostInfo struct {
				Title        string `json:"title"`
				PrivacyLevel string `json:"privacy_level"`
			} `json:"post_info"`
			SourceInfo struct {
				Source   string `json:"source"`
				VideoURL string `json:"video_url"`
			} `json:"source_info"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		title, privacy = body.PostInfo.Title, body.PostInfo.PrivacyLevel
		source, videoURL = body.SourceInfo.Source, body.SourceInfo.VideoURL
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"publish_id": "publish-1"}})
	}))
	defer srv.Close()

	result, err := NewTikTok(newExtraClient(t, srv)).Publish(context.Background(),
		&domain.Post{
			ID: "p1", Platform: domain.PlatformTikTok, Content: "tiktok title",
			Media: []domain.Media{{URL: "https://media.example/v.mp4", Type: "video"}},
		},
		&domain.Channel{ID: "c1", AccessToken: "tt-token"})
	if err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer tt-token" {
		t.Fatalf("unexpected auth: %q", auth)
	}
	if title != "tiktok title" || privacy != "SELF_ONLY" || source != "PULL_FROM_URL" || videoURL != "https://media.example/v.mp4" {
		t.Fatalf("unexpected payload: title=%q privacy=%q source=%q url=%q", title, privacy, source, videoURL)
	}
	if result.PlatformPostID != "publish-1" || result.URL != "" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestTikTokMapsAPIError(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error": map[string]any{"code": "rate_limit_exceeded", "message": "slow down"},
		})
	}))
	defer srv.Close()

	_, err := NewTikTok(newExtraClient(t, srv)).Publish(context.Background(),
		&domain.Post{
			ID: "p1", Platform: domain.PlatformTikTok, Content: "title",
			Media: []domain.Media{{URL: "https://media.example/v.mp4", Type: "video"}},
		},
		&domain.Channel{ID: "c1", AccessToken: "tt-token"})
	pubErr := wantExtraPublishError(t, err, domain.CategoryRateLimit)
	if !pubErr.Retryable {
		t.Fatal("rate limit errors should be retryable")
	}
}

func TestGoogleBusinessPublish(t *testing.T) {
	t.Parallel()
	var auth, summary string
	var media []googleBusinessMedia
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v4/accounts/acc-1/locations/loc-1/localPosts" {
			http.NotFound(w, r)
			return
		}
		auth = r.Header.Get("Authorization")
		var body struct {
			LanguageCode string                `json:"languageCode"`
			Summary      string                `json:"summary"`
			Media        []googleBusinessMedia `json:"media"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.LanguageCode != "en" {
			t.Errorf("unexpected language code: %q", body.LanguageCode)
		}
		summary, media = body.Summary, body.Media
		_ = json.NewEncoder(w).Encode(map[string]any{
			"name":      "accounts/acc-1/locations/loc-1/localPosts/5",
			"searchUrl": "https://g.page/example/post",
		})
	}))
	defer srv.Close()

	result, err := NewGoogleBusiness(newExtraClient(t, srv)).Publish(context.Background(),
		&domain.Post{
			ID: "p1", Platform: domain.PlatformGoogleBusiness, Content: "hello gbp",
			Media: []domain.Media{{URL: "https://media.example/a.png", Type: "image"}},
		},
		&domain.Channel{
			ID: "c1", AccessToken: "gbp-token",
			Meta: map[string]any{"account_id": "acc-1", "location_id": "loc-1"},
		})
	if err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer gbp-token" || summary != "hello gbp" {
		t.Fatalf("unexpected request: auth=%q summary=%q", auth, summary)
	}
	if len(media) != 1 || media[0].MediaFormat != "PHOTO" || media[0].SourceURL != "https://media.example/a.png" {
		t.Fatalf("unexpected media: %+v", media)
	}
	if result.PlatformPostID != "accounts/acc-1/locations/loc-1/localPosts/5" || result.URL != "https://g.page/example/post" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestUploadXMedia(t *testing.T) {
	t.Parallel()
	files := map[string][]byte{
		"/a.png": []byte("png-bytes"),
		"/b.png": []byte("second-image"),
	}
	var uploads int
	var gotAuth string
	var uploaded [][]byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			data, ok := files[r.URL.Path]
			if !ok {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(data)
			return
		}
		if r.URL.Path != "/2/media/upload" {
			http.NotFound(w, r)
			return
		}
		gotAuth = r.Header.Get("Authorization")
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("parse multipart: %v", err)
		}
		file, header, err := r.FormFile("media")
		if err != nil {
			t.Errorf("missing media field: %v", err)
			return
		}
		defer file.Close()
		data, _ := io.ReadAll(file)
		if header.Filename == "" {
			t.Errorf("upload has no filename")
		}
		uploaded = append(uploaded, data)
		uploads++
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{"id": "media-" + strconv.Itoa(uploads)},
		})
	}))
	defer srv.Close()

	ids, err := UploadXMedia(context.Background(), newExtraClient(t, srv), "x-token", []domain.Media{
		{URL: "https://media.example/a.png", Type: "image", MIME: "image/png", OriginalFilename: "a.png"},
		{URL: "https://media.example/b.png", Type: "image", MIME: "image/png", OriginalFilename: "b.png"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if gotAuth != "Bearer x-token" {
		t.Fatalf("unexpected auth: %q", gotAuth)
	}
	if len(ids) != 2 || ids[0] != "media-1" || ids[1] != "media-2" {
		t.Fatalf("unexpected ids: %+v", ids)
	}
	if len(uploaded) != 2 || string(uploaded[0]) != "png-bytes" || string(uploaded[1]) != "second-image" {
		t.Fatalf("unexpected uploaded bytes: %q", uploaded)
	}
}

func TestUploadLinkedInImage(t *testing.T) {
	t.Parallel()
	var initOwner, uploadAuth string
	var uploaded []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/pic.png":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("image-bytes"))
		case r.Method == http.MethodPost && r.URL.Path == "/rest/images":
			if r.URL.Query().Get("action") != "initializeUpload" {
				t.Errorf("unexpected action: %q", r.URL.Query().Get("action"))
			}
			var body struct {
				InitializeUploadRequest struct {
					Owner string `json:"owner"`
				} `json:"initializeUploadRequest"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			initOwner = body.InitializeUploadRequest.Owner
			_ = json.NewEncoder(w).Encode(map[string]any{
				"value": map[string]any{
					"uploadUrl": "http://" + r.Host + "/linkedin-upload",
					"image":     "urn:li:image:55",
				},
			})
		case r.Method == http.MethodPut && r.URL.Path == "/linkedin-upload":
			uploadAuth = r.Header.Get("Authorization")
			uploaded, _ = io.ReadAll(r.Body)
			w.WriteHeader(http.StatusCreated)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	urn, err := UploadLinkedInImage(context.Background(), newExtraClient(t, srv),
		"li-token", "urn:li:organization:42",
		domain.Media{URL: "https://media.example/pic.png", Type: "image", MIME: "image/png"})
	if err != nil {
		t.Fatal(err)
	}
	if urn != "urn:li:image:55" {
		t.Fatalf("unexpected image urn: %q", urn)
	}
	if initOwner != "urn:li:organization:42" {
		t.Fatalf("unexpected owner: %q", initOwner)
	}
	if uploadAuth != "Bearer li-token" || string(uploaded) != "image-bytes" {
		t.Fatalf("unexpected upload: auth=%q bytes=%q", uploadAuth, string(uploaded))
	}
}

func TestUploadLinkedInImageRejectsNonImage(t *testing.T) {
	t.Parallel()
	_, err := UploadLinkedInImage(context.Background(), &Client{}, "tok", "urn:li:person:1",
		domain.Media{URL: "https://media.example/doc.pdf", Type: "document"})
	wantExtraPublishError(t, err, domain.CategoryUnsupported)
}
