package mcp

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"strings"
	"time"

	"github.com/neurorune/trypost-go/internal/domain"
	"github.com/neurorune/trypost-go/internal/service"
)

func channelTools() []tool {
	return []tool{
		{
			name: "create_channel",
			description: "Connect a social account with credentials you already have. " +
				"Use list_platforms for valid platform names. Tokens are encrypted at rest.",
			inputSchema: obj(map[string]any{
				"platform":         str("Platform name, e.g. mastodon, bluesky, x, linkedin"),
				"platform_user_id": str("Account id on the platform"),
				"username":         str("Handle or username"),
				"display_name":     str("Display name"),
				"avatar_url":       str("Avatar image URL"),
				"access_token":     str("OAuth or app access token"),
				"refresh_token":    str("Optional refresh token"),
				"token_expires_at": str("Optional RFC3339 expiry"),
				"scopes":           map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				"meta":             map[string]any{"type": "object", "description": "Platform-specific settings such as instance, guild_id or board_id"},
			}, "platform", "platform_user_id", "access_token"),
			run: func(ctx context.Context, s *Server, raw json.RawMessage) (any, error) {
				var args struct {
					Platform       string         `json:"platform"`
					PlatformUserID string         `json:"platform_user_id"`
					Username       string         `json:"username"`
					DisplayName    string         `json:"display_name"`
					AvatarURL      string         `json:"avatar_url"`
					AccessToken    string         `json:"access_token"`
					RefreshToken   string         `json:"refresh_token"`
					TokenExpiresAt string         `json:"token_expires_at"`
					Scopes         []string       `json:"scopes"`
					Meta           map[string]any `json:"meta"`
				}
				if err := json.Unmarshal(raw, &args); err != nil {
					return nil, err
				}
				in := service.CreateChannelInput{
					Platform:       domain.Platform(strings.TrimSpace(args.Platform)),
					PlatformUserID: args.PlatformUserID, Username: args.Username,
					DisplayName: args.DisplayName, AvatarURL: args.AvatarURL,
					AccessToken: args.AccessToken, RefreshToken: args.RefreshToken,
					Scopes: args.Scopes, Meta: args.Meta,
				}
				if args.TokenExpiresAt != "" {
					t, err := time.Parse(time.RFC3339, args.TokenExpiresAt)
					if err != nil {
						return nil, domain.Invalid("token_expires_at", "must be RFC3339")
					}
					in.TokenExpiresAt = &t
				}
				return s.channels.Create(ctx, s.workspaceID, in)
			},
		},
		{
			name:        "update_channel",
			description: "Edit a channel's profile fields, credentials, metadata or disabled state.",
			inputSchema: obj(map[string]any{
				"id":               str("Channel id"),
				"username":         str("New handle"),
				"display_name":     str("New display name"),
				"avatar_url":       str("New avatar URL"),
				"access_token":     str("Replacement access token"),
				"refresh_token":    str("Replacement refresh token"),
				"token_expires_at": str("RFC3339 token expiry"),
				"scopes":           map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				"meta":             map[string]any{"type": "object"},
				"status":           str("Channel status"),
				"disabled":         boolp("Pause publishing on this channel"),
			}, "id"),
			run: func(ctx context.Context, s *Server, raw json.RawMessage) (any, error) {
				var args struct {
					ID             string         `json:"id"`
					Username       *string        `json:"username"`
					DisplayName    *string        `json:"display_name"`
					AvatarURL      *string        `json:"avatar_url"`
					AccessToken    *string        `json:"access_token"`
					RefreshToken   *string        `json:"refresh_token"`
					TokenExpiresAt *string        `json:"token_expires_at"`
					Scopes         []string       `json:"scopes"`
					Meta           map[string]any `json:"meta"`
					Status         *string        `json:"status"`
					Disabled       *bool          `json:"disabled"`
				}
				if err := json.Unmarshal(raw, &args); err != nil {
					return nil, err
				}
				in := service.UpdateChannelInput{
					Username: args.Username, DisplayName: args.DisplayName,
					AvatarURL: args.AvatarURL, AccessToken: args.AccessToken,
					RefreshToken: args.RefreshToken, Scopes: args.Scopes,
					Meta: args.Meta, Status: args.Status, Disabled: args.Disabled,
				}
				if args.TokenExpiresAt != nil {
					t, err := time.Parse(time.RFC3339, *args.TokenExpiresAt)
					if err != nil {
						return nil, domain.Invalid("token_expires_at", "must be RFC3339")
					}
					in.TokenExpiresAt = &t
				}
				return s.channels.Update(ctx, s.workspaceID, args.ID, in)
			},
		},
		{
			name:        "delete_channel",
			description: "Disconnect a channel. Scheduled posts on it will fail and must be edited or deleted.",
			inputSchema: obj(map[string]any{"id": str("Channel id")}, "id"),
			run: func(ctx context.Context, s *Server, raw json.RawMessage) (any, error) {
				var args struct {
					ID string `json:"id"`
				}
				if err := json.Unmarshal(raw, &args); err != nil {
					return nil, err
				}
				if err := s.channels.Delete(ctx, s.workspaceID, args.ID); err != nil {
					return nil, err
				}
				return map[string]any{"deleted": true, "id": args.ID}, nil
			},
		},
	}
}

func (s *Server) mediaTools() []tool {
	return []tool{
		{
			name:        "list_media",
			description: "List uploaded media in this workspace, newest first.",
			inputSchema: obj(map[string]any{
				"limit":  num("Page size, default 50, max 200"),
				"offset": num("Offset for pagination"),
			}),
			run: func(ctx context.Context, s *Server, raw json.RawMessage) (any, error) {
				var args struct {
					Limit  int `json:"limit"`
					Offset int `json:"offset"`
				}
				_ = json.Unmarshal(raw, &args)
				page, err := s.media.List(ctx, s.workspaceID, args.Limit, args.Offset)
				if err != nil {
					return nil, err
				}
				return map[string]any{"media": page.Assets, "total": page.Total}, nil
			},
		},
		{
			name:        "get_media",
			description: "Return one media asset's metadata and public URL.",
			inputSchema: obj(map[string]any{"id": str("Media id")}, "id"),
			run: func(ctx context.Context, s *Server, raw json.RawMessage) (any, error) {
				var args struct {
					ID string `json:"id"`
				}
				if err := json.Unmarshal(raw, &args); err != nil {
					return nil, err
				}
				return s.media.Get(ctx, s.workspaceID, args.ID)
			},
		},
		{
			name: "upload_media",
			description: "Upload a file from base64 content and return its public URL for use in a post. " +
				"Images, MP4/MOV/WebM video and PDFs are accepted.",
			inputSchema: obj(map[string]any{
				"filename": str("Original filename, e.g. photo.jpg"),
				"content":  str("Base64-encoded file bytes"),
				"alt":      str("Accessibility description"),
			}, "filename", "content"),
			run: func(ctx context.Context, s *Server, raw json.RawMessage) (any, error) {
				var args struct {
					Filename string `json:"filename"`
					Content  string `json:"content"`
					Alt      string `json:"alt"`
				}
				if err := json.Unmarshal(raw, &args); err != nil {
					return nil, err
				}
				decoded, err := decodeBase64(args.Content)
				if err != nil {
					return nil, domain.Invalid("content", "content must be base64")
				}
				return s.media.Upload(ctx, s.workspaceID, args.Filename, args.Alt, bytes.NewReader(decoded))
			},
		},
		{
			name:        "delete_media",
			description: "Delete a media asset and its file.",
			inputSchema: obj(map[string]any{"id": str("Media id")}, "id"),
			run: func(ctx context.Context, s *Server, raw json.RawMessage) (any, error) {
				var args struct {
					ID string `json:"id"`
				}
				if err := json.Unmarshal(raw, &args); err != nil {
					return nil, err
				}
				if err := s.media.Delete(ctx, s.workspaceID, args.ID); err != nil {
					return nil, err
				}
				return map[string]any{"deleted": true, "id": args.ID}, nil
			},
		},
	}
}

func (s *Server) oauthTools() []tool {
	return []tool{
		{
			name:        "list_connect_providers",
			description: "List networks that support a hosted OAuth connect flow, plus manual-credential platforms.",
			inputSchema: obj(map[string]any{}),
			run: func(_ context.Context, s *Server, _ json.RawMessage) (any, error) {
				return map[string]any{"providers": s.oauth.Providers()}, nil
			},
		},
		{
			name:        "get_connect_url",
			description: "Return a URL the user can open to connect a social account. After connecting, call list_channels.",
			inputSchema: obj(map[string]any{
				"platform": str("Platform name, e.g. x, linkedin, instagram, youtube"),
				"return":   str("Relative path to return to after the callback, default /channels"),
				"instance": str("Mastodon instance host, e.g. mastodon.social"),
			}, "platform"),
			run: func(_ context.Context, s *Server, raw json.RawMessage) (any, error) {
				var args struct {
					Platform string `json:"platform"`
					Return   string `json:"return"`
					Instance string `json:"instance"`
				}
				if err := json.Unmarshal(raw, &args); err != nil {
					return nil, err
				}
				returnPath := args.Return
				if returnPath == "" {
					returnPath = "/channels"
				}
				connectURL, err := s.oauth.ConnectURL(domain.Platform(strings.TrimSpace(args.Platform)), args.Instance, s.workspaceID, returnPath)
				if err != nil {
					return nil, err
				}
				return map[string]any{"url": connectURL}, nil
			},
		},
	}
}

func decodeBase64(value string) ([]byte, error) {
	value = strings.TrimSpace(value)
	if comma := strings.IndexByte(value, ','); comma >= 0 && strings.HasPrefix(value, "data:") {
		value = value[comma+1:]
	}
	for _, encoding := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		if decoded, err := encoding.DecodeString(value); err == nil {
			return decoded, nil
		}
	}
	return nil, domain.Invalid("content", "content must be base64")
}
