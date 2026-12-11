package publish

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/neurorune/trypost-go/internal/domain"
)

// GoogleBusiness publishes a local post to a Google Business Profile
// location. The account and location ids come from the channel metadata.
type GoogleBusiness struct {
	client *Client
}

// NewGoogleBusiness builds the Google Business Profile adapter.
func NewGoogleBusiness(c *Client) *GoogleBusiness { return &GoogleBusiness{client: c} }

type googleBusinessMedia struct {
	MediaFormat string `json:"mediaFormat"`
	SourceURL   string `json:"sourceUrl"`
}

type googleBusinessPost struct {
	LanguageCode string                `json:"languageCode"`
	Summary      string                `json:"summary"`
	Media        []googleBusinessMedia `json:"media,omitempty"`
}

func (g *GoogleBusiness) Publish(ctx context.Context, post *domain.Post, account *domain.Channel) (domain.PublishResult, error) {
	accountID := metaString(account.Meta, "account_id")
	locationID := metaString(account.Meta, "location_id")
	if accountID == "" || locationID == "" {
		return domain.PublishResult{}, Fail(domain.CategoryContent, false,
			"google_business: channel metadata needs `account_id` and `location_id`")
	}
	if account.AccessToken == "" {
		return domain.PublishResult{}, Fail(domain.CategoryAuth, false,
			"google_business: access token is missing")
	}

	payload := googleBusinessPost{LanguageCode: "en", Summary: post.Content}
	if len(post.Media) > 0 {
		item := post.Media[0]
		format := "PHOTO"
		if item.IsVideo() {
			format = "VIDEO"
		}
		payload.Media = []googleBusinessMedia{{MediaFormat: format, SourceURL: item.URL}}
	}

	endpoint := fmt.Sprintf(
		"https://mybusiness.googleapis.com/v4/accounts/%s/locations/%s/localPosts",
		url.PathEscape(accountID), url.PathEscape(locationID))
	headers := map[string]string{"Authorization": "Bearer " + account.AccessToken}
	var out struct {
		Name      string `json:"name"`
		SearchURL string `json:"searchUrl"`
	}
	if _, err := g.client.Do(ctx, http.MethodPost, endpoint, headers, payload, &out); err != nil {
		return domain.PublishResult{}, FailHTTP("google_business", err)
	}
	if out.Name == "" {
		return domain.PublishResult{}, Fail(domain.CategoryUnknown, false,
			"google_business: response did not include a post name")
	}
	return domain.PublishResult{
		PlatformPostID: out.Name,
		URL:            out.SearchURL,
	}, nil
}
