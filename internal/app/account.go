package app

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

var platformNetworks = map[string]string{
	"linkedin":           "linkedin",
	"linkedin-page":      "linkedin",
	"x":                  "x",
	"tiktok":             "tiktok",
	"youtube":            "youtube",
	"facebook":           "facebook",
	"instagram":          "instagram",
	"instagram-facebook": "instagram",
	"threads":            "threads",
	"pinterest":          "pinterest",
	"bluesky":            "bluesky",
	"mastodon":           "mastodon",
	"telegram":           "telegram",
	"discord":            "discord",
	"google_business":    "google_business",
}

var platformLabels = map[string]string{
	"linkedin":           "LinkedIn",
	"linkedin-page":      "LinkedIn Page",
	"x":                  "X",
	"tiktok":             "TikTok",
	"youtube":            "YouTube Shorts",
	"facebook":           "Facebook Page",
	"instagram":          "Instagram",
	"instagram-facebook": "Instagram (Facebook Business)",
	"threads":            "Threads",
	"pinterest":          "Pinterest",
	"bluesky":            "Bluesky",
	"mastodon":           "Mastodon",
	"telegram":           "Telegram",
	"discord":            "Discord",
	"google_business":    "Google Business Profile",
}

func platformNetwork(platform string) string {
	if n, ok := platformNetworks[platform]; ok {
		return n
	}
	return platform
}

func platformLabel(platform string) string {
	if l, ok := platformLabels[platform]; ok {
		return l
	}
	return platform
}

func (a *SocialAccount) displayLabel() string {
	if a.DisplayName != "" {
		return a.DisplayName
	}
	if a.Username != "" {
		return a.Username
	}
	return platformLabel(a.Platform)
}

func (a *SocialAccount) handleLabel() string {
	if a.Username != "" {
		return a.Username
	}
	if a.DisplayName != "" {
		return a.DisplayName
	}
	return platformLabel(a.Platform)
}

func (a *SocialAccount) verifiedBadge() any {
	if a.Platform != "x" {
		return nil
	}
	var meta map[string]any
	if json.Unmarshal([]byte(a.Meta), &meta) != nil {
		return nil
	}
	v, _ := meta["x_verified_type"].(string)
	switch v {
	case "blue", "business", "government":
		return v
	}
	return nil
}

func (a *SocialAccount) profileURL() any {
	username := a.Username
	switch a.Platform {
	case "facebook":
		if username != "" {
			return "https://facebook.com/" + username
		}
		if a.PlatformUserID != "" {
			return "https://facebook.com/" + a.PlatformUserID
		}
		return nil
	case "linkedin":
		if username != "" {
			return "https://linkedin.com/in/" + username
		}
	case "linkedin-page":
		if username != "" {
			return "https://linkedin.com/company/" + username
		}
	case "x":
		if username != "" {
			return "https://x.com/" + username
		}
	case "tiktok":
		if username != "" {
			return "https://tiktok.com/@" + username
		}
	case "instagram", "instagram-facebook":
		if username != "" {
			return "https://instagram.com/" + username
		}
	case "youtube":
		if username != "" {
			return "https://youtube.com/@" + username
		}
	case "threads":
		if username != "" {
			return "https://threads.net/@" + username
		}
	case "bluesky":
		if username != "" {
			return "https://bsky.app/profile/" + username
		}
	case "pinterest":
		if username != "" {
			return "https://pinterest.com/" + username
		}
	case "mastodon":
		var meta map[string]any
		_ = json.Unmarshal([]byte(a.Meta), &meta)
		instance, _ := meta["instance"].(string)
		if username != "" && instance != "" {
			return trimRight(instance, "/") + "/@" + username
		}
	case "telegram":
		if username != "" {
			return "https://t.me/" + username
		}
	case "google_business":
		var meta map[string]any
		_ = json.Unmarshal([]byte(a.Meta), &meta)
		if mapsURI, _ := meta["maps_uri"].(string); mapsURI != "" {
			return mapsURI
		}
	}
	return nil
}

func trimRight(s, cut string) string {
	for len(s) >= len(cut) && s[len(s)-len(cut):] == cut {
		s = s[:len(s)-len(cut)]
	}
	return s
}

func (a *SocialAccount) hasPostingSchedule() bool {
	s := &Server{}
	return len(s.slotsBetween(*a, time.Now(), time.Now().AddDate(0, 0, 120))) > 0
}

// socialAccountModel is the Eloquent model serialization attached to post
// cards: every column except the tokens and meta, plus the appended labels.
func (s *Server) socialAccountModel(_ context.Context, a *SocialAccount) map[string]any {
	return map[string]any{
		"id":                   a.ID,
		"workspace_id":         a.WorkspaceID,
		"platform":             a.Platform,
		"platform_user_id":     a.PlatformUserID,
		"username":             nullableString(a.Username),
		"display_name":         nullableString(a.DisplayName),
		"avatar_url":           nullableString(a.AvatarURL),
		"token_expires_at":     isoOrNil(a.TokenExpiresAt),
		"scopes":               jsonText(a.Scopes),
		"status":               a.Status,
		"error_message":        nullableString(a.ErrorMessage),
		"disconnected_at":      isoOrNil(a.DisconnectedAt),
		"last_used_at":         isoOrNil(a.LastUsedAt),
		"created_at":           isoOrNil(a.CreatedAt),
		"updated_at":           isoOrNil(a.UpdatedAt),
		"last_verified_at":     isoOrNil(a.LastVerifiedAt),
		"timezone":             timezoneOrUTC(a.Timezone),
		"posting_goal":         nullableIntString(a.PostingGoal),
		"posting_schedule":     jsonText(a.PostingSchedule),
		"position":             a.Position,
		"has_posting_schedule": a.hasPostingSchedule(),
		"display_label":        a.displayLabel(),
		"handle_label":         a.handleLabel(),
		"verified_badge":       a.verifiedBadge(),
	}
}

// socialAccountResource matches SocialAccountResource.
func (s *Server) socialAccountResource(_ context.Context, a *SocialAccount) map[string]any {
	return map[string]any{
		"id":                   a.ID,
		"platform":             a.Platform,
		"network":              platformNetwork(a.Platform),
		"platform_user_id":     a.PlatformUserID,
		"username":             nullableString(a.Username),
		"display_name":         nullableString(a.DisplayName),
		"display_label":        a.displayLabel(),
		"handle_label":         a.handleLabel(),
		"avatar_url":           nullableString(a.AvatarURL),
		"verified_badge":       a.verifiedBadge(),
		"profile_url":          a.profileURL(),
		"status":               a.Status,
		"timezone":             timezoneOrUTC(a.Timezone),
		"has_posting_schedule": a.hasPostingSchedule(),
		"error_message":        nullableString(a.ErrorMessage),
		"last_used_at":         isoOrNil(a.LastUsedAt),
		"created_at":           isoOrNil(a.CreatedAt),
	}
}

func nullableIntString(raw string) any {
	if raw == "" {
		return nil
	}
	var n int
	if _, err := fmt.Sscanf(raw, "%d", &n); err != nil {
		return nil
	}
	return n
}

func timezoneOrUTC(tz string) string {
	if tz == "" {
		return "UTC"
	}
	return tz
}

func (s *Server) timezoneOption(name string) map[string]any {
	name = timezoneOrUTC(name)
	label := name
	if i := lastSlash(name); i >= 0 {
		label = name[i+1:]
	}
	label = replaceAll(label, "_", " ")
	loc := loadLocation(name)
	_, offset := time.Now().In(loc).Zone()
	return map[string]any{
		"value":  name,
		"label":  label,
		"offset": gmtOffset(offset / 60),
	}
}

func lastSlash(s string) int {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == '/' {
			return i
		}
	}
	return -1
}

func replaceAll(s, old, new string) string {
	out := ""
	for {
		i := indexOf(s, old)
		if i < 0 {
			return out + s
		}
		out += s[:i] + new
		s = s[i+len(old):]
	}
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func gmtOffset(minutes int) string {
	if minutes == 0 {
		return "GMT"
	}
	sign := "+"
	if minutes < 0 {
		sign = "-"
	}
	abs := minutes
	if abs < 0 {
		abs = -abs
	}
	hours := abs / 60
	rest := abs % 60
	if rest == 0 {
		return "GMT" + sign + itoa(hours)
	}
	mm := itoa(rest)
	if len(mm) == 1 {
		mm = "0" + mm
	}
	return "GMT" + sign + itoa(hours) + ":" + mm
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// postingGoalProgress counts published and scheduled posts in the viewer's
// current week for one channel.
func (s *Server) postingGoalProgress(ctx context.Context, a SocialAccount, weekStart string) map[string]any {
	loc := loadLocation(a.Timezone)
	now := time.Now().In(loc)
	start := startOfWeek(now, weekStart)
	end := start.AddDate(0, 0, 7)
	var sent, scheduled int
	_ = s.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM posts WHERE social_account_id = ? AND status IN ('published','failed') AND published_at >= ? AND published_at < ?`,
		a.ID, dbISO(start), dbISO(end)).Scan(&sent)
	_ = s.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM posts WHERE social_account_id = ? AND status IN ('scheduled','publishing') AND scheduled_at >= ? AND scheduled_at < ?`,
		a.ID, dbISO(start), dbISO(end)).Scan(&scheduled)
	return map[string]any{
		"posting_goal":        nullableIntString(a.PostingGoal),
		"sent_this_week":      sent,
		"scheduled_this_week": scheduled,
	}
}

// channelHeader combines the channel resource with its weekly goal progress and
// whether the network has a profile grid.
func (s *Server) channelHeader(a *SocialAccount, weekStart string) map[string]any {
	if a == nil {
		return nil
	}
	out := s.socialAccountResource(context.Background(), a)
	for k, v := range s.postingGoalProgress(context.Background(), *a, weekStart) {
		out[k] = v
	}
	out["has_grid"] = platformNetwork(a.Platform) == "instagram"
	return out
}

// channelListRow adds the channels-settings decorations.
func (s *Server) channelListRow(ctx context.Context, a *SocialAccount, weekStart string) map[string]any {
	out := s.socialAccountResource(ctx, a)
	out["timezone_option"] = s.timezoneOption(a.Timezone)
	out["posting_times_per_week"] = scheduleSlotCount(a.PostingSchedule)
	progress := s.postingGoalProgress(ctx, *a, weekStart)
	out["posting_goal"] = progress["posting_goal"]
	out["sent_this_week"] = progress["sent_this_week"]
	out["scheduled_this_week"] = progress["scheduled_this_week"]
	return out
}

func scheduleSlotCount(raw string) int {
	days := parseSchedule(raw)
	total := 0
	for _, d := range days {
		if d.Enabled {
			total += len(d.Times)
		}
	}
	return total
}
