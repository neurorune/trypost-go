package mcp

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/neurorune/trypost-go/internal/domain"
	"github.com/neurorune/trypost-go/internal/media"
	"github.com/neurorune/trypost-go/internal/oauth"
	"github.com/neurorune/trypost-go/internal/service"
	"github.com/neurorune/trypost-go/internal/store/memory"
)

func newServer(t *testing.T) (*Server, string) {
	t.Helper()
	st := memory.New()
	ws, err := st.EnsureWorkspace(context.Background(), "MCP")
	if err != nil {
		t.Fatal(err)
	}
	ch := &domain.Channel{
		ID: "11111111-1111-4111-8111-111111111111", WorkspaceID: ws.ID,
		Platform: domain.PlatformMastodon, PlatformUserID: "m1", Username: "mcp",
		AccessToken: "token", Status: domain.ChannelConnected,
	}
	if err := st.CreateChannel(context.Background(), ch); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	mediaSvc, err := media.New(st, t.TempDir(), "https://example.test", 8<<20)
	if err != nil {
		t.Fatal(err)
	}
	channels := service.NewChannels(st)
	oauthManager := oauth.NewManager(nil, "https://example.test", []byte("0123456789abcdef0123456789abcdef"))
	oauthSvc := service.NewOAuth(oauthManager, channels, st)
	srv := New(st, service.NewPosts(st, 3, time.Now), channels, ws.ID, log, "test").WithMedia(mediaSvc).WithOAuth(oauthSvc)
	return srv, ch.ID
}

func call(t *testing.T, srv *Server, payload string) map[string]any {
	t.Helper()
	raw := srv.Handle(context.Background(), []byte(payload))
	if raw == nil {
		t.Fatal("expected a response")
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("invalid response JSON: %v (%s)", err, raw)
	}
	return out
}

func TestInitializeAndListTools(t *testing.T) {
	t.Parallel()
	srv, _ := newServer(t)
	resp := call(t, srv, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`)
	result, _ := resp["result"].(map[string]any)
	if result["protocolVersion"] == "" {
		t.Fatalf("missing protocol version: %+v", resp)
	}

	resp = call(t, srv, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	result, _ = resp["result"].(map[string]any)
	tools, _ := result["tools"].([]any)
	if len(tools) < 8 {
		t.Fatalf("expected the core tool set, got %d", len(tools))
	}
	names := map[string]bool{}
	for _, raw := range tools {
		tool, _ := raw.(map[string]any)
		names[tool["name"].(string)] = true
	}
	for _, want := range []string{"list_channels", "create_post", "create_posts", "publish_post", "update_post", "delete_post", "get_workspace"} {
		if !names[want] {
			t.Fatalf("missing tool %q", want)
		}
	}
}

func TestToolCallCreatesAndReadsPost(t *testing.T) {
	t.Parallel()
	srv, chID := newServer(t)
	args, _ := json.Marshal(map[string]any{
		"name": "create_post",
		"arguments": map[string]any{
			"channel_id": chID, "content": "from an agent", "mode": "draft",
		},
	})
	payload, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 3, "method": "tools/call", "params": json.RawMessage(args)})
	resp := call(t, srv, string(payload))
	result, _ := resp["result"].(map[string]any)
	if isErr, _ := result["isError"].(bool); isErr {
		t.Fatalf("tool failed: %+v", result)
	}
	structured, _ := result["structuredContent"].(map[string]any)
	postID, _ := structured["id"].(string)
	if postID == "" || structured["content"] != "from an agent" {
		t.Fatalf("unexpected tool result: %+v", structured)
	}

	getArgs, _ := json.Marshal(map[string]any{"name": "get_post", "arguments": map[string]any{"id": postID}})
	getPayload, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 4, "method": "tools/call", "params": json.RawMessage(getArgs)})
	resp = call(t, srv, string(getPayload))
	result, _ = resp["result"].(map[string]any)
	structured, _ = result["structuredContent"].(map[string]any)
	if structured["id"] != postID {
		t.Fatalf("get_post returned the wrong post: %+v", structured)
	}
}

func TestToolErrorsAreReported(t *testing.T) {
	t.Parallel()
	srv, _ := newServer(t)
	resp := call(t, srv, `{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"get_post","arguments":{"id":"missing"}}}`)
	result, _ := resp["result"].(map[string]any)
	if isErr, _ := result["isError"].(bool); !isErr {
		t.Fatalf("expected an error result: %+v", resp)
	}

	resp = call(t, srv, `{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"nope"}}`)
	result, _ = resp["result"].(map[string]any)
	if isErr, _ := result["isError"].(bool); !isErr {
		t.Fatalf("unknown tool must be an error result: %+v", resp)
	}
}

func TestNotificationsGetNoResponse(t *testing.T) {
	t.Parallel()
	srv, _ := newServer(t)
	if raw := srv.Handle(context.Background(), []byte(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)); raw != nil {
		t.Fatalf("notification should not be answered, got %s", raw)
	}
	raw := srv.Handle(context.Background(), []byte(`not json`))
	if raw == nil {
		t.Fatal("parse errors must be reported")
	}
	var out map[string]any
	_ = json.Unmarshal(raw, &out)
	errObj, _ := out["error"].(map[string]any)
	if errObj["code"].(float64) != -32700 {
		t.Fatalf("want parse error, got %s", raw)
	}
}

func TestListChannelsTool(t *testing.T) {
	t.Parallel()
	srv, _ := newServer(t)
	resp := call(t, srv, `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"list_channels"}}`)
	result, _ := resp["result"].(map[string]any)
	structured, _ := result["structuredContent"].(map[string]any)
	channels, _ := structured["channels"].([]any)
	if len(channels) != 1 {
		t.Fatalf("want one channel, got %+v", structured)
	}
	ch, _ := channels[0].(map[string]any)
	if ch["username"] != "mcp" || ch["platform"] != "mastodon" {
		t.Fatalf("unexpected channel: %+v", ch)
	}
	if _, leaks := ch["access_token"]; leaks {
		t.Fatal("channel tool leaked a token")
	}
}
