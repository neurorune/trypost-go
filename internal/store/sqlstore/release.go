package sqlstore

import (
	"context"
	"time"
)

// ReleaseStalePosts returns abandoned "publishing" rows to the queue.
func (s *Store) ReleaseStalePosts(ctx context.Context, olderThan time.Time) (int, error) {
	const q = `UPDATE posts SET status = 'scheduled', publish_status = 'pending',
		retry_at = NULL, updated_at = ?
		WHERE status = 'publishing' AND publish_status = 'publishing' AND updated_at < ?`
	res, err := s.db.ExecContext(ctx, s.q(q), nowUTC(), olderThan.UTC())
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}
