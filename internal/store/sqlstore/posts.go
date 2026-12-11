package sqlstore

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/neurorune/trypost-go/internal/domain"
)

const postColumns = `id, workspace_id, social_account_id, platform, platform_name,
	platform_username, content, media, status, publish_status, schedule_mode,
	content_type, meta, scheduled_at, published_at, platform_post_id,
	platform_url, error_message, error_category, attempts, max_attempts,
	retry_at, created_via, created_at, updated_at`

func (s *Store) scanPost(row interface{ Scan(...any) error }) (*domain.Post, error) {
	var (
		p         domain.Post
		accountID sql.NullString
		platform  string
		status    string
		publish   string
		mode      string
		via       string
		mediaRaw  []byte
		metaRaw   []byte
		scheduled sql.NullTime
		published sql.NullTime
		retryAt   sql.NullTime
	)
	err := row.Scan(
		&p.ID, &p.WorkspaceID, &accountID, &platform, &p.PlatformName,
		&p.PlatformUsername, &p.Content, &mediaRaw, &status, &publish, &mode,
		&p.ContentType, &metaRaw, &scheduled, &published, &p.PlatformPostID,
		&p.PlatformURL, &p.ErrorMessage, &p.ErrorCategory, &p.Attempts,
		&p.MaxAttempts, &retryAt, &via, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, mapError(err)
	}
	if accountID.Valid {
		id := accountID.String
		p.SocialAccountID = &id
	}
	p.Platform = domain.Platform(platform)
	p.Status = domain.PostStatus(status)
	p.PublishStatus = domain.PublishStatus(publish)
	p.ScheduleMode = domain.ScheduleMode(mode)
	p.CreatedVia = domain.CreatedVia(via)
	unmarshalJSON(mediaRaw, &p.Media)
	unmarshalJSON(metaRaw, &p.Meta)
	if p.Media == nil {
		p.Media = []domain.Media{}
	}
	if p.Meta == nil {
		p.Meta = map[string]any{}
	}
	if scheduled.Valid {
		p.ScheduledAt = &scheduled.Time
	}
	if published.Valid {
		p.PublishedAt = &published.Time
	}
	if retryAt.Valid {
		p.RetryAt = &retryAt.Time
	}
	return &p, nil
}

func (s *Store) CreatePosts(ctx context.Context, posts []domain.Post) error {
	if len(posts) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	const q = `INSERT INTO posts
		(id, workspace_id, social_account_id, platform, platform_name, platform_username,
		 content, media, status, publish_status, schedule_mode, content_type, meta,
		 scheduled_at, published_at, platform_post_id, platform_url, error_message,
		 error_category, attempts, max_attempts, retry_at, created_via, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`
	now := nowUTC()
	stmt, err := tx.PrepareContext(ctx, s.q(q))
	if err != nil {
		return err
	}
	defer stmt.Close()
	for i := range posts {
		p := &posts[i]
		p.CreatedAt, p.UpdatedAt = now, now
		if _, err := stmt.ExecContext(ctx,
			p.ID, p.WorkspaceID, p.SocialAccountID, p.Platform, p.PlatformName,
			p.PlatformUsername, p.Content, mustJSON(p.Media), p.Status, p.PublishStatus,
			p.ScheduleMode, p.ContentType, mustJSON(p.Meta), nullableTime(p.ScheduledAt),
			nullableTime(p.PublishedAt), p.PlatformPostID, p.PlatformURL, p.ErrorMessage,
			p.ErrorCategory, p.Attempts, p.MaxAttempts, nullableTime(p.RetryAt),
			p.CreatedVia, now, now,
		); err != nil {
			return mapError(err)
		}
	}
	return tx.Commit()
}

func (s *Store) GetPost(ctx context.Context, workspaceID, id string) (*domain.Post, error) {
	q := `SELECT ` + postColumns + ` FROM posts WHERE workspace_id = ? AND id = ?`
	return s.scanPost(s.db.QueryRowContext(ctx, s.q(q), workspaceID, id))
}

func (s *Store) getPostByID(ctx context.Context, id string) (*domain.Post, error) {
	q := `SELECT ` + postColumns + ` FROM posts WHERE id = ?`
	return s.scanPost(s.db.QueryRowContext(ctx, s.q(q), id))
}

func inPlaceholders(n int) string {
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

func (s *Store) ListPosts(ctx context.Context, workspaceID string, filter domain.PostFilter) (domain.PostPage, error) {
	filter.Normalize()
	args := []any{workspaceID}
	where := []string{"workspace_id = ?"}
	if len(filter.Status) > 0 {
		where = append(where, "status IN ("+inPlaceholders(len(filter.Status))+")")
		for _, st := range filter.Status {
			args = append(args, string(st))
		}
	}
	if len(filter.PublishStatus) > 0 {
		where = append(where, "publish_status IN ("+inPlaceholders(len(filter.PublishStatus))+")")
		for _, st := range filter.PublishStatus {
			args = append(args, string(st))
		}
	}
	if filter.SocialAccountID != "" {
		where = append(where, "social_account_id = ?")
		args = append(args, filter.SocialAccountID)
	}
	clause := strings.Join(where, " AND ")

	var total int
	if err := s.db.QueryRowContext(ctx, s.q(`SELECT COUNT(*) FROM posts WHERE `+clause), args...).Scan(&total); err != nil {
		return domain.PostPage{}, err
	}

	q := `SELECT ` + postColumns + ` FROM posts WHERE ` + clause +
		` ORDER BY COALESCE(scheduled_at, created_at) DESC, id LIMIT ? OFFSET ?`
	args = append(args, filter.Limit, filter.Offset)
	rows, err := s.db.QueryContext(ctx, s.q(q), args...)
	if err != nil {
		return domain.PostPage{}, err
	}
	defer rows.Close()
	posts := make([]domain.Post, 0)
	for rows.Next() {
		p, err := s.scanPost(rows)
		if err != nil {
			return domain.PostPage{}, err
		}
		posts = append(posts, *p)
	}
	if err := rows.Err(); err != nil {
		return domain.PostPage{}, err
	}
	return domain.PostPage{Posts: posts, Total: total}, nil
}

func (s *Store) UpdatePost(ctx context.Context, p *domain.Post) error {
	const q = `UPDATE posts SET
		social_account_id = ?, platform = ?, platform_name = ?, platform_username = ?,
		content = ?, media = ?, status = ?, publish_status = ?, schedule_mode = ?,
		content_type = ?, meta = ?, scheduled_at = ?, published_at = ?,
		platform_post_id = ?, platform_url = ?, error_message = ?, error_category = ?,
		attempts = ?, max_attempts = ?, retry_at = ?, updated_at = ?
		WHERE workspace_id = ? AND id = ?`
	now := nowUTC()
	res, err := s.db.ExecContext(ctx, s.q(q),
		p.SocialAccountID, p.Platform, p.PlatformName, p.PlatformUsername,
		p.Content, mustJSON(p.Media), p.Status, p.PublishStatus, p.ScheduleMode,
		p.ContentType, mustJSON(p.Meta), nullableTime(p.ScheduledAt),
		nullableTime(p.PublishedAt), p.PlatformPostID, p.PlatformURL,
		p.ErrorMessage, p.ErrorCategory, p.Attempts, p.MaxAttempts,
		nullableTime(p.RetryAt), now, p.WorkspaceID, p.ID,
	)
	if err != nil {
		return mapError(err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	p.UpdatedAt = now
	return nil
}

func (s *Store) DeletePost(ctx context.Context, workspaceID, id string) error {
	res, err := s.db.ExecContext(ctx, s.q(`DELETE FROM posts WHERE workspace_id = ? AND id = ?`), workspaceID, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// ClaimDuePosts picks candidates, then claims each with a conditional UPDATE
// that checks the expected state. Two workers racing on the same row cannot
// both succeed, and no Redis lock or SKIP LOCKED syntax is needed.
func (s *Store) ClaimDuePosts(ctx context.Context, now time.Time, limit int) ([]domain.Post, error) {
	if limit <= 0 {
		limit = 1
	}
	candidateLimit := limit * 2
	if candidateLimit > 500 {
		candidateLimit = 500
	}
	const selectQ = `SELECT id FROM posts
		WHERE status = 'scheduled'
		  AND publish_status IN ('pending', 'retrying')
		  AND social_account_id IS NOT NULL
		  AND scheduled_at IS NOT NULL
		  AND scheduled_at <= ?
		  AND (retry_at IS NULL OR retry_at <= ?)
		ORDER BY scheduled_at, id
		LIMIT ?`
	rows, err := s.db.QueryContext(ctx, s.q(selectQ), now.UTC(), now.UTC(), candidateLimit)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, candidateLimit)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	const claimQ = `UPDATE posts SET status = 'publishing', publish_status = 'publishing',
		attempts = attempts + 1, updated_at = ?
		WHERE id = ? AND status = 'scheduled'
		  AND publish_status IN ('pending', 'retrying')
		  AND scheduled_at <= ?
		  AND (retry_at IS NULL OR retry_at <= ?)`
	out := make([]domain.Post, 0, limit)
	for _, id := range ids {
		if len(out) >= limit {
			break
		}
		res, err := s.db.ExecContext(ctx, s.q(claimQ), now.UTC(), id, now.UTC(), now.UTC())
		if err != nil {
			return nil, err
		}
		n, _ := res.RowsAffected()
		if n != 1 {
			continue
		}
		p, err := s.getPostByID(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("load claimed post %s: %w", id, err)
		}
		out = append(out, *p)
	}
	return out, nil
}
