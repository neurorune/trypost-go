package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Post mirrors the columns of the posts table the card and composer read. The
// nullable columns stay strings, with "" meaning SQL NULL.
type Post struct {
	ID                    string
	WorkspaceID           string
	UserID                string
	Content               string
	Media                 string
	Status                string
	ScheduledAt           string
	PublishedAt           string
	CreatedAt             string
	UpdatedAt             string
	CreatedVia            string
	RepurposeItemID       string
	ScheduleMode          string
	PostGroupID           string
	RecurrenceInterval    sql.NullInt64
	RecurrenceFrequency   string
	RecurrenceRemaining   sql.NullInt64
	RecurrenceAnchorAt    string
	RecurrenceOriginAt    string
	Origin                string
	ApprovalRequestedAt   string
	ApprovedBy            string
	ApprovedAt            string
	ApprovalQueuePosition string
	ApprovalRequestedBy   string
	SocialAccountID       string
	PublishStatus         string
	Platform              string
	ContentType           string
	PlatformName          string
	PlatformUsername      string
	Meta                  string
	PlatformPostID        string
	PlatformURL           string
	ErrorMessage          string
	ErrorContext          string
	ThreadReplyIDs        string
	SubmittedAt           string
	RetryAt               string
	CalendarAt            string
	NotesCount            int
	GroupPostsCount       int
}

const postColumns = `id, workspace_id, COALESCE(user_id,''), COALESCE(content,''), COALESCE(media,''),
	status, COALESCE(scheduled_at,''), COALESCE(published_at,''), COALESCE(created_at,''),
	COALESCE(updated_at,''), COALESCE(created_via,''), COALESCE(repurpose_item_id,''),
	COALESCE(schedule_mode,''), COALESCE(post_group_id,''), recurrence_interval,
	COALESCE(recurrence_frequency,''), recurrence_remaining, COALESCE(recurrence_anchor_at,''),
	COALESCE(recurrence_origin_at,''), COALESCE(origin,'trypost'), COALESCE(approval_requested_at,''),
	COALESCE(approved_by,''), COALESCE(approved_at,''), COALESCE(approval_queue_position,''),
	COALESCE(approval_requested_by,''), COALESCE(social_account_id,''), COALESCE(publish_status,'pending'),
	COALESCE(platform,''), COALESCE(content_type,''), COALESCE(platform_name,''),
	COALESCE(platform_username,''), COALESCE(meta,''), COALESCE(platform_post_id,''),
	COALESCE(platform_url,''), COALESCE(error_message,''), COALESCE(error_context,''),
	COALESCE(thread_reply_ids,''), COALESCE(submitted_at,''), COALESCE(retry_at,'')`

func scanPost(scan func(...any) error) (*Post, error) {
	p := &Post{}
	err := scan(&p.ID, &p.WorkspaceID, &p.UserID, &p.Content, &p.Media,
		&p.Status, &p.ScheduledAt, &p.PublishedAt, &p.CreatedAt,
		&p.UpdatedAt, &p.CreatedVia, &p.RepurposeItemID,
		&p.ScheduleMode, &p.PostGroupID, &p.RecurrenceInterval,
		&p.RecurrenceFrequency, &p.RecurrenceRemaining, &p.RecurrenceAnchorAt,
		&p.RecurrenceOriginAt, &p.Origin, &p.ApprovalRequestedAt,
		&p.ApprovedBy, &p.ApprovedAt, &p.ApprovalQueuePosition,
		&p.ApprovalRequestedBy, &p.SocialAccountID, &p.PublishStatus,
		&p.Platform, &p.ContentType, &p.PlatformName,
		&p.PlatformUsername, &p.Meta, &p.PlatformPostID,
		&p.PlatformURL, &p.ErrorMessage, &p.ErrorContext,
		&p.ThreadReplyIDs, &p.SubmittedAt, &p.RetryAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Server) postByID(ctx context.Context, id string) (*Post, error) {
	row := s.db.QueryRow(ctx, `SELECT `+postColumns+` FROM posts WHERE id = ?`, id)
	return scanPost(row.Scan)
}

// loadPosts runs one card query and decorates the results like
// BuildPublishPageProps::cardQuery + decorate.
func (s *Server) loadPosts(ctx context.Context, query string, args ...any) ([]*Post, error) {
	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Post
	for rows.Next() {
		p, err := scanPost(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// postCard renders the PostCardResource shape. The card deliberately omits the
// hidden columns (error_context, connection warnings and bookkeeping stamps).
func (s *Server) postCard(ctx context.Context, p *Post, accounts map[string]map[string]any) map[string]any {
	notesCount := p.NotesCount
	if notesCount == 0 {
		_ = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM post_notes WHERE post_id = ?`, p.ID).Scan(&notesCount)
	}
	groupCount := p.GroupPostsCount
	if groupCount == 0 && p.PostGroupID != "" {
		_ = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM posts WHERE post_group_id = ?`, p.PostGroupID).Scan(&groupCount)
	}

	card := map[string]any{
		"id":                        p.ID,
		"workspace_id":              p.WorkspaceID,
		"user_id":                   nullableString(p.UserID),
		"content":                   p.Content,
		"media":                     jsonText(p.Media),
		"status":                    p.Status,
		"scheduled_at":              isoOrNil(p.ScheduledAt),
		"published_at":              isoOrNil(p.PublishedAt),
		"created_at":                isoOrNil(p.CreatedAt),
		"updated_at":                isoOrNil(p.UpdatedAt),
		"created_via":               nullableString(p.CreatedVia),
		"repurpose_item_id":         nullableString(p.RepurposeItemID),
		"schedule_mode":             nullableString(p.ScheduleMode),
		"post_group_id":             nullableString(p.PostGroupID),
		"recurrence_interval":       nullInt(p.RecurrenceInterval),
		"recurrence_frequency":      nullableString(p.RecurrenceFrequency),
		"recurrence_remaining":      nullInt(p.RecurrenceRemaining),
		"recurrence_anchor_at":      isoOrNil(p.RecurrenceAnchorAt),
		"recurrence_origin_at":      isoOrNil(p.RecurrenceOriginAt),
		"origin":                    p.Origin,
		"approval_requested_at":     isoOrNil(p.ApprovalRequestedAt),
		"approved_by":               nullableString(p.ApprovedBy),
		"approved_at":               isoOrNil(p.ApprovedAt),
		"approval_queue_position":   nullableString(p.ApprovalQueuePosition),
		"approval_requested_by":     nullableString(p.ApprovalRequestedBy),
		"social_account_id":         nullableString(p.SocialAccountID),
		"publish_status":            p.PublishStatus,
		"platform":                  nullableString(p.Platform),
		"content_type":              nullableString(p.ContentType),
		"platform_name":             nullableString(p.PlatformName),
		"platform_username":         nullableString(p.PlatformUsername),
		"meta":                      jsonText(p.Meta),
		"platform_post_id":          nullableString(p.PlatformPostID),
		"platform_url":              nullableString(p.PlatformURL),
		"error_message":             nullableString(p.ErrorMessage),
		"thread_reply_ids":          jsonText(p.ThreadReplyIDs),
		"submitted_at":              isoOrNil(p.SubmittedAt),
		"retry_at":                  isoOrNil(p.RetryAt),
		"notes_count":               notesCount,
		"group_posts_count":         groupCount,
		"can_delete":                !blocksDeletion(p.Status),
		"failure":                   failureOf(p.ErrorContext),
		"youtube_thumbnail_warning": nil,
	}

	if p.SocialAccountID != "" {
		if cached, ok := accounts[p.SocialAccountID]; ok {
			card["social_account"] = cached
		} else if a, err := s.socialAccountByID(ctx, p.SocialAccountID); err == nil {
			model := s.socialAccountModel(ctx, a)
			if accounts != nil {
				accounts[a.ID] = model
			}
			card["social_account"] = model
		} else {
			card["social_account"] = nil
		}
	} else {
		card["social_account"] = nil
	}

	if p.UserID != "" {
		var name string
		if err := s.db.QueryRow(ctx, `SELECT name FROM users WHERE id = ?`, p.UserID).Scan(&name); err == nil {
			card["user"] = map[string]any{"id": p.UserID, "name": name, "photo_url": nil}
		} else {
			card["user"] = nil
		}
	} else {
		card["user"] = nil
	}

	labels := s.labelsForPost(ctx, p.ID)
	card["labels"] = labels

	if p.CalendarAt != "" {
		card["calendar_at"] = isoOrNil(p.CalendarAt)
	}
	return card
}

func (s *Server) labelsForPost(ctx context.Context, postID string) []any {
	rows, err := s.db.Query(ctx,
		`SELECT l.id, l.workspace_id, l.name, l.color, COALESCE(l.created_at,''), COALESCE(l.updated_at,'')
		 FROM workspace_labels l JOIN post_workspace_label pl ON pl.workspace_label_id = l.id
		 WHERE pl.post_id = ? ORDER BY l.name`, postID)
	if err != nil {
		return []any{}
	}
	defer rows.Close()
	out := []any{}
	for rows.Next() {
		var id, wid, name, color, created, updated string
		if rows.Scan(&id, &wid, &name, &color, &created, &updated) != nil {
			continue
		}
		out = append(out, map[string]any{
			"id": id, "workspace_id": wid, "name": name, "color": color,
			"created_at": isoOrNil(created), "updated_at": isoOrNil(updated), "deleted_at": nil,
			"pivot": map[string]any{"post_id": postID, "workspace_label_id": id},
		})
	}
	return out
}

func (s *Server) postCards(ctx context.Context, posts []*Post) []any {
	accounts := map[string]map[string]any{}
	out := make([]any, 0, len(posts))
	for _, p := range posts {
		out = append(out, s.postCard(ctx, p, accounts))
	}
	return out
}

func blocksDeletion(status string) bool {
	return status == "publishing" || status == "published" || status == "failed"
}

func failureOf(raw string) any {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return nil
	}
	var m map[string]any
	if json.Unmarshal([]byte(raw), &m) != nil {
		return nil
	}
	category, _ := m["category"].(string)
	failedAt, _ := m["failed_at"].(string)
	if category == "" && failedAt == "" {
		return nil
	}
	return map[string]any{"category": nullableString(category), "failed_at": nullableString(failedAt)}
}

func isoOrNil(raw string) any {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	t, ok := parseTime(raw)
	if !ok {
		return raw
	}
	return iso(t)
}

func nullInt(v sql.NullInt64) any {
	if !v.Valid {
		return nil
	}
	return v.Int64
}

// --- filters and page props -------------------------------------------------

type publishFilters struct {
	LabelIDs          []string
	Untagged          bool
	RequestedChannels []string
	ChannelIDs        []string
	Timezone          string
	Status            string
}

func (s *Server) filtersFor(r *http.Request, u *User, channel *SocialAccount) publishFilters {
	f := publishFilters{
		LabelIDs: queryIDs(r, "labels"),
		Untagged: queryBool(r, "untagged"),
		Timezone: strings.TrimSpace(r.URL.Query().Get("tz")),
	}
	if channel != nil {
		f.ChannelIDs = []string{channel.ID}
	} else {
		f.RequestedChannels = queryIDs(r, "channels")
		if len(f.RequestedChannels) > 0 {
			f.ChannelIDs = f.RequestedChannels
		}
	}
	if !s.knownTimezone(f.Timezone) {
		f.Timezone = u.Timezone
	}
	if f.Timezone == "" {
		f.Timezone = "UTC"
	}
	return f
}

func (f publishFilters) prop() map[string]any {
	return map[string]any{
		"labels":   f.LabelIDs,
		"untagged": f.Untagged,
		"channels": f.RequestedChannels,
	}
}

func (s *Server) knownTimezone(name string) bool {
	raw, ok := s.static["timezones"].([]any)
	if !ok {
		return false
	}
	for _, item := range raw {
		if m, ok := item.(map[string]any); ok && m["value"] == name {
			return true
		}
	}
	return false
}

func (s *Server) timezoneOptions() any { return s.static["timezones"] }

type postScope struct {
	WorkspaceID string
	ChannelIDs  []string
	LabelIDs    []string
	Untagged    bool
}

// where builds the shared workspace/channel/label predicate. It returns the SQL
// fragment and the arguments in order.
func (sc postScope) where() (string, []any) {
	parts := []string{"p.workspace_id = ?"}
	args := []any{sc.WorkspaceID}
	if len(sc.ChannelIDs) > 0 {
		placeholders := make([]string, len(sc.ChannelIDs))
		for i, id := range sc.ChannelIDs {
			placeholders[i] = "?"
			args = append(args, id)
		}
		parts = append(parts, "p.social_account_id IN ("+strings.Join(placeholders, ",")+")")
	}
	if len(sc.LabelIDs) > 0 {
		placeholders := make([]string, len(sc.LabelIDs))
		for i, id := range sc.LabelIDs {
			placeholders[i] = "?"
			args = append(args, id)
		}
		parts = append(parts, "EXISTS (SELECT 1 FROM post_workspace_label pl WHERE pl.post_id = p.id AND pl.workspace_label_id IN ("+strings.Join(placeholders, ",")+"))")
	}
	if sc.Untagged {
		parts = append(parts, "NOT EXISTS (SELECT 1 FROM post_workspace_label pl2 WHERE pl2.post_id = p.id)")
	}
	return strings.Join(parts, " AND "), args
}

func (s *Server) scopedPosts(ctx context.Context, sc postScope, extra string, extraArgs []any, order string, limit, offset int) ([]*Post, int, error) {
	where, args := sc.where()
	if extra != "" {
		where += " AND " + extra
		args = append(args, extraArgs...)
	}
	var total int
	if err := s.db.QueryRow(ctx, `SELECT COUNT(*) FROM posts p WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	q := `SELECT ` + postColumns + ` FROM posts p WHERE ` + where
	if order != "" {
		q += " ORDER BY " + order
	}
	if limit > 0 {
		q += " LIMIT " + strconv.Itoa(limit) + " OFFSET " + strconv.Itoa(offset)
	}
	posts, err := s.loadPosts(ctx, q, args...)
	return posts, total, err
}

// --- calendar ---------------------------------------------------------------

func (s *Server) calendar(w http.ResponseWriter, r *http.Request) {
	s.calendarPage(w, r, nil, r.PathValue("view"))
}

func (s *Server) channelCalendar(w http.ResponseWriter, r *http.Request) {
	a, ok := s.channelFor(w, r)
	if !ok {
		return
	}
	s.calendarPage(w, r, a, r.PathValue("view"))
}

func (s *Server) calendarPage(w http.ResponseWriter, r *http.Request, channel *SocialAccount, view string) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	f := s.filtersFor(r, u, channel)
	if view != "days" && view != "week" && view != "month" {
		view = "week"
	}
	status := r.URL.Query().Get("status")
	if status != "drafts" && status != "scheduled" && status != "sent" {
		status = "all"
	}
	f.Status = status
	loc := loadLocation(f.Timezone)
	now := time.Now().In(loc)
	today := startOfDay(now)
	weekStart := startOfWeek(today, u.WeekStartsOn)
	monthDate := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, loc)
	dayStart := today
	if d, ok := parseDateIn(r.URL.Query().Get("week"), loc); ok {
		weekStart = startOfWeek(d, u.WeekStartsOn)
	}
	if d, ok := parseDateIn(r.URL.Query().Get("month"), loc); ok {
		monthDate = time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, loc)
	}
	if d, ok := parseDateIn(r.URL.Query().Get("day"), loc); ok {
		dayStart = d
	}

	var rangeStart, rangeEnd time.Time
	switch view {
	case "month":
		rangeStart = startOfWeek(monthDate, u.WeekStartsOn)
		last := monthDate.AddDate(0, 1, -1)
		rangeEnd = endOfDay(endOfWeek(last, u.WeekStartsOn))
	case "days":
		rangeStart = dayStart
		rangeEnd = endOfDay(dayStart.AddDate(0, 0, 2))
	default:
		rangeStart = weekStart
		rangeEnd = endOfDay(endOfWeek(weekStart, u.WeekStartsOn))
	}

	sent := status == "sent"
	where := "((p.status IN ('published','failed') AND p.published_at IS NOT NULL AND p.published_at BETWEEN ? AND ?)"
	baseArgs := []any{dbISO(rangeStart), dbISO(rangeEnd)}
	if sent {
		where += ") OR 1=0)"
	} else {
		where += " OR (p.status NOT IN ('published','failed') AND p.scheduled_at BETWEEN ? AND ?))"
		baseArgs = append(baseArgs, dbISO(rangeStart), dbISO(rangeEnd))
	}
	switch status {
	case "drafts":
		where = "(p.status = 'draft' AND p.scheduled_at BETWEEN ? AND ?)"
	case "scheduled":
		where = "(p.status IN ('scheduled','publishing') AND p.scheduled_at BETWEEN ? AND ?)"
	case "sent":
		where = "(p.status IN ('published','failed') AND p.published_at BETWEEN ? AND ?)"
	}
	if status != "all" {
		baseArgs = []any{dbISO(rangeStart), dbISO(rangeEnd)}
	}

	posts, _, err := s.scopedPosts(r.Context(), postScope{
		WorkspaceID: ws.ID, ChannelIDs: f.ChannelIDs, LabelIDs: f.LabelIDs, Untagged: f.Untagged,
	}, where, baseArgs, "CASE WHEN p.status IN ('published','failed') THEN p.published_at ELSE p.scheduled_at END, p.id", 0, 0)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	grouped := map[string][]any{}
	accounts := map[string]map[string]any{}
	for _, p := range posts {
		at := p.ScheduledAt
		if (p.Status == "published" || p.Status == "failed") && p.PublishedAt != "" {
			at = p.PublishedAt
		}
		if at == "" {
			continue
		}
		p.CalendarAt = at
		key := dayKeyIn(mustTime(at), loc)
		grouped[key] = append(grouped[key], s.postCard(r.Context(), p, accounts))
	}

	props := map[string]any{
		"workspace":        s.workspaceDetail(r.Context(), ws),
		"scope":            scopeOf(channel),
		"channel":          s.channelHeader(channel, u.WeekStartsOn),
		"posts":            grouped,
		"currentDay":       dayStart.Format("2006-01-02"),
		"currentWeekStart": weekStart.Format("2006-01-02"),
		"currentMonth":     monthDate.Format("2006-01-02"),
		"view":             view,
		"displayTimezone":  f.Timezone,
		"timezones":        s.timezoneOptions(),
		"labels":           s.labelsBrief(r.Context(), ws.ID),
		"filters":          withStatus(f.prop(), status),
		"filterAccounts":   s.filterAccounts(r.Context(), ws.ID, channel),
		"slots":            s.calendarSlots(r.Context(), ws, channel, f, rangeStart, rangeEnd),
	}
	opts := renderOptions{}
	// Upstream only sends the undated drafts when the panel is open; the page
	// uses the prop's presence to decide whether to show the panel.
	if queryBool(r, "undated") {
		undated, _, _ := s.scopedPosts(r.Context(), postScope{
			WorkspaceID: ws.ID, ChannelIDs: f.ChannelIDs, LabelIDs: f.LabelIDs, Untagged: f.Untagged,
		}, "(p.status = 'draft' AND (p.scheduled_at IS NULL OR p.scheduled_at = ''))", nil, "p.updated_at DESC", 0, 0)
		undatedCards := []any{}
		for _, p := range undated {
			undatedCards = append(undatedCards, s.postCard(r.Context(), p, accounts))
		}
		undatedPage := queryInt(r, "page", 1)
		props["undatedDrafts"] = scrollPage(s.baseURL(r), undatedPage, 25, len(undatedCards), pageSlice(undatedCards, undatedPage, 25), "page")
		opts.Merge = []string{"undatedDrafts.data"}
		opts.Scroll = map[string]any{"undatedDrafts": scrollPagination("page", undatedPage, lastPage(len(undatedCards), 25))}
	}
	s.renderWith(w, r, sessionFrom(r.Context()), u, "posts/Calendar", props, opts)
}

func (s *Server) calendarSlots(ctx context.Context, ws *Workspace, channel *SocialAccount, f publishFilters, from, to time.Time) map[string]any {
	if to.Before(time.Now()) {
		return map[string]any{}
	}
	channels, err := s.socialAccounts(ctx, ws.ID)
	if err != nil {
		return map[string]any{}
	}
	if channel != nil {
		channels = []SocialAccount{*channel}
	} else if len(f.ChannelIDs) > 0 {
		filtered := make([]SocialAccount, 0, len(channels))
		for _, a := range channels {
			if containsString(f.ChannelIDs, a.ID) {
				filtered = append(filtered, a)
			}
		}
		channels = filtered
	}
	if len(f.LabelIDs) > 0 || f.Untagged {
		return map[string]any{}
	}
	out := map[string]any{}
	loc := loadLocation(f.Timezone)
	for _, a := range channels {
		for _, slot := range s.slotsBetween(a, time.Now().Add(time.Minute), to) {
			if slot.Before(from) {
				continue
			}
			key := dayKeyIn(slot, loc)
			list, _ := out[key].([]any)
			list = append(list, map[string]any{
				"at":         iso(slot),
				"channel_id": a.ID,
				"queueable":  true,
			})
			out[key] = list
		}
	}
	return out
}

// --- board ------------------------------------------------------------------

func (s *Server) board(w http.ResponseWriter, r *http.Request) {
	s.boardPage(w, r, nil)
}

func (s *Server) channelBoard(w http.ResponseWriter, r *http.Request) {
	a, ok := s.channelFor(w, r)
	if !ok {
		return
	}
	s.boardPage(w, r, a)
}

func (s *Server) boardPage(w http.ResponseWriter, r *http.Request, channel *SocialAccount) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	f := s.filtersFor(r, u, channel)
	accounts, _ := s.socialAccounts(r.Context(), ws.ID)
	labels := s.labelsBrief(r.Context(), ws.ID)
	hasChannels := channel != nil || len(accounts) > 0

	groups := []string{"status", "tag", "channel"}
	if channel != nil {
		groups = []string{"status", "tag"}
	}
	group := r.URL.Query().Get("group")
	if !containsString(groups, group) {
		group = "status"
	}

	type column struct {
		key   string
		typ   string
		label map[string]any
		acc   *SocialAccount
	}
	var columns []column
	if hasChannels {
		switch group {
		case "tag":
			filtering := len(f.LabelIDs) > 0 || f.Untagged
			for _, lbl := range labels {
				m := lbl.(map[string]any)
				if filtering && !containsString(f.LabelIDs, m["id"].(string)) {
					continue
				}
				columns = append(columns, column{key: "label_" + m["id"].(string), typ: "label", label: m})
			}
			if !filtering || f.Untagged {
				columns = append(columns, column{key: "untagged", typ: "untagged"})
			}
		case "channel":
			for i := range accounts {
				if len(f.RequestedChannels) > 0 && !containsString(f.RequestedChannels, accounts[i].ID) {
					continue
				}
				columns = append(columns, column{key: "channel_" + accounts[i].ID, typ: "channel", acc: &accounts[i]})
			}
		default:
			for _, key := range []string{"draft", "approvals", "scheduled", "published", "failed"} {
				columns = append(columns, column{key: key, typ: "status"})
			}
		}
	}

	boardColumns := []any{}
	for _, c := range columns {
		item := map[string]any{"key": c.key, "type": c.typ}
		if c.label != nil {
			item["label"] = map[string]any{"id": c.label["id"], "name": c.label["name"], "color": c.label["color"]}
		}
		if c.acc != nil {
			item["channel"] = s.socialAccountResource(r.Context(), c.acc)
		}
		boardColumns = append(boardColumns, item)
	}

	columnsProp := map[string]any{}
	scroll := map[string]any{}
	merge := []string{}
	for _, c := range columns {
		extra := ""
		var extraArgs []any
		order := "p.id"
		switch c.typ {
		case "status":
			switch c.key {
			case "draft":
				extra, order = "p.status = ?", "p.created_at DESC, p.id"
				extraArgs = []any{"draft"}
			case "approvals":
				extra, order = "p.status = ?", "p.scheduled_at, p.id"
				extraArgs = []any{"pending_approval"}
			case "scheduled":
				extra, order = "p.status IN (?,?)", "p.scheduled_at, p.id"
				extraArgs = []any{"scheduled", "publishing"}
			case "published":
				extra, order = "p.status = ?", "COALESCE(p.published_at,p.updated_at) DESC, p.id"
				extraArgs = []any{"published"}
			case "failed":
				extra, order = "p.status = ?", "COALESCE(p.published_at,p.updated_at) DESC, p.id"
				extraArgs = []any{"failed"}
			}
		case "label":
			extra, order = "EXISTS (SELECT 1 FROM post_workspace_label pl3 WHERE pl3.post_id = p.id AND pl3.workspace_label_id = ?)", "COALESCE(p.published_at,p.scheduled_at,p.created_at) DESC, p.id"
			extraArgs = []any{strings.TrimPrefix(c.key, "label_")}
		case "untagged":
			extra, order = "NOT EXISTS (SELECT 1 FROM post_workspace_label pl4 WHERE pl4.post_id = p.id)", "COALESCE(p.published_at,p.scheduled_at,p.created_at) DESC, p.id"
		case "channel":
			extra, order = "p.social_account_id = ?", "COALESCE(p.published_at,p.scheduled_at,p.created_at) DESC, p.id"
			extraArgs = []any{c.acc.ID}
		}
		// The tag board ignores its own label filter when grouping by label, as
		// upstream does; keep the other filters.
		scope := postScope{WorkspaceID: ws.ID, ChannelIDs: f.ChannelIDs, LabelIDs: f.LabelIDs, Untagged: f.Untagged}
		if group == "tag" {
			scope.LabelIDs = nil
			scope.Untagged = false
		}
		posts, total, err := s.scopedPosts(r.Context(), scope, extra, extraArgs, order, 25, 0)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		cards := s.postCards(r.Context(), posts)
		lastPage := 1
		if total > 0 {
			lastPage = (total + 24) / 25
		}
		columnsProp[c.key] = paginate(s.baseURL(r), 1, 25, total, cards, c.key+"_page")
		scroll["columns."+c.key] = scrollPagination(c.key+"_page", 1, lastPage)
		merge = append(merge, "columns."+c.key+".data")
	}

	props := map[string]any{
		"scope":           scopeOf(channel),
		"channel":         s.channelHeader(channel, u.WeekStartsOn),
		"group":           group,
		"groups":          groups,
		"boardColumns":    boardColumns,
		"columns":         columnsProp,
		"displayTimezone": f.Timezone,
		"timezones":       s.timezoneOptions(),
		"labels":          labels,
		"filters":         f.prop(),
		"filterAccounts":  s.filterAccounts(r.Context(), ws.ID, channel),
		"hasChannels":     hasChannels,
	}
	s.renderWith(w, r, sessionFrom(r.Context()), u, "posts/Board", props, renderOptions{Merge: merge, Scroll: scroll})
}

// --- publish list -----------------------------------------------------------

func (s *Server) scheduleIndex(w http.ResponseWriter, r *http.Request) {
	s.publishPage(w, r, nil)
}

func (s *Server) channelPublish(w http.ResponseWriter, r *http.Request) {
	a, ok := s.channelFor(w, r)
	if !ok {
		return
	}
	s.publishPage(w, r, a)
}

func (s *Server) publishPage(w http.ResponseWriter, r *http.Request, channel *SocialAccount) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	f := s.filtersFor(r, u, channel)
	// A details or notes link opens its post regardless of the tab, so the
	// tab follows the focused post when the visitor did not pick one.
	focusNotesID := requestUUID(r, "notes")
	focusPostID := requestUUID(r, "post")
	focusForTab := focusNotesID
	if focusForTab == "" {
		focusForTab = focusPostID
	}
	tab := r.URL.Query().Get("tab")
	if tab == "" && focusForTab != "" {
		if focused, err := s.postByID(r.Context(), focusForTab); err == nil && focused.WorkspaceID == ws.ID {
			switch focused.Status {
			case "pending_approval":
				tab = "approvals"
			case "draft":
				tab = "drafts"
			case "published", "failed":
				tab = "sent"
			default:
				tab = "queue"
			}
		}
	}
	if tab != "drafts" && tab != "sent" && tab != "approvals" {
		tab = "queue"
	}
	scope := postScope{WorkspaceID: ws.ID, ChannelIDs: f.ChannelIDs, LabelIDs: f.LabelIDs, Untagged: f.Untagged}

	counts := map[string]int{}
	for _, t := range []struct {
		key  string
		cond string
		args []any
	}{
		{"queue", "p.status IN (?,?)", []any{"scheduled", "publishing"}},
		{"drafts", "p.status = ?", []any{"draft"}},
		{"sent", "p.status IN (?,?)", []any{"published", "failed"}},
		{"approvals", "p.status = ?", []any{"pending_approval"}},
	} {
		where, args := scope.where()
		where += " AND " + t.cond
		args = append(args, t.args...)
		var n int
		_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM posts p WHERE `+where, args...).Scan(&n)
		counts[t.key] = n
	}

	page := queryInt(r, "page", 1)
	if page < 1 {
		page = 1
	}
	extra, extraArgs, order := "", []any{}, "p.id"
	switch tab {
	case "drafts":
		extra, order = "p.status = ?", "CASE WHEN p.scheduled_at IS NULL THEN 0 ELSE 1 END, p.scheduled_at, p.created_at DESC, p.id"
		extraArgs = []any{"draft"}
	case "approvals":
		extra, order = "p.status = ?", "p.approval_queue_position, p.id"
		extraArgs = []any{"pending_approval"}
	case "sent":
		extra, order = "p.status IN (?,?)", "COALESCE(p.published_at,p.updated_at) DESC, p.id"
		extraArgs = []any{"published", "failed"}
	default:
		extra, order = "p.status = ?", "p.scheduled_at, p.id"
		extraArgs = []any{"scheduled"}
	}
	// A details or notes link pins the list to that post, like upstream.
	if focusForTab != "" {
		if extra != "" {
			extra = "(" + extra + ") AND p.id = ?"
		} else {
			extra = "p.id = ?"
		}
		extraArgs = append(extraArgs, focusForTab)
	}
	posts, total, err := s.scopedPosts(r.Context(), scope, extra, extraArgs, order, 25, (page-1)*25)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	cards := s.postCards(r.Context(), posts)
	lastPage := 1
	if total > 0 {
		lastPage = (total + 24) / 25
	}
	paginator := paginate(s.baseURL(r), page, 25, total, cards, "page")

	accounts, _ := s.socialAccounts(r.Context(), ws.ID)
	hasQueueSlots := false
	for _, a := range accounts {
		if channel != nil && a.ID != channel.ID {
			continue
		}
		if a.PostingSchedule != "" && a.PostingSchedule != "null" {
			hasQueueSlots = true
		}
	}

	queue := map[string]any{"days": []any{}, "pending": []any{}, "publishing": []any{}, "queueDays": 14, "maxQueueDays": 90}
	if tab == "queue" {
		channels := accounts
		if channel != nil {
			channels = []SocialAccount{*channel}
		} else if len(f.ChannelIDs) > 0 {
			filtered := make([]SocialAccount, 0, len(channels))
			for _, a := range channels {
				if containsString(f.ChannelIDs, a.ID) {
					filtered = append(filtered, a)
				}
			}
			channels = filtered
		}
		queue = s.queueView(r.Context(), ws, channels, f, tab == "queue")
	}

	hasData := total > 0 || (tab == "queue" && (len(queue["days"].([]any)) > 0 || len(queue["pending"].([]any)) > 0))
	hasData = hasData || counts[tab] > 0

	openDetailsID, openNotesID, highlightNoteID, postNotes := s.publishFocusProps(r, ws.ID, focusNotesID, focusPostID)

	props := map[string]any{
		"workspace":             s.workspaceDetail(r.Context(), ws),
		"scope":                 scopeOf(channel),
		"channel":               s.channelHeader(channel, u.WeekStartsOn),
		"tab":                   tab,
		"counts":                counts,
		"displayTimezone":       f.Timezone,
		"timezones":             s.timezoneOptions(),
		"labels":                s.labelsBrief(r.Context(), ws.ID),
		"filters":               f.prop(),
		"filterAccounts":        s.filterAccounts(r.Context(), ws.ID, channel),
		"hasData":               hasData,
		"hasQueueSlots":         hasQueueSlots,
		"posts":                 paginator,
		"queue":                 queue,
		"openComposer":          r.URL.Query().Get("edit") != "",
		"openComposerAssistant": queryBool(r, "assistant"),
		"openPostNotesId":       openNotesID,
		"highlightNoteId":       highlightNoteID,
		"postNotes":             postNotes,
		"openPostDetailsId":     openDetailsID,
		"authUserId":            u.ID,
		"editPost":              s.editPost(r.Context(), r.URL.Query().Get("edit")),
	}
	opts := renderOptions{
		Merge:  []string{"posts.data"},
		Scroll: map[string]any{"posts": scrollPagination("page", page, lastPage)},
	}
	if postNotes != nil {
		opts.Merge = append(opts.Merge, "postNotes.data")
		lastNotesPage := 1
		if meta, ok := postNotes["meta"].(map[string]any); ok {
			if v, ok := meta["last_page"].(int); ok {
				lastNotesPage = v
			}
		}
		opts.Scroll["postNotes"] = scrollPagination("notes_cursor", 1, lastNotesPage)
	}
	s.renderWith(w, r, sessionFrom(r.Context()), u, "publish/Index", props, opts)
}

// publishFocusProps resolves the ?post= details overlay and the ?notes=
// thread props for the publish page.
func (s *Server) publishFocusProps(r *http.Request, workspaceID, notesID, postID string) (any, any, any, map[string]any) {
	var details any
	if postID != "" {
		if p, err := s.postByID(r.Context(), postID); err == nil && p.WorkspaceID == workspaceID {
			details = p.ID
		}
	}
	if notesID == "" {
		return details, nil, nil, nil
	}
	p, err := s.postByID(r.Context(), notesID)
	if err != nil || p.WorkspaceID != workspaceID {
		return details, nil, nil, nil
	}
	highlight := any(nil)
	if noteID := requestUUID(r, "note"); noteID != "" {
		var n int
		_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM post_notes WHERE id = ? AND post_id = ?`, noteID, p.ID).Scan(&n)
		if n > 0 {
			highlight = noteID
		}
	}
	var total int
	_ = s.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM post_notes WHERE post_id = ?`, p.ID).Scan(&total)
	rows, err := s.db.Query(r.Context(),
		`SELECT id, body, COALESCE(user_id,''), COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM post_notes WHERE post_id = ? ORDER BY created_at DESC, id DESC LIMIT 26`, p.ID)
	notes := []any{}
	if err == nil {
		people := s.noteAudience(r.Context(), p)
		for rows.Next() {
			var id, body, userID, created, updated string
			if rows.Scan(&id, &body, &userID, &created, &updated) == nil {
				notes = append(notes, s.noteResourceFor(r.Context(), people, id, body, userID, created, updated))
			}
		}
		rows.Close()
	}
	if len(notes) > 25 {
		notes = notes[:25]
	}
	return details, p.ID, highlight, scrollPage(s.baseURL(r), 1, 25, total, notes, "notes_cursor")
}

func (s *Server) queueView(ctx context.Context, ws *Workspace, channels []SocialAccount, f publishFilters, withSlots bool) map[string]any {
	loc := loadLocation(f.Timezone)
	until := time.Now().AddDate(0, 0, 14)
	items := []map[string]any{}
	occupied := map[string]map[int64]bool{}

	scope := postScope{WorkspaceID: ws.ID, LabelIDs: f.LabelIDs, Untagged: f.Untagged}
	if len(channels) > 0 {
		ids := make([]string, len(channels))
		for i := range channels {
			ids[i] = channels[i].ID
		}
		scope.ChannelIDs = ids
	}
	posts, _, err := s.scopedPosts(ctx, scope,
		"p.status IN (?,?) AND p.scheduled_at BETWEEN ? AND ?",
		[]any{"scheduled", "publishing", dbISO(time.Now()), dbISO(until)},
		"p.scheduled_at, p.id", 0, 0)
	if err == nil {
		for _, p := range posts {
			if p.SocialAccountID == "" || p.ScheduledAt == "" {
				continue
			}
			if occupied[p.SocialAccountID] == nil {
				occupied[p.SocialAccountID] = map[int64]bool{}
			}
			t := mustTime(p.ScheduledAt)
			occupied[p.SocialAccountID][t.Unix()] = true
			if p.Status == "scheduled" {
				items = append(items, map[string]any{
					"type": "post", "at": iso(t), "channel_id": p.SocialAccountID, "post_id": p.ID,
				})
			}
		}
	}
	if withSlots && len(f.LabelIDs) == 0 && !f.Untagged {
		for _, a := range channels {
			for _, slot := range s.slotsBetween(a, time.Now().Add(time.Minute), until) {
				if occupied[a.ID][slot.Unix()] {
					continue
				}
				items = append(items, map[string]any{
					"type": "slot", "at": iso(slot), "channel_id": a.ID, "post_id": nil,
				})
			}
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i]["at"].(string) == items[j]["at"].(string) {
			return items[i]["type"].(string) < items[j]["type"].(string)
		}
		return items[i]["at"].(string) < items[j]["at"].(string)
	})
	days := []any{}
	var current string
	var dayItems []any
	for _, item := range items {
		key := dayKeyIn(mustTime(item["at"].(string)), loc)
		if key != current {
			if current != "" {
				days = append(days, map[string]any{"date": current, "items": dayItems})
			}
			current = key
			dayItems = []any{}
		}
		dayItems = append(dayItems, item)
	}
	if current != "" {
		days = append(days, map[string]any{"date": current, "items": dayItems})
	}

	pending, _, _ := s.scopedPosts(ctx, scope,
		"p.status = ? AND p.schedule_mode = ? AND p.scheduled_at > ?",
		[]any{"pending_approval", "queue", dbISO(time.Now())}, "p.scheduled_at, p.id", 25, 0)
	publishing, _, _ := s.scopedPosts(ctx, scope, "p.status = ?", []any{"publishing"}, "p.scheduled_at, p.id", 25, 0)

	return map[string]any{
		"days":         days,
		"pending":      s.postCards(ctx, pending),
		"publishing":   s.postCards(ctx, publishing),
		"queueDays":    14,
		"maxQueueDays": 90,
	}
}

func (s *Server) editPost(ctx context.Context, id string) any {
	if id == "" {
		return nil
	}
	p, err := s.postByID(ctx, id)
	if err != nil {
		return nil
	}
	return s.postCard(ctx, p, map[string]map[string]any{})
}

// --- workspace context helpers ---------------------------------------------

func (s *Server) workspaceContext(w http.ResponseWriter, r *http.Request) (*User, *Workspace, bool) {
	// Public API requests carry a workspace-scoped bearer token instead of a
	// browser session. Resolve it first so shared handlers behave the same.
	if strings.HasPrefix(r.URL.Path, "/api/v1/") {
		if p, err := s.resolveAPIToken(r.Context(), r); err == nil {
			return p.User, p.Workspace, true
		}
	}
	u, ok := s.requireUser(w, r)
	if !ok {
		return nil, nil, false
	}
	ws, err := s.currentWorkspace(r.Context(), u)
	if err != nil {
		sess := sessionFrom(r.Context())
		if sess != nil {
			sess.Errors = map[string]string{"workspace": "No workspace selected."}
		}
		http.Redirect(w, r, "/workspaces", http.StatusFound)
		return nil, nil, false
	}
	return u, ws, true
}

func (s *Server) channelFor(w http.ResponseWriter, r *http.Request) (*SocialAccount, bool) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return nil, false
	}
	a, err := s.socialAccountByID(r.Context(), r.PathValue("account"))
	if err != nil || a.WorkspaceID != ws.ID {
		http.NotFound(w, r)
		return nil, false
	}
	return a, true
}

func scopeOf(channel *SocialAccount) string {
	if channel != nil {
		return "channel"
	}
	return "all"
}

func (s *Server) filterAccounts(ctx context.Context, workspaceID string, channel *SocialAccount) []any {
	if channel != nil {
		return []any{}
	}
	accounts, _ := s.socialAccounts(ctx, workspaceID)
	out := make([]any, 0, len(accounts))
	for i := range accounts {
		out = append(out, s.socialAccountResource(ctx, &accounts[i]))
	}
	return out
}

func withStatus(m map[string]any, status string) map[string]any {
	m["status"] = status
	return m
}

func (s *Server) labelsBrief(ctx context.Context, workspaceID string) []any {
	rows, err := s.db.Query(ctx,
		`SELECT id, name, color FROM workspace_labels WHERE workspace_id = ? ORDER BY name`, workspaceID)
	if err != nil {
		return []any{}
	}
	defer rows.Close()
	out := []any{}
	for rows.Next() {
		var id, name, color string
		if rows.Scan(&id, &name, &color) == nil {
			out = append(out, map[string]any{"id": id, "name": name, "color": color})
		}
	}
	return out
}

// --- date helpers -----------------------------------------------------------

func startOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func endOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 999999999, t.Location())
}

func dayIndex(t time.Time) int {
	// Posting schedules are Sunday=0 through Saturday=6, like Carbon.
	return int(t.Weekday())
}

func weekStartIndex(weekStartsOn string) int {
	switch weekStartsOn {
	case "sunday":
		return 0
	case "saturday":
		return 6
	default:
		return 1
	}
}

func startOfWeek(t time.Time, weekStartsOn string) time.Time {
	start := weekStartIndex(weekStartsOn)
	delta := (int(t.Weekday()) - start + 7) % 7
	d := t.AddDate(0, 0, -delta)
	return startOfDay(d)
}

func endOfWeek(t time.Time, weekStartsOn string) time.Time {
	return startOfWeek(t, weekStartsOn).AddDate(0, 0, 6)
}

func parseDateIn(raw string, loc *time.Location) (time.Time, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, false
	}
	t, err := time.ParseInLocation("2006-01-02", raw, loc)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

func mustTime(raw string) time.Time {
	if t, ok := parseTime(raw); ok {
		return t
	}
	return time.Now().UTC()
}

// --- posting schedule -------------------------------------------------------

type scheduleDay struct {
	Day     int      `json:"day"`
	Enabled bool     `json:"enabled"`
	Times   []string `json:"times"`
}

func parseSchedule(raw string) []scheduleDay {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return nil
	}
	var days []scheduleDay
	if json.Unmarshal([]byte(raw), &days) != nil || len(days) != 7 {
		return nil
	}
	return days
}

// slotsBetween lists enabled slots in a channel's zone between from and until.
func (s *Server) slotsBetween(a SocialAccount, from, until time.Time) []time.Time {
	days := parseSchedule(a.PostingSchedule)
	if len(days) == 0 || !until.After(from) {
		return nil
	}
	loc := loadLocation(a.Timezone)
	if a.Timezone == "" {
		loc = time.UTC
	}
	start := from.In(loc)
	end := until.In(loc)
	cursor := startOfDay(start)
	var out []time.Time
	for !cursor.After(end) {
		entry := days[dayIndex(cursor)]
		if entry.Enabled {
			for _, clock := range entry.Times {
				parts := strings.Split(clock, ":")
				if len(parts) != 2 {
					continue
				}
				hour, _ := strconv.Atoi(parts[0])
				minute, _ := strconv.Atoi(parts[1])
				slot := time.Date(cursor.Year(), cursor.Month(), cursor.Day(), hour, minute, 0, 0, loc)
				if slot.After(from) && !slot.After(until) {
					out = append(out, slot.UTC())
				}
			}
		}
		cursor = cursor.AddDate(0, 0, 1)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Before(out[j]) })
	return out
}

func (s *Server) nextSlot(a SocialAccount, after time.Time) (time.Time, bool) {
	slots := s.slotsBetween(a, after, after.AddDate(0, 0, 120))
	if len(slots) == 0 {
		return time.Time{}, false
	}
	return slots[0], true
}

// --- post actions -----------------------------------------------------------

type destinationInput struct {
	SocialAccountID string         `json:"social_account_id"`
	ContentType     string         `json:"content_type"`
	Meta            map[string]any `json:"meta"`
	Content         *string        `json:"content"`
	Media           []any          `json:"media"`
}

type postPayload struct {
	Status           string             `json:"status"`
	Content          string             `json:"content"`
	Media            []any              `json:"media"`
	ScheduledAt      string             `json:"scheduled_at"`
	Queue            string             `json:"queue"`
	QueueSlot        string             `json:"queue_slot"`
	LabelIDs         []string           `json:"label_ids"`
	Destinations     []destinationInput `json:"destinations"`
	RecoverPostID    string             `json:"recover_post_id"`
	ContentType      string             `json:"content_type"`
	Meta             map[string]any     `json:"meta"`
	SaveForReconnect bool               `json:"save_for_reconnect"`
}

func decodePostPayload(r *http.Request) (postPayload, error) {
	var in postPayload
	if err := decodeJSONBody(r, &in); err != nil {
		return in, err
	}
	// Inertia still posts HTML forms for a few actions; fill from the form.
	if in.Status == "" {
		in.Status = r.PostFormValue("status")
	}
	if in.Content == "" && len(in.Destinations) == 0 {
		in.Content = r.PostFormValue("content")
	}
	if len(in.LabelIDs) == 0 {
		in.LabelIDs = queryIDs(r, "label_ids")
	}
	return in, nil
}

func (s *Server) postCreate(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	in, err := decodePostPayload(r)
	if err != nil {
		http.Error(w, "Invalid post.", http.StatusUnprocessableEntity)
		return
	}
	if len(in.Destinations) == 0 {
		sess := sessionFrom(r.Context())
		if sess != nil {
			sess.Errors = map[string]string{"destinations": "Select at least one channel."}
		}
		redirectBack(w, r, "/schedule/calendar")
		return
	}
	if _, err := s.createPosts(r.Context(), u, ws, in, "web"); err != nil {
		s.serverError(w, r, err)
		return
	}
	flash(sessionFrom(r.Context()), "Post saved.", "success")
	target := "/schedule/calendar"
	if in.Status == "scheduled" || in.Status == "publishing" {
		target = "/schedule?tab=queue"
	} else if in.Status == "draft" {
		target = "/schedule?tab=drafts"
	}
	redirectBack(w, r, target)
}

// createPosts writes one row per destination. The web composer, the public API
// and MCP all go through it, so scheduling, queueing and approval behave the
// same whichever surface created the post.
func (s *Server) createPosts(ctx context.Context, u *User, ws *Workspace, in postPayload, via string) ([]string, error) {
	if len(in.Destinations) == 0 {
		return nil, fmt.Errorf("select at least one channel")
	}
	if in.Status != "draft" && in.Status != "scheduled" && in.Status != "publishing" {
		in.Status = "draft"
	}

	groupID := ""
	if len(in.Destinations) > 1 {
		groupID = newID()
	}
	_, requiresApproval, _ := s.workspaceMembership(ctx, u.ID, ws.ID)
	now := nowISO()
	ids := make([]string, 0, len(in.Destinations))
	for _, dest := range in.Destinations {
		account, err := s.socialAccountByID(ctx, dest.SocialAccountID)
		if err != nil || account.WorkspaceID != ws.ID {
			return nil, fmt.Errorf("channel %s was not found in this workspace", dest.SocialAccountID)
		}
		content := in.Content
		if dest.Content != nil {
			content = *dest.Content
		}
		media := in.Media
		if dest.Media != nil {
			media = dest.Media
		}
		status := in.Status
		scheduledAt := ""
		scheduleMode := "custom"
		if status == "scheduled" {
			switch {
			case in.QueueSlot != "":
				scheduledAt = in.QueueSlot
				scheduleMode = "queue"
			case in.Queue != "":
				scheduleMode = "queue"
				if slot, ok := s.nextSlot(*account, time.Now()); ok {
					scheduledAt = iso(slot)
				} else if in.ScheduledAt != "" {
					scheduledAt = in.ScheduledAt
				}
			default:
				scheduledAt = in.ScheduledAt
				if scheduledAt == "" {
					if slot, ok := s.nextSlot(*account, time.Now()); ok {
						scheduledAt = iso(slot)
					}
				}
			}
		} else if status != "publishing" {
			status = "draft"
		}
		// Members who need approval queue the post instead of scheduling it.
		// It keeps its requested time so approving can schedule it as asked.
		if requiresApproval && (status == "scheduled" || status == "publishing") {
			if status == "publishing" {
				scheduledAt = ""
			}
			status = "pending_approval"
		}
		meta := jsonString(dest.Meta)
		if dest.Meta == nil {
			meta = ""
		}
		postID := newID()
		if in.RecoverPostID != "" {
			if legacy, err := s.postByID(ctx, in.RecoverPostID); err == nil && legacy.WorkspaceID == ws.ID {
				postID = legacy.ID
			}
		}
		_, err = s.db.Exec(ctx,
			`INSERT INTO posts (id, workspace_id, user_id, content, media, status, scheduled_at, created_at,
			 updated_at, created_via, schedule_mode, post_group_id, origin, social_account_id, publish_status,
			 meta, content_type)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			postID, ws.ID, u.ID, content, jsonString(media), status, strOrNil(scheduledAt), now, now,
			via, scheduleMode, strOrNil(groupID), "trypost", account.ID, "pending",
			strOrNil(meta), strOrNil(dest.ContentType))
		if err != nil {
			return nil, err
		}
		s.syncPostLabels(ctx, postID, in.LabelIDs, ws.ID)
		ids = append(ids, postID)
	}
	return ids, nil
}

func (s *Server) postUpdate(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	_, requiresApproval, _ := s.workspaceMembership(r.Context(), u.ID, ws.ID)
	p, err := s.postByID(r.Context(), r.PathValue("post"))
	if err != nil || p.WorkspaceID != ws.ID {
		http.NotFound(w, r)
		return
	}
	if p.Status == "published" || p.Status == "failed" || p.Status == "publishing" {
		flash(sessionFrom(r.Context()), "This post can no longer be edited.", "danger")
		redirectBack(w, r, "/schedule")
		return
	}
	in, err := decodePostPayload(r)
	if err != nil {
		http.Error(w, "Invalid post.", http.StatusUnprocessableEntity)
		return
	}
	status := in.Status
	if status != "draft" && status != "scheduled" && status != "publishing" {
		status = p.Status
	}
	content := in.Content
	if content == "" && r.PostFormValue("content") == "" && len(in.Destinations) == 0 {
		content = p.Content
	}
	scheduledAt := p.ScheduledAt
	scheduleMode := p.ScheduleMode
	if status == "draft" {
		scheduledAt = ""
		scheduleMode = "custom"
	} else if status == "scheduled" {
		if in.QueueSlot != "" {
			scheduledAt = in.QueueSlot
			scheduleMode = "queue"
		} else if in.Queue != "" {
			scheduleMode = "queue"
			if a, err := s.socialAccountByID(r.Context(), p.SocialAccountID); err == nil {
				if slot, ok := s.nextSlot(*a, time.Now()); ok {
					scheduledAt = iso(slot)
				}
			}
		} else if in.ScheduledAt != "" {
			scheduledAt = in.ScheduledAt
			scheduleMode = "custom"
		}
	}
	if requiresApproval && (status == "scheduled" || status == "publishing") {
		if status == "publishing" {
			scheduledAt = ""
		}
		status = "pending_approval"
	}
	meta := p.Meta
	if in.Meta != nil {
		meta = jsonString(in.Meta)
	}
	contentType := p.ContentType
	if in.ContentType != "" {
		contentType = in.ContentType
	}
	_, err = s.db.Exec(r.Context(),
		`UPDATE posts SET content = ?, media = ?, status = ?, scheduled_at = ?, updated_at = ?,
		 schedule_mode = ?, meta = ?, content_type = ? WHERE id = ?`,
		content, jsonString(in.Media), status, strOrNil(scheduledAt), nowISO(),
		scheduleMode, strOrNil(meta), strOrNil(contentType), p.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if status == "publishing" {
		s.anchorRecurrence(r.Context(), p)
	}
	if in.LabelIDs != nil {
		s.syncPostLabels(r.Context(), p.ID, in.LabelIDs, ws.ID)
	}
	flash(sessionFrom(r.Context()), "Post updated.", "success")
	redirectBack(w, r, "/schedule")
}

// anchorRecurrence remembers which occurrence a publish-now consumed, so the
// next post of the series keeps the original rhythm. It is only meaningful for
// a post that carries a recurrence rule and still has its old scheduled time.
func (s *Server) anchorRecurrence(ctx context.Context, p *Post) {
	if p.RecurrenceFrequency == "" || !p.RecurrenceInterval.Valid ||
		p.RecurrenceAnchorAt != "" || p.ScheduledAt == "" {
		return
	}
	_, _ = s.db.Exec(ctx,
		`UPDATE posts SET recurrence_anchor_at = ? WHERE id = ? AND recurrence_anchor_at IS NULL`,
		p.ScheduledAt, p.ID)
}

func (s *Server) postSchedule(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	p, err := s.postByID(r.Context(), r.PathValue("post"))
	if err != nil || p.WorkspaceID != ws.ID {
		http.NotFound(w, r)
		return
	}
	if p.Status == "pending_approval" {
		flash(sessionFrom(r.Context()), "This post is waiting for approval.", "danger")
		redirectBack(w, r, "/schedule")
		return
	}
	if blocksDeletion(p.Status) {
		flash(sessionFrom(r.Context()), "This post can no longer be rescheduled.", "danger")
		redirectBack(w, r, "/schedule")
		return
	}
	var in struct {
		Action      string `json:"action"`
		ScheduledAt string `json:"scheduled_at"`
		QueueSlot   bool   `json:"queue_slot"`
	}
	_ = decodeJSONBody(r, &in)
	if in.Action == "" {
		in.Action = r.PostFormValue("action")
	}
	if in.ScheduledAt == "" {
		in.ScheduledAt = r.PostFormValue("scheduled_at")
	}
	status, scheduledAt, mode := p.Status, p.ScheduledAt, p.ScheduleMode
	switch in.Action {
	case "draft":
		status, scheduledAt, mode = "draft", "", "custom"
	case "publish_now":
		status, scheduledAt = "publishing", nowISO()
	case "queue_next", "queue_top":
		status, mode = "scheduled", "queue"
		if a, err := s.socialAccountByID(r.Context(), p.SocialAccountID); err == nil {
			if slot, ok := s.nextSlot(*a, time.Now()); ok {
				scheduledAt = iso(slot)
			}
		}
	case "reschedule":
		status, scheduledAt = "scheduled", in.ScheduledAt
		if in.QueueSlot {
			mode = "queue"
		} else {
			mode = "custom"
		}
	}
	now := nowISO()
	_, err = s.db.Exec(r.Context(),
		`UPDATE posts SET status = ?, scheduled_at = ?, schedule_mode = ?, updated_at = ? WHERE id = ?`,
		status, strOrNil(scheduledAt), mode, now, p.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if status == "publishing" {
		s.anchorRecurrence(r.Context(), p)
	}
	flash(sessionFrom(r.Context()), "Schedule updated.", "success")
	redirectBack(w, r, "/schedule")
}

func (s *Server) postDelete(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	p, err := s.postByID(r.Context(), r.PathValue("post"))
	if err != nil || p.WorkspaceID != ws.ID {
		http.NotFound(w, r)
		return
	}
	if blocksDeletion(p.Status) {
		flash(sessionFrom(r.Context()), "This post can no longer be deleted.", "danger")
		redirectBack(w, r, "/schedule")
		return
	}
	_, _ = s.db.Exec(r.Context(), `DELETE FROM post_workspace_label WHERE post_id = ?`, p.ID)
	_, _ = s.db.Exec(r.Context(), `DELETE FROM post_notes WHERE post_id = ?`, p.ID)
	_, _ = s.db.Exec(r.Context(), `DELETE FROM posts WHERE id = ?`, p.ID)
	flash(sessionFrom(r.Context()), "Post deleted.", "success")
	redirectBack(w, r, "/schedule")
}

func (s *Server) postDuplicate(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	p, err := s.postByID(r.Context(), r.PathValue("post"))
	if err != nil || p.WorkspaceID != ws.ID {
		http.NotFound(w, r)
		return
	}
	id := newID()
	now := nowISO()
	_, err = s.db.Exec(r.Context(),
		`INSERT INTO posts (id, workspace_id, user_id, content, media, status, scheduled_at, created_at, updated_at,
		 created_via, schedule_mode, origin, social_account_id, publish_status, content_type, meta)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		id, ws.ID, u.ID, p.Content, strOrNil(p.Media), "draft", nil, now, now,
		"web", "custom", "trypost", strOrNil(p.SocialAccountID), "pending", strOrNil(p.ContentType), strOrNil(p.Meta))
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	for _, lbl := range s.labelsForPost(r.Context(), p.ID) {
		m := lbl.(map[string]any)
		_, _ = s.db.Exec(r.Context(), `INSERT INTO post_workspace_label (post_id, workspace_label_id) VALUES (?,?)`,
			id, m["id"].(string))
	}
	flash(sessionFrom(r.Context()), "Post duplicated.", "success")
	http.Redirect(w, r, "/schedule?tab=drafts&edit="+url.QueryEscape(id), http.StatusSeeOther)
}

func (s *Server) postLabels(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	p, err := s.postByID(r.Context(), r.PathValue("post"))
	if err != nil || p.WorkspaceID != ws.ID {
		http.NotFound(w, r)
		return
	}
	var in struct {
		LabelIDs []string `json:"label_ids"`
	}
	_ = decodeJSONBody(r, &in)
	if in.LabelIDs == nil {
		in.LabelIDs = queryIDs(r, "label_ids")
	}
	s.syncPostLabels(r.Context(), p.ID, in.LabelIDs, ws.ID)
	flash(sessionFrom(r.Context()), "Labels updated.", "success")
	redirectBack(w, r, "/schedule")
}

func (s *Server) syncPostLabels(ctx context.Context, postID string, labelIDs []string, workspaceID string) {
	_, _ = s.db.Exec(ctx, `DELETE FROM post_workspace_label WHERE post_id = ?`, postID)
	for _, id := range labelIDs {
		if id == "" {
			continue
		}
		var exists int
		if err := s.db.QueryRow(ctx, `SELECT COUNT(*) FROM workspace_labels WHERE id = ? AND workspace_id = ?`, id, workspaceID).Scan(&exists); err != nil || exists == 0 {
			continue
		}
		_, _ = s.db.Exec(ctx, `INSERT INTO post_workspace_label (post_id, workspace_label_id) VALUES (?,?)`, postID, id)
	}
}

func (s *Server) postShow(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	p, err := s.postByID(r.Context(), r.PathValue("post"))
	if err != nil || p.WorkspaceID != ws.ID {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, s.postCard(r.Context(), p, nil))
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}
