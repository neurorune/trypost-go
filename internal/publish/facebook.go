package publish

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/neurorune/trypost-go/internal/domain"
)

// Facebook publishes to a Page through the Graph API. The channel's platform
// user id is the Page id and the channel access token is a Page token.
type Facebook struct {
	client *Client
}

// NewFacebook builds the Facebook Page adapter.
func NewFacebook(c *Client) *Facebook { return &Facebook{client: c} }

func (f *Facebook) Publish(ctx context.Context, post *domain.Post, account *domain.Channel) (domain.PublishResult, error) {
	pageID := strings.TrimSpace(account.PlatformUserID)
	if pageID == "" {
		return domain.PublishResult{}, Fail(domain.CategoryAuth, false,
			"facebook: channel is missing a page id")
	}
	if account.AccessToken == "" {
		return domain.PublishResult{}, Fail(domain.CategoryAuth, false,
			"facebook: page access token is missing")
	}
	base := fmt.Sprintf("https://graph.facebook.com/%s/%s", graphAPIVersion(account), pageID)
	headers := map[string]string{"Authorization": "Bearer " + account.AccessToken}

	if len(post.Media) == 0 {
		var out struct {
			ID string `json:"id"`
		}
		payload := map[string]any{"message": post.Content}
		if _, err := f.client.Do(ctx, http.MethodPost, base+"/feed", headers, payload, &out); err != nil {
			return domain.PublishResult{}, FailHTTP("facebook", err)
		}
		if out.ID == "" {
			return domain.PublishResult{}, Fail(domain.CategoryUnknown, false,
				"facebook: response did not include a post id")
		}
		return domain.PublishResult{
			PlatformPostID: out.ID,
			URL:            "https://www.facebook.com/" + out.ID,
		}, nil
	}

	if len(post.Media) > 1 {
		return domain.PublishResult{}, Fail(domain.CategoryUnsupported, false,
			"facebook: publishing more than one media item is not implemented in this build")
	}
	item := post.Media[0]
	switch {
	case item.IsImage():
		var out struct {
			ID     string `json:"id"`
			PostID string `json:"post_id"`
		}
		payload := map[string]any{
			"url":       item.URL,
			"caption":   post.Content,
			"published": true,
		}
		if _, err := f.client.Do(ctx, http.MethodPost, base+"/photos", headers, payload, &out); err != nil {
			return domain.PublishResult{}, FailHTTP("facebook", err)
		}
		id := out.PostID
		if id == "" {
			id = out.ID
		}
		if id == "" {
			return domain.PublishResult{}, Fail(domain.CategoryUnknown, false,
				"facebook: response did not include a post id")
		}
		return domain.PublishResult{
			PlatformPostID: id,
			URL:            "https://www.facebook.com/" + id,
		}, nil
	case item.IsVideo():
		var out struct {
			ID string `json:"id"`
		}
		payload := map[string]any{
			"file_url":    item.URL,
			"description": post.Content,
		}
		if _, err := f.client.Do(ctx, http.MethodPost, base+"/videos", headers, payload, &out); err != nil {
			return domain.PublishResult{}, FailHTTP("facebook", err)
		}
		if out.ID == "" {
			return domain.PublishResult{}, Fail(domain.CategoryUnknown, false,
				"facebook: response did not include a video id")
		}
		return domain.PublishResult{
			PlatformPostID: out.ID,
			URL:            "https://www.facebook.com/" + out.ID,
		}, nil
	default:
		return domain.PublishResult{}, Fail(domain.CategoryUnsupported, false,
			"facebook: only images and videos can be published")
	}
}

// graphAPIVersion returns the Graph API version stored on the channel,
// defaulting to the version this build was written against.
func graphAPIVersion(account *domain.Channel) string {
	if version := metaString(account.Meta, "graph_version"); version != "" {
		return version
	}
	return "v21.0"
}
