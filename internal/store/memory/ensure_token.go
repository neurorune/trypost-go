package memory

import (
	"context"

	"github.com/google/uuid"

	"github.com/neurorune/trypost-go/internal/domain"
)

// EnsureToken inserts a caller-chosen token if its hash is not stored yet.
func (s *Store) EnsureToken(_ context.Context, workspaceID, name, plaintext string, scopes []string) (*domain.APIToken, error) {
	hash := hashToken(plaintext)
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.workspaces[workspaceID]; !ok {
		return nil, domain.ErrNotFound
	}
	if rec, ok := s.tokens[hash]; ok {
		copy := rec.token
		return &copy, nil
	}
	tok := domain.APIToken{
		ID: uuid.NewString(), WorkspaceID: workspaceID, Name: name,
		Scopes: scopes, CreatedAt: s.now().UTC(),
	}
	if tok.Scopes == nil {
		tok.Scopes = []string{}
	}
	s.tokens[hash] = tokenRecord{token: tok, hash: hash}
	s.byTokenID[tok.ID] = hash
	copy := tok
	return &copy, nil
}
