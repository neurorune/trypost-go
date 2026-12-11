package publish

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/neurorune/trypost-go/internal/domain"
)

// LinkedIn publishes through the versioned Posts API. Text and images are
// supported; video and documents need flows that are reported as unsupported
// instead of silently dropping the media.
type LinkedIn struct {
	client *Client
}

// NewLinkedIn builds the LinkedIn adapter.
func NewLinkedIn(c *Client) *LinkedIn { return &LinkedIn{client: c} }

func (l *LinkedIn) Publish(ctx context.Context, post *domain.Post, account *domain.Channel) (domain.PublishResult, error) {
	author := metaString(account.Meta, "author_urn")
	if author == "" {
		kind := "person"
		if post.Platform == domain.PlatformLinkedInPage {
			kind = "organization"
		}
		author = fmt.Sprintf("urn:li:%s:%s", kind, account.PlatformUserID)
	}
	if strings.HasSuffix(author, ":") {
		return domain.PublishResult{}, Fail(domain.CategoryAuth, false, "linkedin: author URN is missing")
	}

	payload := map[string]any{
		"author":     author,
		"commentary": littleText(post.Content),
		"visibility": "PUBLIC",
		"distribution": map[string]any{
			"feedDistribution":               "MAIN_FEED",
			"targetEntities":                 []any{},
			"thirdPartyDistributionChannels": []any{},
		},
		"lifecycleState":            "PUBLISHED",
		"isReshareDisabledByAuthor": false,
	}
	if len(post.Media) > 0 {
		images := make([]any, 0, len(post.Media))
		for _, item := range post.Media {
			if !item.IsImage() {
				return domain.PublishResult{}, Fail(domain.CategoryUnsupported, false,
					"linkedin: only image attachments are supported")
			}
			urn, err := UploadLinkedInImage(ctx, l.client, account.AccessToken, author, item)
			if err != nil {
				return domain.PublishResult{}, err
			}
			image := map[string]any{"id": urn}
			if item.Alt != "" {
				image["altText"] = item.Alt
			}
			images = append(images, image)
		}
		if len(images) == 1 {
			payload["content"] = map[string]any{"media": images[0]}
		} else {
			payload["content"] = map[string]any{"multiImage": map[string]any{"images": images}}
		}
	}
	headers := map[string]string{
		"Authorization":             "Bearer " + account.AccessToken,
		"X-Restli-Protocol-Version": "2.0.0",
		"LinkedIn-Version":          "202401",
	}
	resp, err := l.client.Do(ctx, http.MethodPost, "https://api.linkedin.com/rest/posts", headers, payload, nil)
	if err != nil {
		return domain.PublishResult{}, FailHTTP("linkedin", err)
	}
	urn := resp.Header.Get("x-restli-id")
	if urn == "" {
		return domain.PublishResult{}, Fail(domain.CategoryUnknown, false, "linkedin: response did not include a post id")
	}
	return domain.PublishResult{
		PlatformPostID: urn,
		URL:            "https://www.linkedin.com/feed/update/" + urn + "/",
	}, nil
}

// littleText escapes the characters LinkedIn reserves in `little` text
// (mentions, templates and formatting). Unescaped reserved characters can
// truncate the commentary without an API error.
func littleText(content string) string {
	var b strings.Builder
	b.Grow(len(content))
	for _, r := range content {
		switch r {
		case '\\', '|', '{', '}', '@', '[', ']', '(', ')', '<', '>', '#', '*', '_', '~':
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}
