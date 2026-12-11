package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/neurorune/trypost-go/internal/domain"
	"github.com/neurorune/trypost-go/internal/service"
)

type tool struct {
	name        string
	description string
	inputSchema map[string]any
	run         func(ctx context.Context, s *Server, args json.RawMessage) (any, error)
}

type toolContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type toolResult struct {
	Content           []toolContent `json:"content"`
	StructuredContent any           `json:"structuredContent,omitempty"`
	IsError           bool          `json:"isError,omitempty"`
}

func (s *Server) toolDescriptors() []map[string]any {
	out := make([]map[string]any, 0, len(s.tools))
	for _, t := range s.tools {
		out = append(out, map[string]any{
			"name": t.name, "description": t.description, "inputSchema": t.inputSchema,
		})
	}
	return out
}

func obj(props map[string]any, required ...string) map[string]any {
	schema := map[string]any{
		"type": "object", "properties": props, "additionalProperties": false,
	}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func str(desc string) map[string]any   { return map[string]any{"type": "string", "description": desc} }
func num(desc string) map[string]any   { return map[string]any{"type": "integer", "description": desc} }
func boolp(desc string) map[string]any { return map[string]any{"type": "boolean", "description": desc} }

func (s *Server) defineTools() []tool {
	mediaSchema := map[string]any{
		"type": "array",
		"items": obj(map[string]any{
			"url":       str("Publicly reachable media URL"),
			"type":      str("image, video or document"),
			"mime_type": str("MIME type, e.g. image/jpeg"),
			"alt":       str("Accessibility description"),
		}, "url"),
	}
	return s.appendExtraTools([]tool{
		{
			name: "get_workspace", description: "Return the current workspace and basic counts.",
			inputSchema: obj(map[string]any{}),
			run: func(ctx context.Context, s *Server, _ json.RawMessage) (any, error) {
				ws, err := s.store.GetWorkspace(ctx, s.workspaceID)
				if err != nil {
					return nil, err
				}
				channels, err := s.channels.List(ctx, s.workspaceID)
				if err != nil {
					return nil, err
				}
				posts, err := s.posts.List(ctx, s.workspaceID, domain.PostFilter{Limit: 1})
				if err != nil {
					return nil, err
				}
				return map[string]any{"workspace": ws, "channels": len(channels), "posts": posts.Total}, nil
			},
		},
		{
			name: "list_channels", description: "List connected social channels with their platform and handle.",
			inputSchema: obj(map[string]any{}),
			run: func(ctx context.Context, s *Server, _ json.RawMessage) (any, error) {
				channels, err := s.channels.List(ctx, s.workspaceID)
				if err != nil {
					return nil, err
				}
				out := make([]map[string]any, 0, len(channels))
				for _, ch := range channels {
					out = append(out, map[string]any{
						"id": ch.ID, "platform": ch.Platform, "label": ch.Platform.Spec().Label,
						"username": ch.Username, "display_name": ch.DisplayName,
						"status": ch.Status, "disabled": ch.Disabled,
					})
				}
				return map[string]any{"channels": out}, nil
			},
		},
		{
			name: "list_platforms", description: "List supported platforms and their content limits.",
			inputSchema: obj(map[string]any{}),
			run: func(_ context.Context, _ *Server, _ json.RawMessage) (any, error) {
				out := make([]domain.PlatformSpec, 0, len(domain.AllPlatforms()))
				for _, p := range domain.AllPlatforms() {
					out = append(out, p.Spec())
				}
				return map[string]any{"platforms": out}, nil
			},
		},
		{
			name: "list_posts", description: "List posts, optionally filtered by status or channel.",
			inputSchema: obj(map[string]any{
				"status":     str("Comma-separated: draft, scheduled, publishing, published, failed"),
				"channel_id": str("Only posts for this channel"),
				"limit":      num("Page size, default 50, max 200"),
				"offset":     num("Offset for pagination"),
			}),
			run: func(ctx context.Context, s *Server, raw json.RawMessage) (any, error) {
				var args struct {
					Status    string `json:"status"`
					ChannelID string `json:"channel_id"`
					Limit     int    `json:"limit"`
					Offset    int    `json:"offset"`
				}
				_ = json.Unmarshal(raw, &args)
				statuses := make([]domain.PostStatus, 0)
				for _, part := range splitComma(args.Status) {
					statuses = append(statuses, domain.PostStatus(part))
				}
				page, err := s.posts.List(ctx, s.workspaceID, domain.PostFilter{
					Status: statuses, SocialAccountID: args.ChannelID,
					Limit: args.Limit, Offset: args.Offset,
				})
				if err != nil {
					return nil, err
				}
				return map[string]any{"posts": page.Posts, "total": page.Total}, nil
			},
		},
		{
			name: "get_post", description: "Return one post by id, including its publish state and URL.",
			inputSchema: obj(map[string]any{"id": str("Post UUID")}, "id"),
			run: func(ctx context.Context, s *Server, raw json.RawMessage) (any, error) {
				var args struct {
					ID string `json:"id"`
				}
				if err := json.Unmarshal(raw, &args); err != nil {
					return nil, err
				}
				return s.posts.Get(ctx, s.workspaceID, args.ID)
			},
		},
		{
			name: "create_post", description: "Create a draft, scheduled or immediately-due post on one channel.",
			inputSchema: obj(map[string]any{
				"channel_id":   str("Channel id from list_channels"),
				"content":      str("Post text"),
				"mode":         map[string]any{"type": "string", "enum": []string{"draft", "schedule", "now"}, "description": "draft (default), schedule or now"},
				"scheduled_at": str("RFC3339 timestamp, required when mode=schedule"),
				"content_type": str("Optional platform content type, e.g. x_post"),
				"media":        mediaSchema,
				"meta":         map[string]any{"type": "object", "description": "Platform-specific options"},
			}, "channel_id"),
			run: func(ctx context.Context, s *Server, raw json.RawMessage) (any, error) {
				in, err := parseCreateInput(raw)
				if err != nil {
					return nil, err
				}
				in.CreatedVia = domain.CreatedViaMCP
				return s.posts.Create(ctx, s.workspaceID, in)
			},
		},
		{
			name: "create_posts", description: "Create up to 100 posts atomically.",
			inputSchema: obj(map[string]any{
				"posts": map[string]any{
					"type": "array",
					"items": obj(map[string]any{
						"channel_id":   str("Channel id"),
						"content":      str("Post text"),
						"mode":         map[string]any{"type": "string", "enum": []string{"draft", "schedule", "now"}},
						"scheduled_at": str("RFC3339 timestamp"),
						"content_type": str("Optional content type"),
						"media":        mediaSchema,
						"meta":         map[string]any{"type": "object"},
					}, "channel_id"),
				},
			}, "posts"),
			run: func(ctx context.Context, s *Server, raw json.RawMessage) (any, error) {
				var args struct {
					Posts []json.RawMessage `json:"posts"`
				}
				if err := json.Unmarshal(raw, &args); err != nil {
					return nil, err
				}
				inputs := make([]service.CreateInput, 0, len(args.Posts))
				for _, item := range args.Posts {
					in, err := parseCreateInput(item)
					if err != nil {
						return nil, err
					}
					in.CreatedVia = domain.CreatedViaMCP
					inputs = append(inputs, in)
				}
				return s.posts.CreateBatch(ctx, s.workspaceID, inputs)
			},
		},
		{
			name: "update_post", description: "Edit a draft or scheduled post, or reschedule it.",
			inputSchema: obj(map[string]any{
				"id":           str("Post UUID"),
				"content":      str("New text"),
				"scheduled_at": str("New RFC3339 time"),
				"mode":         map[string]any{"type": "string", "enum": []string{"draft", "schedule", "now"}},
				"content_type": str("New content type"),
				"media":        mediaSchema,
				"meta":         map[string]any{"type": "object"},
			}, "id"),
			run: func(ctx context.Context, s *Server, raw json.RawMessage) (any, error) {
				var args struct {
					ID          string         `json:"id"`
					Content     *string        `json:"content"`
					ScheduledAt *string        `json:"scheduled_at"`
					Mode        *string        `json:"mode"`
					ContentType *string        `json:"content_type"`
					Media       *[]mediaArg    `json:"media"`
					Meta        map[string]any `json:"meta"`
				}
				if err := json.Unmarshal(raw, &args); err != nil {
					return nil, err
				}
				in := service.UpdateInput{Content: args.Content, Mode: args.Mode, ContentType: args.ContentType, Meta: args.Meta}
				if args.ScheduledAt != nil {
					t, err := time.Parse(time.RFC3339, *args.ScheduledAt)
					if err != nil {
						return nil, fmt.Errorf("scheduled_at must be RFC3339: %w", err)
					}
					in.ScheduledAt = &t
				}
				if args.Media != nil {
					media := make([]domain.Media, 0, len(*args.Media))
					for _, m := range *args.Media {
						media = append(media, m.domain())
					}
					in.Media = &media
				}
				return s.posts.Update(ctx, s.workspaceID, args.ID, in)
			},
		},
		{
			name: "publish_post", description: "Publish a post now. The worker performs the network call and retries transient failures.",
			inputSchema: obj(map[string]any{"id": str("Post UUID")}, "id"),
			run: func(ctx context.Context, s *Server, raw json.RawMessage) (any, error) {
				var args struct {
					ID string `json:"id"`
				}
				if err := json.Unmarshal(raw, &args); err != nil {
					return nil, err
				}
				return s.posts.PublishNow(ctx, s.workspaceID, args.ID)
			},
		},
		{
			name: "delete_post", description: "Delete a draft or scheduled post. Published posts are kept as history.",
			inputSchema: obj(map[string]any{"id": str("Post UUID")}, "id"),
			run: func(ctx context.Context, s *Server, raw json.RawMessage) (any, error) {
				var args struct {
					ID string `json:"id"`
				}
				if err := json.Unmarshal(raw, &args); err != nil {
					return nil, err
				}
				if err := s.posts.Delete(ctx, s.workspaceID, args.ID); err != nil {
					return nil, err
				}
				return map[string]any{"deleted": true, "id": args.ID}, nil
			},
		},
	})
}

// appendExtraTools adds channel management and, when configured, media tools.
func (s *Server) appendExtraTools(base []tool) []tool {
	base = append(base, channelTools()...)
	if s.media != nil {
		base = append(base, s.mediaTools()...)
	}
	if s.oauth != nil {
		base = append(base, s.oauthTools()...)
	}
	return base
}

type mediaArg struct {
	URL              string `json:"url"`
	Type             string `json:"type"`
	MIME             string `json:"mime_type"`
	OriginalFilename string `json:"original_filename"`
	Alt              string `json:"alt"`
}

func (m mediaArg) domain() domain.Media {
	return domain.Media{URL: m.URL, Type: m.Type, MIME: m.MIME, OriginalFilename: m.OriginalFilename, Alt: m.Alt}
}

func parseCreateInput(raw json.RawMessage) (service.CreateInput, error) {
	var args struct {
		ChannelID   string         `json:"channel_id"`
		Content     string         `json:"content"`
		Mode        string         `json:"mode"`
		ScheduledAt *string        `json:"scheduled_at"`
		ContentType string         `json:"content_type"`
		Media       []mediaArg     `json:"media"`
		Meta        map[string]any `json:"meta"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return service.CreateInput{}, err
	}
	in := service.CreateInput{
		ChannelID: args.ChannelID, Content: args.Content, Mode: args.Mode,
		ContentType: args.ContentType, Meta: args.Meta,
	}
	if args.ScheduledAt != nil {
		t, err := time.Parse(time.RFC3339, *args.ScheduledAt)
		if err != nil {
			return service.CreateInput{}, fmt.Errorf("scheduled_at must be RFC3339: %w", err)
		}
		in.ScheduledAt = &t
	}
	for _, m := range args.Media {
		in.Media = append(in.Media, m.domain())
	}
	return in, nil
}

func splitComma(raw string) []string {
	out := make([]string, 0)
	start := 0
	for i := 0; i <= len(raw); i++ {
		if i == len(raw) || raw[i] == ',' {
			part := trimSpace(raw[start:i])
			if part != "" {
				out = append(out, part)
			}
			start = i + 1
		}
	}
	return out
}

func trimSpace(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t' || s[0] == '\n' || s[0] == '\r') {
		s = s[1:]
	}
	for len(s) > 0 {
		c := s[len(s)-1]
		if c != ' ' && c != '\t' && c != '\n' && c != '\r' {
			break
		}
		s = s[:len(s)-1]
	}
	return s
}
