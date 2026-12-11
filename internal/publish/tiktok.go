package publish

import (
	"context"
	"net/http"
	"strings"

	"github.com/neurorune/trypost-go/internal/domain"
)

// TikTok publishes through the Content Posting API using the direct-post
// pull-from-URL flow. TikTok fetches the video itself, so the media must be
// reachable from the public internet.
type TikTok struct {
	client *Client
}

// NewTikTok builds the TikTok adapter.
func NewTikTok(c *Client) *TikTok { return &TikTok{client: c} }

func (t *TikTok) Publish(ctx context.Context, post *domain.Post, account *domain.Channel) (domain.PublishResult, error) {
	if len(post.Media) != 1 || !post.Media[0].IsVideo() {
		return domain.PublishResult{}, Fail(domain.CategoryUnsupported, false,
			"tiktok: a post needs exactly one video")
	}
	if account.AccessToken == "" {
		return domain.PublishResult{}, Fail(domain.CategoryAuth, false,
			"tiktok: access token is missing")
	}
	privacy := metaString(post.Meta, "privacy_level")
	if privacy == "" {
		privacy = metaString(account.Meta, "privacy_level")
	}
	if privacy == "" {
		privacy = "SELF_ONLY"
	}
	payload := struct {
		PostInfo struct {
			Title        string `json:"title"`
			PrivacyLevel string `json:"privacy_level"`
		} `json:"post_info"`
		SourceInfo struct {
			Source   string `json:"source"`
			VideoURL string `json:"video_url"`
		} `json:"source_info"`
	}{}
	payload.PostInfo.Title = post.Content
	payload.PostInfo.PrivacyLevel = privacy
	payload.SourceInfo.Source = "PULL_FROM_URL"
	payload.SourceInfo.VideoURL = post.Media[0].URL

	headers := map[string]string{"Authorization": "Bearer " + account.AccessToken}
	var out struct {
		Data struct {
			PublishID string `json:"publish_id"`
		} `json:"data"`
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if _, err := t.client.Do(ctx, http.MethodPost,
		"https://open.tiktokapis.com/v2/post/publish/video/init/",
		headers, payload, &out); err != nil {
		return domain.PublishResult{}, FailHTTP("tiktok", err)
	}
	if out.Error.Code != "" && !strings.EqualFold(out.Error.Code, "ok") {
		return domain.PublishResult{}, tiktokError(out.Error.Code, out.Error.Message)
	}
	if out.Data.PublishID == "" {
		return domain.PublishResult{}, Fail(domain.CategoryUnknown, false,
			"tiktok: response did not include a publish id")
	}
	return domain.PublishResult{PlatformPostID: out.Data.PublishID}, nil
}

func tiktokError(code, message string) *domain.PublishError {
	if message == "" {
		message = code
	} else {
		message = code + ": " + message
	}
	switch code {
	case "access_token_invalid", "access_token_expired":
		return Fail(domain.CategoryAuth, false, "tiktok: %s", message)
	case "scope_not_authorized", "scope_permission_missed":
		return Fail(domain.CategoryPermission, false, "tiktok: %s", message)
	case "rate_limit_exceeded", "spam_risk_too_many_posts":
		return Fail(domain.CategoryRateLimit, true, "tiktok: %s", message)
	case "video_pull_failed":
		return Fail(domain.CategoryMedia, true, "tiktok: %s", message)
	case "invalid_params", "invalid_file_upload", "video_format_check_failed":
		return Fail(domain.CategoryContent, false, "tiktok: %s", message)
	case "internal_error":
		return Fail(domain.CategoryServer, true, "tiktok: %s", message)
	default:
		return Fail(domain.CategoryUnknown, false, "tiktok: %s", message)
	}
}
