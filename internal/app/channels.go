package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

func (s *Server) channelsPage(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	networkFilter := queryIDs(r, "networks")
	accounts, err := s.socialAccounts(r.Context(), ws.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	rows := []any{}
	networks := map[string]bool{}
	total := 0
	for i := range accounts {
		a := &accounts[i]
		if search != "" {
			hay := strings.ToLower(a.DisplayName + " " + a.Username)
			if !strings.Contains(hay, strings.ToLower(search)) {
				continue
			}
		}
		if len(networkFilter) > 0 && !containsString(networkFilter, platformNetwork(a.Platform)) {
			continue
		}
		total++
		rows = append(rows, s.channelListRow(r.Context(), a, u.WeekStartsOn))
	}
	for _, a := range accounts {
		networks[platformNetwork(a.Platform)] = true
	}
	netList := make([]string, 0, len(networks))
	for n := range networks {
		netList = append(netList, n)
	}
	sort.Strings(netList)
	page := queryInt(r, "page", 1)
	props := map[string]any{
		"connectedChannels": connectedChannelsPaginator(s.baseURL(r), page, total, pageSlice(rows, page, 25)),
		"total":             total,
		"networks":          netList,
		"filters":           map[string]any{"search": search, "networks": networkFilter},
	}
	s.renderWith(w, r, sessionFrom(r.Context()), u, "settings/workspace/Channels", props, renderOptions{
		Merge:  []string{"connectedChannels.data"},
		Scroll: map[string]any{"connectedChannels": scrollPagination("page", page, lastPage(total, 25))},
	})
}

// connectedChannelsPaginator emits the minimal paginator shape the channels
// settings list reads: data, links and a meta block.
func connectedChannelsPaginator(baseURL string, page, total int, data []any) map[string]any {
	return scrollPage(baseURL, page, 25, total, data, "page")
}

func pageURLFor(baseURL, param string, page int) string {
	u := baseURL
	sep := "?"
	if strings.Contains(u, "?") {
		sep = "&"
	}
	return u + sep + param + "=" + itoa(page)
}

func (s *Server) channelSettings(w http.ResponseWriter, r *http.Request) {
	a, ok := s.channelFor(w, r)
	if !ok {
		return
	}
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	others, _ := s.socialAccounts(r.Context(), ws.ID)
	otherList := []any{}
	for i := range others {
		o := &others[i]
		if o.ID == a.ID || strings.TrimSpace(o.PostingSchedule) == "" {
			continue
		}
		otherList = append(otherList, map[string]any{
			"id": o.ID, "display_name": nullableString(o.DisplayName),
			"username": nullableString(o.Username), "platform": o.Platform,
			"avatar_url": nullableString(o.AvatarURL), "verified_badge": o.verifiedBadge(),
		})
	}
	props := map[string]any{
		"channel":       s.socialAccountResource(r.Context(), a),
		"schedule":      channelScheduleState(a),
		"timezones":     s.timezoneOptions(),
		"otherChannels": otherList,
	}
	s.render(w, r, sessionFrom(r.Context()), u, "channels/Settings", props)
}

func channelScheduleState(a *SocialAccount) map[string]any {
	goal := nullableIntString(a.PostingGoal)
	return map[string]any{
		"timezone":         timezoneOrUTC(a.Timezone),
		"posting_goal":     goal,
		"posting_schedule": jsonText(a.PostingSchedule),
	}
}

func (s *Server) channelGrid(w http.ResponseWriter, r *http.Request) {
	a, ok := s.channelFor(w, r)
	if !ok {
		return
	}
	if platformNetwork(a.Platform) != "instagram" {
		http.NotFound(w, r)
		return
	}
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	_ = ws
	rows, _ := s.db.Query(r.Context(),
		`SELECT id, content, media, COALESCE(published_at,''), content_type
		 FROM posts WHERE social_account_id = ? AND status = 'published'
		 ORDER BY published_at DESC`, a.ID)
	tiles := []any{}
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var id, content, media, published, contentType string
			if rows.Scan(&id, &content, &media, &published, &contentType) != nil {
				continue
			}
			kind := "single"
			items := []any{}
			var list []map[string]any
			if json.Unmarshal([]byte(media), &list) == nil {
				for _, m := range list {
					items = append(items, m)
				}
			}
			if contentType == "reel" || contentType == "video" {
				kind = "reel"
			} else if len(items) > 1 {
				kind = "carousel"
			}
			tiles = append(tiles, map[string]any{
				"id": id, "published_at": isoOrNil(published), "kind": kind, "items": items,
			})
		}
	}
	props := map[string]any{
		"channel": s.channelHeader(a, u.WeekStartsOn),
		"posts":   scrollPage(s.baseURL(r), 1, 25, len(tiles), tiles, "page"),
	}
	s.renderWith(w, r, sessionFrom(r.Context()), u, "channels/Grid", props, renderOptions{
		Merge:  []string{"posts.data"},
		Scroll: map[string]any{"posts": scrollPagination("page", 1, 1)},
	})
}

func (s *Server) channelInsights(w http.ResponseWriter, r *http.Request) {
	a, ok := s.channelFor(w, r)
	if !ok {
		return
	}
	u, _, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	network := platformNetwork(a.Platform)
	supported := network != "linkedin" && network != "telegram" && network != "discord" && network != "google_business"
	props := map[string]any{
		"channel":   s.channelHeader(a, u.WeekStartsOn),
		"supported": supported,
	}
	if supported {
		report := analyticsReport(r, []string{a.ID})
		props["sortableMetrics"] = channelSortableMetrics()
		props["contentTypes"] = contentTypeOptions(a.Platform)
		props["filters"] = map[string]any{
			"range":    queryDefault(r, "range", "30d"),
			"start":    report["range"].(map[string]any)["start"],
			"end":      report["range"].(map[string]any)["end"],
			"period":   queryDefault(r, "period", "current"),
			"sort":     "reactions",
			"labels":   queryIDs(r, "labels"),
			"untagged": queryBool(r, "untagged"),
			"types":    queryIDs(r, "types"),
		}
		props["publications"] = paginate(s.baseURL(r), 1, 10, 0, []any{}, "page")
		props["report"] = report
		props["availableMetrics"] = availableChannelMetrics(a.Platform)
		props["sync"] = map[string]any{"metrics_days": 30}
		props["labels"] = s.labelsBrief(r.Context(), u.CurrentWorkspaceID)
	}
	s.render(w, r, sessionFrom(r.Context()), u, "channels/Insights", props)
}

func channelSortableMetrics() []string {
	return []string{"reactions", "comments", "engagement_rate", "views", "impressions", "shares", "saves", "reach"}
}

// availableChannelMetrics is what ChannelMetrics would offer with no snapshots:
// the follower and post series every network reports.
func availableChannelMetrics(_ string) []string {
	return []string{"followers", "posts"}
}

// contentTypeOptions lists the composer post types a network accepts.
func contentTypeOptions(platform string) []any {
	byPlatform := map[string][]string{
		"instagram":          {"instagram_feed", "instagram_reel", "instagram_story"},
		"instagram-facebook": {"instagram_feed", "instagram_reel", "instagram_story"},
		"linkedin":           {"linkedin_post"},
		"linkedin-page":      {"linkedin_page_post"},
		"facebook":           {"facebook_post", "facebook_reel", "facebook_story"},
		"tiktok":             {"tiktok_video", "tiktok_photo"},
		"youtube":            {"youtube_short"},
		"x":                  {"x_post", "x_poll"},
		"threads":            {"threads_post", "threads_ghost_post", "threads_poll"},
		"pinterest":          {"pinterest_pin", "pinterest_video_pin", "pinterest_carousel"},
		"bluesky":            {"bluesky_post"},
		"mastodon":           {"mastodon_post", "mastodon_poll"},
		"telegram":           {"telegram_post"},
		"discord":            {"discord_message"},
		"google-business":    {"google_business_post"},
	}
	labels := map[string]string{
		"instagram_feed": "Feed Post", "instagram_reel": "Reel", "instagram_story": "Story",
		"linkedin_post": "Post", "linkedin_page_post": "Post", "facebook_post": "Post",
		"facebook_reel": "Reel", "facebook_story": "Story", "tiktok_video": "Video",
		"tiktok_photo": "Photos", "youtube_short": "Short", "x_post": "Post", "x_poll": "Poll",
		"threads_post": "Post", "threads_ghost_post": "Ghost Post", "threads_poll": "Poll",
		"pinterest_pin": "Pin", "pinterest_video_pin": "Video Pin", "pinterest_carousel": "Carousel",
		"bluesky_post": "Post", "mastodon_post": "Post", "mastodon_poll": "Poll",
		"telegram_post": "Post", "discord_message": "Message", "google_business_post": "Post",
	}
	out := []any{}
	for _, key := range byPlatform[platform] {
		out = append(out, map[string]any{"value": key, "label": labels[key]})
	}
	return out
}

// analyticsWindow is the report period the query string asks for.
type analyticsWindow struct {
	preset string
	start  time.Time
	end    time.Time
}

func analyticsWindowFor(r *http.Request) analyticsWindow {
	now := timeNow()
	end := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	preset := queryDefault(r, "range", "30d")
	days := 30
	switch preset {
	case "7d":
		days = 7
	case "90d":
		days = 90
	case "custom":
		if start, err := time.Parse("2006-01-02", r.URL.Query().Get("start")); err == nil {
			if finish, err := time.Parse("2006-01-02", r.URL.Query().Get("end")); err == nil && !finish.Before(start) {
				return analyticsWindow{preset: preset, start: start, end: finish}
			}
		}
		preset = "30d"
	}
	return analyticsWindow{preset: preset, start: end.AddDate(0, 0, -(days - 1)), end: end}
}

// analyticsReport is the empty report a self-hosted workspace sees before any
// analytics are collected. Its shape mirrors BuildWorkspaceAnalyticsReport.
func analyticsReport(r *http.Request, accountIDs []string) map[string]any {
	win := analyticsWindowFor(r)
	prevEnd := win.start.AddDate(0, 0, -1)
	prevStart := prevEnd.AddDate(0, 0, -29)
	series := func() map[string]any { return map[string]any{"value": nil, "previous": nil, "change": nil} }

	followerSeries := []any{}
	for day := win.start; !day.After(win.end); day = day.AddDate(0, 0, 1) {
		followerSeries = append(followerSeries, map[string]any{
			"date":     day.Format("2006-01-02"),
			"accounts": []any{},
		})
	}
	buckets := []any{}
	for day := win.start; !day.After(win.end); {
		last := day.AddDate(0, 0, 6)
		if last.After(win.end) {
			last = win.end
		}
		buckets = append(buckets, map[string]any{
			"start":    day.Format("2006-01-02"),
			"end":      last.Format("2006-01-02"),
			"accounts": []any{},
			"total":    0,
		})
		day = last.AddDate(0, 0, 1)
	}

	coverage := []any{}
	targetSince := timeNow().UTC().AddDate(-1, 0, 0).Format("2006-01-02T15:04:05.000000Z")
	for _, id := range accountIDs {
		coverage = append(coverage,
			map[string]any{
				"social_account_id": id, "collector": "publication_backfill", "status": "failed",
				"target_since": targetSince, "oldest_reached_at": nil, "high_watermark_at": nil,
				"last_success_at": nil, "last_error_category": "malformed",
			},
			map[string]any{
				"social_account_id": id, "collector": "publication_discovery", "status": "pending",
				"target_since": nil, "oldest_reached_at": nil, "high_watermark_at": nil,
				"last_success_at": nil, "last_error_category": nil,
			},
		)
	}

	return map[string]any{
		"bounds":         map[string]any{"min": nil, "max": nil},
		"range":          map[string]any{"start": win.start.Format("2006-01-02"), "end": win.end.Format("2006-01-02")},
		"previous_range": map[string]any{"start": prevStart.Format("2006-01-02"), "end": prevEnd.Format("2006-01-02")},
		"summary": map[string]any{
			"posts":     map[string]any{"value": 0, "previous": 0, "change": nil},
			"followers": series(), "net_followers": series(), "reactions": series(),
			"comments": series(), "engagement_rate": series(), "views": series(),
			"impressions": series(), "clicks": series(), "reposts": series(),
			"quotes": series(), "reach": series(), "saves": series(), "shares": series(),
			"watch_time_minutes": series(), "average_watch_time_seconds": series(),
			"follows_gained": series(),
		},
		"followers": map[string]any{
			"total": nil, "accounts": []any{}, "series": followerSeries,
		},
		"posts": map[string]any{
			"resolution": "weekly", "total": 0, "accounts": []any{}, "buckets": buckets,
		},
		"top_posts":   map[string]any{"reactions": []any{}, "comments": []any{}},
		"performance": []any{},
		"coverage":    coverage,
	}
}

// emptyAnalyticsReport keeps the old call shape for callers with no accounts.
func emptyAnalyticsReport() map[string]any {
	return analyticsReport(&http.Request{URL: &url.URL{}}, nil)
}

// --- posting schedule actions ----------------------------------------------

func (s *Server) channelScheduleUpdate(w http.ResponseWriter, r *http.Request) {
	a, ws, ok := s.channelAction(w, r)
	if !ok {
		return
	}
	_ = ws
	var in map[string]any
	_ = decodeJSONBody(r, &in)
	if raw, ok := in["posting_schedule"]; ok {
		_ = updatePostingSchedule(s, r.Context(), a, raw, in)
	}
	writeJSON(w, channelScheduleState(a))
}

func updatePostingSchedule(s *Server, ctx context.Context, a *SocialAccount, raw any, in map[string]any) error {
	days := normalizeSchedule(raw)
	goal := intField(in, "posting_goal")
	_, hasGoal := in["posting_goal"]
	timezone := stringField(in, "timezone")
	now := nowISO()
	sets := []string{"posting_schedule = ?", "updated_at = ?"}
	args := []any{jsonString(days), now}
	if hasGoal {
		sets = append(sets, "posting_goal = ?")
		args = append(args, goal)
		a.PostingGoal = itoaOrEmpty(goal)
	}
	if timezone != "" {
		sets = append(sets, "timezone = ?")
		args = append(args, timezone)
		a.Timezone = timezone
	}
	args = append(args, a.ID)
	if _, err := s.db.Exec(ctx, `UPDATE social_accounts SET `+strings.Join(sets, ", ")+` WHERE id = ?`, args...); err != nil {
		return err
	}
	a.PostingSchedule = jsonString(days)
	return nil
}

func (s *Server) channelScheduleCopy(w http.ResponseWriter, r *http.Request) {
	a, _, ok := s.channelAction(w, r)
	if !ok {
		return
	}
	from := formValue(r, "from")
	if from == "" {
		var in map[string]any
		_ = decodeJSONBody(r, &in)
		from = stringField(in, "from")
	}
	src, err := s.socialAccountByID(r.Context(), from)
	if err != nil || src.WorkspaceID != a.WorkspaceID {
		writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{"message": "Unknown channel."})
		return
	}
	now := nowISO()
	_, _ = s.db.Exec(r.Context(),
		`UPDATE social_accounts SET posting_schedule = ?, timezone = ?, posting_goal = ?, updated_at = ? WHERE id = ?`,
		src.PostingSchedule, src.Timezone, nullableIntString(src.PostingGoal), now, a.ID)
	a.PostingSchedule, a.Timezone, a.PostingGoal = src.PostingSchedule, src.Timezone, src.PostingGoal
	writeJSON(w, channelScheduleState(a))
}

func (s *Server) channelScheduleGenerate(w http.ResponseWriter, r *http.Request) {
	a, _, ok := s.channelAction(w, r)
	if !ok {
		return
	}
	var in map[string]any
	_ = decodeJSONBody(r, &in)
	goal := intField(in, "goal")
	if goal <= 0 {
		goal = 3
	}
	loc := loadLocation(a.Timezone)
	_ = loc
	days := make([]scheduleDay, 7)
	times := []string{"09:00", "12:00", "15:00", "18:00", "20:00"}
	for d := 0; d < 7; d++ {
		days[d] = scheduleDay{Day: d, Enabled: true, Times: []string{}}
	}
	for i := 0; i < goal; i++ {
		day := i % 5 // Monday through Friday
		days[day].Times = append(days[day].Times, times[i%len(times)])
	}
	_ = updatePostingSchedule(s, r.Context(), a, scheduleToAny(days), map[string]any{"posting_goal": goal})
	writeJSON(w, channelScheduleState(a))
}

func scheduleToAny(days []scheduleDay) []any {
	out := make([]any, len(days))
	for i, d := range days {
		out[i] = map[string]any{"day": d.Day, "enabled": d.Enabled, "times": d.Times}
	}
	return out
}

func normalizeSchedule(raw any) []any {
	out := make([]any, 0, 7)
	list, _ := raw.([]any)
	for i := 0; i < 7; i++ {
		entry := map[string]any{"day": i, "enabled": true, "times": []any{}}
		if i < len(list) {
			if m, ok := list[i].(map[string]any); ok {
				if v, ok := m["enabled"].(bool); ok {
					entry["enabled"] = v
				}
				if v, ok := m["times"].([]any); ok {
					entry["times"] = v
				}
				if v, ok := m["day"].(float64); ok {
					entry["day"] = int(v)
				}
			}
		}
		out = append(out, entry)
	}
	return out
}

func (s *Server) channelAction(w http.ResponseWriter, r *http.Request) (*SocialAccount, *Workspace, bool) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return nil, nil, false
	}
	_ = u
	a, err := s.socialAccountByID(r.Context(), r.PathValue("account"))
	if err != nil || a.WorkspaceID != ws.ID {
		http.NotFound(w, r)
		return nil, nil, false
	}
	return a, ws, true
}

func (s *Server) channelDisconnect(w http.ResponseWriter, r *http.Request) {
	a, _, ok := s.channelAction(w, r)
	if !ok {
		return
	}
	now := nowISO()
	_, _ = s.db.Exec(r.Context(),
		`UPDATE social_accounts SET status = 'disconnected', disconnected_at = ?, updated_at = ? WHERE id = ?`,
		now, now, a.ID)
	flash(sessionFrom(r.Context()), "Channel disconnected.", "success")
	redirectBack(w, r, "/settings/workspace/channels")
}

func itoaOrEmpty(n int) string {
	if n <= 0 {
		return ""
	}
	return itoa(n)
}

func intField(in map[string]any, key string) int {
	if in == nil {
		return 0
	}
	switch v := in[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case string:
		n := 0
		for _, c := range v {
			if c < '0' || c > '9' {
				break
			}
			n = n*10 + int(c-'0')
		}
		return n
	}
	return 0
}
