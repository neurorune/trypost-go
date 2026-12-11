package api

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"testing"
)

func tinyPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for x := 0; x < 4; x++ {
		for y := 0; y < 4; y++ {
			img.Set(x, y, color.RGBA{R: 10, G: 20, B: 30, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func (h *harness) upload(t *testing.T, token, filename, alt string, raw []byte) (*http.Response, map[string]any) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(raw); err != nil {
		t.Fatal(err)
	}
	if err := writer.WriteField("alt", alt); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, h.server.URL+"/api/v1/media", &body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := h.server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	decoded := map[string]any{}
	respBody, _ := io.ReadAll(resp.Body)
	if len(respBody) > 0 {
		_ = json.Unmarshal(respBody, &decoded)
	}
	return resp, decoded
}

func TestMediaLifecycle(t *testing.T) {
	t.Parallel()
	h := newHarness(t)

	resp, body := h.upload(t, h.token, "dot.png", "a dot", tinyPNG(t))
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("upload status %d: %+v", resp.StatusCode, body)
	}
	asset, _ := body["data"].(map[string]any)
	id, _ := asset["id"].(string)
	url, _ := asset["url"].(string)
	if id == "" || url == "" {
		t.Fatalf("unexpected asset: %+v", asset)
	}
	if asset["mime_type"] != "image/png" || asset["alt"] != "a dot" {
		t.Fatalf("wrong metadata: %+v", asset)
	}

	// Public file endpoint has no auth by design.
	publicResp, err := http.Get(h.server.URL + url)
	if err != nil {
		t.Fatal(err)
	}
	defer publicResp.Body.Close()
	served, _ := io.ReadAll(publicResp.Body)
	if publicResp.StatusCode != http.StatusOK || !bytes.Equal(served, tinyPNG(t)) {
		t.Fatalf("public media did not round-trip: status %d", publicResp.StatusCode)
	}
	if publicResp.Header.Get("Content-Type") != "image/png" {
		t.Fatalf("wrong content type: %s", publicResp.Header.Get("Content-Type"))
	}

	resp, body = h.do(t, http.MethodGet, "/api/v1/media", h.token, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list status %d", resp.StatusCode)
	}
	list, _ := body["data"].([]any)
	if len(list) != 1 {
		t.Fatalf("want one asset, got %+v", body)
	}
	meta, _ := body["meta"].(map[string]any)
	if meta["total"] != float64(1) {
		t.Fatalf("wrong total: %+v", meta)
	}

	resp, _ = h.do(t, http.MethodDelete, "/api/v1/media/"+id, h.token, nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status %d", resp.StatusCode)
	}
	resp, body = h.do(t, http.MethodGet, "/api/v1/media", h.token, nil)
	list, _ = body["data"].([]any)
	if resp.StatusCode != http.StatusOK || len(list) != 0 {
		t.Fatalf("asset still listed: %+v", body)
	}
}

func TestMediaRequiresAuth(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	resp, _ := h.upload(t, "", "dot.png", "", tinyPNG(t))
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", resp.StatusCode)
	}
}

func TestMediaRejectsBadType(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	resp, body := h.upload(t, h.token, "run.sh", "", []byte("#!/bin/sh\nexit 0\n"))
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("want 422, got %d: %+v", resp.StatusCode, body)
	}
}
