// Package mcp implements the Model Context Protocol server over stdio and
// streamable HTTP. Agents get the same rules as the REST API because both
// call the service layer.
package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/neurorune/trypost-go/internal/media"
	"github.com/neurorune/trypost-go/internal/service"
	"github.com/neurorune/trypost-go/internal/store"
)

const protocolVersion = "2025-06-18"

// Server is the MCP endpoint for one workspace.
type Server struct {
	store       store.Store
	posts       *service.Posts
	channels    *service.Channels
	media       *media.Service
	oauth       *service.OAuth
	workspaceID string
	log         *slog.Logger
	version     string
	tools       []tool
}

// New builds an MCP server bound to a workspace.
func New(st store.Store, posts *service.Posts, channels *service.Channels, workspaceID string, log *slog.Logger, version string) *Server {
	s := &Server{
		store: st, posts: posts, channels: channels, workspaceID: workspaceID,
		log: log, version: version,
	}
	s.tools = s.defineTools()
	return s
}

// WithMedia enables media library tools.
func (s *Server) WithMedia(m *media.Service) *Server {
	s.media = m
	s.tools = s.defineTools()
	return s
}

// WithOAuth enables connect-provider tools.
func (s *Server) WithOAuth(o *service.OAuth) *Server {
	s.oauth = o
	s.tools = s.defineTools()
	return s
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

// Handle processes one JSON-RPC message and returns the response. A nil
// response means the message was a notification and must not be answered.
func (s *Server) Handle(ctx context.Context, raw []byte) []byte {
	var req rpcRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		return marshal(rpcResponse{JSONRPC: "2.0", Error: &rpcError{Code: -32700, Message: "parse error"}})
	}
	isNotification := len(req.ID) == 0 || string(req.ID) == "null"
	resp := rpcResponse{JSONRPC: "2.0", ID: req.ID}
	switch req.Method {
	case "initialize":
		resp.Result = map[string]any{
			"protocolVersion": protocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo":      map[string]any{"name": "trypost", "version": s.version},
			"instructions":    "TryPost social media scheduler. Use list_channels, then create_post with a channel_id. Use publish_post to send immediately.",
		}
	case "notifications/initialized", "initialized":
		return nil
	case "ping":
		resp.Result = map[string]any{}
	case "tools/list":
		resp.Result = map[string]any{"tools": s.toolDescriptors()}
	case "tools/call":
		result, err := s.callTool(ctx, req.Params)
		if err != nil {
			resp.Result = toolResult{IsError: true, Content: []toolContent{{Type: "text", Text: err.Error()}}}
		} else {
			resp.Result = result
		}
	default:
		if isNotification {
			return nil
		}
		resp.Error = &rpcError{Code: -32601, Message: "method not found: " + req.Method}
	}
	if isNotification {
		return nil
	}
	return marshal(resp)
}

func (s *Server) callTool(ctx context.Context, raw json.RawMessage) (toolResult, error) {
	var params struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(raw, &params); err != nil {
		return toolResult{}, fmt.Errorf("invalid tool parameters: %w", err)
	}
	for _, t := range s.tools {
		if t.name != params.Name {
			continue
		}
		value, err := t.run(ctx, s, params.Arguments)
		if err != nil {
			return toolResult{}, err
		}
		encoded, _ := json.MarshalIndent(value, "", "  ")
		return toolResult{
			Content:           []toolContent{{Type: "text", Text: string(encoded)}},
			StructuredContent: value,
		}, nil
	}
	return toolResult{}, fmt.Errorf("unknown tool %q", params.Name)
}

func marshal(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

// ServeStdio reads newline-delimited JSON-RPC (and LSP-style Content-Length
// frames for clients that use them) until the input closes.
func (s *Server) ServeStdio(ctx context.Context, in io.Reader, out io.Writer) error {
	reader := bufio.NewReaderSize(in, 64<<10)
	for {
		message, err := readMessage(reader)
		if errorsIsEOF(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if len(bytes.TrimSpace(message)) == 0 {
			continue
		}
		response := s.Handle(ctx, message)
		if response != nil {
			if _, err := out.Write(append(response, '\n')); err != nil {
				return err
			}
		}
	}
}

func readMessage(reader *bufio.Reader) ([]byte, error) {
	line, err := reader.ReadString('\n')
	if err != nil && len(line) == 0 {
		return nil, err
	}
	line = strings.TrimRight(line, "\r\n")
	if strings.HasPrefix(strings.ToLower(line), "content-length:") {
		n, _ := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(strings.ToLower(line), "content-length:")))
		// Consume the rest of the headers.
		for {
			header, err := reader.ReadString('\n')
			if err != nil {
				return nil, err
			}
			if strings.TrimSpace(header) == "" {
				break
			}
		}
		body := make([]byte, n)
		if _, err := io.ReadFull(reader, body); err != nil {
			return nil, err
		}
		return body, nil
	}
	return []byte(line), nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "use POST", http.StatusMethodNotAllowed)
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
	if err != nil {
		http.Error(w, "cannot read body", http.StatusBadRequest)
		return
	}
	response := s.Handle(r.Context(), raw)
	if response == nil {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(response)
}

func errorsIsEOF(err error) bool {
	return err == io.EOF || err == io.ErrUnexpectedEOF
}
