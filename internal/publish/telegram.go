package publish

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/neurorune/trypost-go/internal/domain"
)

// Telegram publishes through the Bot API. The bot token is stored as the
// channel access token and the target chat in metadata.
type Telegram struct {
	client *Client
}

// NewTelegram builds the Telegram adapter.
func NewTelegram(c *Client) *Telegram { return &Telegram{client: c} }

func (t *Telegram) Publish(ctx context.Context, post *domain.Post, account *domain.Channel) (domain.PublishResult, error) {
	chatID := metaString(account.Meta, "chat_id")
	if chatID == "" {
		chatID = account.PlatformUserID
	}
	if chatID == "" {
		return domain.PublishResult{}, Fail(domain.CategoryAuth, false, "telegram: channel metadata is missing `chat_id`")
	}
	if account.AccessToken == "" {
		return domain.PublishResult{}, Fail(domain.CategoryAuth, false, "telegram: bot token is missing")
	}
	apiBase := "https://api.telegram.org"
	if base := metaString(account.Meta, "api_base"); base != "" {
		apiBase = strings.TrimRight(base, "/")
	}
	endpoint := fmt.Sprintf("%s/bot%s/", apiBase, account.AccessToken)

	var messageID int
	var err error
	if len(post.Media) == 0 {
		messageID, err = t.sendMessage(ctx, endpoint, chatID, post.Content)
	} else {
		messageID, err = t.sendMedia(ctx, endpoint, chatID, post.Content, post.Media)
	}
	if err != nil {
		return domain.PublishResult{}, err
	}
	return domain.PublishResult{PlatformPostID: fmt.Sprint(messageID), URL: telegramURL(account, chatID, messageID)}, nil
}

func telegramURL(account *domain.Channel, chatID string, messageID int) string {
	username := metaString(account.Meta, "username")
	if username == "" {
		username = account.Username
	}
	if username != "" {
		return fmt.Sprintf("https://t.me/%s/%d", username, messageID)
	}
	internal := strings.TrimPrefix(chatID, "-100")
	return fmt.Sprintf("https://t.me/c/%s/%d", internal, messageID)
}

func (t *Telegram) sendMessage(ctx context.Context, endpoint, chatID, text string) (int, error) {
	payload := map[string]any{"chat_id": chatID, "text": text, "disable_web_page_preview": true}
	var out struct {
		OK     bool `json:"ok"`
		Result struct {
			MessageID int `json:"message_id"`
		} `json:"result"`
		Description string `json:"description"`
	}
	if _, err := t.client.Do(ctx, http.MethodPost, endpoint+"sendMessage", nil, payload, &out); err != nil {
		return 0, FailHTTP("telegram", err)
	}
	if !out.OK {
		return 0, Fail(domain.CategoryContent, false, "telegram: %s", out.Description)
	}
	return out.Result.MessageID, nil
}

func (t *Telegram) sendMedia(ctx context.Context, endpoint, chatID, content string, media []domain.Media) (int, error) {
	if len(media) > 10 {
		media = media[:10]
	}
	fitsCaption := len([]rune(content)) <= 1024
	caption := ""
	if fitsCaption {
		caption = content
	}
	var messageID int
	var err error
	if len(media) == 1 {
		messageID, err = t.sendSingle(ctx, endpoint, chatID, media[0], caption)
	} else {
		messageID, err = t.sendAlbum(ctx, endpoint, chatID, media, caption)
	}
	if err != nil {
		return 0, err
	}
	if !fitsCaption && content != "" {
		if _, err := t.sendMessage(ctx, endpoint, chatID, content); err != nil {
			return 0, err
		}
	}
	return messageID, nil
}

func telegramMediaType(item domain.Media) (string, string) {
	if item.IsVideo() {
		return "video", "sendVideo"
	}
	if item.IsImage() {
		return "photo", "sendPhoto"
	}
	return "document", "sendDocument"
}

func (t *Telegram) sendSingle(ctx context.Context, endpoint, chatID string, item domain.Media, caption string) (int, error) {
	kind, method := telegramMediaType(item)
	payload := map[string]any{"chat_id": chatID, kind: item.URL}
	if caption != "" {
		payload["caption"] = caption
	}
	var out struct {
		OK     bool `json:"ok"`
		Result struct {
			MessageID int `json:"message_id"`
		} `json:"result"`
		Description string `json:"description"`
	}
	if _, err := t.client.Do(ctx, http.MethodPost, endpoint+method, nil, payload, &out); err != nil {
		return 0, FailHTTP("telegram", err)
	}
	if !out.OK {
		return 0, Fail(domain.CategoryContent, false, "telegram: %s", out.Description)
	}
	return out.Result.MessageID, nil
}

func (t *Telegram) sendAlbum(ctx context.Context, endpoint, chatID string, media []domain.Media, caption string) (int, error) {
	group := make([]map[string]any, 0, len(media))
	for i, item := range media {
		kind, _ := telegramMediaType(item)
		entry := map[string]any{"type": kind, "media": item.URL}
		if i == 0 && caption != "" {
			entry["caption"] = caption
		}
		group = append(group, entry)
	}
	encoded, _ := json.Marshal(group)
	payload := map[string]any{"chat_id": chatID, "media": string(encoded)}
	var out struct {
		OK     bool `json:"ok"`
		Result []struct {
			MessageID int `json:"message_id"`
		} `json:"result"`
		Description string `json:"description"`
	}
	if _, err := t.client.Do(ctx, http.MethodPost, endpoint+"sendMediaGroup", nil, payload, &out); err != nil {
		return 0, FailHTTP("telegram", err)
	}
	if !out.OK || len(out.Result) == 0 {
		return 0, Fail(domain.CategoryContent, false, "telegram: %s", out.Description)
	}
	return out.Result[0].MessageID, nil
}
