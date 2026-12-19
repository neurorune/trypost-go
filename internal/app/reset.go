package app

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ResetPostsOptions controls ResetPosts.
type ResetPostsOptions struct {
	// KeepMedia leaves uploaded media rows and files in place. Posts,
	// labels, notes and reactions are still deleted.
	KeepMedia bool
}

// ResetPostsSummary reports what ResetPosts removed.
type ResetPostsSummary struct {
	Posts             int64
	PostLabels        int64
	PostNotes         int64
	PostNoteReactions int64
	MediaRows         int64
	MediaFiles        int64
	MediaBytes        int64
	Vacuumed          bool
	VacuumError       string
}

type uploadedMedia struct {
	id   string
	path string
}

// ResetPosts empties the post tables and removes uploaded media that no
// surviving idea or feed item refers to. Channels, workspaces, labels, ideas
// and settings are left untouched. SQLite is checkpointed and vacuumed so the
// database file actually shrinks instead of keeping free pages.
func ResetPosts(ctx context.Context, db *DB, cfg Config, opts ResetPostsOptions) (ResetPostsSummary, error) {
	var summary ResetPostsSummary

	referenced, err := referencedMediaPaths(ctx, db, cfg)
	if err != nil {
		return summary, err
	}

	var uploads []uploadedMedia
	if !opts.KeepMedia {
		rows, err := db.Query(ctx, `SELECT id, path FROM medias WHERE collection = 'uploads'`)
		if err != nil {
			return summary, fmt.Errorf("list uploaded media: %w", err)
		}
		for rows.Next() {
			var m uploadedMedia
			if err := rows.Scan(&m.id, &m.path); err != nil {
				rows.Close()
				return summary, err
			}
			uploads = append(uploads, m)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return summary, err
		}
		rows.Close()
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return summary, err
	}
	defer tx.Rollback()

	del := func(query string, args ...any) (int64, error) {
		res, err := tx.ExecContext(ctx, db.rebind(query), args...)
		if err != nil {
			return 0, err
		}
		n, _ := res.RowsAffected()
		return n, nil
	}

	if summary.PostNoteReactions, err = del(`DELETE FROM post_note_reactions`); err != nil {
		return summary, fmt.Errorf("delete post note reactions: %w", err)
	}
	if summary.PostNotes, err = del(`DELETE FROM post_notes`); err != nil {
		return summary, fmt.Errorf("delete post notes: %w", err)
	}
	if summary.PostLabels, err = del(`DELETE FROM post_workspace_label`); err != nil {
		return summary, fmt.Errorf("delete post labels: %w", err)
	}
	if summary.Posts, err = del(`DELETE FROM posts`); err != nil {
		return summary, fmt.Errorf("delete posts: %w", err)
	}

	var removed []uploadedMedia
	for _, m := range uploads {
		rel := normalizeMediaRelPath(cfg, m.path)
		if rel != "" && referenced[rel] {
			continue
		}
		if _, err := del(`DELETE FROM medias WHERE id = ?`, m.id); err != nil {
			return summary, fmt.Errorf("delete media row: %w", err)
		}
		summary.MediaRows++
		removed = append(removed, m)
	}

	if err := tx.Commit(); err != nil {
		return summary, err
	}

	// Delete files only after the rows are committed. A failure here leaves an
	// orphan file, never a database row pointing at a missing file.
	for _, m := range removed {
		size, ok := removeMediaFile(cfg.MediaDir, normalizeMediaRelPath(cfg, m.path))
		if !ok {
			continue
		}
		summary.MediaFiles++
		summary.MediaBytes += size
	}

	summary.Vacuumed, summary.VacuumError = compactAfterReset(ctx, db)
	return summary, nil
}

// referencedMediaPaths collects local media paths that survive the reset.
// Ideas keep their images and feed items keep downloaded covers, even though
// the posts that were created from them are deleted.
func referencedMediaPaths(ctx context.Context, db *DB, cfg Config) (map[string]bool, error) {
	out := map[string]bool{}

	rows, err := db.Query(ctx, `SELECT COALESCE(media, '') FROM ideas`)
	if err != nil {
		return nil, fmt.Errorf("list idea media: %w", err)
	}
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			rows.Close()
			return nil, err
		}
		for _, p := range mediaPathsInJSON(cfg, raw) {
			out[p] = true
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	rows, err = db.Query(ctx,
		`SELECT path FROM medias
		 WHERE (idea_id IS NOT NULL AND idea_id <> '') OR (rss_feed_item_id IS NOT NULL AND rss_feed_item_id <> '')`)
	if err != nil {
		return nil, fmt.Errorf("list attached media: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		if p := normalizeMediaRelPath(cfg, raw); p != "" {
			out[p] = true
		}
	}
	return out, rows.Err()
}

// mediaPathsInJSON reads the path and url fields from a stored media array.
func mediaPathsInJSON(cfg Config, raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return nil
	}
	var list []map[string]any
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return nil
	}
	var out []string
	for _, item := range list {
		for _, key := range []string{"path", "url"} {
			value, _ := item[key].(string)
			if p := normalizeMediaRelPath(cfg, value); p != "" {
				out = append(out, p)
			}
		}
	}
	return out
}

// normalizeMediaRelPath turns a stored path or /storage URL into a relative
// path inside MediaDir. Anything outside that directory is rejected.
func normalizeMediaRelPath(cfg Config, raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if i := strings.IndexAny(raw, "?#"); i >= 0 {
		raw = raw[:i]
	}
	if cfg.PublicURL != "" {
		raw = strings.TrimPrefix(raw, strings.TrimRight(cfg.PublicURL, "/"))
	}
	switch {
	case strings.HasPrefix(raw, "/storage/"):
		raw = strings.TrimPrefix(raw, "/storage/")
	case strings.HasPrefix(raw, "storage/"):
		raw = strings.TrimPrefix(raw, "storage/")
	case strings.HasPrefix(raw, "/"):
		// An absolute path is never a media path; only /storage/... is.
		return ""
	}
	if strings.Contains(raw, "://") || raw == "" || !filepath.IsLocal(raw) {
		return ""
	}
	return filepath.Clean(raw)
}

func removeMediaFile(mediaDir, rel string) (int64, bool) {
	if strings.TrimSpace(mediaDir) == "" || rel == "" {
		return 0, false
	}
	full := filepath.Join(mediaDir, filepath.FromSlash(rel))
	info, err := os.Lstat(full)
	if err != nil || !info.Mode().IsRegular() {
		return 0, false
	}
	if err := os.Remove(full); err != nil {
		return 0, false
	}
	return info.Size(), true
}

// compactAfterReset truncates the SQLite WAL and vacuums the database. The
// server must be stopped first, otherwise another connection holds the WAL.
func compactAfterReset(ctx context.Context, db *DB) (bool, string) {
	switch db.Dialect {
	case "sqlite":
		if _, err := db.ExecContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`); err != nil {
			return false, err.Error()
		}
		if _, err := db.ExecContext(ctx, `VACUUM`); err != nil {
			return false, err.Error()
		}
		return true, ""
	case "postgres":
		if _, err := db.ExecContext(ctx, `VACUUM`); err != nil {
			return false, err.Error()
		}
		return true, ""
	default:
		return false, ""
	}
}
