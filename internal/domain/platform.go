// Package domain holds the core types of TryPost. It has no dependencies on
// HTTP, SQL or any provider SDK so the scheduling rules can be tested in
// isolation and reused by the REST API, the MCP server and the worker.
package domain

// Platform identifies one connected social network identity.
type Platform string

const (
	PlatformX              Platform = "x"
	PlatformLinkedIn       Platform = "linkedin"
	PlatformLinkedInPage   Platform = "linkedin-page"
	PlatformInstagram      Platform = "instagram"
	PlatformInstagramFB    Platform = "instagram-facebook"
	PlatformFacebook       Platform = "facebook"
	PlatformThreads        Platform = "threads"
	PlatformTikTok         Platform = "tiktok"
	PlatformYouTube        Platform = "youtube"
	PlatformPinterest      Platform = "pinterest"
	PlatformBluesky        Platform = "bluesky"
	PlatformMastodon       Platform = "mastodon"
	PlatformTelegram       Platform = "telegram"
	PlatformDiscord        Platform = "discord"
	PlatformGoogleBusiness Platform = "google_business"
)

// PlatformSpec describes the limits and capabilities the composer and the
// validators enforce. It mirrors App\Enums\SocialAccount\Platform in the
// original Laravel application.
type PlatformSpec struct {
	Platform         Platform `json:"platform"`
	Label            string   `json:"label"`
	MaxContentLength int      `json:"max_content_length"`
	MaxImages        int      `json:"max_images"`
	RequiresContent  bool     `json:"requires_content"`
	SupportsTextOnly bool     `json:"supports_text_only"`
	Publishable      bool     `json:"publishable"`
}

var platformSpecs = map[Platform]PlatformSpec{
	PlatformX:              {PlatformX, "X", 280, 4, false, true, true},
	PlatformLinkedIn:       {PlatformLinkedIn, "LinkedIn", 3000, 10, false, true, true},
	PlatformLinkedInPage:   {PlatformLinkedInPage, "LinkedIn Page", 3000, 10, false, true, true},
	PlatformInstagram:      {PlatformInstagram, "Instagram", 2200, 10, false, false, false},
	PlatformInstagramFB:    {PlatformInstagramFB, "Instagram (Facebook Business)", 2200, 10, false, false, false},
	PlatformFacebook:       {PlatformFacebook, "Facebook Page", 10000, 10, false, true, false},
	PlatformThreads:        {PlatformThreads, "Threads", 500, 10, false, true, false},
	PlatformTikTok:         {PlatformTikTok, "TikTok", 2200, 0, false, false, false},
	PlatformYouTube:        {PlatformYouTube, "YouTube Shorts", 5000, 0, true, false, false},
	PlatformPinterest:      {PlatformPinterest, "Pinterest", 800, 5, false, false, false},
	PlatformBluesky:        {PlatformBluesky, "Bluesky", 300, 4, false, true, true},
	PlatformMastodon:       {PlatformMastodon, "Mastodon", 500, 4, false, true, true},
	PlatformTelegram:       {PlatformTelegram, "Telegram", 4096, 10, false, true, true},
	PlatformDiscord:        {PlatformDiscord, "Discord", 2000, 10, false, true, true},
	PlatformGoogleBusiness: {PlatformGoogleBusiness, "Google Business Profile", 1500, 1, false, true, false},
}

// Spec returns the limits for a platform. Unknown platforms are rejected by
// Valid() well before this is used.
func (p Platform) Spec() PlatformSpec {
	if spec, ok := platformSpecs[p]; ok {
		return spec
	}
	return PlatformSpec{Platform: p, Label: string(p)}
}

// Valid reports whether p is a platform this build knows about.
func (p Platform) Valid() bool {
	_, ok := platformSpecs[p]
	return ok
}

// AllPlatforms returns every known platform in a stable order.
func AllPlatforms() []Platform {
	return []Platform{
		PlatformX, PlatformLinkedIn, PlatformLinkedInPage, PlatformInstagram,
		PlatformInstagramFB, PlatformFacebook, PlatformThreads, PlatformTikTok,
		PlatformYouTube, PlatformPinterest, PlatformBluesky, PlatformMastodon,
		PlatformTelegram, PlatformDiscord, PlatformGoogleBusiness,
	}
}
