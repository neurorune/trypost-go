package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func apiTestServer(t *testing.T) (*Server, string) {
	t.Helper()
	s := mastodonTestServer(t)
	token := "tp_test_token"
	_, err := s.db.Exec(context.Background(),
		`INSERT INTO api_tokens (id, workspace_id, user_id, name, token_hash, abilities, created_at, updated_at)
		 VALUES (?,?,?,?,?,?,?,?)`,
		"tok-1", "ws-1", "user-1", "Test key", hashToken(token), `["*"]`, nowISO(), nowISO())
	if err != nil {
		t.Fatalf("insert token: %v", err)
	}
	return s, token
}

func doAPI(t *testing.T, s *Server, method, path, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	s.routes().ServeHTTP(w, req)
	return w
}

func TestAPIRequiresBearerToken(t *testing.T) {
	s, _ := apiTestServer(t)

	w := doAPI(t, s, http.MethodGet, "/api/v1/workspace", "", "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	if got := w.Header().Get("WWW-Authenticate"); !strings.Contains(got, "Bearer") {
		t.Fatalf("WWW-Authenticate = %q", got)
	}
}

func TestAPIWorkspaceWithBearerToken(t *testing.T) {
	s, token := apiTestServer(t)

	w := doAPI(t, s, http.MethodGet, "/api/v1/workspace", token, "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	var body struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Data["id"] != "ws-1" {
		t.Fatalf("workspace = %#v", body.Data["id"])
	}
}

func TestAPIIdeasCRUD(t *testing.T) {
	s, token := apiTestServer(t)

	w := doAPI(t, s, http.MethodPost, "/api/v1/ideas", token, `{"title":"Launch","body":"Write it"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", w.Code, w.Body.String())
	}
	var created struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create: %v", err)
	}
	id, _ := created.Data["id"].(string)
	if id == "" {
		t.Fatalf("missing idea id: %s", w.Body.String())
	}

	w = doAPI(t, s, http.MethodGet, "/api/v1/ideas", token, "")
	if w.Code != http.StatusOK {
		t.Fatalf("list status = %d, body = %s", w.Code, w.Body.String())
	}
	var list struct {
		Data []any `json:"data"`
		Meta struct {
			Total int `json:"total"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if list.Meta.Total != 1 || len(list.Data) != 1 {
		t.Fatalf("list = %s", w.Body.String())
	}

	w = doAPI(t, s, http.MethodPut, "/api/v1/ideas/"+id, token, `{"title":"Launch v2"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("update status = %d, body = %s", w.Code, w.Body.String())
	}

	w = doAPI(t, s, http.MethodDelete, "/api/v1/ideas/"+id, token, "")
	if w.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, body = %s", w.Code, w.Body.String())
	}
}

func doMCP(t *testing.T, s *Server, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/mcp/trypost", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	s.routes().ServeHTTP(w, req)
	return w
}

func TestMCPDiscoveryAndToolCall(t *testing.T) {
	s, token := apiTestServer(t)

	w := doMCP(t, s, "", `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous initialize status = %d, body = %s", w.Code, w.Body.String())
	}
	if got := w.Header().Get("WWW-Authenticate"); !strings.Contains(got, "resource_metadata") {
		t.Fatalf("WWW-Authenticate = %q", got)
	}

	w = doMCP(t, s, token, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`)
	if w.Code != http.StatusOK {
		t.Fatalf("initialize status = %d, body = %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"serverInfo"`) {
		t.Fatalf("initialize body = %s", w.Body.String())
	}

	w = doMCP(t, s, token, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("tools/list status = %d, body = %s", w.Code, w.Body.String())
	}
	var listed struct {
		Result struct {
			Tools []struct {
				Name string `json:"name"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &listed); err != nil {
		t.Fatalf("decode tools: %v", err)
	}
	if len(listed.Result.Tools) < 20 {
		t.Fatalf("tool count = %d", len(listed.Result.Tools))
	}
	names := map[string]bool{}
	for _, tool := range listed.Result.Tools {
		names[tool.Name] = true
	}
	for _, want := range []string{"get-workspace", "create-post", "list-social-accounts", "list-content-types"} {
		if !names[want] {
			t.Fatalf("missing tool %q", want)
		}
	}

	w = doMCP(t, s, "", `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"get-workspace","arguments":{}}}`)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous call status = %d, body = %s", w.Code, w.Body.String())
	}

	w = doMCP(t, s, token, `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"get-workspace","arguments":{}}}`)
	if w.Code != http.StatusOK {
		t.Fatalf("call status = %d, body = %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"isError":false`) || !strings.Contains(w.Body.String(), `"ws-1"`) {
		t.Fatalf("call body = %s", w.Body.String())
	}
}

func TestMCPCreatePost(t *testing.T) {
	s, token := apiTestServer(t)
	ctx := context.Background()
	if _, err := s.db.Exec(ctx,
		`INSERT INTO social_accounts (id, workspace_id, platform, platform_user_id, username, access_token, status)
		 VALUES (?,?,?,?,?,?,?)`,
		"chan-1", "ws-1", "bluesky", "did:plc:test", "tester.bsky.social", "token", "connected"); err != nil {
		t.Fatalf("insert channel: %v", err)
	}

	body := `{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"create-post","arguments":{"social_account_id":"chan-1","content":"Hello from MCP"}}}`
	w := doMCP(t, s, token, body)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Hello from MCP") || !strings.Contains(w.Body.String(), `"isError":false`) {
		t.Fatalf("body = %s", w.Body.String())
	}

	var content string
	if err := s.db.QueryRow(ctx, `SELECT content FROM posts WHERE workspace_id = ?`, "ws-1").Scan(&content); err != nil {
		t.Fatalf("post row: %v", err)
	}
	if content != "Hello from MCP" {
		t.Fatalf("content = %q", content)
	}
}
