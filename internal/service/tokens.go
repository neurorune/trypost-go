package service

import (
	"context"
	"time"

	"github.com/neurorune/trypost-go/internal/domain"
	"github.com/neurorune/trypost-go/internal/store"
)

// Tokens issues and resolves workspace API tokens.
type Tokens struct {
	store store.Store
}

// NewTokens builds the token service.
func NewTokens(st store.Store) *Tokens { return &Tokens{store: st} }

// Create returns the plaintext token exactly once; only its hash is stored.
func (s *Tokens) Create(ctx context.Context, workspaceID, name string, scopes []string, expiresAt *time.Time) (string, *domain.APIToken, error) {
	if name == "" {
		name = "default"
	}
	if len(scopes) == 0 {
		scopes = []string{"*"}
	}
	return s.store.CreateToken(ctx, workspaceID, name, scopes, expiresAt)
}

// Resolve authenticates a bearer token.
func (s *Tokens) Resolve(ctx context.Context, plaintext string) (*domain.APIToken, error) {
	return s.store.ResolveToken(ctx, plaintext)
}

// Touch records last use without failing the request.
func (s *Tokens) Touch(ctx context.Context, id string) {
	_ = s.store.TouchToken(ctx, id)
}
