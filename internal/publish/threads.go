package publish

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/neurorune/trypost-go/internal/domain"
)

// Threads publishes through the Threads Graph API. The channel platform user
// id is the Threads user id and the access token is a Threads user token.
type Threads struct {
	client *Client
}

// NewThreads builds the Threads adapter.
func NewThreads(c *Client) *Threads { return &Threads{client: c} }

func (t *Threads) Publish(ctx context.Context, post *domain.Post, account *domain.Channel) (domain.PublishResult, error) {
	userID := strings.TrimSpace(account.PlatformUserID)
	if userID == "" {
		return domain.PublishResult{}, Fail(domain.CategoryAuth, false,
			"threads: channel is missing a Threads user id")
	}
	if account.AccessToken == "" {
		return domain.PublishResult{}, Fail(domain.CategoryAuth, false,
			"threads: access token is missing")
	}
	if len(post.Media) > 1 {
		return domain.PublishResult{}, Fail(domain.CategoryUnsupported, false,
			"threads: publishing more than one media item is not implemented in this build")
	}

	root := fmt.Sprintf("https://graph.threads.net/%s/%s", threadsAPIVersion(account), userID)
	headers := map[string]string{"Authorization": "Bearer " + account.AccessToken}

	payload := map[string]any{"text": post.Content}
	if len(post.Media) == 1 {
		item := post.Media[0]
		switch {
		case item.IsImage():
			payload["media_type"] = "IMAGE"
			payload["image_url"] = item.URL
		case item.IsVideo():
			payload["media_type"] = "VIDEO"
			payload["video_url"] = item.URL
		default:
			return domain.PublishResult{}, Fail(domain.CategoryUnsupported, false,
				"threads: only images and videos can be published")
		}
	} else {
		payload["media_type"] = "TEXT"
	}

	var created struct {
		ID        string `json:"id"`
		Permalink string `json:"permalink"`
		Error     *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if _, err := t.client.Do(ctx, http.MethodPost, root+"/threads", headers, payload, &created); err != nil {
		return domain.PublishResult{}, FailHTTP("threads", err)
	}
	if created.Error != nil {
		return domain.PublishResult{}, Fail(domain.CategoryContent, false,
			"threads: %s", created.Error.Message)
	}
	if created.ID == "" {
		return domain.PublishResult{}, Fail(domain.CategoryUnknown, false,
			"threads: response did not include a container id")
	}

	publishPayload := map[string]any{"creation_id": created.ID}
	var published struct {
		ID        string `json:"id"`
		Permalink string `json:"permalink"`
		Error     *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if _, err := t.client.Do(ctx, http.MethodPost, root+"/threads_publish", headers, publishPayload, &published); err != nil {
		return domain.PublishResult{}, FailHTTP("threads", err)
	}
	if published.Error != nil {
		return domain.PublishResult{}, Fail(domain.CategoryContent, false,
			"threads: %s", published.Error.Message)
	}
	if published.ID == "" {
		return domain.PublishResult{}, Fail(domain.CategoryUnknown, false,
			"threads: response did not include a post id")
	}
	permalink := published.Permalink
	if permalink == "" {
		permalink = created.Permalink
	}
	return domain.PublishResult{
		PlatformPostID: published.ID,
		URL:            permalink,
	}, nil
}

// threadsAPIVersion returns the Threads API version stored on the channel,
// defaulting to the version this build was written against.
func threadsAPIVersion(account *domain.Channel) string {
	if version := metaString(account.Meta, "threads_version"); version != "" {
		return version
	}
	if version := metaString(account.Meta, "graph_version"); version != "" {
		return version
	}
	return "v1.0"
}
