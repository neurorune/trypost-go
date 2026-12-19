package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A 1x1 transparent PNG, enough for MIME sniffing and image.DecodeConfig.
const tinyPNG = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=="

func findMCPTool(t *testing.T, s *Server, name string) mcpToolDef {
	t.Helper()
	for _, tool := range s.mcpTools() {
		if tool.Name == name {
			return tool
		}
	}
	t.Fatalf("tool %q is not registered", name)
	return mcpToolDef{}
}

func TestUploadMediaToolStoresBase64Data(t *testing.T) {
	s := testServer(t)
	tool := findMCPTool(t, s, "upload-media")
	principal := &apiPrincipal{Workspace: &Workspace{ID: "ws1"}}

	out, err := tool.handler(context.Background(), principal, map[string]any{
		"data":      "data:image/png;base64," + tinyPNG,
		"file_name": "generated.png",
	})
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	media, ok := out.(map[string]any)
	if !ok {
		t.Fatalf("out = %T", out)
	}
	path, _ := media["path"].(string)
	if path == "" || media["type"] != "image" || media["mime_type"] != "image/png" {
		t.Fatalf("media = %v", media)
	}
	if media["url"] != "/storage/"+path {
		t.Fatalf("url = %v", media["url"])
	}
	data, err := os.ReadFile(filepath.Join(s.cfg.MediaDir, path))
	if err != nil {
		t.Fatalf("stored file: %v", err)
	}
	if base64.StdEncoding.EncodeToString(data) != tinyPNG {
		t.Fatal("stored bytes differ from the uploaded image")
	}
}

func TestUploadMediaToolDownloadsURL(t *testing.T) {
	valid, err := base64.StdEncoding.DecodeString(tinyPNG)
	if err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(valid)
	}))
	defer srv.Close()

	s := testServer(t)
	tool := findMCPTool(t, s, "upload-media")
	out, err := tool.handler(context.Background(), &apiPrincipal{Workspace: &Workspace{ID: "ws1"}}, map[string]any{
		"url": srv.URL + "/images/generated.png",
	})
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	media := out.(map[string]any)
	if media["original_filename"] != "generated.png" {
		t.Fatalf("file name = %v", media["original_filename"])
	}
	path, _ := media["path"].(string)
	data, err := os.ReadFile(filepath.Join(s.cfg.MediaDir, path))
	if err != nil {
		t.Fatalf("stored file: %v", err)
	}
	if !bytes.Equal(data, valid) {
		t.Fatalf("stored bytes differ from the downloaded image")
	}
}

func TestUploadMediaToolRejectsTruncatedImage(t *testing.T) {
	s := testServer(t)
	tool := findMCPTool(t, s, "upload-media")

	// Drop the last base64 group. The payload still decodes to a valid base64
	// stream and keeps the PNG header, which is exactly the corruption that
	// used to reach a post and publish as a broken image.
	truncated := strings.TrimRight(tinyPNG, "=")
	if len(truncated) > 8 {
		truncated = truncated[:len(truncated)-8]
	}
	_, err := tool.handler(context.Background(), &apiPrincipal{Workspace: &Workspace{ID: "ws1"}}, map[string]any{
		"data":      "data:image/png;base64," + truncated,
		"file_name": "broken.png",
	})
	if err == nil {
		t.Fatal("expected a truncated image to be rejected")
	}
	if !strings.Contains(err.Error(), "corrupt") {
		t.Fatalf("error = %v", err)
	}
	entries, _ := os.ReadDir(filepath.Join(s.cfg.MediaDir, "medias"))
	if len(entries) != 0 {
		t.Fatalf("a rejected image must not be stored: %v", entries)
	}
}

func TestUploadMediaToolUsesRealTypeNotFileName(t *testing.T) {
	s := testServer(t)
	tool := findMCPTool(t, s, "upload-media")

	out, err := tool.handler(context.Background(), &apiPrincipal{Workspace: &Workspace{ID: "ws1"}}, map[string]any{
		"data":      "data:image/jpeg;base64," + tinyPNG,
		"file_name": "actually-a-png.jpg",
	})
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	media := out.(map[string]any)
	if media["mime_type"] != "image/png" {
		t.Fatalf("mime = %v, want the sniffed image/png", media["mime_type"])
	}
	if path, _ := media["path"].(string); !strings.HasSuffix(path, ".png") {
		t.Fatalf("path = %v, want a .png extension", media["path"])
	}
}

func TestValidateMediaBytesRejectsUnsupportedVideo(t *testing.T) {
	if err := validateMediaBytes("video/mp4", []byte("not really an mp4")); err == nil {
		t.Fatal("expected garbage video bytes to be rejected")
	}
	mp4 := append([]byte{0, 0, 0, 0x18}, []byte("ftypisom")...)
	if err := validateMediaBytes("video/mp4", mp4); err != nil {
		t.Fatalf("valid mp4 header rejected: %v", err)
	}
}

func TestUploadMediaToolChunked(t *testing.T) {
	s := testServer(t)
	tool := findMCPTool(t, s, "upload-media")
	whole, err := base64.StdEncoding.DecodeString(tinyPNG)
	if err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	step := (len(whole) + 2) / 3
	principal := &apiPrincipal{Workspace: &Workspace{ID: "ws1"}}

	var uploadID string
	var final map[string]any
	for offset := 0; offset < len(whole); {
		end := offset + step
		if end > len(whole) {
			end = len(whole)
		}
		args := map[string]any{
			"data":       base64.StdEncoding.EncodeToString(whole[offset:end]),
			"file_name":  "chunked.png",
			"total_size": len(whole),
			"offset":     offset,
		}
		if uploadID != "" {
			args["upload_id"] = uploadID
		}
		out, err := tool.handler(context.Background(), principal, args)
		if err != nil {
			t.Fatalf("chunk at %d: %v", offset, err)
		}
		got := out.(map[string]any)
		if done, _ := got["done"].(bool); done {
			final = got
			break
		}
		uploadID = got["upload_id"].(string)
		next := int(asInt(got["next_offset"]))
		if next != end {
			t.Fatalf("next_offset = %d, want %d", next, end)
		}
		offset = next
	}
	if final == nil {
		t.Fatal("chunked upload never completed")
	}
	path := final["path"].(string)
	stored, err := os.ReadFile(filepath.Join(s.cfg.MediaDir, path))
	if err != nil {
		t.Fatalf("stored file: %v", err)
	}
	if !bytes.Equal(stored, whole) {
		t.Fatal("assembled bytes differ from the original image")
	}
	if entries, _ := os.ReadDir(filepath.Join(s.cfg.MediaDir, "chunks")); len(entries) != 0 {
		t.Fatalf("chunk files were left behind: %v", entries)
	}
}

func TestUploadMediaToolChunkOffsetMismatch(t *testing.T) {
	s := testServer(t)
	tool := findMCPTool(t, s, "upload-media")
	_, err := tool.handler(context.Background(), &apiPrincipal{Workspace: &Workspace{ID: "ws1"}}, map[string]any{
		"data":       tinyPNG,
		"file_name":  "chunked.png",
		"total_size": 200,
		"offset":     50,
	})
	if err == nil || !strings.Contains(err.Error(), "offset") {
		t.Fatalf("error = %v, want an offset mismatch", err)
	}
}

// asInt normalizes the numeric types the tool returns in tests.
func asInt(v any) int64 {
	switch n := v.(type) {
	case int:
		return int64(n)
	case int64:
		return n
	case float64:
		return int64(n)
	}
	return -1
}

func TestListMediaToolReturnsRecentUploads(t *testing.T) {
	s := testServer(t)
	ctx := context.Background()
	for _, row := range []struct{ id, name, created string }{
		{"m1", "first.png", "2026-12-01T10:00:00Z"},
		{"m2", "second.png", "2026-12-02T10:00:00Z"},
	} {
		if _, err := s.db.Exec(ctx,
			`INSERT INTO medias (id, workspace_id, collection, type, path, original_filename, mime_type, size, order_index, meta, upload_token, created_at, updated_at)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			row.id, "ws1", "uploads", "image", "medias/"+row.id+".png", row.name, "image/png", 100, 0, "{}", row.id, row.created, row.created); err != nil {
			t.Fatalf("insert media: %v", err)
		}
	}
	if _, err := s.db.Exec(ctx,
		`INSERT INTO medias (id, workspace_id, collection, type, path, original_filename, mime_type, size, order_index, meta, upload_token, created_at, updated_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		"other", "ws2", "uploads", "image", "medias/other.png", "other.png", "image/png", 100, 0, "{}", "o", "2026-12-03T10:00:00Z", "2026-12-03T10:00:00Z"); err != nil {
		t.Fatalf("insert other media: %v", err)
	}

	tool := findMCPTool(t, s, "list-media")
	out, err := tool.handler(ctx, &apiPrincipal{Workspace: &Workspace{ID: "ws1"}}, map[string]any{})
	if err != nil {
		t.Fatalf("list media: %v", err)
	}
	list := out.(map[string]any)["data"].([]any)
	if len(list) != 2 {
		t.Fatalf("items = %d, want 2", len(list))
	}
	first := list[0].(map[string]any)
	if first["original_filename"] != "second.png" || first["path"] != "medias/m2.png" {
		t.Fatalf("newest first is wrong: %v", first)
	}
	if first["url"] != "/storage/medias/m2.png" {
		t.Fatalf("url = %v", first["url"])
	}

	limited, err := tool.handler(ctx, &apiPrincipal{Workspace: &Workspace{ID: "ws1"}}, map[string]any{"limit": 1})
	if err != nil {
		t.Fatalf("list media limit: %v", err)
	}
	if got := len(limited.(map[string]any)["data"].([]any)); got != 1 {
		t.Fatalf("limited items = %d, want 1", got)
	}
}

func TestUploadMediaToolRejectsMissingSource(t *testing.T) {
	s := testServer(t)
	tool := findMCPTool(t, s, "upload-media")
	if _, err := tool.handler(context.Background(), &apiPrincipal{Workspace: &Workspace{ID: "ws1"}}, map[string]any{}); err == nil {
		t.Fatal("expected an error when neither url nor data is sent")
	}
}
