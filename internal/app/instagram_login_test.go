package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func useInstagramLoginHosts(t *testing.T, graph, token, longToken, refresh string) {
	t.Helper()
	oldGraph, oldToken, oldLong, oldRefresh := instagramGraphBase, instagramTokenURL, instagramLongTokenURL, instagramRefreshURL
	instagramGraphBase, instagramTokenURL, instagramLongTokenURL, instagramRefreshURL = graph, token, longToken, refresh
	t.Cleanup(func() {
		instagramGraphBase, instagramTokenURL, instagramLongTokenURL, instagramRefreshURL = oldGraph, oldToken, oldLong, oldRefresh
	})
}

func instagramLoginTestAccount(t *testing.T, s *Server, id, token, expires string) {
	t.Helper()
	_, err := s.db.Exec(context.Background(),
		`INSERT INTO social_accounts (id, workspace_id, platform, platform_user_id, username, access_token, token_expires_at, status, meta, timezone)
		 VALUES (?,?,?,?,?,?,?,?,?,?)`,
		id, "ws1", "instagram", "ig1", "alice", token, expires, "connected", "{}", "UTC")
	if err != nil {
		t.Fatalf("insert instagram account: %v", err)
	}
}

func TestInstagramLoginAuthorizeURL(t *testing.T) {
	s := testServer(t)
	s.cfg.InstagramClientID = "ig-app"
	s.cfg.InstagramClientSecret = "ig-secret"
	s.cfg.InstagramRedirect = "https://kiwi.example/accounts/instagram/callback"
	s.cfg.InstagramScopes = instagramLoginScopes

	raw := s.instagramLoginAuthorizeURL("state1")
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if u.Host != "www.instagram.com" || u.Path != "/oauth/authorize" {
		t.Fatalf("authorize endpoint = %s%s", u.Host, u.Path)
	}
	q := u.Query()
	if q.Get("client_id") != "ig-app" {
		t.Errorf("client_id = %q", q.Get("client_id"))
	}
	if q.Get("redirect_uri") != "https://kiwi.example/accounts/instagram/callback" {
		t.Errorf("redirect_uri = %q", q.Get("redirect_uri"))
	}
	if q.Get("response_type") != "code" || q.Get("state") != "state1" {
		t.Errorf("response_type/state = %q/%q", q.Get("response_type"), q.Get("state"))
	}
	if q.Get("scope") != instagramLoginScopes {
		t.Errorf("scope = %q", q.Get("scope"))
	}
	if !strings.Contains(q.Get("scope"), "instagram_business_manage_insights") {
		t.Errorf("scope must keep insights: %q", q.Get("scope"))
	}
}

func TestInstagramExchangeCodeAcceptsBothResponseShapes(t *testing.T) {
	cases := map[string]string{
		"wrapped": `{"data":[{"access_token":"short-token","user_id":"1020","permissions":"instagram_business_basic,instagram_business_content_publish"}]}`,
		"flat":    `{"access_token":"short-token","user_id":"1020","permissions":"instagram_business_basic"}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			var got url.Values
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				got = r.PostForm
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(body))
			}))
			t.Cleanup(srv.Close)
			useInstagramLoginHosts(t, instagramGraphBase, srv.URL, instagramLongTokenURL, instagramRefreshURL)

			s := testServer(t)
			s.cfg.InstagramClientID = "ig-app"
			s.cfg.InstagramClientSecret = "ig-secret"
			s.cfg.InstagramRedirect = "https://kiwi.example/accounts/instagram/callback"

			token, userID, perms, err := s.instagramExchangeCode(context.Background(), "code1")
			if err != nil {
				t.Fatalf("exchange: %v", err)
			}
			if token != "short-token" || userID != "1020" {
				t.Fatalf("token/user = %q/%q", token, userID)
			}
			if !strings.Contains(perms, "instagram_business_basic") {
				t.Errorf("permissions = %q", perms)
			}
			if got.Get("grant_type") != "authorization_code" || got.Get("code") != "code1" {
				t.Errorf("form = %v", got)
			}
			if got.Get("redirect_uri") != s.cfg.InstagramRedirect {
				t.Errorf("redirect_uri = %q", got.Get("redirect_uri"))
			}
		})
	}
}

func TestInstagramProfilePrefersProfessionalAccountID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/me" {
			http.NotFound(w, r)
			return
		}
		if r.URL.Query().Get("fields") != "user_id,username,name,account_type,profile_picture_url" {
			t.Errorf("fields = %q", r.URL.Query().Get("fields"))
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{{
				"user_id": "17841436621836445", "username": "inniashines",
				"name": "Innia Shines", "account_type": "BUSINESS",
				"profile_picture_url": "https://example.com/ig.png",
			}},
		})
	}))
	t.Cleanup(srv.Close)
	useInstagramLoginHosts(t, srv.URL+"/", instagramTokenURL, instagramLongTokenURL, instagramRefreshURL)

	s := testServer(t)
	me, err := s.instagramProfile(context.Background(), "ig-token")
	if err != nil {
		t.Fatalf("profile: %v", err)
	}
	if me.UserID != "17841436621836445" || me.Username != "inniashines" {
		t.Fatalf("profile = %+v", me)
	}
	if me.AccountType != "BUSINESS" || me.Avatar != "https://example.com/ig.png" {
		t.Fatalf("profile = %+v", me)
	}
}

func TestPublishToInstagramLoginUsesInstagramHost(t *testing.T) {
	srv, calls := newInstagramGraphServer(t, nil)
	useInstagramLoginHosts(t, srv.URL+"/", instagramTokenURL, instagramLongTokenURL, instagramRefreshURL)

	s := testServer(t)
	s.cfg.PublicURL = "https://posts.example"
	instagramLoginTestAccount(t, s, "acc2", "ig-token", "")
	instagramTestPost(t, s, "instagram_feed",
		jsonString([]map[string]any{{"path": "medias/pic.jpg", "type": "image", "mime_type": "image/jpeg"}}))
	// instagramTestPost points at acc1; retarget it at the Instagram Login account.
	if _, err := s.db.Exec(context.Background(),
		`UPDATE posts SET social_account_id = 'acc2' WHERE id = 'post1'`); err != nil {
		t.Fatalf("retarget post: %v", err)
	}

	acc, _ := s.socialAccountByID(context.Background(), "acc2")
	p, _ := s.postByID(context.Background(), "post1")
	result, err := s.publishToInstagram(context.Background(), p, acc)
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	if result.ID != "media1" || result.URL != "https://www.instagram.com/p/abc/" {
		t.Fatalf("result = %+v", result)
	}
	if len(*calls) != 2 {
		t.Fatalf("calls = %d, want container + publish", len(*calls))
	}
	container := (*calls)[0].form
	if container["image_url"][0] != "https://posts.example/storage/medias/pic.jpg" {
		t.Errorf("image_url = %v", container["image_url"])
	}
	if container["access_token"][0] != "ig-token" {
		t.Errorf("access_token = %v", container["access_token"])
	}
}

func TestInstagramAccessTokenRefreshesNearExpiry(t *testing.T) {
	var refreshed *url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/refresh" {
			http.NotFound(w, r)
			return
		}
		q := r.URL.Query()
		refreshed = &q
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "long-token-2", "token_type": "bearer", "expires_in": 5184000,
		})
	}))
	t.Cleanup(srv.Close)
	useInstagramLoginHosts(t, instagramGraphBase, instagramTokenURL, instagramLongTokenURL, srv.URL+"/refresh")

	s := testServer(t)
	soon := dbISO(time.Now().Add(time.Hour))
	instagramLoginTestAccount(t, s, "acc2", "long-token-1", soon)

	acc, _ := s.socialAccountByID(context.Background(), "acc2")
	token, err := s.instagramAccessToken(context.Background(), acc)
	if err != nil {
		t.Fatalf("access token: %v", err)
	}
	if token != "long-token-2" {
		t.Fatalf("token = %q", token)
	}
	if refreshed == nil || refreshed.Get("grant_type") != "ig_refresh_token" || refreshed.Get("access_token") != "long-token-1" {
		t.Fatalf("refresh query = %v", refreshed)
	}
	reloaded, _ := s.socialAccountByID(context.Background(), "acc2")
	if reloaded.AccessToken != "long-token-2" || reloaded.TokenExpiresAt == "" {
		t.Fatalf("stored token = %q expires = %q", reloaded.AccessToken, reloaded.TokenExpiresAt)
	}
	if at, ok := parsePostTime(reloaded.TokenExpiresAt); !ok || at.Before(time.Now().Add(30*24*time.Hour)) {
		t.Fatalf("expiry was not extended: %q", reloaded.TokenExpiresAt)
	}
}

func TestInstagramAccessTokenKeepsFreshToken(t *testing.T) {
	s := testServer(t)
	instagramLoginTestAccount(t, s, "acc2", "long-token-1", dbISO(time.Now().Add(40*24*time.Hour)))

	acc, _ := s.socialAccountByID(context.Background(), "acc2")
	if _, err := s.instagramAccessToken(context.Background(), acc); err != nil {
		t.Fatalf("access token: %v", err)
	}
	reloaded, _ := s.socialAccountByID(context.Background(), "acc2")
	if reloaded.AccessToken != "long-token-1" {
		t.Fatalf("a fresh token must not be replaced: %q", reloaded.AccessToken)
	}
}

func TestUpsertInstagramLoginAccountStoresExpiry(t *testing.T) {
	s := testServer(t)
	ch := instagramChannel{
		ID: "ig1", Username: "alice", Name: "Alice",
		AccessToken: "long-token", TokenExpiresAt: "2026-02-11T00:00:00Z",
		Scopes: "instagram_business_basic,instagram_business_content_publish",
		Meta:   map[string]any{"login": "instagram"},
	}
	id, created, err := s.upsertInstagramAccount(context.Background(), "ws1", "UTC", "instagram", ch)
	if err != nil || !created {
		t.Fatalf("create: id=%q created=%v err=%v", id, created, err)
	}
	acc, err := s.socialAccountByID(context.Background(), id)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if acc.Platform != "instagram" || acc.TokenExpiresAt != "2026-02-11T00:00:00Z" {
		t.Fatalf("platform/expiry = %q/%q", acc.Platform, acc.TokenExpiresAt)
	}
}
