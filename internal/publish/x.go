package publish

import (
	"context"
	"fmt"
	"net/http"

	"github.com/neurorune/trypost-go/internal/domain"
)

// X publishes text and images through the v2 API with the OAuth2 user token
// stored on the channel.
type X struct {
	client *Client
}

// NewX builds the X adapter.
func NewX(c *Client) *X { return &X{client: c} }

func (x *X) Publish(ctx context.Context, post *domain.Post, account *domain.Channel) (domain.PublishResult, error) {
	payload := map[string]any{"text": post.Content}
	if len(post.Media) > 0 {
		if len(post.Media) > 4 {
			return domain.PublishResult{}, Fail(domain.CategoryContent, false,
				"x: a post can attach at most 4 images")
		}
		for _, item := range post.Media {
			if !item.IsImage() {
				return domain.PublishResult{}, Fail(domain.CategoryUnsupported, false,
					"x: only images are supported; video needs the chunked upload flow")
			}
		}
		ids, err := UploadXMedia(ctx, x.client, account.AccessToken, post.Media)
		if err != nil {
			return domain.PublishResult{}, err
		}
		payload["media"] = map[string]any{"media_ids": ids}
	}
	headers := map[string]string{"Authorization": "Bearer " + account.AccessToken}
	var out struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if _, err := x.client.Do(ctx, http.MethodPost, "https://api.x.com/2/tweets", headers, payload, &out); err != nil {
		return domain.PublishResult{}, FailHTTP("x", err)
	}
	if out.Data.ID == "" {
		return domain.PublishResult{}, Fail(domain.CategoryUnknown, true, "x: response did not include a tweet id")
	}
	return domain.PublishResult{
		PlatformPostID: out.Data.ID,
		URL:            fmt.Sprintf("https://x.com/i/web/status/%s", out.Data.ID),
	}, nil
}
