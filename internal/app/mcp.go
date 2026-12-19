package app

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// The MCP endpoint speaks JSON-RPC 2.0 over Streamable HTTP. Discovery
// (initialize, ping, tools/list) is open so connectors can show the tool list;
// tools/call needs an API key in the Authorization header.

type mcpRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type mcpError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type mcpTool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

type mcpToolDef struct {
	mcpTool
	handler func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error)
}

func (s *Server) mcpEndpoint(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		// Streamable HTTP allows a GET for server-initiated messages. This
		// server does not push, so an empty event stream is the honest answer.
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(http.StatusOK)
		return
	case http.MethodDelete:
		w.WriteHeader(http.StatusNoContent)
		return
	case http.MethodPost:
		if _, err := s.resolveAPIToken(r.Context(), r); err != nil {
			w.Header().Set("WWW-Authenticate",
				fmt.Sprintf(`Bearer resource_metadata=%q`, s.oauthOrigin(r)+"/.well-known/oauth-protected-resource"))
			writeJSONStatus(w, http.StatusUnauthorized, map[string]any{
				"jsonrpc": "2.0", "id": nil, "error": mcpError{-32001, "Unauthenticated. Add an API key as a Bearer token."},
			})
			return
		}
	default:
		w.Header().Set("Allow", "GET, POST, DELETE")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		writeJSONStatus(w, http.StatusBadRequest, map[string]any{"jsonrpc": "2.0", "error": mcpError{-32700, "Parse error"}})
		return
	}

	var single mcpRequest
	if err := json.Unmarshal(body, &single); err != nil {
		var batch []mcpRequest
		if err2 := json.Unmarshal(body, &batch); err2 != nil || len(batch) == 0 {
			writeJSONStatus(w, http.StatusBadRequest, map[string]any{"jsonrpc": "2.0", "error": mcpError{-32700, "Parse error"}})
			return
		}
		out := make([]any, 0, len(batch))
		for i := range batch {
			if resp := s.mcpHandle(r, &batch[i]); resp != nil {
				out = append(out, resp)
			}
		}
		if len(out) == 0 {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		writeJSON(w, out)
		return
	}

	resp := s.mcpHandle(r, &single)
	if single.Method == "initialize" {
		w.Header().Set("Mcp-Session-Id", newToken())
	}
	if resp == nil {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	if resp.err != nil && resp.err.Code == -32001 {
		w.Header().Set("WWW-Authenticate", `Bearer realm="TryPost MCP"`)
		writeJSONStatus(w, http.StatusUnauthorized, map[string]any{
			"jsonrpc": "2.0", "id": resp.id, "error": resp.err,
		})
		return
	}
	payload := map[string]any{"jsonrpc": "2.0", "id": resp.id}
	if resp.err != nil {
		payload["error"] = resp.err
	} else {
		payload["result"] = resp.result
	}
	writeJSON(w, payload)
}

type mcpResponse struct {
	id     json.RawMessage
	result any
	err    *mcpError
}

func (s *Server) mcpHandle(r *http.Request, req *mcpRequest) *mcpResponse {
	if req.JSONRPC != "" && req.JSONRPC != "2.0" {
		return &mcpResponse{id: req.ID, err: &mcpError{-32600, "Invalid Request"}}
	}
	isNotification := len(req.ID) == 0

	switch req.Method {
	case "initialize":
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(req.Params, &params)
		version := params.ProtocolVersion
		if version == "" {
			version = "2025-06-18"
		}
		return &mcpResponse{id: req.ID, result: map[string]any{
			"protocolVersion": version,
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo":      map[string]any{"name": "TryPost", "version": "1.0.0"},
			"instructions":    mcpInstructions,
		}}
	case "notifications/initialized", "notifications/cancelled":
		return nil
	case "ping":
		return &mcpResponse{id: req.ID, result: map[string]any{}}
	case "tools/list":
		tools := make([]mcpTool, 0, len(s.mcpTools()))
		for _, tool := range s.mcpTools() {
			tools = append(tools, tool.mcpTool)
		}
		return &mcpResponse{id: req.ID, result: map[string]any{"tools": tools}}
	case "tools/call":
		principal, err := s.resolveAPIToken(r.Context(), r)
		if err != nil {
			return &mcpResponse{id: req.ID, err: &mcpError{-32001, "Unauthenticated. Add an API key as a Bearer token."}}
		}
		var params struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil || params.Name == "" {
			return &mcpResponse{id: req.ID, err: &mcpError{-32602, "Invalid params"}}
		}
		for _, tool := range s.mcpTools() {
			if tool.Name != params.Name {
				continue
			}
			out, err := tool.handler(r.Context(), principal, params.Arguments)
			if err != nil {
				return &mcpResponse{id: req.ID, result: map[string]any{
					"content": []any{map[string]any{"type": "text", "text": err.Error()}},
					"isError": true,
				}}
			}
			encoded, _ := json.MarshalIndent(out, "", "  ")
			result := map[string]any{
				"content": []any{map[string]any{"type": "text", "text": string(encoded)}},
				"isError": false,
			}
			if structured, ok := out.(map[string]any); ok {
				result["structuredContent"] = structured
			}
			return &mcpResponse{id: req.ID, result: result}
		}
		return &mcpResponse{id: req.ID, err: &mcpError{-32602, fmt.Sprintf("Unknown tool: %s", params.Name)}}
	default:
		if isNotification {
			return nil
		}
		return &mcpResponse{id: req.ID, err: &mcpError{-32601, "Method not found"}}
	}
}

const mcpInstructions = "TryPost is a social media scheduling platform. Use these tools to read and manage posts, ideas, channels, labels, signatures, webhooks and analytics in the current workspace. Times are UTC. Call list-content-types before choosing a content_type. If the user uploaded an image through the web app, call list-media and attach the returned path/url to the post, so no file bytes pass through the model. Otherwise call upload-media with the whole base64 payload in one call, or pass a public url; if a call is cut off, resend the remainder with upload_id and offset until done is true. Tools that write need an API key created under Settings / Workspace / API keys, sent as `Authorization: Bearer tp_...`."

func schema(props map[string]any, required ...string) map[string]any {
	if props == nil {
		// JSON Schema requires properties to be an object. A nil map marshals
		// as null, and clients such as Claude's connector drop the whole tool
		// when the schema is invalid.
		props = map[string]any{}
	}
	out := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		out["required"] = required
	}
	return out
}

func strProp(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

func numProp(description string) map[string]any {
	return map[string]any{"type": "integer", "description": description}
}

func arrProp(description string) map[string]any {
	return map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": description}
}

func (s *Server) mcpTools() []mcpToolDef {
	return []mcpToolDef{
		{
			mcpTool: mcpTool{Name: "get-workspace", Description: "Get the current workspace and what the caller may do there.", InputSchema: schema(nil)},
			handler: func(ctx context.Context, p *apiPrincipal, _ map[string]any) (any, error) {
				out := s.workspaceDetail(ctx, p.Workspace)
				isAdmin, requiresApproval, _ := s.workspaceMembership(ctx, p.User.ID, p.Workspace.ID)
				out["me"] = map[string]any{"id": p.User.ID, "name": p.User.Name, "email": p.User.Email,
					"is_admin": isAdmin, "requires_approval": requiresApproval, "publishes_directly": !requiresApproval}
				return out, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "list-social-accounts", Description: "List the connected channels in the workspace.", InputSchema: schema(nil)},
			handler: func(ctx context.Context, p *apiPrincipal, _ map[string]any) (any, error) {
				accounts, err := s.socialAccounts(ctx, p.Workspace.ID)
				if err != nil {
					return nil, err
				}
				data := make([]any, 0, len(accounts))
				for i := range accounts {
					data = append(data, s.socialAccountResource(ctx, &accounts[i]))
				}
				return map[string]any{"data": data}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "list-posts", Description: "List posts, newest scheduled first.", InputSchema: schema(map[string]any{
				"status":   strProp("Filter by status: draft, scheduled, published, failed, pending_approval."),
				"search":   strProp("Only posts whose text contains this string."),
				"channels": arrProp("Only posts for these social account IDs."),
			})},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				where := []string{"workspace_id = ?"}
				params := []any{p.Workspace.ID}
				if v := argString(args, "status"); v != "" {
					where = append(where, "status = ?")
					params = append(params, v)
				}
				if v := argString(args, "search"); v != "" {
					where = append(where, "content LIKE ?")
					params = append(params, "%"+v+"%")
				}
				if ids := argStrings(args, "channels"); len(ids) > 0 {
					where = append(where, "social_account_id IN ("+strings.TrimRight(strings.Repeat("?,", len(ids)), ",")+")")
					for _, id := range ids {
						params = append(params, id)
					}
				}
				posts, err := s.loadPosts(ctx, `SELECT `+postColumns+` FROM posts WHERE `+strings.Join(where, " AND ")+
					` ORDER BY COALESCE(scheduled_at, created_at) DESC LIMIT 200`, params...)
				if err != nil {
					return nil, err
				}
				return map[string]any{"data": s.postCards(ctx, posts)}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "get-post", Description: "Get one post by ID.", InputSchema: schema(map[string]any{"post_id": strProp("The post ID.")}, "post_id")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				post, err := s.postByID(ctx, argString(args, "post_id"))
				if err != nil || post.WorkspaceID != p.Workspace.ID {
					return nil, fmt.Errorf("post not found")
				}
				return s.postCard(ctx, post, nil), nil
			},
		},
		{
			mcpTool: mcpTool{Name: "create-post", Description: "Create a draft, scheduled, queued or publishing post for one channel.", InputSchema: schema(map[string]any{
				"social_account_id": strProp("The channel ID from list-social-accounts."),
				"content":           strProp("The post text."),
				"status":            strProp("draft (default), scheduled or publishing."),
				"scheduled_at":      strProp("ISO 8601 time in UTC; required when status is scheduled without queue."),
				"queue":             strProp("next or top: use the channel queue instead of scheduled_at."),
				"queue_slot":        strProp("A specific free slot from list-free-slots."),
				"content_type":      strProp("A content type from list-content-types."),
				"media":             map[string]any{"type": "array", "items": map[string]any{"type": "object"}, "description": "Media attached to the post."},
				"meta":              map[string]any{"type": "object", "description": "Network-specific metadata."},
				"label_ids":         arrProp("Workspace label IDs."),
			}, "social_account_id", "content")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				in := postPayload{
					Status:      argString(args, "status"),
					Content:     argString(args, "content"),
					Media:       argObjects(args, "media"),
					ScheduledAt: argString(args, "scheduled_at"),
					Queue:       argString(args, "queue"),
					QueueSlot:   argString(args, "queue_slot"),
					LabelIDs:    argStrings(args, "label_ids"),
					Meta:        argMap(args, "meta"),
					Destinations: []destinationInput{{
						SocialAccountID: argString(args, "social_account_id"),
						ContentType:     argString(args, "content_type"),
						Meta:            argMap(args, "meta"),
					}},
				}
				ids, err := s.createPosts(ctx, p.User, p.Workspace, in, "mcp")
				if err != nil {
					return nil, err
				}
				post, err := s.postByID(ctx, ids[0])
				if err != nil {
					return nil, err
				}
				return s.postCard(ctx, post, nil), nil
			},
		},
		{
			mcpTool: mcpTool{Name: "upload-media", Description: "Upload an image or video and return the media object to put in a post's media array. If the user uploaded the file through the web app, find it with list-media instead. Otherwise send the base64 in one call with data, total_size and file_name; if that call gets cut off, send the rest in chunks by repeating with upload_id, offset and the next data until done is true. If the file already has a public URL, pass url and send no bytes. data is base64, optionally a data: URL, and must not be abbreviated.", InputSchema: schema(map[string]any{
				"url":        strProp("Public http(s) URL to download. Use this instead of data when a link exists."),
				"data":       strProp("Base64 bytes, optionally a data: URL. Send the whole file at once unless the call is cut off."),
				"file_name":  strProp("File name with extension, for example photo.png. Ignored after the first chunk."),
				"total_size": numProp("Whole file size in bytes. Optional for a single call; required with upload_id and offset."),
				"upload_id":  strProp("Only for a chunked retry; returned by the interrupted call."),
				"offset":     numProp("Only for a chunked retry; the number of bytes already received."),
			})},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				rawURL := strings.TrimSpace(argString(args, "url"))
				rawData := strings.TrimSpace(argString(args, "data"))
				fileName := strings.TrimSpace(argString(args, "file_name"))
				totalSize := argInt(args, "total_size")
				offset := argInt(args, "offset")
				uploadID := strings.TrimSpace(argString(args, "upload_id"))
				if (rawURL == "") == (rawData == "") {
					return nil, fmt.Errorf("send either url or data, not both")
				}
				if totalSize > 0 {
					return s.mcpUploadChunk(ctx, p, uploadID, fileName, rawData, offset, totalSize)
				}
				var data []byte
				var mimeType string
				if rawURL != "" {
					if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
						return nil, fmt.Errorf("url must start with http:// or https://")
					}
					req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
					if err != nil {
						return nil, fmt.Errorf("download media: %v", err)
					}
					req.Header.Set("User-Agent", "TryPost/1.0")
					resp, err := (&http.Client{Timeout: 90 * time.Second}).Do(req)
					if err != nil {
						return nil, fmt.Errorf("download media: %v", err)
					}
					defer resp.Body.Close()
					if resp.StatusCode < 200 || resp.StatusCode >= 300 {
						return nil, fmt.Errorf("download media: HTTP %d", resp.StatusCode)
					}
					limit := s.cfg.MaxUploadBytes
					if limit <= 0 {
						limit = 64 << 20
					}
					data, err = io.ReadAll(io.LimitReader(resp.Body, limit+1))
					if err != nil {
						return nil, fmt.Errorf("download media: %v", err)
					}
					if int64(len(data)) > limit {
						return nil, fmt.Errorf("download media: file is larger than %d MB", limit/(1024*1024))
					}
					mimeType = strings.TrimSpace(strings.Split(resp.Header.Get("Content-Type"), ";")[0])
					if fileName == "" {
						if u, err := url.Parse(rawURL); err == nil {
							fileName = path.Base(u.Path)
						}
					}
				} else {
					decoded, declared, err := decodeBase64Payload(rawData)
					if err != nil {
						return nil, err
					}
					data, mimeType = decoded, declared
				}
				m, err := s.storeMediaBytes(ctx, p.Workspace.ID, data, fileName, mimeType)
				if err != nil {
					return nil, err
				}
				out := s.mediaJSON(m)
				out["done"] = true
				return out, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "list-media", Description: "List recently uploaded images and videos with their path, url, type and size. Use it to attach a file the user already uploaded through the web app, so its bytes never have to pass through the model.", InputSchema: schema(map[string]any{
				"limit": numProp("How many recent items to return. Default 20, maximum 100."),
			})},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				limit := argInt(args, "limit")
				if limit <= 0 {
					limit = 20
				}
				if limit > 100 {
					limit = 100
				}
				rows, err := s.db.Query(ctx,
					`SELECT id, path, type, mime_type, original_filename, size, COALESCE(meta,''), COALESCE(created_at,'')
					 FROM medias WHERE workspace_id = ? AND collection = 'uploads'
					 ORDER BY created_at DESC LIMIT ?`, p.Workspace.ID, limit)
				if err != nil {
					return nil, err
				}
				defer rows.Close()
				out := []any{}
				for rows.Next() {
					var id, path, kind, mimeType, name, meta, created string
					var size int64
					if rows.Scan(&id, &path, &kind, &mimeType, &name, &size, &meta, &created) != nil {
						continue
					}
					out = append(out, map[string]any{
						"id": id, "path": path, "url": mediaURL(path), "type": kind,
						"mime_type": mimeType, "original_filename": name, "size": size,
						"meta": jsonText(meta), "created_at": isoOrNil(created),
					})
				}
				return map[string]any{"data": out}, rows.Err()
			},
		},
		{
			mcpTool: mcpTool{Name: "update-post", Description: "Update a post's text, schedule, media or labels.", InputSchema: schema(map[string]any{
				"post_id":      strProp("The post ID."),
				"content":      strProp("New text."),
				"status":       strProp("draft, scheduled or publishing."),
				"scheduled_at": strProp("New ISO 8601 time in UTC."),
				"content_type": strProp("New content type."),
				"media":        map[string]any{"type": "array", "items": map[string]any{"type": "object"}},
				"meta":         map[string]any{"type": "object"},
				"label_ids":    arrProp("Replacement label IDs."),
			}, "post_id")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				post, err := s.postByID(ctx, argString(args, "post_id"))
				if err != nil || post.WorkspaceID != p.Workspace.ID {
					return nil, fmt.Errorf("post not found")
				}
				if blocksDeletion(post.Status) {
					return nil, fmt.Errorf("this post can no longer be edited")
				}
				status := argString(args, "status")
				if status != "draft" && status != "scheduled" && status != "publishing" {
					status = post.Status
				}
				content := argString(args, "content")
				if content == "" {
					content = post.Content
				}
				media := post.Media
				if v, ok := args["media"]; ok {
					media = jsonString(v)
				}
				scheduledAt := post.ScheduledAt
				if status == "draft" {
					scheduledAt = ""
				} else if v := argString(args, "scheduled_at"); v != "" {
					scheduledAt = v
				}
				meta := post.Meta
				if v, ok := args["meta"]; ok {
					meta = jsonString(v)
				}
				contentType := post.ContentType
				if v := argString(args, "content_type"); v != "" {
					contentType = v
				}
				if _, err := s.db.Exec(ctx,
					`UPDATE posts SET content = ?, media = ?, status = ?, scheduled_at = ?, updated_at = ?, meta = ?, content_type = ?
					 WHERE id = ? AND workspace_id = ?`,
					content, media, status, strOrNil(scheduledAt), nowISO(), strOrNil(meta), strOrNil(contentType),
					post.ID, p.Workspace.ID); err != nil {
					return nil, err
				}
				if ids := argStrings(args, "label_ids"); args["label_ids"] != nil {
					s.syncPostLabels(ctx, post.ID, ids, p.Workspace.ID)
				}
				updated, _ := s.postByID(ctx, post.ID)
				return s.postCard(ctx, updated, nil), nil
			},
		},
		{
			mcpTool: mcpTool{Name: "delete-post", Description: "Delete a draft or scheduled post.", InputSchema: schema(map[string]any{"post_id": strProp("The post ID.")}, "post_id")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				post, err := s.postByID(ctx, argString(args, "post_id"))
				if err != nil || post.WorkspaceID != p.Workspace.ID {
					return nil, fmt.Errorf("post not found")
				}
				if blocksDeletion(post.Status) {
					return nil, fmt.Errorf("this post can no longer be deleted")
				}
				_, _ = s.db.Exec(ctx, `DELETE FROM post_workspace_label WHERE post_id = ?`, post.ID)
				_, _ = s.db.Exec(ctx, `DELETE FROM post_notes WHERE post_id = ?`, post.ID)
				_, err = s.db.Exec(ctx, `DELETE FROM posts WHERE id = ? AND workspace_id = ?`, post.ID, p.Workspace.ID)
				if err != nil {
					return nil, err
				}
				return map[string]any{"deleted": true, "id": post.ID}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "publish-post", Description: "Publish a post now (or submit it for approval).", InputSchema: schema(map[string]any{"post_id": strProp("The post ID.")}, "post_id")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				post, err := s.postByID(ctx, argString(args, "post_id"))
				if err != nil || post.WorkspaceID != p.Workspace.ID {
					return nil, fmt.Errorf("post not found")
				}
				if post.Status != "draft" && post.Status != "scheduled" && post.Status != "pending_approval" {
					return nil, fmt.Errorf("this post cannot be published")
				}
				status := "publishing"
				if _, requiresApproval, _ := s.workspaceMembership(ctx, p.User.ID, p.Workspace.ID); requiresApproval {
					status = "pending_approval"
				}
				if _, err := s.db.Exec(ctx,
					`UPDATE posts SET status = ?, scheduled_at = NULL, publish_status = 'pending', updated_at = ? WHERE id = ?`,
					status, nowISO(), post.ID); err != nil {
					return nil, err
				}
				updated, _ := s.postByID(ctx, post.ID)
				return s.postCard(ctx, updated, nil), nil
			},
		},
		{
			mcpTool: mcpTool{Name: "list-post-notes", Description: "List the notes on a post.", InputSchema: schema(map[string]any{"post_id": strProp("The post ID.")}, "post_id")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				post, err := s.postByID(ctx, argString(args, "post_id"))
				if err != nil || post.WorkspaceID != p.Workspace.ID {
					return nil, fmt.Errorf("post not found")
				}
				rows, err := s.db.Query(ctx,
					`SELECT n.id, n.body, COALESCE(n.user_id,''), COALESCE(u.name,''), COALESCE(n.created_at,'')
					 FROM post_notes n LEFT JOIN users u ON u.id = n.user_id WHERE n.post_id = ? ORDER BY n.created_at`, post.ID)
				if err != nil {
					return nil, err
				}
				defer rows.Close()
				data := []any{}
				for rows.Next() {
					var id, body, userID, name, created string
					if rows.Scan(&id, &body, &userID, &name, &created) == nil {
						data = append(data, map[string]any{"id": id, "body": body, "user_id": nullableString(userID),
							"user_name": name, "created_at": isoOrNil(created)})
					}
				}
				return map[string]any{"data": data}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "create-post-note", Description: "Add a note to a post.", InputSchema: schema(map[string]any{
				"post_id": strProp("The post ID."), "body": strProp("The note text."),
			}, "post_id", "body")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				post, err := s.postByID(ctx, argString(args, "post_id"))
				if err != nil || post.WorkspaceID != p.Workspace.ID {
					return nil, fmt.Errorf("post not found")
				}
				body := strings.TrimSpace(argString(args, "body"))
				if body == "" {
					return nil, fmt.Errorf("body is required")
				}
				id, now := newID(), nowISO()
				if _, err := s.db.Exec(ctx,
					`INSERT INTO post_notes (id, post_id, user_id, body, created_at, updated_at) VALUES (?,?,?,?,?,?)`,
					id, post.ID, p.User.ID, body, now, now); err != nil {
					return nil, err
				}
				return map[string]any{"id": id, "post_id": post.ID, "body": body, "created_at": now}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "list-ideas", Description: "List ideas in the workspace.", InputSchema: schema(nil)},
			handler: func(ctx context.Context, p *apiPrincipal, _ map[string]any) (any, error) {
				rows, err := s.db.Query(ctx,
					`SELECT id FROM ideas WHERE workspace_id = ? ORDER BY sort_position, created_at DESC LIMIT 200`, p.Workspace.ID)
				if err != nil {
					return nil, err
				}
				ids := []string{}
				for rows.Next() {
					var id string
					if rows.Scan(&id) == nil {
						ids = append(ids, id)
					}
				}
				rows.Close()
				data := make([]any, 0, len(ids))
				for _, id := range ids {
					if idea, err := s.apiIdeaResource(ctx, id); err == nil {
						data = append(data, idea)
					}
				}
				return map[string]any{"data": data}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "get-idea", Description: "Get one idea by ID.", InputSchema: schema(map[string]any{"idea_id": strProp("The idea ID.")}, "idea_id")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				idea, err := s.apiIdeaResource(ctx, argString(args, "idea_id"))
				if err != nil || stringField(idea, "workspace_id") != p.Workspace.ID {
					return nil, fmt.Errorf("idea not found")
				}
				return idea, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "create-idea", Description: "Create an idea.", InputSchema: schema(map[string]any{
				"title": strProp("Short title."), "body": strProp("Longer text."),
				"idea_stage_id": strProp("Optional stage ID."), "label_ids": arrProp("Label IDs."),
			})},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				title, body := argString(args, "title"), argString(args, "body")
				if title == "" && body == "" {
					return nil, fmt.Errorf("title or body is required")
				}
				id, now := newID(), nowISO()
				if _, err := s.db.Exec(ctx,
					`INSERT INTO ideas (id, workspace_id, user_id, idea_stage_id, title, body, media, sort_position, created_at, updated_at)
					 VALUES (?,?,?,?,?,?,?,?,?,?)`,
					id, p.Workspace.ID, p.User.ID, strOrNil(argString(args, "idea_stage_id")),
					strOrNil(title), body, "[]", 0, now, now); err != nil {
					return nil, err
				}
				s.syncIdeaLabelsContext(ctx, id, args, p.Workspace.ID)
				return s.apiIdeaResource(ctx, id)
			},
		},
		{
			mcpTool: mcpTool{Name: "update-idea", Description: "Update an idea's title, body, stage or labels.", InputSchema: schema(map[string]any{
				"idea_id": strProp("The idea ID."), "title": strProp("New title."), "body": strProp("New body."),
				"idea_stage_id": strProp("New stage ID."), "label_ids": arrProp("Replacement label IDs."),
			}, "idea_id")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				idea, err := s.apiIdeaResource(ctx, argString(args, "idea_id"))
				if err != nil || stringField(idea, "workspace_id") != p.Workspace.ID {
					return nil, fmt.Errorf("idea not found")
				}
				sets, params := []string{}, []any{}
				if v := argString(args, "title"); v != "" {
					sets = append(sets, "title = ?")
					params = append(params, v)
				}
				if v, ok := args["body"]; ok {
					sets = append(sets, "body = ?")
					params = append(params, stringify(v))
				}
				if v, ok := args["idea_stage_id"]; ok {
					sets = append(sets, "idea_stage_id = ?")
					params = append(params, strOrNil(stringify(v)))
				}
				if len(sets) > 0 {
					sets = append(sets, "updated_at = ?")
					params = append(params, nowISO(), stringField(idea, "id"), p.Workspace.ID)
					if _, err := s.db.Exec(ctx, `UPDATE ideas SET `+strings.Join(sets, ", ")+` WHERE id = ? AND workspace_id = ?`, params...); err != nil {
						return nil, err
					}
				}
				s.syncIdeaLabelsContext(ctx, stringField(idea, "id"), args, p.Workspace.ID)
				return s.apiIdeaResource(ctx, stringField(idea, "id"))
			},
		},
		{
			mcpTool: mcpTool{Name: "delete-ideas", Description: "Delete one or more ideas.", InputSchema: schema(map[string]any{"idea_ids": arrProp("The idea IDs.")}, "idea_ids")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				ids := argStrings(args, "idea_ids")
				if len(ids) == 0 {
					return nil, fmt.Errorf("idea_ids is required")
				}
				deleted := 0
				for _, id := range ids {
					idea, err := s.apiIdeaResource(ctx, id)
					if err != nil || stringField(idea, "workspace_id") != p.Workspace.ID {
						continue
					}
					_, _ = s.db.Exec(ctx, `DELETE FROM idea_workspace_label WHERE idea_id = ?`, id)
					if res, err := s.db.Exec(ctx, `DELETE FROM ideas WHERE id = ? AND workspace_id = ?`, id, p.Workspace.ID); err == nil {
						if n, _ := res.RowsAffected(); n > 0 {
							deleted++
						}
					}
				}
				return map[string]any{"deleted": deleted}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "list-labels", Description: "List workspace labels.", InputSchema: schema(nil)},
			handler: func(ctx context.Context, p *apiPrincipal, _ map[string]any) (any, error) {
				return s.mcpLabels(ctx, p.Workspace.ID)
			},
		},
		{
			mcpTool: mcpTool{Name: "create-label", Description: "Create a workspace label.", InputSchema: schema(map[string]any{
				"name": strProp("Label name."), "color": strProp("Hex color, for example #64748b."),
			}, "name")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				name := strings.TrimSpace(argString(args, "name"))
				if name == "" {
					return nil, fmt.Errorf("name is required")
				}
				color := argString(args, "color")
				if color == "" {
					color = "#64748b"
				}
				id, now := newID(), nowISO()
				if _, err := s.db.Exec(ctx,
					`INSERT INTO workspace_labels (id, workspace_id, name, color, created_at, updated_at) VALUES (?,?,?,?,?,?)`,
					id, p.Workspace.ID, name, color, now, now); err != nil {
					return nil, err
				}
				return map[string]any{"id": id, "name": name, "color": color}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "update-label", Description: "Rename or recolor a label.", InputSchema: schema(map[string]any{
				"label_id": strProp("The label ID."), "name": strProp("New name."), "color": strProp("New hex color."),
			}, "label_id")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				sets, params := []string{}, []any{}
				if v := argString(args, "name"); v != "" {
					sets = append(sets, "name = ?")
					params = append(params, v)
				}
				if v := argString(args, "color"); v != "" {
					sets = append(sets, "color = ?")
					params = append(params, v)
				}
				if len(sets) == 0 {
					return nil, fmt.Errorf("name or color is required")
				}
				sets = append(sets, "updated_at = ?")
				params = append(params, nowISO(), argString(args, "label_id"), p.Workspace.ID)
				res, err := s.db.Exec(ctx, `UPDATE workspace_labels SET `+strings.Join(sets, ", ")+` WHERE id = ? AND workspace_id = ?`, params...)
				if err != nil {
					return nil, err
				}
				if n, _ := res.RowsAffected(); n == 0 {
					return nil, fmt.Errorf("label not found")
				}
				return map[string]any{"id": argString(args, "label_id"), "name": argString(args, "name"), "color": argString(args, "color")}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "delete-label", Description: "Delete a label.", InputSchema: schema(map[string]any{"label_id": strProp("The label ID.")}, "label_id")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				id := argString(args, "label_id")
				_, _ = s.db.Exec(ctx, `DELETE FROM post_workspace_label WHERE workspace_label_id = ?`, id)
				_, _ = s.db.Exec(ctx, `DELETE FROM idea_workspace_label WHERE workspace_label_id = ?`, id)
				res, err := s.db.Exec(ctx, `DELETE FROM workspace_labels WHERE id = ? AND workspace_id = ?`, id, p.Workspace.ID)
				if err != nil {
					return nil, err
				}
				if n, _ := res.RowsAffected(); n == 0 {
					return nil, fmt.Errorf("label not found")
				}
				return map[string]any{"deleted": true, "id": id}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "list-signatures", Description: "List workspace signatures.", InputSchema: schema(nil)},
			handler: func(ctx context.Context, p *apiPrincipal, _ map[string]any) (any, error) {
				return s.mcpSignatures(ctx, p.Workspace.ID)
			},
		},
		{
			mcpTool: mcpTool{Name: "create-signature", Description: "Create a signature.", InputSchema: schema(map[string]any{
				"name": strProp("Signature name."), "content": strProp("Signature text."),
			}, "name", "content")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				name, content := strings.TrimSpace(argString(args, "name")), argString(args, "content")
				if name == "" || content == "" {
					return nil, fmt.Errorf("name and content are required")
				}
				id, now := newID(), nowISO()
				if _, err := s.db.Exec(ctx,
					`INSERT INTO workspace_signatures (id, workspace_id, name, content, created_at, updated_at) VALUES (?,?,?,?,?,?)`,
					id, p.Workspace.ID, name, content, now, now); err != nil {
					return nil, err
				}
				return map[string]any{"id": id, "name": name, "content": content}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "update-signature", Description: "Update a signature.", InputSchema: schema(map[string]any{
				"signature_id": strProp("The signature ID."), "name": strProp("New name."), "content": strProp("New text."),
			}, "signature_id")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				sets, params := []string{}, []any{}
				if v := argString(args, "name"); v != "" {
					sets = append(sets, "name = ?")
					params = append(params, v)
				}
				if v := argString(args, "content"); v != "" {
					sets = append(sets, "content = ?")
					params = append(params, v)
				}
				if len(sets) == 0 {
					return nil, fmt.Errorf("name or content is required")
				}
				sets = append(sets, "updated_at = ?")
				params = append(params, nowISO(), argString(args, "signature_id"), p.Workspace.ID)
				res, err := s.db.Exec(ctx, `UPDATE workspace_signatures SET `+strings.Join(sets, ", ")+` WHERE id = ? AND workspace_id = ?`, params...)
				if err != nil {
					return nil, err
				}
				if n, _ := res.RowsAffected(); n == 0 {
					return nil, fmt.Errorf("signature not found")
				}
				return map[string]any{"id": argString(args, "signature_id"), "name": argString(args, "name"), "content": argString(args, "content")}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "delete-signature", Description: "Delete a signature.", InputSchema: schema(map[string]any{"signature_id": strProp("The signature ID.")}, "signature_id")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				id := argString(args, "signature_id")
				res, err := s.db.Exec(ctx, `DELETE FROM workspace_signatures WHERE id = ? AND workspace_id = ?`, id, p.Workspace.ID)
				if err != nil {
					return nil, err
				}
				if n, _ := res.RowsAffected(); n == 0 {
					return nil, fmt.Errorf("signature not found")
				}
				return map[string]any{"deleted": true, "id": id}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "list-webhooks", Description: "List outgoing webhooks.", InputSchema: schema(nil)},
			handler: func(ctx context.Context, p *apiPrincipal, _ map[string]any) (any, error) {
				rows, err := s.db.Query(ctx,
					`SELECT id, endpoint, events, status, COALESCE(last_sent_at,''), COALESCE(created_at,'')
					 FROM webhooks WHERE workspace_id = ? ORDER BY created_at`, p.Workspace.ID)
				if err != nil {
					return nil, err
				}
				defer rows.Close()
				data := []any{}
				for rows.Next() {
					var id, endpoint, events, status, last, created string
					if rows.Scan(&id, &endpoint, &events, &status, &last, &created) == nil {
						data = append(data, map[string]any{"id": id, "endpoint": endpoint, "events": jsonStringArray(events),
							"status": status, "last_sent_at": isoOrNil(last), "created_at": isoOrNil(created)})
					}
				}
				return map[string]any{"data": data}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "create-webhook", Description: "Create an outgoing webhook.", InputSchema: schema(map[string]any{
				"endpoint": strProp("HTTPS endpoint."), "events": arrProp("Events to send."),
			}, "endpoint")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				endpoint := strings.TrimSpace(argString(args, "endpoint"))
				if endpoint == "" {
					return nil, fmt.Errorf("endpoint is required")
				}
				events := argStrings(args, "events")
				if len(events) == 0 {
					events = []string{"post.published", "post.failed"}
				}
				id, now := newID(), nowISO()
				secret := "whsec_" + hashToken(newID())
				if _, err := s.db.Exec(ctx,
					`INSERT INTO webhooks (id, workspace_id, endpoint, events, status, signing_secret, consecutive_failures, created_at, updated_at)
					 VALUES (?,?,?,?,?,?,?,?,?)`,
					id, p.Workspace.ID, endpoint, jsonString(events), "enabled", secret, 0, now, now); err != nil {
					return nil, err
				}
				return map[string]any{"id": id, "endpoint": endpoint, "events": events, "signing_secret": secret}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "delete-webhook", Description: "Delete a webhook.", InputSchema: schema(map[string]any{"webhook_id": strProp("The webhook ID.")}, "webhook_id")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				id := argString(args, "webhook_id")
				_, _ = s.db.Exec(ctx, `DELETE FROM webhook_logs WHERE webhook_id = ?`, id)
				res, err := s.db.Exec(ctx, `DELETE FROM webhooks WHERE id = ? AND workspace_id = ?`, id, p.Workspace.ID)
				if err != nil {
					return nil, err
				}
				if n, _ := res.RowsAffected(); n == 0 {
					return nil, fmt.Errorf("webhook not found")
				}
				return map[string]any{"deleted": true, "id": id}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "list-content-types", Description: "List content types, media rules and text limits per network.", InputSchema: schema(nil)},
			handler: func(_ context.Context, _ *apiPrincipal, _ map[string]any) (any, error) {
				platforms := []string{"bluesky", "mastodon", "x", "linkedin", "facebook", "instagram", "threads", "pinterest", "tiktok", "youtube", "telegram", "discord", "google-business"}
				data := make([]any, 0, len(platforms))
				for _, platform := range platforms {
					cfg := platformConfigs[platform]
					data = append(data, map[string]any{
						"platform": platform, "content_types": contentTypeOptions(platform),
						"max_content_length": cfg.maxContentLength, "max_hashtags": cfg.maxHashtags,
						"max_media": cfg.maxImages, "allowed_media": cfg.allowedMediaTypes,
						"supports_text_only": cfg.supportsTextOnly,
					})
				}
				return map[string]any{"data": data}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "get-analytics-report", Description: "Get post and channel counts for the workspace.", InputSchema: schema(nil)},
			handler: func(ctx context.Context, p *apiPrincipal, _ map[string]any) (any, error) {
				var total, scheduled, published, failed, drafts int
				_ = s.db.QueryRow(ctx,
					`SELECT COUNT(*),
					        COALESCE(SUM(CASE WHEN status = 'scheduled' THEN 1 ELSE 0 END),0),
					        COALESCE(SUM(CASE WHEN status = 'published' THEN 1 ELSE 0 END),0),
					        COALESCE(SUM(CASE WHEN status = 'failed' THEN 1 ELSE 0 END),0),
					        COALESCE(SUM(CASE WHEN status = 'draft' THEN 1 ELSE 0 END),0)
					 FROM posts WHERE workspace_id = ?`, p.Workspace.ID).Scan(&total, &scheduled, &published, &failed, &drafts)
				var accounts int
				_ = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM social_accounts WHERE workspace_id = ?`, p.Workspace.ID).Scan(&accounts)
				return map[string]any{"posts_total": total, "posts_scheduled": scheduled, "posts_published": published,
					"posts_failed": failed, "posts_draft": drafts, "social_accounts": accounts}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "get-posting-schedule", Description: "Get a channel's weekly posting schedule.", InputSchema: schema(map[string]any{"social_account_id": strProp("The channel ID.")}, "social_account_id")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				account, err := s.socialAccountByID(ctx, argString(args, "social_account_id"))
				if err != nil || account.WorkspaceID != p.Workspace.ID {
					return nil, fmt.Errorf("channel not found")
				}
				return map[string]any{"social_account_id": account.ID, "timezone": timezoneOrUTC(account.Timezone),
					"posting_schedule": jsonText(account.PostingSchedule)}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "update-posting-schedule", Description: "Replace a channel's weekly posting schedule.", InputSchema: schema(map[string]any{
				"social_account_id": strProp("The channel ID."),
				"posting_schedule":  map[string]any{"type": "object", "description": "Schedule keyed by weekday."},
			}, "social_account_id", "posting_schedule")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				account, err := s.socialAccountByID(ctx, argString(args, "social_account_id"))
				if err != nil || account.WorkspaceID != p.Workspace.ID {
					return nil, fmt.Errorf("channel not found")
				}
				schedule, _ := args["posting_schedule"]
				if _, err := s.db.Exec(ctx, `UPDATE social_accounts SET posting_schedule = ?, updated_at = ? WHERE id = ?`,
					jsonString(schedule), nowISO(), account.ID); err != nil {
					return nil, err
				}
				return map[string]any{"social_account_id": account.ID, "posting_schedule": schedule}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "list-free-slots", Description: "List the next free queue slots for a channel.", InputSchema: schema(map[string]any{
				"social_account_id": strProp("The channel ID."), "count": numProp("How many slots (default 20, max 100)."),
			}, "social_account_id")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				account, err := s.socialAccountByID(ctx, argString(args, "social_account_id"))
				if err != nil || account.WorkspaceID != p.Workspace.ID {
					return nil, fmt.Errorf("channel not found")
				}
				count := argInt(args, "count")
				if count <= 0 {
					count = 20
				}
				if count > 100 {
					count = 100
				}
				slots := s.slotsBetween(*account, time.Now(), time.Now().AddDate(1, 0, 0))
				out := make([]any, 0, count)
				for _, slot := range slots {
					if len(out) == count {
						break
					}
					out = append(out, iso(slot))
				}
				return map[string]any{"data": out}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "create-posts", Description: "Create the same post for several channels at once.", InputSchema: schema(map[string]any{
				"social_account_ids": arrProp("The channel IDs to publish to."),
				"content":            strProp("The post text."),
				"status":             strProp("draft (default), scheduled or publishing."),
				"scheduled_at":       strProp("ISO 8601 time in UTC."),
				"queue":              strProp("next or top: use each channel queue."),
				"content_type":       strProp("A content type from list-content-types."),
				"media":              map[string]any{"type": "array", "items": map[string]any{"type": "object"}},
				"label_ids":          arrProp("Workspace label IDs."),
			}, "social_account_ids", "content")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				ids := argStrings(args, "social_account_ids")
				if len(ids) == 0 {
					return nil, fmt.Errorf("social_account_ids is required")
				}
				in := postPayload{
					Status:      argString(args, "status"),
					Content:     argString(args, "content"),
					Media:       argObjects(args, "media"),
					ScheduledAt: argString(args, "scheduled_at"),
					Queue:       argString(args, "queue"),
					LabelIDs:    argStrings(args, "label_ids"),
				}
				for _, id := range ids {
					in.Destinations = append(in.Destinations, destinationInput{
						SocialAccountID: id, ContentType: argString(args, "content_type"),
					})
				}
				created, err := s.createPosts(ctx, p.User, p.Workspace, in, "mcp")
				if err != nil {
					return nil, err
				}
				posts := make([]any, 0, len(created))
				for _, id := range created {
					if post, err := s.postByID(ctx, id); err == nil {
						posts = append(posts, s.postCard(ctx, post, nil))
					}
				}
				return map[string]any{"data": posts}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "approve-post", Description: "Approve a post waiting for review.", InputSchema: schema(map[string]any{
				"post_id": strProp("The post ID."), "scheduled_at": strProp("Optional new publish time."),
				"publish_now": map[string]any{"type": "boolean", "description": "Publish immediately instead of scheduling."},
			}, "post_id")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				post, err := s.postByID(ctx, argString(args, "post_id"))
				if err != nil || post.WorkspaceID != p.Workspace.ID {
					return nil, fmt.Errorf("post not found")
				}
				isAdmin, _, _ := s.workspaceMembership(ctx, p.User.ID, p.Workspace.ID)
				if !isAdmin && p.Workspace.UserID != p.User.ID {
					return nil, fmt.Errorf("you are not allowed to approve this post")
				}
				if post.Status != "pending_approval" {
					return nil, fmt.Errorf("this post is not waiting for approval")
				}
				status, scheduledAt := "scheduled", post.ScheduledAt
				if v := argString(args, "scheduled_at"); v != "" {
					scheduledAt = v
				}
				if b, _ := args["publish_now"].(bool); b {
					status, scheduledAt = "publishing", ""
				}
				now := nowISO()
				if _, err := s.db.Exec(ctx,
					`UPDATE posts SET status = ?, scheduled_at = ?, approved_at = ?, approved_by = ?,
					        approval_queue_position = NULL, updated_at = ? WHERE id = ? AND workspace_id = ?`,
					status, strOrNil(scheduledAt), now, p.User.ID, now, post.ID, p.Workspace.ID); err != nil {
					return nil, err
				}
				updated, _ := s.postByID(ctx, post.ID)
				return s.postCard(ctx, updated, nil), nil
			},
		},
		{
			mcpTool: mcpTool{Name: "reject-post", Description: "Return a post waiting for review to drafts.", InputSchema: schema(map[string]any{
				"post_id": strProp("The post ID."),
			}, "post_id")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				post, err := s.postByID(ctx, argString(args, "post_id"))
				if err != nil || post.WorkspaceID != p.Workspace.ID {
					return nil, fmt.Errorf("post not found")
				}
				isAdmin, _, _ := s.workspaceMembership(ctx, p.User.ID, p.Workspace.ID)
				if !isAdmin && p.Workspace.UserID != p.User.ID {
					return nil, fmt.Errorf("you are not allowed to review this post")
				}
				if _, err := s.db.Exec(ctx,
					`UPDATE posts SET status = 'draft', schedule_mode = NULL, approval_requested_at = NULL,
					        approval_requested_by = NULL, approved_by = NULL, approved_at = NULL,
					        approval_queue_position = NULL, updated_at = ? WHERE id = ? AND workspace_id = ?`,
					nowISO(), post.ID, p.Workspace.ID); err != nil {
					return nil, err
				}
				updated, _ := s.postByID(ctx, post.ID)
				return s.postCard(ctx, updated, nil), nil
			},
		},
		{
			mcpTool: mcpTool{Name: "set-post-recurrence", Description: "Make a scheduled post repeat.", InputSchema: schema(map[string]any{
				"post_id":   strProp("The post ID."),
				"interval":  numProp("Repeat every N units (1-365)."),
				"frequency": strProp("day, week, month or year."),
				"times":     numProp("How many further occurrences (1-100)."),
			}, "post_id", "interval", "frequency", "times")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				post, err := s.postByID(ctx, argString(args, "post_id"))
				if err != nil || post.WorkspaceID != p.Workspace.ID {
					return nil, fmt.Errorf("post not found")
				}
				interval, frequency, times := argInt(args, "interval"), argString(args, "frequency"), argInt(args, "times")
				if interval < 1 || interval > 365 || times < 1 || times > 100 {
					return nil, fmt.Errorf("interval must be 1-365 and times 1-100")
				}
				if !containsString([]string{"day", "week", "month", "year"}, frequency) {
					return nil, fmt.Errorf("frequency must be day, week, month or year")
				}
				if post.Status != "scheduled" || post.ScheduledAt == "" {
					return nil, fmt.Errorf("only scheduled posts can repeat")
				}
				if _, err := s.db.Exec(ctx,
					`UPDATE posts SET recurrence_interval = ?, recurrence_frequency = ?, recurrence_remaining = ?,
					        recurrence_anchor_at = NULL, recurrence_origin_at = NULL, updated_at = ?
					 WHERE id = ? AND workspace_id = ?`,
					interval, frequency, times, nowISO(), post.ID, p.Workspace.ID); err != nil {
					return nil, err
				}
				updated, _ := s.postByID(ctx, post.ID)
				return s.postCard(ctx, updated, nil), nil
			},
		},
		{
			mcpTool: mcpTool{Name: "clear-post-recurrence", Description: "Stop a repeating post.", InputSchema: schema(map[string]any{
				"post_id": strProp("The post ID."),
			}, "post_id")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				post, err := s.postByID(ctx, argString(args, "post_id"))
				if err != nil || post.WorkspaceID != p.Workspace.ID {
					return nil, fmt.Errorf("post not found")
				}
				if _, err := s.db.Exec(ctx,
					`UPDATE posts SET recurrence_interval = NULL, recurrence_frequency = NULL, recurrence_remaining = NULL,
					        recurrence_anchor_at = NULL, recurrence_origin_at = NULL, updated_at = ?
					 WHERE id = ? AND workspace_id = ?`, nowISO(), post.ID, p.Workspace.ID); err != nil {
					return nil, err
				}
				updated, _ := s.postByID(ctx, post.ID)
				return s.postCard(ctx, updated, nil), nil
			},
		},
		{
			mcpTool: mcpTool{Name: "duplicate-idea", Description: "Copy an idea.", InputSchema: schema(map[string]any{
				"idea_id": strProp("The idea ID."),
			}, "idea_id")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				idea, err := s.apiIdeaResource(ctx, argString(args, "idea_id"))
				if err != nil || stringField(idea, "workspace_id") != p.Workspace.ID {
					return nil, fmt.Errorf("idea not found")
				}
				id, now := newID(), nowISO()
				if _, err := s.db.Exec(ctx,
					`INSERT INTO ideas (id, workspace_id, user_id, idea_stage_id, title, body, media, sort_position, created_at, updated_at)
					 VALUES (?,?,?,?,?,?,?,?,?,?)`,
					id, p.Workspace.ID, p.User.ID, nullableString(stringField(idea, "idea_stage_id")),
					stringField(idea, "title"), stringField(idea, "body"), jsonString(idea["media"]), 0, now, now); err != nil {
					return nil, err
				}
				for _, label := range argStrings(idea, "label_ids") {
					_, _ = s.db.Exec(ctx, `INSERT INTO idea_workspace_label (idea_id, workspace_label_id) VALUES (?,?)`, id, label)
				}
				return s.apiIdeaResource(ctx, id)
			},
		},
		{
			mcpTool: mcpTool{Name: "move-ideas", Description: "Move ideas to another stage.", InputSchema: schema(map[string]any{
				"idea_ids": arrProp("The idea IDs."), "idea_stage_id": strProp("The target stage ID."),
			}, "idea_ids", "idea_stage_id")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				ids, stageID := argStrings(args, "idea_ids"), argString(args, "idea_stage_id")
				if len(ids) == 0 || stageID == "" {
					return nil, fmt.Errorf("idea_ids and idea_stage_id are required")
				}
				moved := 0
				for _, id := range ids {
					idea, err := s.apiIdeaResource(ctx, id)
					if err != nil || stringField(idea, "workspace_id") != p.Workspace.ID {
						continue
					}
					if _, err := s.db.Exec(ctx,
						`UPDATE ideas SET idea_stage_id = ?, updated_at = ? WHERE id = ? AND workspace_id = ?`,
						stageID, nowISO(), id, p.Workspace.ID); err == nil {
						moved++
					}
				}
				return map[string]any{"moved": moved}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "list-idea-stages", Description: "List the idea board stages.", InputSchema: schema(nil)},
			handler: func(ctx context.Context, p *apiPrincipal, _ map[string]any) (any, error) {
				rows, err := s.db.Query(ctx,
					`SELECT id, name, sort_position FROM idea_stages WHERE workspace_id = ? ORDER BY sort_position, name`, p.Workspace.ID)
				if err != nil {
					return nil, err
				}
				defer rows.Close()
				data := []any{}
				for rows.Next() {
					var id, name string
					var pos int
					if rows.Scan(&id, &name, &pos) == nil {
						data = append(data, map[string]any{"id": id, "name": name, "sort_position": pos})
					}
				}
				return map[string]any{"data": data}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "create-idea-stage", Description: "Add an idea board stage.", InputSchema: schema(map[string]any{
				"name": strProp("Stage name."),
			}, "name")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				name := strings.TrimSpace(argString(args, "name"))
				if name == "" {
					return nil, fmt.Errorf("name is required")
				}
				var pos int
				_ = s.db.QueryRow(ctx, `SELECT COALESCE(MAX(sort_position),0)+1 FROM idea_stages WHERE workspace_id = ?`, p.Workspace.ID).Scan(&pos)
				id, now := newID(), nowISO()
				if _, err := s.db.Exec(ctx,
					`INSERT INTO idea_stages (id, workspace_id, name, sort_position, created_at, updated_at) VALUES (?,?,?,?,?,?)`,
					id, p.Workspace.ID, name, pos, now, now); err != nil {
					return nil, err
				}
				return map[string]any{"id": id, "name": name, "sort_position": pos}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "update-idea-stage", Description: "Rename an idea board stage.", InputSchema: schema(map[string]any{
				"idea_stage_id": strProp("The stage ID."), "name": strProp("New name."),
			}, "idea_stage_id", "name")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				name := strings.TrimSpace(argString(args, "name"))
				if name == "" {
					return nil, fmt.Errorf("name is required")
				}
				res, err := s.db.Exec(ctx,
					`UPDATE idea_stages SET name = ?, updated_at = ? WHERE id = ? AND workspace_id = ?`,
					name, nowISO(), argString(args, "idea_stage_id"), p.Workspace.ID)
				if err != nil {
					return nil, err
				}
				if n, _ := res.RowsAffected(); n == 0 {
					return nil, fmt.Errorf("stage not found")
				}
				return map[string]any{"id": argString(args, "idea_stage_id"), "name": name}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "delete-idea-stage", Description: "Delete an idea board stage.", InputSchema: schema(map[string]any{
				"idea_stage_id": strProp("The stage ID."),
			}, "idea_stage_id")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				id := argString(args, "idea_stage_id")
				_, _ = s.db.Exec(ctx, `UPDATE ideas SET idea_stage_id = NULL WHERE idea_stage_id = ? AND workspace_id = ?`, id, p.Workspace.ID)
				res, err := s.db.Exec(ctx, `DELETE FROM idea_stages WHERE id = ? AND workspace_id = ?`, id, p.Workspace.ID)
				if err != nil {
					return nil, err
				}
				if n, _ := res.RowsAffected(); n == 0 {
					return nil, fmt.Errorf("stage not found")
				}
				return map[string]any{"deleted": true, "id": id}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "reorder-idea-stages", Description: "Set the order of idea board stages.", InputSchema: schema(map[string]any{
				"stage_ids": arrProp("Stage IDs in the new order."),
			}, "stage_ids")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				for i, id := range argStrings(args, "stage_ids") {
					_, _ = s.db.Exec(ctx,
						`UPDATE idea_stages SET sort_position = ?, updated_at = ? WHERE id = ? AND workspace_id = ?`,
						i, nowISO(), id, p.Workspace.ID)
				}
				return map[string]any{"ok": true}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "update-post-note", Description: "Edit a note on a post.", InputSchema: schema(map[string]any{
				"post_id": strProp("The post ID."), "note_id": strProp("The note ID."), "body": strProp("New text."),
			}, "post_id", "note_id", "body")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				post, err := s.postByID(ctx, argString(args, "post_id"))
				if err != nil || post.WorkspaceID != p.Workspace.ID {
					return nil, fmt.Errorf("post not found")
				}
				body := strings.TrimSpace(argString(args, "body"))
				if body == "" {
					return nil, fmt.Errorf("body is required")
				}
				res, err := s.db.Exec(ctx,
					`UPDATE post_notes SET body = ?, updated_at = ? WHERE id = ? AND post_id = ?`,
					body, nowISO(), argString(args, "note_id"), post.ID)
				if err != nil {
					return nil, err
				}
				if n, _ := res.RowsAffected(); n == 0 {
					return nil, fmt.Errorf("note not found")
				}
				return s.apiNoteResource(ctx, post, argString(args, "note_id"))
			},
		},
		{
			mcpTool: mcpTool{Name: "delete-post-note", Description: "Delete a note on a post.", InputSchema: schema(map[string]any{
				"post_id": strProp("The post ID."), "note_id": strProp("The note ID."),
			}, "post_id", "note_id")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				post, err := s.postByID(ctx, argString(args, "post_id"))
				if err != nil || post.WorkspaceID != p.Workspace.ID {
					return nil, fmt.Errorf("post not found")
				}
				id := argString(args, "note_id")
				_, _ = s.db.Exec(ctx, `DELETE FROM post_note_reactions WHERE post_note_id = ?`, id)
				res, err := s.db.Exec(ctx, `DELETE FROM post_notes WHERE id = ? AND post_id = ?`, id, post.ID)
				if err != nil {
					return nil, err
				}
				if n, _ := res.RowsAffected(); n == 0 {
					return nil, fmt.Errorf("note not found")
				}
				return map[string]any{"deleted": true, "id": id}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "list-api-keys", Description: "List the caller's API keys for this workspace.", InputSchema: schema(nil)},
			handler: func(ctx context.Context, p *apiPrincipal, _ map[string]any) (any, error) {
				rows, err := s.db.Query(ctx,
					`SELECT id, name, COALESCE(last_used_at,''), COALESCE(expires_at,''), COALESCE(created_at,'')
					 FROM api_tokens WHERE user_id = ? AND workspace_id = ? AND COALESCE(client_id,'') = ''
					 ORDER BY created_at DESC`, p.User.ID, p.Workspace.ID)
				if err != nil {
					return nil, err
				}
				defer rows.Close()
				data := []any{}
				for rows.Next() {
					var id, name, last, expires, created string
					if rows.Scan(&id, &name, &last, &expires, &created) == nil {
						data = append(data, map[string]any{"id": id, "name": name,
							"last_used_at": isoOrNil(last), "expires_at": isoOrNil(expires), "created_at": isoOrNil(created)})
					}
				}
				return map[string]any{"data": data}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "create-api-key", Description: "Create an API key. The token is shown once.", InputSchema: schema(map[string]any{
				"name": strProp("What the key is for."),
			}, "name")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				name := strings.TrimSpace(argString(args, "name"))
				if name == "" {
					return nil, fmt.Errorf("name is required")
				}
				plain := "tp_" + newToken()
				id, now := newID(), nowISO()
				if _, err := s.db.Exec(ctx,
					`INSERT INTO api_tokens (id, workspace_id, user_id, name, token_hash, abilities, created_at, updated_at)
					 VALUES (?,?,?,?,?,?,?,?)`,
					id, p.Workspace.ID, p.User.ID, name, hashToken(plain), `["*"]`, now, now); err != nil {
					return nil, err
				}
				return map[string]any{"id": id, "name": name, "token": plain, "created_at": now}, nil
			},
		},
		{
			mcpTool: mcpTool{Name: "delete-api-key", Description: "Revoke one of the caller's API keys.", InputSchema: schema(map[string]any{
				"api_key_id": strProp("The API key ID."),
			}, "api_key_id")},
			handler: func(ctx context.Context, p *apiPrincipal, args map[string]any) (any, error) {
				id := argString(args, "api_key_id")
				if id == p.TokenID {
					return nil, fmt.Errorf("you cannot delete the key you are using")
				}
				res, err := s.db.Exec(ctx,
					`DELETE FROM api_tokens WHERE id = ? AND user_id = ? AND workspace_id = ?`, id, p.User.ID, p.Workspace.ID)
				if err != nil {
					return nil, err
				}
				if n, _ := res.RowsAffected(); n == 0 {
					return nil, fmt.Errorf("API key not found")
				}
				return map[string]any{"deleted": true, "id": id}, nil
			},
		},
	}
}

func (s *Server) mcpLabels(ctx context.Context, workspaceID string) (any, error) {
	rows, err := s.db.Query(ctx,
		`SELECT id, name, color FROM workspace_labels WHERE workspace_id = ? ORDER BY name`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	data := []any{}
	for rows.Next() {
		var id, name, color string
		if rows.Scan(&id, &name, &color) == nil {
			data = append(data, map[string]any{"id": id, "name": name, "color": color})
		}
	}
	return map[string]any{"data": data}, nil
}

func (s *Server) mcpSignatures(ctx context.Context, workspaceID string) (any, error) {
	rows, err := s.db.Query(ctx,
		`SELECT id, name, content FROM workspace_signatures WHERE workspace_id = ? ORDER BY name`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	data := []any{}
	for rows.Next() {
		var id, name, content string
		if rows.Scan(&id, &name, &content) == nil {
			data = append(data, map[string]any{"id": id, "name": name, "content": content})
		}
	}
	return map[string]any{"data": data}, nil
}

// --- JSON helpers for tool arguments ----------------------------------------

// decodeBase64Payload accepts raw base64 or a data: URL and drops the line
// breaks models add when they wrap long strings.
func decodeBase64Payload(raw string) ([]byte, string, error) {
	raw = strings.TrimSpace(raw)
	mimeType := ""
	if strings.HasPrefix(raw, "data:") {
		comma := strings.Index(raw, ",")
		if comma < 0 {
			return nil, "", fmt.Errorf("data URL is missing its comma")
		}
		header := raw[5:comma]
		if semi := strings.Index(header, ";"); semi >= 0 {
			header = header[:semi]
		}
		mimeType = header
		raw = raw[comma+1:]
	}
	raw = strings.Map(func(r rune) rune {
		switch r {
		case ' ', '\t', '\r', '\n':
			return -1
		}
		return r
	}, raw)
	decoded, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		decoded, err = base64.RawStdEncoding.DecodeString(strings.TrimRight(raw, "="))
	}
	if err != nil {
		return nil, "", fmt.Errorf("data is not valid base64 (it may have been truncated): %v", err)
	}
	return decoded, mimeType, nil
}

// mcpUploadChunk appends one base64 piece to a temporary file and stores it as
// media on the last piece. A chat client cannot attach a file to a tool call,
// and one very large call is easy to cut off, so several small calls are the
// reliable way to send bytes through MCP.
func (s *Server) mcpUploadChunk(ctx context.Context, p *apiPrincipal, uploadID, fileName, rawData string, offset, totalSize int) (any, error) {
	if rawData == "" {
		return nil, fmt.Errorf("send data for every chunk")
	}
	data, mimeType, err := decodeBase64Payload(rawData)
	if err != nil {
		return nil, err
	}
	if uploadID == "" {
		if offset != 0 {
			return nil, fmt.Errorf("the first chunk must start at offset 0")
		}
		uploadID = newID()
	}
	if !validUploadID(uploadID) {
		return nil, fmt.Errorf("upload_id is invalid")
	}
	dir := filepath.Join(s.cfg.MediaDir, "chunks")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	chunkPath := filepath.Join(dir, "mcp-"+uploadID)
	var current int64
	if info, err := os.Stat(chunkPath); err == nil {
		current = info.Size()
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	if offset == 0 && current > 0 {
		// Repeating the first chunk restarts the transfer, which is what a
		// client does after an interrupted upload.
		if err := os.Remove(chunkPath); err != nil {
			return nil, err
		}
		current = 0
	}
	if int64(offset) != current {
		return nil, fmt.Errorf("expected offset %d for this upload, got %d", current, offset)
	}
	if current+int64(len(data)) > int64(totalSize) {
		_ = os.Remove(chunkPath)
		return nil, fmt.Errorf("this chunk makes the upload larger than total_size %d", totalSize)
	}
	f, err := os.OpenFile(chunkPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}
	_, writeErr := f.Write(data)
	closeErr := f.Close()
	if writeErr == nil {
		writeErr = closeErr
	}
	if writeErr != nil {
		return nil, writeErr
	}
	size := current + int64(len(data))
	if size < int64(totalSize) {
		return map[string]any{
			"upload_id": uploadID, "file_name": fileName,
			"received": size, "total_size": totalSize, "next_offset": size, "done": false,
		}, nil
	}
	m, err := s.storeMediaFile(ctx, p.Workspace.ID, chunkPath, fileName, mimeType)
	if err != nil {
		_ = os.Remove(chunkPath)
		return nil, err
	}
	out := s.mediaJSON(m)
	out["done"] = true
	return out, nil
}

func validUploadID(id string) bool {
	if id == "" || len(id) > 64 {
		return false
	}
	for _, r := range id {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
		default:
			return false
		}
	}
	return true
}

func argString(args map[string]any, key string) string {
	if args == nil {
		return ""
	}
	switch v := args[key].(type) {
	case string:
		return v
	case json.Number:
		return v.String()
	case float64:
		return strconvFormatFloat(v)
	default:
		return ""
	}
}

func strconvFormatFloat(v float64) string {
	if v == float64(int64(v)) {
		return fmt.Sprintf("%d", int64(v))
	}
	return fmt.Sprintf("%g", v)
}

func argInt(args map[string]any, key string) int {
	switch v := args[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case json.Number:
		n, _ := v.Int64()
		return int(n)
	case string:
		var n int
		_, _ = fmt.Sscanf(v, "%d", &n)
		return n
	default:
		return 0
	}
}

func argStrings(args map[string]any, key string) []string {
	raw, ok := args[key]
	if !ok {
		return nil
	}
	list, ok := raw.([]any)
	if !ok {
		if single, ok := raw.(string); ok && single != "" {
			return []string{single}
		}
		return nil
	}
	out := make([]string, 0, len(list))
	for _, item := range list {
		if s, ok := item.(string); ok && s != "" {
			out = append(out, s)
		}
	}
	return out
}

func argObjects(args map[string]any, key string) []any {
	list, _ := args[key].([]any)
	return list
}

func argMap(args map[string]any, key string) map[string]any {
	out, _ := args[key].(map[string]any)
	return out
}
