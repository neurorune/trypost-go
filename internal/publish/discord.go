package publish

import (
	"context"
	"fmt"
	"net/http"

	"github.com/neurorune/trypost-go/internal/domain"
)

// Discord posts a message through a bot token. The guild is the channel's
// platform user id; the target channel is in metadata.
type Discord struct {
	client *Client
}

// NewDiscord builds the Discord adapter.
func NewDiscord(c *Client) *Discord { return &Discord{client: c} }

func (d *Discord) Publish(ctx context.Context, post *domain.Post, account *domain.Channel) (domain.PublishResult, error) {
	channelID := metaString(post.Meta, "channel_id")
	if channelID == "" {
		return domain.PublishResult{}, Fail(domain.CategoryContent, false,
			"discord: select a channel for this post (meta.channel_id)")
	}
	payload := map[string]any{}
	if post.Content != "" {
		payload["content"] = post.Content
	}
	embeds := make([]map[string]any, 0, len(post.Media))
	for _, item := range post.Media {
		if len(embeds) >= 10 {
			break
		}
		if item.IsImage() {
			embeds = append(embeds, map[string]any{"image": map[string]any{"url": item.URL}})
		} else if item.IsVideo() {
			embeds = append(embeds, map[string]any{"url": item.URL})
		}
	}
	if len(embeds) > 0 {
		payload["embeds"] = embeds
	}
	headers := map[string]string{"Authorization": "Bot " + account.AccessToken}
	var out struct {
		ID string `json:"id"`
	}
	endpoint := fmt.Sprintf("https://discord.com/api/v10/channels/%s/messages", channelID)
	if _, err := d.client.Do(ctx, http.MethodPost, endpoint, headers, payload, &out); err != nil {
		return domain.PublishResult{}, FailHTTP("discord", err)
	}
	url := fmt.Sprintf("https://discord.com/channels/%s/%s/%s", account.PlatformUserID, channelID, out.ID)
	return domain.PublishResult{PlatformPostID: out.ID, URL: url}, nil
}
