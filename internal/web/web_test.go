package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServesIndexAndFallsBack(t *testing.T) {
	t.Parallel()
	handler := Handler()
	for _, path := range []string{"/", "/calendar", "/posts/123"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d", path, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "<!doctype html") && !strings.Contains(rec.Body.String(), "<!DOCTYPE html") {
			t.Fatalf("%s did not serve the app shell: %.80s", path, rec.Body.String())
		}
		if rec.Header().Get("Content-Security-Policy") == "" {
			t.Fatalf("%s: missing CSP", path)
		}
	}
}

func TestRejectsWrites(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader("x")))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("want 405, got %d", rec.Code)
	}
}

func TestMissingAssetIs404(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/assets/nope.js", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", rec.Code)
	}
}

func TestServesAssets(t *testing.T) {
	t.Parallel()
	handler := Handler()
	for _, asset := range []struct {
		path        string
		contentType string
		needle      string
	}{
		{"/assets/app.js", "javascript", "trypost"},
		{"/assets/styles.css", "text/css", "--"},
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, asset.path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d", asset.path, rec.Code)
		}
		if got := rec.Header().Get("Content-Type"); !strings.Contains(got, asset.contentType) {
			t.Fatalf("%s: content type %q", asset.path, got)
		}
		if !strings.Contains(rec.Body.String(), asset.needle) {
			t.Fatalf("%s: body does not look like the expected asset", asset.path)
		}
		if rec.Header().Get("Cache-Control") == "" {
			t.Fatalf("%s: missing cache header", asset.path)
		}
	}
}
