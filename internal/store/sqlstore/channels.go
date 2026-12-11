package sqlstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/neurorune/trypost-go/internal/domain"
)

const channelColumns = `id, workspace_id, platform, platform_user_id, username, display_name,
	avatar_url, access_token, refresh_token, token_expires_at, scopes, meta,
	status, error_message, disabled, last_used_at, created_at, updated_at`

func (s *Store) scanChannel(row interface{ Scan(...any) error }) (*domain.Channel, error) {
	var (
		ch        domain.Channel
		platform  string
		access    []byte
		refresh   []byte
		scopesRaw []byte
		metaRaw   []byte
		expires   sql.NullTime
		lastUsed  sql.NullTime
	)
	err := row.Scan(
		&ch.ID, &ch.WorkspaceID, &platform, &ch.PlatformUserID, &ch.Username,
		&ch.DisplayName, &ch.AvatarURL, &access, &refresh, &expires, &scopesRaw,
		&metaRaw, &ch.Status, &ch.ErrorMessage, &ch.Disabled, &lastUsed,
		&ch.CreatedAt, &ch.UpdatedAt,
	)
	if err != nil {
		return nil, mapError(err)
	}
	ch.Platform = domain.Platform(platform)
	unmarshalJSON(scopesRaw, &ch.Scopes)
	unmarshalJSON(metaRaw, &ch.Meta)
	if ch.Scopes == nil {
		ch.Scopes = []string{}
	}
	if ch.Meta == nil {
		ch.Meta = map[string]any{}
	}
	if expires.Valid {
		ch.TokenExpiresAt = &expires.Time
	}
	if lastUsed.Valid {
		ch.LastUsedAt = &lastUsed.Time
	}
	if len(access) > 0 {
		plain, err := s.cipher.Decrypt(access, ch.ID)
		if err != nil {
			return nil, fmt.Errorf("channel %s access token: %w", ch.ID, err)
		}
		ch.AccessToken = plain
	}
	if len(refresh) > 0 {
		plain, err := s.cipher.Decrypt(refresh, ch.ID)
		if err != nil {
			return nil, fmt.Errorf("channel %s refresh token: %w", ch.ID, err)
		}
		ch.RefreshToken = plain
	}
	return &ch, nil
}

func (s *Store) GetChannel(ctx context.Context, workspaceID, id string) (*domain.Channel, error) {
	q := `SELECT ` + channelColumns + ` FROM social_accounts WHERE workspace_id = ? AND id = ?`
	return s.scanChannel(s.db.QueryRowContext(ctx, s.q(q), workspaceID, id))
}

func (s *Store) ListChannels(ctx context.Context, workspaceID string) ([]domain.Channel, error) {
	q := `SELECT ` + channelColumns + ` FROM social_accounts WHERE workspace_id = ? ORDER BY platform, created_at`
	rows, err := s.db.QueryContext(ctx, s.q(q), workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]domain.Channel, 0)
	for rows.Next() {
		ch, err := s.scanChannel(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *ch)
	}
	return out, rows.Err()
}

func (s *Store) encryptTokens(ch *domain.Channel) ([]byte, []byte, error) {
	access, err := s.cipher.Encrypt(ch.AccessToken, ch.ID)
	if err != nil {
		return nil, nil, err
	}
	var refresh []byte
	if ch.RefreshToken != "" {
		refresh, err = s.cipher.Encrypt(ch.RefreshToken, ch.ID)
		if err != nil {
			return nil, nil, err
		}
	}
	return access, refresh, nil
}

func (s *Store) CreateChannel(ctx context.Context, ch *domain.Channel) error {
	access, refresh, err := s.encryptTokens(ch)
	if err != nil {
		return err
	}
	if ch.Status == "" {
		ch.Status = domain.ChannelConnected
	}
	if ch.Meta == nil {
		ch.Meta = map[string]any{}
	}
	if ch.Scopes == nil {
		ch.Scopes = []string{}
	}
	now := nowUTC()
	ch.CreatedAt, ch.UpdatedAt = now, now
	const q = `INSERT INTO social_accounts
		(id, workspace_id, platform, platform_user_id, username, display_name, avatar_url,
		 access_token, refresh_token, token_expires_at, scopes, meta, status, error_message,
		 disabled, last_used_at, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`
	_, err = s.db.ExecContext(ctx, s.q(q),
		ch.ID, ch.WorkspaceID, ch.Platform, ch.PlatformUserID, ch.Username,
		ch.DisplayName, ch.AvatarURL, access, refresh, nullableTime(ch.TokenExpiresAt),
		mustJSON(ch.Scopes), mustJSON(ch.Meta), ch.Status, ch.ErrorMessage, ch.Disabled,
		nullableTime(ch.LastUsedAt), now, now,
	)
	return mapError(err)
}

func (s *Store) UpdateChannel(ctx context.Context, ch *domain.Channel) error {
	access, refresh, err := s.encryptTokens(ch)
	if err != nil {
		return err
	}
	now := nowUTC()
	const q = `UPDATE social_accounts SET
		username = ?, display_name = ?, avatar_url = ?, access_token = ?, refresh_token = ?,
		token_expires_at = ?, scopes = ?, meta = ?, status = ?, error_message = ?,
		disabled = ?, last_used_at = ?, updated_at = ?
		WHERE workspace_id = ? AND id = ?`
	res, err := s.db.ExecContext(ctx, s.q(q),
		ch.Username, ch.DisplayName, ch.AvatarURL, access, refresh,
		nullableTime(ch.TokenExpiresAt), mustJSON(ch.Scopes), mustJSON(ch.Meta),
		ch.Status, ch.ErrorMessage, ch.Disabled, nullableTime(ch.LastUsedAt), now,
		ch.WorkspaceID, ch.ID,
	)
	if err != nil {
		return mapError(err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	ch.UpdatedAt = now
	return nil
}

func (s *Store) DeleteChannel(ctx context.Context, workspaceID, id string) error {
	res, err := s.db.ExecContext(ctx, s.q(`DELETE FROM social_accounts WHERE workspace_id = ? AND id = ?`), workspaceID, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

var _ = json.Marshal
