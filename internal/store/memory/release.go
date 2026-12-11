package memory

import (
	"context"
	"time"

	"github.com/neurorune/trypost-go/internal/domain"
)

// ReleaseStalePosts is part of store.Store.
func (s *Store) ReleaseStalePosts(_ context.Context, olderThan time.Time) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for id, p := range s.posts {
		if p.Status == domain.StatusPublishing && p.PublishStatus == domain.PublishPublishing && p.UpdatedAt.Before(olderThan) {
			p.Status = domain.StatusScheduled
			p.PublishStatus = domain.PublishPending
			p.RetryAt = nil
			p.UpdatedAt = s.now().UTC()
			s.posts[id] = p
			n++
		}
	}
	return n, nil
}
