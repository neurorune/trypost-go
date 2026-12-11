package publish

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/neurorune/trypost-go/internal/domain"
)

// Instagram publishes to an Instagram Business account through the Facebook
// Graph API. Every post needs media: text-only posts are not supported by
// Instagram, so they are reported as unsupported instead of being dropped.
type Instagram struct {
	client *Client
}

// NewInstagram builds the Instagram adapter.
func NewInstagram(c *Client) *Instagram { return &Instagram{client: c} }

func (i *Instagram) Publish(ctx context.Context, post *domain.Post, account *domain.Channel) (domain.PublishResult, error) {
	userID := strings.TrimSpace(account.PlatformUserID)
	if userID == "" {
		return domain.PublishResult{}, Fail(domain.CategoryAuth, false,
			"instagram: channel is missing an Instagram user id")
	}
	if account.AccessToken == "" {
		return domain.PublishResult{}, Fail(domain.CategoryAuth, false,
			"instagram: access token is missing")
	}
	if len(post.Media) == 0 {
		return domain.PublishResult{}, Fail(domain.CategoryUnsupported, false,
			"instagram: a post needs at least one image or video")
	}
	for idx, item := range post.Media {
		if !item.IsImage() && !item.IsVideo() {
			return domain.PublishResult{}, Fail(domain.CategoryUnsupported, false,
				"instagram: media[%d] is not an image or video", idx)
		}
	}

	root := fmt.Sprintf("https://graph.facebook.com/%s/%s", graphAPIVersion(account), userID)
	headers := map[string]string{"Authorization": "Bearer " + account.AccessToken}

	var containerID string
	var err error
	if len(post.Media) == 1 {
		containerID, err = i.createContainer(ctx, root+"/media", headers, post.Content, post.Media[0], false)
	} else {
		children := make([]string, 0, len(post.Media))
		for _, item := range post.Media {
			childID, childErr := i.createContainer(ctx, root+"/media", headers, "", item, true)
			if childErr != nil {
				return domain.PublishResult{}, childErr
			}
			children = append(children, childID)
		}
		containerID, err = i.createCarouselContainer(ctx, root+"/media", headers, post.Content, children)
	}
	if err != nil {
		return domain.PublishResult{}, err
	}

	var published struct {
		ID    string `json:"id"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	payload := map[string]any{"creation_id": containerID}
	if _, err := i.client.Do(ctx, http.MethodPost, root+"/media_publish", headers, payload, &published); err != nil {
		return domain.PublishResult{}, FailHTTP("instagram", err)
	}
	if published.Error != nil {
		return domain.PublishResult{}, Fail(domain.CategoryContent, false,
			"instagram: %s", published.Error.Message)
	}
	if published.ID == "" {
		return domain.PublishResult{}, Fail(domain.CategoryUnknown, false,
			"instagram: response did not include a media id")
	}
	return domain.PublishResult{
		PlatformPostID: published.ID,
		URL:            fmt.Sprintf("https://www.instagram.com/p/%s/", published.ID),
	}, nil
}

func (i *Instagram) createContainer(ctx context.Context, endpoint string, headers map[string]string, caption string, item domain.Media, carouselItem bool) (string, error) {
	payload := map[string]any{}
	if item.IsVideo() {
		payload["video_url"] = item.URL
	} else {
		payload["image_url"] = item.URL
	}
	if carouselItem {
		payload["is_carousel_item"] = true
	} else {
		payload["caption"] = caption
	}
	return i.postContainer(ctx, endpoint, headers, payload)
}

func (i *Instagram) createCarouselContainer(ctx context.Context, endpoint string, headers map[string]string, caption string, children []string) (string, error) {
	payload := map[string]any{
		"media_type": "CAROUSEL",
		"children":   strings.Join(children, ","),
		"caption":    caption,
	}
	return i.postContainer(ctx, endpoint, headers, payload)
}

func (i *Instagram) postContainer(ctx context.Context, endpoint string, headers map[string]string, payload map[string]any) (string, error) {
	var out struct {
		ID    string `json:"id"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if _, err := i.client.Do(ctx, http.MethodPost, endpoint, headers, payload, &out); err != nil {
		return "", FailHTTP("instagram", err)
	}
	if out.Error != nil {
		return "", Fail(domain.CategoryContent, false, "instagram: %s", out.Error.Message)
	}
	if out.ID == "" {
		return "", Fail(domain.CategoryUnknown, false,
			"instagram: response did not include a container id")
	}
	return out.ID, nil
}
