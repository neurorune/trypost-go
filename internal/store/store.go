// Package store defines the persistence contract. The service layer depends
// only on this interface, which keeps the Postgres and in-memory
// implementations interchangeable and the HTTP/MCP layers testable.
package store

import (
	"context"
	"time"

	"github.com/neurorune/trypost-go/internal/domain"
)

// Store is the persistence surface needed by the API, MCP server and worker.
type Store interface {
	Ping(ctx context.Context) error
	Close()

	// Workspaces.
	GetWorkspace(ctx context.Context, id string) (*domain.Workspace, error)
	ListWorkspaces(ctx context.Context) ([]domain.Workspace, error)
	EnsureWorkspace(ctx context.Context, name string) (*domain.Workspace, error)

	// API tokens. Only the SHA-256 hash of a token is persisted.
	CreateToken(ctx context.Context, workspaceID, name string, scopes []string, expiresAt *time.Time) (plaintext string, token *domain.APIToken, err error)
	EnsureToken(ctx context.Context, workspaceID, name, plaintext string, scopes []string) (*domain.APIToken, error)
	ResolveToken(ctx context.Context, plaintext string) (*domain.APIToken, error)
	TouchToken(ctx context.Context, id string) error

	// Channels.
	GetChannel(ctx context.Context, workspaceID, id string) (*domain.Channel, error)
	ListChannels(ctx context.Context, workspaceID string) ([]domain.Channel, error)
	CreateChannel(ctx context.Context, channel *domain.Channel) error
	UpdateChannel(ctx context.Context, channel *domain.Channel) error
	DeleteChannel(ctx context.Context, workspaceID, id string) error

	// Media library.
	CreateMedia(ctx context.Context, asset *domain.MediaAsset) error
	GetMedia(ctx context.Context, workspaceID, id string) (*domain.MediaAsset, error)
	ListMedia(ctx context.Context, workspaceID string, limit, offset int) (domain.MediaPage, error)
	DeleteMedia(ctx context.Context, workspaceID, id string) error

	// Posts.
	CreatePosts(ctx context.Context, posts []domain.Post) error
	GetPost(ctx context.Context, workspaceID, id string) (*domain.Post, error)
	ListPosts(ctx context.Context, workspaceID string, filter domain.PostFilter) (domain.PostPage, error)
	UpdatePost(ctx context.Context, post *domain.Post) error
	DeletePost(ctx context.Context, workspaceID, id string) error

	// ClaimDuePosts atomically moves up to limit due posts into the
	// "publishing" state and returns them. It must be safe to run from several
	// worker processes at once.
	ClaimDuePosts(ctx context.Context, now time.Time, limit int) ([]domain.Post, error)

	// ReleaseStalePosts returns posts stuck in "publishing" (for example after
	// a crash) to the queue so a restart cannot strand them forever.
	ReleaseStalePosts(ctx context.Context, olderThan time.Time) (int, error)
}
