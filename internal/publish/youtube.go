package publish

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/neurorune/trypost-go/internal/domain"
)

// YouTube uploads a Short through the resumable upload endpoint. The adapter
// buffers the video once because the resumable protocol needs the exact byte
// length before the upload starts.
type YouTube struct {
	client *Client
}

// NewYouTube builds the YouTube adapter.
func NewYouTube(c *Client) *YouTube { return &YouTube{client: c} }

func (y *YouTube) Publish(ctx context.Context, post *domain.Post, account *domain.Channel) (domain.PublishResult, error) {
	if len(post.Media) != 1 || !post.Media[0].IsVideo() {
		return domain.PublishResult{}, Fail(domain.CategoryUnsupported, false,
			"youtube: a post needs exactly one video")
	}
	if account.AccessToken == "" {
		return domain.PublishResult{}, Fail(domain.CategoryAuth, false,
			"youtube: access token is missing")
	}
	item := post.Media[0]
	data, contentType, err := y.client.Download(ctx, item.URL)
	if err != nil {
		return domain.PublishResult{}, Fail(domain.CategoryMedia, true,
			"youtube: %v", err)
	}
	if contentType == "" {
		contentType = item.MIME
	}
	if contentType == "" {
		contentType = "video/mp4"
	}

	title := truncateRunes(firstLine(post.Content), 100)
	if title == "" {
		title = "Untitled"
	}
	privacy := metaString(account.Meta, "privacy_status")
	if privacy == "" {
		privacy = "public"
	}
	initPayload := map[string]any{
		"snippet": map[string]any{
			"title":       title,
			"description": post.Content,
		},
		"status": map[string]any{
			"privacyStatus": privacy,
		},
	}
	headers := map[string]string{
		"Authorization":           "Bearer " + account.AccessToken,
		"X-Upload-Content-Type":   contentType,
		"X-Upload-Content-Length": strconv.Itoa(len(data)),
	}
	resp, err := y.client.Do(ctx, http.MethodPost,
		"https://www.googleapis.com/upload/youtube/v3/videos?uploadType=resumable&part=snippet,status",
		headers, initPayload, nil)
	if err != nil {
		return domain.PublishResult{}, FailHTTP("youtube", err)
	}
	uploadURL := resp.Header.Get("Location")
	if uploadURL == "" {
		return domain.PublishResult{}, Fail(domain.CategoryUnknown, false,
			"youtube: upload session did not include a Location header")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, uploadURL, bytes.NewReader(data))
	if err != nil {
		return domain.PublishResult{}, Fail(domain.CategoryUnknown, false,
			"youtube: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+account.AccessToken)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Content-Length", strconv.Itoa(len(data)))
	resp, err = y.client.HTTP.Do(req)
	if err != nil {
		return domain.PublishResult{}, Fail(domain.CategoryServer, true,
			"youtube: upload failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return domain.PublishResult{}, failHTTPResponse("youtube media", resp)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return domain.PublishResult{}, Fail(domain.CategoryServer, true,
			"youtube: reading upload response: %v", err)
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return domain.PublishResult{}, Fail(domain.CategoryUnknown, false,
			"youtube: decoding upload response: %v", err)
	}
	if out.ID == "" {
		return domain.PublishResult{}, Fail(domain.CategoryUnknown, false,
			"youtube: response did not include a video id")
	}
	return domain.PublishResult{
		PlatformPostID: out.ID,
		URL:            "https://youtu.be/" + out.ID,
	}, nil
}

// failHTTPResponse turns a raw non-2xx response into a categorized error.
// Callers keep ownership of resp.Body and must close it.
func failHTTPResponse(platform string, resp *http.Response) *domain.PublishError {
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return FailHTTP(platform, &HTTPError{
		Status:     resp.StatusCode,
		Body:       strings.TrimSpace(string(raw)),
		RetryAfter: parseRetryAfter(resp.Header.Get("Retry-After")),
	})
}
