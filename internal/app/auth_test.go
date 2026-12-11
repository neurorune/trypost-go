package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func loginTestServer(t *testing.T) (*Server, string) {
	t.Helper()
	s := testServer(t)
	hash, err := hashPassword("Password123!")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	const userID = "user-1"
	_, err = s.db.Exec(context.Background(),
		`INSERT INTO users (id, name, email, password) VALUES (?,?,?,?)`,
		userID, "Admin", "admin@example.com", hash)
	if err != nil {
		t.Fatalf("insert user: %v", err)
	}
	return s, userID
}

func TestLoginAcceptsInertiaJSON(t *testing.T) {
	s, userID := loginTestServer(t)
	sess := &Session{ID: "old", CSRF: "csrf", Flash: map[string]any{}}
	req := httptest.NewRequest(http.MethodPost, "/login",
		strings.NewReader(`{"email":"admin@example.com","password":"Password123!","remember":true}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Inertia", "true")
	req = req.WithContext(context.WithValue(req.Context(), sessionCtxKey, sess))
	w := httptest.NewRecorder()

	s.loginSubmit(w, req)

	if w.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	if got := w.Header().Get("Location"); got != "/schedule/calendar" {
		t.Fatalf("location = %q", got)
	}
	if sess.UserID != userID || !sess.Remember {
		t.Fatalf("session = %#v", sess)
	}
}

func TestLoginReturnsInertiaValidationErrors(t *testing.T) {
	s, _ := loginTestServer(t)
	sess := &Session{ID: "old", CSRF: "csrf", Flash: map[string]any{}}
	req := httptest.NewRequest(http.MethodPost, "/login",
		strings.NewReader(`{"email":"admin@example.com","password":"wrong"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Inertia", "true")
	req = req.WithContext(context.WithValue(req.Context(), sessionCtxKey, sess))
	w := httptest.NewRecorder()

	s.loginSubmit(w, req)

	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	var body struct {
		Errors map[string]string `json:"errors"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Errors["email"] == "" {
		t.Fatalf("missing email error: %s", w.Body.String())
	}
	if sess.UserID != "" {
		t.Fatalf("user was logged in: %#v", sess)
	}
}
