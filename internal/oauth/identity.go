package oauth

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/neurorune/trypost-go/internal/domain"
)

const graphBase = "https://graph.facebook.com/v21.0"

func defaultIdentity(platform domain.Platform) IdentityFunc {
	switch platform {
	case domain.PlatformX:
		return identityX
	case domain.PlatformLinkedIn, domain.PlatformLinkedInPage:
		return identityLinkedIn
	case domain.PlatformInstagram:
		return identityInstagram
	case domain.PlatformFacebook:
		return identityFacebook
	case domain.PlatformThreads:
		return identityThreads
	case domain.PlatformTikTok:
		return identityTikTok
	case domain.PlatformYouTube:
		return identityYouTube
	case domain.PlatformPinterest:
		return identityPinterest
	case domain.PlatformMastodon:
		return identityMastodon
	case domain.PlatformGoogleBusiness:
		return identityGoogleBusiness
	}
	return nil
}

func identityX(ctx context.Context, m *Manager, p *Provider, accessToken string) (*Identity, error) {
	var out struct {
		Data struct {
			ID              string `json:"id"`
			Username        string `json:"username"`
			Name            string `json:"name"`
			ProfileImageURL string `json:"profile_image_url"`
		} `json:"data"`
	}
	endpoint := "https://api.x.com/2/users/me?user.fields=profile_image_url"
	if err := m.getJSON(ctx, endpoint, accessToken, &out); err != nil {
		return nil, err
	}
	if out.Data.ID == "" {
		return nil, errors.New("oauth: x identity response is missing data.id")
	}
	return &Identity{
		PlatformUserID: out.Data.ID,
		Username:       out.Data.Username,
		DisplayName:    out.Data.Name,
		AvatarURL:      out.Data.ProfileImageURL,
		Meta:           map[string]any{"kind": "x"},
	}, nil
}

func identityLinkedIn(ctx context.Context, m *Manager, p *Provider, accessToken string) (*Identity, error) {
	var out struct {
		Sub     string `json:"sub"`
		Name    string `json:"name"`
		Picture string `json:"picture"`
	}
	if err := m.getJSON(ctx, "https://api.linkedin.com/v2/userinfo", accessToken, &out); err != nil {
		return nil, err
	}
	if out.Sub == "" {
		return nil, errors.New("oauth: linkedin identity response is missing sub")
	}
	meta := map[string]any{
		"kind":       "linkedin",
		"author_urn": "urn:li:person:" + out.Sub,
	}
	platformUserID := out.Sub
	username := out.Name
	displayName := out.Name
	if p.Platform == domain.PlatformLinkedInPage {
		meta["kind"] = "linkedin_page"
		// Prefer the first organisation the member administers. If the app
		// lacks the admin scope, the connect still succeeds as a personal
		// account and the operator can override author_urn on the channel.
		if orgID, orgName, err := linkedInOrganization(ctx, m, accessToken); err == nil && orgID != "" {
			platformUserID = orgID
			username = orgName
			displayName = orgName
			meta["author_urn"] = "urn:li:organization:" + orgID
		}
	}
	return &Identity{
		PlatformUserID: platformUserID,
		Username:       username,
		DisplayName:    displayName,
		AvatarURL:      out.Picture,
		Meta:           meta,
	}, nil
}

func linkedInOrganization(ctx context.Context, m *Manager, accessToken string) (string, string, error) {
	var out struct {
		Elements []struct {
			OrganizationalTarget string `json:"organizationalTarget"`
			Name                 string `json:"name"`
		} `json:"elements"`
	}
	endpoint := "https://api.linkedin.com/v2/organizationalEntityAcls?q=roleAssignee&role=ADMINISTRATOR&projection=(elements*(organizationalTarget,name))"
	if err := m.getJSON(ctx, endpoint, accessToken, &out); err != nil {
		return "", "", err
	}
	for _, element := range out.Elements {
		target := strings.TrimSpace(element.OrganizationalTarget)
		if target == "" {
			continue
		}
		id := target
		if idx := strings.LastIndex(target, ":"); idx >= 0 {
			id = target[idx+1:]
		}
		name := strings.TrimSpace(element.Name)
		if name == "" {
			name = id
		}
		return id, name, nil
	}
	return "", "", nil
}

func identityMastodon(ctx context.Context, m *Manager, p *Provider, accessToken string) (*Identity, error) {
	instance := p.Instance
	if instance == "" {
		return nil, errors.New("oauth: mastodon identity requires an instance")
	}
	origin, err := normalizeInstance(instance)
	if err != nil {
		return nil, err
	}
	var out struct {
		ID          string `json:"id"`
		Username    string `json:"username"`
		Acct        string `json:"acct"`
		DisplayName string `json:"display_name"`
		Avatar      string `json:"avatar"`
	}
	if err := m.getJSON(ctx, origin+"/api/v1/accounts/verify_credentials", accessToken, &out); err != nil {
		return nil, err
	}
	if out.ID == "" {
		return nil, errors.New("oauth: mastodon identity response is missing id")
	}
	username := out.Acct
	if username == "" {
		username = out.Username
	}
	displayName := out.DisplayName
	if displayName == "" {
		displayName = username
	}
	return &Identity{
		PlatformUserID: out.ID,
		Username:       username,
		DisplayName:    displayName,
		AvatarURL:      out.Avatar,
		Meta:           map[string]any{"instance": origin},
	}, nil
}

func identityFacebook(ctx context.Context, m *Manager, p *Provider, accessToken string) (*Identity, error) {
	var out struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		Picture struct {
			Data struct {
				URL string `json:"url"`
			} `json:"data"`
		} `json:"picture"`
	}
	query := url.Values{}
	query.Set("fields", "id,name,picture")
	if err := m.getJSON(ctx, graphBase+"/me?"+query.Encode(), accessToken, &out); err != nil {
		return nil, err
	}
	if out.ID == "" {
		return nil, errors.New("oauth: facebook identity response is missing id")
	}
	username := out.Name
	if username == "" {
		username = out.ID
	}
	return &Identity{
		PlatformUserID: out.ID,
		Username:       username,
		DisplayName:    out.Name,
		AvatarURL:      out.Picture.Data.URL,
		Meta:           map[string]any{"kind": "facebook"},
	}, nil
}

func identityInstagram(ctx context.Context, m *Manager, p *Provider, accessToken string) (*Identity, error) {
	var out struct {
		Data []struct {
			ID                       string `json:"id"`
			Name                     string `json:"name"`
			AccessToken              string `json:"access_token"`
			InstagramBusinessAccount *struct {
				ID                string `json:"id"`
				Username          string `json:"username"`
				Name              string `json:"name"`
				ProfilePictureURL string `json:"profile_picture_url"`
			} `json:"instagram_business_account"`
		} `json:"data"`
	}
	query := url.Values{}
	query.Set("fields", "id,name,access_token,instagram_business_account{id,username,name,profile_picture_url}")
	if err := m.getJSON(ctx, graphBase+"/me/accounts?"+query.Encode(), accessToken, &out); err != nil {
		return nil, err
	}
	for _, page := range out.Data {
		ig := page.InstagramBusinessAccount
		if ig == nil || ig.ID == "" {
			continue
		}
		if page.AccessToken == "" {
			return nil, errors.New("oauth: instagram page response is missing a page access token")
		}
		displayName := ig.Name
		if displayName == "" {
			displayName = ig.Username
		}
		return &Identity{
			PlatformUserID: ig.ID,
			Username:       ig.Username,
			DisplayName:    displayName,
			AvatarURL:      ig.ProfilePictureURL,
			AccessToken:    page.AccessToken,
			Meta: map[string]any{
				"kind":    "instagram",
				"page_id": page.ID,
			},
		}, nil
	}
	return nil, errors.New("oauth: no Facebook page with a connected Instagram business account was found")
}

func identityThreads(ctx context.Context, m *Manager, p *Provider, accessToken string) (*Identity, error) {
	var out struct {
		ID                     string `json:"id"`
		Username               string `json:"username"`
		Name                   string `json:"name"`
		ThreadsProfileImageURL string `json:"threads_profile_picture_url"`
	}
	query := url.Values{}
	query.Set("fields", "id,username,name,threads_profile_picture_url")
	if err := m.getJSON(ctx, "https://graph.threads.net/v1.0/me?"+query.Encode(), accessToken, &out); err != nil {
		return nil, err
	}
	if out.ID == "" {
		return nil, errors.New("oauth: threads identity response is missing id")
	}
	displayName := out.Name
	if displayName == "" {
		displayName = out.Username
	}
	return &Identity{
		PlatformUserID: out.ID,
		Username:       out.Username,
		DisplayName:    displayName,
		AvatarURL:      out.ThreadsProfileImageURL,
		Meta:           map[string]any{"kind": "threads"},
	}, nil
}

func identityTikTok(ctx context.Context, m *Manager, p *Provider, accessToken string) (*Identity, error) {
	var out struct {
		Data struct {
			User struct {
				OpenID      string `json:"open_id"`
				UnionID     string `json:"union_id"`
				AvatarURL   string `json:"avatar_url"`
				DisplayName string `json:"display_name"`
			} `json:"user"`
		} `json:"data"`
	}
	endpoint := "https://open.tiktokapis.com/v2/user/info/?fields=open_id,union_id,avatar_url,display_name"
	if err := m.getJSON(ctx, endpoint, accessToken, &out); err != nil {
		return nil, err
	}
	user := out.Data.User
	if user.OpenID == "" {
		return nil, errors.New("oauth: tiktok identity response is missing open_id")
	}
	meta := map[string]any{"kind": "tiktok"}
	if user.UnionID != "" {
		meta["union_id"] = user.UnionID
	}
	return &Identity{
		PlatformUserID: user.OpenID,
		Username:       user.DisplayName,
		DisplayName:    user.DisplayName,
		AvatarURL:      user.AvatarURL,
		Meta:           meta,
	}, nil
}

func identityYouTube(ctx context.Context, m *Manager, p *Provider, accessToken string) (*Identity, error) {
	var profile struct {
		Sub     string `json:"sub"`
		Name    string `json:"name"`
		Picture string `json:"picture"`
	}
	// The userinfo endpoint needs an openid scope that the upload scopes do
	// not imply. It is useful when present but the channel endpoint below is
	// authoritative for the connected channel.
	_ = m.getJSON(ctx, "https://www.googleapis.com/oauth2/v2/userinfo", accessToken, &profile)

	var channels struct {
		Items []struct {
			ID      string `json:"id"`
			Snippet struct {
				Title      string `json:"title"`
				Thumbnails struct {
					Default struct {
						URL string `json:"url"`
					} `json:"default"`
				} `json:"thumbnails"`
			} `json:"snippet"`
		} `json:"items"`
	}
	if err := m.getJSON(ctx, "https://www.googleapis.com/youtube/v3/channels?part=snippet&mine=true", accessToken, &channels); err != nil {
		return nil, err
	}
	if len(channels.Items) == 0 || channels.Items[0].ID == "" {
		return nil, errors.New("oauth: no YouTube channel is connected to this Google account")
	}
	channel := channels.Items[0]
	avatar := profile.Picture
	if avatar == "" {
		avatar = channel.Snippet.Thumbnails.Default.URL
	}
	meta := map[string]any{"kind": "youtube", "channel_id": channel.ID}
	if profile.Sub != "" {
		meta["google_sub"] = profile.Sub
	}
	return &Identity{
		PlatformUserID: channel.ID,
		Username:       channel.Snippet.Title,
		DisplayName:    channel.Snippet.Title,
		AvatarURL:      avatar,
		Meta:           meta,
	}, nil
}

func identityGoogleBusiness(ctx context.Context, m *Manager, p *Provider, accessToken string) (*Identity, error) {
	var out struct {
		Sub     string `json:"sub"`
		Name    string `json:"name"`
		Picture string `json:"picture"`
	}
	if err := m.getJSON(ctx, "https://www.googleapis.com/oauth2/v2/userinfo", accessToken, &out); err != nil {
		return nil, err
	}
	if out.Sub == "" {
		return nil, errors.New("oauth: google identity response is missing sub")
	}
	meta := map[string]any{"kind": "google_business", "google_sub": out.Sub}

	// Account and location selection can be completed later in the UI. Fetch
	// the first pair when the account has them, but never fail the connect
	// flow because the optional APIs are disabled.
	var accounts struct {
		Accounts []struct {
			Name string `json:"name"`
		} `json:"accounts"`
	}
	if err := m.getJSON(ctx, "https://mybusinessaccountmanagement.googleapis.com/v1/accounts", accessToken, &accounts); err == nil && len(accounts.Accounts) > 0 {
		account := accounts.Accounts[0].Name
		meta["account_id"] = strings.TrimPrefix(account, "accounts/")
		var locations struct {
			Locations []struct {
				Name string `json:"name"`
			} `json:"locations"`
		}
		endpoint := fmt.Sprintf("https://mybusinessbusinessinformation.googleapis.com/v1/%s/locations?readMask=name,title&pageSize=1", account)
		if err := m.getJSON(ctx, endpoint, accessToken, &locations); err == nil && len(locations.Locations) > 0 {
			meta["location_id"] = strings.TrimPrefix(locations.Locations[0].Name, "locations/")
		}
	}

	return &Identity{
		PlatformUserID: out.Sub,
		Username:       out.Name,
		DisplayName:    out.Name,
		AvatarURL:      out.Picture,
		Meta:           meta,
	}, nil
}

func identityPinterest(ctx context.Context, m *Manager, p *Provider, accessToken string) (*Identity, error) {
	var out struct {
		Username     string `json:"username"`
		ProfileImage string `json:"profile_image"`
		AccountType  string `json:"account_type"`
	}
	if err := m.getJSON(ctx, "https://api.pinterest.com/v5/user_account", accessToken, &out); err != nil {
		return nil, err
	}
	username := strings.TrimSpace(out.Username)
	if username == "" {
		return nil, errors.New("oauth: pinterest identity response is missing username")
	}
	meta := map[string]any{"kind": "pinterest"}
	if out.AccountType != "" {
		meta["account_type"] = out.AccountType
	}
	return &Identity{
		PlatformUserID: username,
		Username:       username,
		DisplayName:    username,
		AvatarURL:      out.ProfileImage,
		Meta:           meta,
	}, nil
}
