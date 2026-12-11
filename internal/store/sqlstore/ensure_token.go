package sqlstore

import (
	"context"
	"database/sql"

	"github.com/google/uuid"

	"github.com/neurorune/trypost-go/internal/domain"
)

// EnsureToken stores a fixed bootstrap token once. It is idempotent across
// restarts and safe when two instances start together.
func (s *Store) EnsureToken(ctx context.Context, workspaceID, name, plaintext string, scopes []string) (*domain.APIToken, error) {
	hash := tokenHash(plaintext)
	now := nowUTC()
	tok := domain.APIToken{
		ID: uuid.NewString(), WorkspaceID: workspaceID, Name: name,
		Scopes: scopes, CreatedAt: now,
	}
	if tok.Scopes == nil {
		tok.Scopes = []string{}
	}
	const insertQ = `INSERT INTO api_tokens (id, workspace_id, name, token_hash, scopes, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`
	if _, err := s.db.ExecContext(ctx, s.q(insertQ), tok.ID, workspaceID, name, hash, mustJSON(scopes), now); err != nil {
		if mapError(err) != domain.ErrConflict {
			return nil, err
		}
	}
	const selectQ = `SELECT id, workspace_id, name, scopes, last_used_at, expires_at, created_at
		FROM api_tokens WHERE token_hash = ?`
	var (
		out       domain.APIToken
		scopesRaw []byte
		lastUsed  sql.NullTime
		expires   sql.NullTime
	)
	if err := s.db.QueryRowContext(ctx, s.q(selectQ), hash).Scan(
		&out.ID, &out.WorkspaceID, &out.Name, &scopesRaw, &lastUsed, &expires, &out.CreatedAt,
	); err != nil {
		return nil, mapError(err)
	}
	unmarshalJSON(scopesRaw, &out.Scopes)
	if lastUsed.Valid {
		out.LastUsedAt = &lastUsed.Time
	}
	if expires.Valid {
		out.ExpiresAt = &expires.Time
	}
	return &out, nil
}
