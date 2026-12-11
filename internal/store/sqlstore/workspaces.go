package sqlstore

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/neurorune/trypost-go/internal/domain"
)

func (s *Store) GetWorkspace(ctx context.Context, id string) (*domain.Workspace, error) {
	const q = `SELECT id, name, timezone, created_at, updated_at FROM workspaces WHERE id = ?`
	var w domain.Workspace
	err := s.db.QueryRowContext(ctx, s.q(q), id).Scan(&w.ID, &w.Name, &w.Timezone, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		return nil, mapError(err)
	}
	return &w, nil
}

func (s *Store) ListWorkspaces(ctx context.Context) ([]domain.Workspace, error) {
	const q = `SELECT id, name, timezone, created_at, updated_at FROM workspaces ORDER BY created_at`
	rows, err := s.db.QueryContext(ctx, s.q(q))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]domain.Workspace, 0)
	for rows.Next() {
		var w domain.Workspace
		if err := rows.Scan(&w.ID, &w.Name, &w.Timezone, &w.CreatedAt, &w.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

func (s *Store) EnsureWorkspace(ctx context.Context, name string) (*domain.Workspace, error) {
	const selectQ = `SELECT id, name, timezone, created_at, updated_at FROM workspaces WHERE name = ?`
	var w domain.Workspace
	err := s.db.QueryRowContext(ctx, s.q(selectQ), name).Scan(&w.ID, &w.Name, &w.Timezone, &w.CreatedAt, &w.UpdatedAt)
	if err == nil {
		return &w, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	now := nowUTC()
	w = domain.Workspace{ID: uuid.NewString(), Name: name, Timezone: "UTC", CreatedAt: now, UpdatedAt: now}
	const insertQ = `INSERT INTO workspaces (id, name, timezone, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`
	if _, err := s.db.ExecContext(ctx, s.q(insertQ), w.ID, w.Name, w.Timezone, w.CreatedAt, w.UpdatedAt); err != nil {
		// Another process created it between SELECT and INSERT.
		if errors.Is(mapError(err), domain.ErrConflict) {
			if err := s.db.QueryRowContext(ctx, s.q(selectQ), name).Scan(&w.ID, &w.Name, &w.Timezone, &w.CreatedAt, &w.UpdatedAt); err == nil {
				return &w, nil
			}
		}
		return nil, err
	}
	return &w, nil
}

// ---------- api tokens ----------

func (s *Store) CreateToken(ctx context.Context, workspaceID, name string, scopes []string, expiresAt *time.Time) (string, *domain.APIToken, error) {
	plaintext, hash := newToken()
	now := nowUTC()
	tok := domain.APIToken{
		ID: uuid.NewString(), WorkspaceID: workspaceID, Name: name,
		Scopes: scopes, ExpiresAt: expiresAt, CreatedAt: now,
	}
	if tok.Scopes == nil {
		tok.Scopes = []string{}
	}
	scopesJSON := mustJSON(tok.Scopes)
	const q = `INSERT INTO api_tokens (id, workspace_id, name, token_hash, scopes, expires_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`
	_, err := s.db.ExecContext(ctx, s.q(q), tok.ID, tok.WorkspaceID, tok.Name, hash, scopesJSON, nullableTime(expiresAt), now)
	if err != nil {
		return "", nil, mapError(err)
	}
	return plaintext, &tok, nil
}

func (s *Store) ResolveToken(ctx context.Context, plaintext string) (*domain.APIToken, error) {
	hash := tokenHash(plaintext)
	const q = `SELECT id, workspace_id, name, scopes, last_used_at, expires_at, created_at
		FROM api_tokens WHERE token_hash = ? AND (expires_at IS NULL OR expires_at > ?)`
	var (
		tok       domain.APIToken
		scopesRaw []byte
		lastUsed  sql.NullTime
		expires   sql.NullTime
	)
	err := s.db.QueryRowContext(ctx, s.q(q), hash, nowUTC()).Scan(
		&tok.ID, &tok.WorkspaceID, &tok.Name, &scopesRaw, &lastUsed, &expires, &tok.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrUnauthorized
		}
		return nil, err
	}
	unmarshalJSON(scopesRaw, &tok.Scopes)
	if lastUsed.Valid {
		tok.LastUsedAt = &lastUsed.Time
	}
	if expires.Valid {
		tok.ExpiresAt = &expires.Time
	}
	return &tok, nil
}

func (s *Store) TouchToken(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, s.q(`UPDATE api_tokens SET last_used_at = ? WHERE id = ?`), nowUTC(), id)
	return err
}
