package memory

import (
	"context"
	"sort"

	"github.com/neurorune/trypost-go/internal/domain"
)

func (s *Store) CreateMedia(_ context.Context, asset *domain.MediaAsset) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.workspaces[asset.WorkspaceID]; !ok {
		return domain.ErrNotFound
	}
	s.media[asset.ID] = *asset
	return nil
}

func (s *Store) GetMedia(_ context.Context, workspaceID, id string) (*domain.MediaAsset, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	asset, ok := s.media[id]
	if !ok || asset.WorkspaceID != workspaceID {
		return nil, domain.ErrNotFound
	}
	copy := asset
	return &copy, nil
}

func (s *Store) ListMedia(_ context.Context, workspaceID string, limit, offset int) (domain.MediaPage, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	if offset < 0 {
		offset = 0
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	all := make([]domain.MediaAsset, 0)
	for _, asset := range s.media {
		if asset.WorkspaceID == workspaceID {
			all = append(all, asset)
		}
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].CreatedAt.Equal(all[j].CreatedAt) {
			return all[i].ID > all[j].ID
		}
		return all[i].CreatedAt.After(all[j].CreatedAt)
	})
	total := len(all)
	if offset >= total {
		return domain.MediaPage{Assets: []domain.MediaAsset{}, Total: total}, nil
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return domain.MediaPage{Assets: all[offset:end], Total: total}, nil
}

func (s *Store) DeleteMedia(_ context.Context, workspaceID, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	asset, ok := s.media[id]
	if !ok || asset.WorkspaceID != workspaceID {
		return domain.ErrNotFound
	}
	delete(s.media, id)
	return nil
}
