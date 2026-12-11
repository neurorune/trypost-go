package mcp

import (
	"encoding/json"
	"testing"
)

// 1x1 transparent PNG.
const tinyPNGBase64 = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg=="

func TestChannelTools(t *testing.T) {
	t.Parallel()
	srv, _ := newServer(t)
	args, _ := json.Marshal(map[string]any{
		"name": "create_channel",
		"arguments": map[string]any{
			"platform": "telegram", "platform_user_id": "-100123",
			"username": "channel", "access_token": "bot-token",
			"meta": map[string]any{"chat_id": "-100123"},
		},
	})
	payload, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": json.RawMessage(args)})
	resp := call(t, srv, string(payload))
	result, _ := resp["result"].(map[string]any)
	if isErr, _ := result["isError"].(bool); isErr {
		t.Fatalf("create_channel failed: %+v", result)
	}
	structured, _ := result["structuredContent"].(map[string]any)
	if structured["platform"] != "telegram" {
		t.Fatalf("unexpected channel: %+v", structured)
	}

	args, _ = json.Marshal(map[string]any{
		"name":      "delete_channel",
		"arguments": map[string]any{"id": structured["id"]},
	})
	payload, _ = json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/call", "params": json.RawMessage(args)})
	resp = call(t, srv, string(payload))
	result, _ = resp["result"].(map[string]any)
	if isErr, _ := result["isError"].(bool); isErr {
		t.Fatalf("delete_channel failed: %+v", result)
	}
}

func TestMediaTools(t *testing.T) {
	t.Parallel()
	srv, _ := newServer(t)

	args, _ := json.Marshal(map[string]any{
		"name": "upload_media",
		"arguments": map[string]any{
			"filename": "pixel.png", "alt": "a pixel", "content": tinyPNGBase64,
		},
	})
	payload, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": json.RawMessage(args)})
	resp := call(t, srv, string(payload))
	result, _ := resp["result"].(map[string]any)
	if isErr, _ := result["isError"].(bool); isErr {
		t.Fatalf("upload_media failed: %+v", result)
	}
	asset, _ := result["structuredContent"].(map[string]any)
	if asset["mime_type"] != "image/png" || asset["id"] == "" {
		t.Fatalf("unexpected asset: %+v", asset)
	}

	args, _ = json.Marshal(map[string]any{"name": "list_media", "arguments": map[string]any{}})
	payload, _ = json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/call", "params": json.RawMessage(args)})
	resp = call(t, srv, string(payload))
	result, _ = resp["result"].(map[string]any)
	structured, _ := result["structuredContent"].(map[string]any)
	media, _ := structured["media"].([]any)
	if len(media) != 1 {
		t.Fatalf("want one media asset, got %+v", structured)
	}

	args, _ = json.Marshal(map[string]any{"name": "delete_media", "arguments": map[string]any{"id": asset["id"]}})
	payload, _ = json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 3, "method": "tools/call", "params": json.RawMessage(args)})
	resp = call(t, srv, string(payload))
	result, _ = resp["result"].(map[string]any)
	if isErr, _ := result["isError"].(bool); isErr {
		t.Fatalf("delete_media failed: %+v", result)
	}
}

func TestOAuthTools(t *testing.T) {
	t.Parallel()
	srv, _ := newServer(t)
	resp := call(t, srv, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"list_connect_providers"}}`)
	result, _ := resp["result"].(map[string]any)
	if isErr, _ := result["isError"].(bool); isErr {
		t.Fatalf("list_connect_providers failed: %+v", result)
	}
	structured, _ := result["structuredContent"].(map[string]any)
	providers, _ := structured["providers"].([]any)
	if len(providers) < 10 {
		t.Fatalf("want every platform, got %d", len(providers))
	}
	var telegram map[string]any
	for _, raw := range providers {
		p, _ := raw.(map[string]any)
		if p["platform"] == "telegram" {
			telegram = p
		}
	}
	if telegram == nil || telegram["manual"] != true {
		t.Fatalf("telegram should be manual: %+v", structured)
	}

	// X has no client credentials in tests, so the URL builder fails cleanly.
	args, _ := json.Marshal(map[string]any{
		"name": "get_connect_url", "arguments": map[string]any{"platform": "x"},
	})
	payload, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/call", "params": json.RawMessage(args)})
	resp = call(t, srv, string(payload))
	result, _ = resp["result"].(map[string]any)
	if isErr, _ := result["isError"].(bool); !isErr {
		t.Fatalf("unconfigured provider should error: %+v", result)
	}
}

func TestMediaToolRejectsBadBase64(t *testing.T) {
	t.Parallel()
	srv, _ := newServer(t)
	args, _ := json.Marshal(map[string]any{
		"name": "upload_media",
		"arguments": map[string]any{
			"filename": "pixel.png", "content": "not base64!!!",
		},
	})
	payload, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": json.RawMessage(args)})
	resp := call(t, srv, string(payload))
	result, _ := resp["result"].(map[string]any)
	if isErr, _ := result["isError"].(bool); !isErr {
		t.Fatalf("bad base64 must be an error result: %+v", result)
	}
}
