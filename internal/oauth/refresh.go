package oauth

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/neurorune/trypost-go/internal/domain"
)

// Refresh exchanges a stored refresh token for a new access token. Providers
// that use the Facebook long-lived-token exchange and Threads' own refresh
// endpoint are handled specially; everything else uses the standard
// refresh_token grant.
//
// A nil expiresAt means the provider did not return an expiry. newRefresh is
// the same value the caller supplied unless the provider rotated it.
func (m *Manager) Refresh(ctx context.Context, platform domain.Platform, refreshToken string) (string, string, *time.Time, error) {
	if strings.TrimSpace(refreshToken) == "" {
		return "", "", nil, ErrNoRefreshToken
	}
	p := m.ProviderMap[platform]
	if p == nil {
		return "", "", nil, fmt.Errorf("oauth: %s is not supported", platform)
	}
	if p.Manual {
		return "", "", nil, fmt.Errorf("oauth: %s uses manual credentials, not OAuth", platform)
	}
	if !p.Refresh {
		return "", "", nil, fmt.Errorf("oauth: %s does not support token refresh", platform)
	}
	if !p.configured() {
		return "", "", nil, fmt.Errorf("oauth: %s is not configured", platform)
	}

	grant := p.refreshGrant()
	form := url.Values{}
	endpoint := p.TokenURL

	switch grant {
	case GrantFacebookLongLived:
		form.Set("grant_type", "fb_exchange_token")
		form.Set("fb_exchange_token", refreshToken)
	case GrantThreadsRefresh:
		endpoint = p.RefreshURL
		if endpoint == "" {
			endpoint = "https://graph.threads.net/refresh_access_token"
		}
		form.Set("grant_type", "th_refresh_token")
		form.Set("access_token", refreshToken)
	default:
		form.Set("grant_type", "refresh_token")
		form.Set("refresh_token", refreshToken)
	}

	var (
		raw []byte
		err error
	)
	if grant == GrantThreadsRefresh {
		// Threads documents this endpoint as a GET with query parameters.
		// request() strips the URL from transport errors so the access token
		// in the query cannot leak into a log.
		raw, err = m.request(ctx, http.MethodGet, endpoint+"?"+form.Encode(), nil, "", nil)
	} else {
		raw, err = m.tokenRequest(ctx, p, form)
	}
	if err != nil {
		return "", "", nil, err
	}
	token, err := decodeTokenResponse(raw)
	if err != nil {
		return "", "", nil, err
	}

	newRefresh := token.RefreshToken
	if newRefresh == "" {
		newRefresh = refreshToken
	}
	return token.AccessToken, newRefresh, m.expiry(token.ExpiresIn), nil
}
