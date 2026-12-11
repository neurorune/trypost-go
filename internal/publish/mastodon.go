package publish

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"strings"

	"github.com/neurorune/trypost-go/internal/domain"
)

// Mastodon publishes through the instance's REST API. Credentials are the
// account access token; the instance host lives in the channel metadata.
type Mastodon struct {
	client *Client
}

// NewMastodon builds the Mastodon adapter.
func NewMastodon(c *Client) *Mastodon { return &Mastodon{client: c} }

func (m *Mastodon) Publish(ctx context.Context, post *domain.Post, account *domain.Channel) (domain.PublishResult, error) {
	instance := metaString(account.Meta, "instance")
	if instance == "" {
		return domain.PublishResult{}, Fail(domain.CategoryAuth, false,
			"mastodon: channel metadata is missing `instance`")
	}
	if !strings.HasPrefix(instance, "http://") && !strings.HasPrefix(instance, "https://") {
		instance = "https://" + instance
	}
	base := strings.TrimRight(instance, "/")

	mediaIDs := make([]string, 0, len(post.Media))
	for _, item := range post.Media {
		if len(mediaIDs) >= 4 {
			break
		}
		id, err := m.uploadMedia(ctx, base, account.AccessToken, item)
		if err != nil {
			return domain.PublishResult{}, err
		}
		mediaIDs = append(mediaIDs, id)
	}

	payload := map[string]any{
		"status":     post.Content,
		"visibility": "public",
	}
	if len(mediaIDs) > 0 {
		payload["media_ids"] = mediaIDs
	}
	if spoiler := metaString(post.Meta, "spoiler_text"); spoiler != "" {
		payload["spoiler_text"] = spoiler
	}
	headers := map[string]string{
		"Authorization":   "Bearer " + account.AccessToken,
		"Idempotency-Key": post.ID,
	}
	var out struct {
		ID  string `json:"id"`
		URL string `json:"url"`
	}
	if _, err := m.client.Do(ctx, http.MethodPost, base+"/api/v1/statuses", headers, payload, &out); err != nil {
		return domain.PublishResult{}, FailHTTP("mastodon", err)
	}
	return domain.PublishResult{PlatformPostID: out.ID, URL: out.URL}, nil
}

func (m *Mastodon) uploadMedia(ctx context.Context, base, token string, item domain.Media) (string, error) {
	data, contentType, err := m.client.Download(ctx, item.URL)
	if err != nil {
		return "", Fail(domain.CategoryMedia, true, "mastodon: %v", err)
	}
	if contentType == "" {
		contentType = item.MIME
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	filename := item.OriginalFilename
	if filename == "" {
		filename = "media"
	}
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return "", Fail(domain.CategoryMedia, false, "mastodon: %v", err)
	}
	if _, err := part.Write(data); err != nil {
		return "", Fail(domain.CategoryMedia, false, "mastodon: %v", err)
	}
	if item.Alt != "" {
		_ = writer.WriteField("description", item.Alt)
	}
	if err := writer.Close(); err != nil {
		return "", Fail(domain.CategoryMedia, false, "mastodon: %v", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/api/v1/media", &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("User-Agent", "trypost-go/0.1")
	resp, err := m.client.HTTP.Do(req)
	if err != nil {
		return "", Fail(domain.CategoryMedia, true, "mastodon: upload failed: %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", FailHTTP("mastodon media", &HTTPError{Status: resp.StatusCode, Body: strings.TrimSpace(string(raw))})
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || out.ID == "" {
		return "", Fail(domain.CategoryMedia, false, "mastodon: unexpected media response")
	}
	return out.ID, nil
}

func metaString(meta map[string]any, key string) string {
	if meta == nil {
		return ""
	}
	if v, ok := meta[key].(string); ok {
		return strings.TrimSpace(v)
	}
	return ""
}
