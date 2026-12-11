package publish

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/neurorune/trypost-go/internal/domain"
)

// Pinterest publishes a Pin. The destination board comes from the channel
// metadata and every Pin needs an image.
type Pinterest struct {
	client *Client
}

// NewPinterest builds the Pinterest adapter.
func NewPinterest(c *Client) *Pinterest { return &Pinterest{client: c} }

func (p *Pinterest) Publish(ctx context.Context, post *domain.Post, account *domain.Channel) (domain.PublishResult, error) {
	boardID := metaString(account.Meta, "board_id")
	if boardID == "" {
		return domain.PublishResult{}, Fail(domain.CategoryContent, false,
			"pinterest: channel metadata is missing `board_id`")
	}
	if account.AccessToken == "" {
		return domain.PublishResult{}, Fail(domain.CategoryAuth, false,
			"pinterest: access token is missing")
	}
	var image *domain.Media
	for idx := range post.Media {
		if post.Media[idx].IsImage() {
			image = &post.Media[idx]
			break
		}
	}
	if image == nil {
		return domain.PublishResult{}, Fail(domain.CategoryContent, false,
			"pinterest: a post needs an image")
	}

	payload := map[string]any{
		"board_id":    boardID,
		"title":       truncateRunes(firstLine(post.Content), 100),
		"description": post.Content,
		"media_source": map[string]any{
			"source_type": "image_url",
			"url":         image.URL,
		},
	}
	var out struct {
		ID string `json:"id"`
	}
	headers := map[string]string{"Authorization": "Bearer " + account.AccessToken}
	if _, err := p.client.Do(ctx, http.MethodPost, "https://api.pinterest.com/v5/pins", headers, payload, &out); err != nil {
		return domain.PublishResult{}, FailHTTP("pinterest", err)
	}
	if out.ID == "" {
		return domain.PublishResult{}, Fail(domain.CategoryUnknown, false,
			"pinterest: response did not include a pin id")
	}
	return domain.PublishResult{
		PlatformPostID: out.ID,
		URL:            fmt.Sprintf("https://www.pinterest.com/pin/%s/", out.ID),
	}, nil
}

// firstLine returns the first line of content with surrounding whitespace
// removed. Several networks use it as a title.
func firstLine(content string) string {
	if idx := strings.IndexByte(content, '\n'); idx >= 0 {
		content = content[:idx]
	}
	return strings.TrimSpace(content)
}
