package publish

import (
	"context"
	"fmt"
	"net/http"

	"github.com/neurorune/trypost-go/internal/domain"
)

// X publishes text through the v2 API with the OAuth2 user token stored on
// the channel. Media needs the v1.1 upload flow and is intentionally a clear
// error for now rather than a silently text-only post.
type X struct {
	client *Client
}

// NewX builds the X adapter.
func NewX(c *Client) *X { return &X{client: c} }

func (x *X) Publish(ctx context.Context, post *domain.Post, account *domain.Channel) (domain.PublishResult, error) {
	if len(post.Media) > 0 {
		return domain.PublishResult{}, Fail(domain.CategoryUnsupported, false,
			"x: media publishing is not implemented in this build yet")
	}
	headers := map[string]string{"Authorization": "Bearer " + account.AccessToken}
	payload := map[string]any{"text": post.Content}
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
