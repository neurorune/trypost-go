package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestApplyMethodOverride(t *testing.T) {
	t.Run("query string", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodPost, "/settings/workspace?_method=PUT", nil)
		applyMethodOverride(r)
		if r.Method != http.MethodPut {
			t.Fatalf("method = %s", r.Method)
		}
	})

	t.Run("header", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodPost, "/settings/workspace", nil)
		r.Header.Set("X-HTTP-Method-Override", "PATCH")
		applyMethodOverride(r)
		if r.Method != http.MethodPatch {
			t.Fatalf("method = %s", r.Method)
		}
	})

	t.Run("form body", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodPost, "/settings/workspace", strings.NewReader("_method=DELETE&name=Glow"))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		applyMethodOverride(r)
		if r.Method != http.MethodDelete {
			t.Fatalf("method = %s", r.Method)
		}
		if got := r.PostFormValue("name"); got != "Glow" {
			t.Fatalf("the body must still be readable, got name %q", got)
		}
	})

	t.Run("no override", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodPost, "/settings/workspace", nil)
		applyMethodOverride(r)
		if r.Method != http.MethodPost {
			t.Fatalf("method = %s", r.Method)
		}
	})

	t.Run("unsafe verbs are ignored", func(t *testing.T) {
		for _, method := range []string{"GET", "CONNECT", "TRACE"} {
			r := httptest.NewRequest(http.MethodPost, "/settings/workspace?_method="+method, nil)
			applyMethodOverride(r)
			if r.Method != http.MethodPost {
				t.Fatalf("%s: method = %s", method, r.Method)
			}
		}
	})
}
