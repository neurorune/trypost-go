package sqlstore

import (
	"context"

	"github.com/neurorune/trypost-go/internal/domain"
)

const mediaColumns = `id, workspace_id, filename, mime_type, size_bytes, width, height,
	alt, url, storage_key, created_at`

func scanMedia(row interface{ Scan(...any) error }) (*domain.MediaAsset, error) {
	var asset domain.MediaAsset
	err := row.Scan(
		&asset.ID, &asset.WorkspaceID, &asset.Filename, &asset.MIME, &asset.Size,
		&asset.Width, &asset.Height, &asset.Alt, &asset.URL, &asset.StorageKey,
		&asset.CreatedAt,
	)
	if err != nil {
		return nil, mapError(err)
	}
	return &asset, nil
}

func (s *Store) CreateMedia(ctx context.Context, asset *domain.MediaAsset) error {
	now := nowUTC()
	asset.CreatedAt = now
	const q = `INSERT INTO media_assets
		(id, workspace_id, filename, mime_type, size_bytes, width, height, alt, url, storage_key, created_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?)`
	_, err := s.db.ExecContext(ctx, s.q(q),
		asset.ID, asset.WorkspaceID, asset.Filename, asset.MIME, asset.Size,
		asset.Width, asset.Height, asset.Alt, asset.URL, asset.StorageKey, now,
	)
	return mapError(err)
}

func (s *Store) GetMedia(ctx context.Context, workspaceID, id string) (*domain.MediaAsset, error) {
	q := `SELECT ` + mediaColumns + ` FROM media_assets WHERE workspace_id = ? AND id = ?`
	return scanMedia(s.db.QueryRowContext(ctx, s.q(q), workspaceID, id))
}

func (s *Store) ListMedia(ctx context.Context, workspaceID string, limit, offset int) (domain.MediaPage, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	if offset < 0 {
		offset = 0
	}
	var total int
	if err := s.db.QueryRowContext(ctx, s.q(`SELECT COUNT(*) FROM media_assets WHERE workspace_id = ?`), workspaceID).Scan(&total); err != nil {
		return domain.MediaPage{}, err
	}
	q := `SELECT ` + mediaColumns + ` FROM media_assets WHERE workspace_id = ?
		ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?`
	rows, err := s.db.QueryContext(ctx, s.q(q), workspaceID, limit, offset)
	if err != nil {
		return domain.MediaPage{}, err
	}
	defer rows.Close()
	out := make([]domain.MediaAsset, 0)
	for rows.Next() {
		asset, err := scanMedia(rows)
		if err != nil {
			return domain.MediaPage{}, err
		}
		out = append(out, *asset)
	}
	if err := rows.Err(); err != nil {
		return domain.MediaPage{}, err
	}
	return domain.MediaPage{Assets: out, Total: total}, nil
}

func (s *Store) DeleteMedia(ctx context.Context, workspaceID, id string) error {
	res, err := s.db.ExecContext(ctx, s.q(`DELETE FROM media_assets WHERE workspace_id = ? AND id = ?`), workspaceID, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}
