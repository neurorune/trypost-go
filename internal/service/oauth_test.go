package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/neurorune/trypost-go/internal/domain"
	"github.com/neurorune/trypost-go/internal/oauth"
	"github.com/neurorune/trypost-go/internal/store/memory"
)

func TestEnsureFreshRefreshesExpiringToken(t *testing.T) {
	t.Parallel()
	var sawRefresh string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		sawRefresh = r.PostForm.Get("refresh_token")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "new-access", "refresh_token": "rotated-refresh", "expires_in": 7200,
		})
	}))
	defer srv.Close()

	st := memory.New()
	ws, err := st.EnsureWorkspace(context.Background(), "Refresh")
	if err != nil {
		t.Fatal(err)
	}
	channels := NewChannels(st)
	soon := time.Now().Add(time.Minute)
	ch, err := channels.Create(context.Background(), ws.ID, CreateChannelInput{
		Platform: domain.PlatformX, PlatformUserID: "u1", Username: "refresh",
		AccessToken: "old-access", RefreshToken: "old-refresh", TokenExpiresAt: &soon,
	})
	if err != nil {
		t.Fatal(err)
	}

	manager := oauth.NewManager(&http.Client{Timeout: 5 * time.Second}, "http://localhost", []byte("0123456789abcdef0123456789abcdef"))
	manager.ProviderMap[domain.PlatformX] = &oauth.Provider{
		Platform: domain.PlatformX, Label: "X", TokenURL: srv.URL,
		ClientID: "id", ClientSecret: "secret", Refresh: true,
	}
	svc := NewOAuth(manager, channels, st)

	updated, err := svc.EnsureFresh(context.Background(), ch)
	if err != nil {
		t.Fatal(err)
	}
	if sawRefresh != "old-refresh" {
		t.Fatalf("refresh token not sent: %q", sawRefresh)
	}
	if updated.AccessToken != "new-access" || updated.RefreshToken != "rotated-refresh" {
		t.Fatalf("tokens not refreshed: %+v", updated)
	}
	if updated.TokenExpiresAt == nil || !updated.TokenExpiresAt.After(time.Now().Add(time.Hour)) {
		t.Fatalf("expiry not updated: %+v", updated.TokenExpiresAt)
	}
	stored, err := st.GetChannel(context.Background(), ws.ID, ch.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.AccessToken != "new-access" {
		t.Fatalf("refresh was not persisted: %+v", stored)
	}
}

func TestEnsureFreshLeavesValidTokenAlone(t *testing.T) {
	t.Parallel()
	st := memory.New()
	ws, _ := st.EnsureWorkspace(context.Background(), "Valid")
	channels := NewChannels(st)
	expiry := time.Now().Add(time.Hour)
	ch, err := channels.Create(context.Background(), ws.ID, CreateChannelInput{
		Platform: domain.PlatformX, PlatformUserID: "u1", AccessToken: "still-good",
		RefreshToken: "refresh", TokenExpiresAt: &expiry,
	})
	if err != nil {
		t.Fatal(err)
	}
	manager := oauth.NewManager(nil, "http://localhost", []byte("key"))
	svc := NewOAuth(manager, channels, st)
	returned, err := svc.EnsureFresh(context.Background(), ch)
	if err != nil {
		t.Fatal(err)
	}
	if returned.AccessToken != "still-good" {
		t.Fatalf("token was changed: %+v", returned)
	}
}
