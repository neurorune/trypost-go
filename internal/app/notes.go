package app

import (
	"context"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// Notes carry mentions as markup: @[user:<uuid>] for a member and @[everyone]
// for the whole audience. Names are never stored in the body; the resource
// resolves them from the people who can see the post, exactly like upstream
// App\Support\PostNoteMentions.

const noteUUID = `[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`

var (
	noteMentionPattern = regexp.MustCompile(`@\[(?:user:(` + noteUUID + `)|everyone)\]`)
	noteSplitPattern   = regexp.MustCompile(`(@\[(?:user:` + noteUUID + `|everyone)\])`)
	noteUserPattern    = regexp.MustCompile(`^@\[user:(` + noteUUID + `)\]$`)
)

const noteEveryone = "@[everyone]"

type notePerson struct {
	ID       string
	Name     string
	Timezone string
}

// noteAudience lists the members who can see the post's notes: the whole
// workspace, narrowed on a pending approval request to its requester and the
// people who publish directly.
func (s *Server) noteAudience(ctx context.Context, p *Post) []notePerson {
	query := `SELECT u.id, u.name, COALESCE(u.timezone,'UTC')
		 FROM users u JOIN user_workspace uw ON uw.user_id = u.id
		 WHERE uw.workspace_id = ?`
	args := []any{p.WorkspaceID}
	if p.Status == "pending_approval" {
		query += ` AND (u.id = ? OR uw.is_admin <> 0 OR uw.requires_approval = 0)`
		args = append(args, p.ApprovalRequestedBy)
	}
	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	people := []notePerson{}
	for rows.Next() {
		var person notePerson
		if rows.Scan(&person.ID, &person.Name, &person.Timezone) != nil {
			continue
		}
		people = append(people, person)
	}
	sort.SliceStable(people, func(i, j int) bool {
		a, b := strings.ToLower(people[i].Name), strings.ToLower(people[j].Name)
		if a == b {
			return people[i].ID < people[j].ID
		}
		return a < b
	})
	return people
}

func noteMentionIDs(body string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, match := range noteMentionPattern.FindAllStringSubmatch(body, -1) {
		id := strings.ToLower(match[1])
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

// noteWithoutMentionsOutside drops mentions of people who cannot see the post
// so a note never names someone it cannot reach.
func noteWithoutMentionsOutside(body string, people []notePerson) string {
	allowed := map[string]bool{}
	for _, person := range people {
		allowed[strings.ToLower(person.ID)] = true
	}
	return noteMentionPattern.ReplaceAllStringFunc(body, func(match string) string {
		sub := noteUserPattern.FindStringSubmatch(match)
		if sub == nil || allowed[strings.ToLower(sub[1])] {
			return match
		}
		return ""
	})
}

// noteSegments returns the body's text runs with the mention markup kept as
// its own segments, in order. Go's Split drops the separators, so the indexes
// are walked by hand.
func noteSegments(body string) []string {
	matches := noteSplitPattern.FindAllStringIndex(body, -1)
	segments := make([]string, 0, len(matches)*2+1)
	last := 0
	for _, match := range matches {
		if match[0] > last {
			segments = append(segments, body[last:match[0]])
		}
		segments = append(segments, body[match[0]:match[1]])
		last = match[1]
	}
	if last < len(body) {
		segments = append(segments, body[last:])
	}
	return segments
}

// noteParts splits a body into text and mention segments so the editor never
// has to read the markup itself.
func noteParts(body string, people []notePerson) []any {
	names := map[string]string{}
	for _, person := range people {
		names[strings.ToLower(person.ID)] = person.Name
	}
	segments := noteSegments(body)
	parts := make([]any, 0, len(segments))
	for _, segment := range segments {
		if segment == "" {
			continue
		}
		if segment == noteEveryone {
			parts = append(parts, map[string]any{"type": "everyone"})
			continue
		}
		if sub := noteUserPattern.FindStringSubmatch(segment); sub != nil {
			id := strings.ToLower(sub[1])
			var name any
			if found, ok := names[id]; ok {
				name = found
			}
			parts = append(parts, map[string]any{"type": "mention", "id": id, "name": name})
			continue
		}
		parts = append(parts, map[string]any{"type": "text", "text": segment})
	}
	return parts
}

// noteReactionSummary groups a note's reactions by emoji in the order each
// emoji was first used, with who reacted.
func (s *Server) noteReactionSummary(ctx context.Context, noteID string) []any {
	rows, err := s.db.Query(ctx,
		`SELECT r.emoji, r.user_id, COALESCE(u.name,'')
		 FROM post_note_reactions r LEFT JOIN users u ON u.id = r.user_id
		 WHERE r.post_note_id = ? ORDER BY r.created_at, r.id`, noteID)
	if err != nil {
		return []any{}
	}
	defer rows.Close()
	order := []string{}
	users := map[string][]any{}
	counts := map[string]int{}
	for rows.Next() {
		var emoji, userID, name string
		if rows.Scan(&emoji, &userID, &name) != nil {
			continue
		}
		if _, ok := users[emoji]; !ok {
			order = append(order, emoji)
		}
		users[emoji] = append(users[emoji], map[string]any{"id": userID, "name": name})
		counts[emoji]++
	}
	out := make([]any, 0, len(order))
	for _, emoji := range order {
		out = append(out, map[string]any{
			"emoji": emoji, "count": counts[emoji], "users": users[emoji],
		})
	}
	return out
}

func (s *Server) noteResource(ctx context.Context, p *Post, id, body, userID, created, updated string) map[string]any {
	return s.noteResourceFor(ctx, s.noteAudience(ctx, p), id, body, userID, created, updated)
}

func (s *Server) noteResourceFor(ctx context.Context, people []notePerson, id, body, userID, created, updated string) map[string]any {
	names := map[string]string{}
	for _, person := range people {
		names[strings.ToLower(person.ID)] = person.Name
	}
	mentions := []any{}
	for _, mentionID := range noteMentionIDs(body) {
		name, ok := names[mentionID]
		var value any
		if ok {
			value = name
		}
		mentions = append(mentions, map[string]any{"id": mentionID, "name": value})
	}
	var user any
	if userID != "" {
		if author, err := s.userByID(ctx, userID); err == nil {
			user = map[string]any{"id": author.ID, "name": author.Name, "photo_url": nil}
		}
	}
	return map[string]any{
		"id": id, "body": body, "user_id": nullableString(userID),
		"mentions": mentions, "parts": noteParts(body, people),
		"reactions":  s.noteReactionSummary(ctx, id),
		"created_at": isoOrNil(created), "updated_at": isoOrNil(updated),
		"user": user,
	}
}

func noteBodyTooLong(body string) bool {
	return utf8.RuneCountInString(body) > 2000
}
