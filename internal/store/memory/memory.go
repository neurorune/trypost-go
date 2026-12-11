// Package memory is a fully functional in-memory Store used for local
// development without Postgres and for the test suite. It is deliberately
// small and uses copy-on-read so callers can never mutate shared state.
package memory

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/neurorune/trypost-go/internal/domain"
	"github.com/neurorune/trypost-go/internal/store"
)

// Store implements store.Store. Every method is safe for concurrent use.
type Store struct {
	mu         sync.RWMutex
	workspaces map[string]domain.Workspace
	channels   map[string]domain.Channel
	posts      map[string]domain.Post
	media      map[string]domain.MediaAsset
	tokens     map[string]tokenRecord // keyed by hex SHA-256
	byTokenID  map[string]string
	now        func() time.Time
}

type tokenRecord struct {
	token domain.APIToken
	hash  string
}

// New returns an empty store.
func New() *Store {
	return &Store{
		workspaces: make(map[string]domain.Workspace),
		channels:   make(map[string]domain.Channel),
		posts:      make(map[string]domain.Post),
		media:      make(map[string]domain.MediaAsset),
		tokens:     make(map[string]tokenRecord),
		byTokenID:  make(map[string]string),
		now:        time.Now,
	}
}

var _ store.Store = (*Store)(nil)

func (s *Store) Ping(context.Context) error { return nil }
func (s *Store) Close()                     {}

func (s *Store) GetWorkspace(_ context.Context, id string) (*domain.Workspace, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	w, ok := s.workspaces[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &w, nil
}

func (s *Store) ListWorkspaces(context.Context) ([]domain.Workspace, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.Workspace, 0, len(s.workspaces))
	for _, w := range s.workspaces {
		out = append(out, w)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

func (s *Store) EnsureWorkspace(_ context.Context, name string) (*domain.Workspace, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, w := range s.workspaces {
		if w.Name == name {
			copy := w
			return &copy, nil
		}
	}
	now := s.now().UTC()
	w := domain.Workspace{ID: uuid.NewString(), Name: name, Timezone: "UTC", CreatedAt: now, UpdatedAt: now}
	s.workspaces[w.ID] = w
	return &w, nil
}

// AddWorkspace inserts a workspace with a chosen ID, for seeds and tests.
func (s *Store) AddWorkspace(w domain.Workspace) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.workspaces[w.ID] = w
}

func (s *Store) CreateToken(_ context.Context, workspaceID, name string, scopes []string, expiresAt *time.Time) (string, *domain.APIToken, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", nil, err
	}
	plaintext := "tp_" + base64.RawURLEncoding.EncodeToString(raw)
	hash := hashToken(plaintext)
	now := s.now().UTC()
	tok := domain.APIToken{
		ID: uuid.NewString(), WorkspaceID: workspaceID, Name: name,
		Scopes: scopes, ExpiresAt: expiresAt, CreatedAt: now,
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.workspaces[workspaceID]; !ok {
		return "", nil, domain.ErrNotFound
	}
	s.tokens[hash] = tokenRecord{token: tok, hash: hash}
	s.byTokenID[tok.ID] = hash
	copy := tok
	return plaintext, &copy, nil
}

func (s *Store) ResolveToken(_ context.Context, plaintext string) (*domain.APIToken, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rec, ok := s.tokens[hashToken(plaintext)]
	if !ok {
		return nil, domain.ErrUnauthorized
	}
	if rec.token.ExpiresAt != nil && rec.token.ExpiresAt.Before(s.now()) {
		return nil, domain.ErrUnauthorized
	}
	copy := rec.token
	return &copy, nil
}

func (s *Store) TouchToken(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	hash, ok := s.byTokenID[id]
	if !ok {
		return domain.ErrNotFound
	}
	rec := s.tokens[hash]
	now := s.now().UTC()
	rec.token.LastUsedAt = &now
	s.tokens[hash] = rec
	return nil
}

func (s *Store) GetChannel(_ context.Context, workspaceID, id string) (*domain.Channel, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ch, ok := s.channels[id]
	if !ok || ch.WorkspaceID != workspaceID {
		return nil, domain.ErrNotFound
	}
	copy := ch
	copy.Meta = cloneMap(ch.Meta)
	copy.Scopes = append([]string(nil), ch.Scopes...)
	return &copy, nil
}

func (s *Store) ListChannels(_ context.Context, workspaceID string) ([]domain.Channel, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.Channel, 0)
	for _, ch := range s.channels {
		if ch.WorkspaceID != workspaceID {
			continue
		}
		copy := ch
		copy.Meta = cloneMap(ch.Meta)
		copy.Scopes = append([]string(nil), ch.Scopes...)
		out = append(out, copy)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Platform == out[j].Platform {
			return out[i].CreatedAt.Before(out[j].CreatedAt)
		}
		return out[i].Platform < out[j].Platform
	})
	return out, nil
}

func (s *Store) CreateChannel(_ context.Context, channel *domain.Channel) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.workspaces[channel.WorkspaceID]; !ok {
		return domain.ErrNotFound
	}
	for _, ch := range s.channels {
		if ch.WorkspaceID == channel.WorkspaceID && ch.Platform == channel.Platform && ch.PlatformUserID == channel.PlatformUserID {
			return domain.ErrConflict
		}
	}
	now := s.now().UTC()
	channel.CreatedAt, channel.UpdatedAt = now, now
	if channel.Status == "" {
		channel.Status = domain.ChannelConnected
	}
	s.channels[channel.ID] = *channel
	return nil
}

func (s *Store) UpdateChannel(_ context.Context, channel *domain.Channel) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.channels[channel.ID]
	if !ok || existing.WorkspaceID != channel.WorkspaceID {
		return domain.ErrNotFound
	}
	channel.CreatedAt = existing.CreatedAt
	channel.UpdatedAt = s.now().UTC()
	s.channels[channel.ID] = *channel
	return nil
}

func (s *Store) DeleteChannel(_ context.Context, workspaceID, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	ch, ok := s.channels[id]
	if !ok || ch.WorkspaceID != workspaceID {
		return domain.ErrNotFound
	}
	delete(s.channels, id)
	return nil
}

func (s *Store) CreatePosts(_ context.Context, posts []domain.Post) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now().UTC()
	for i := range posts {
		p := &posts[i]
		if p.ID == "" {
			p.ID = uuid.NewString()
		}
		if _, exists := s.posts[p.ID]; exists {
			return domain.ErrConflict
		}
		p.CreatedAt, p.UpdatedAt = now, now
		s.posts[p.ID] = clonePost(*p)
	}
	return nil
}

func (s *Store) GetPost(_ context.Context, workspaceID, id string) (*domain.Post, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.posts[id]
	if !ok || p.WorkspaceID != workspaceID {
		return nil, domain.ErrNotFound
	}
	copy := clonePost(p)
	return &copy, nil
}

func (s *Store) ListPosts(_ context.Context, workspaceID string, filter domain.PostFilter) (domain.PostPage, error) {
	filter.Normalize()
	s.mu.RLock()
	defer s.mu.RUnlock()
	all := make([]domain.Post, 0)
	for _, p := range s.posts {
		if p.WorkspaceID != workspaceID {
			continue
		}
		if len(filter.Status) > 0 && !containsStatus(filter.Status, p.Status) {
			continue
		}
		if len(filter.PublishStatus) > 0 && !containsPublishStatus(filter.PublishStatus, p.PublishStatus) {
			continue
		}
		if filter.SocialAccountID != "" && (p.SocialAccountID == nil || *p.SocialAccountID != filter.SocialAccountID) {
			continue
		}
		all = append(all, clonePost(p))
	}
	sort.Slice(all, func(i, j int) bool {
		ti, tj := all[i].CreatedAt, all[j].CreatedAt
		if all[i].ScheduledAt != nil {
			ti = *all[i].ScheduledAt
		}
		if all[j].ScheduledAt != nil {
			tj = *all[j].ScheduledAt
		}
		if ti.Equal(tj) {
			return all[i].ID < all[j].ID
		}
		return ti.After(tj)
	})
	total := len(all)
	if filter.Offset >= len(all) {
		return domain.PostPage{Posts: []domain.Post{}, Total: total}, nil
	}
	all = all[filter.Offset:]
	if len(all) > filter.Limit {
		all = all[:filter.Limit]
	}
	return domain.PostPage{Posts: all, Total: total}, nil
}

func (s *Store) UpdatePost(_ context.Context, post *domain.Post) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.posts[post.ID]
	if !ok || existing.WorkspaceID != post.WorkspaceID {
		return domain.ErrNotFound
	}
	post.CreatedAt = existing.CreatedAt
	post.UpdatedAt = s.now().UTC()
	s.posts[post.ID] = clonePost(*post)
	return nil
}

func (s *Store) DeletePost(_ context.Context, workspaceID, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.posts[id]
	if !ok || p.WorkspaceID != workspaceID {
		return domain.ErrNotFound
	}
	delete(s.posts, id)
	return nil
}

func (s *Store) ClaimDuePosts(_ context.Context, now time.Time, limit int) ([]domain.Post, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	due := make([]domain.Post, 0)
	for _, p := range s.posts {
		if p.Due(now) {
			due = append(due, p)
		}
	}
	sort.Slice(due, func(i, j int) bool {
		if due[i].ScheduledAt.Equal(*due[j].ScheduledAt) {
			return due[i].ID < due[j].ID
		}
		return due[i].ScheduledAt.Before(*due[j].ScheduledAt)
	})
	if limit > 0 && len(due) > limit {
		due = due[:limit]
	}
	out := make([]domain.Post, 0, len(due))
	for _, p := range due {
		p.Status = domain.StatusPublishing
		p.PublishStatus = domain.PublishPublishing
		p.Attempts++
		p.UpdatedAt = now.UTC()
		s.posts[p.ID] = p
		out = append(out, clonePost(p))
	}
	return out, nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func clonePost(p domain.Post) domain.Post {
	copy := p
	copy.Media = make([]domain.Media, len(p.Media))
	for i := range p.Media {
		copy.Media[i] = p.Media[i]
		copy.Media[i].Meta = cloneMap(copy.Media[i].Meta)
	}
	copy.Meta = cloneMap(p.Meta)
	if p.SocialAccountID != nil {
		id := *p.SocialAccountID
		copy.SocialAccountID = &id
	}
	return copy
}

func cloneMap(in map[string]any) map[string]any {
	if in == nil {
		return map[string]any{}
	}
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func containsStatus(list []domain.PostStatus, v domain.PostStatus) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func containsPublishStatus(list []domain.PublishStatus, v domain.PublishStatus) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

// ParseStatuses splits a comma-separated query parameter, discarding empties.
func ParseStatuses(raw string) []domain.PostStatus {
	out := make([]domain.PostStatus, 0)
	for _, part := range strings.Split(raw, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, domain.PostStatus(part))
		}
	}
	return out
}

// ParsePublishStatuses splits a comma-separated publish status parameter.
func ParsePublishStatuses(raw string) []domain.PublishStatus {
	out := make([]domain.PublishStatus, 0)
	for _, part := range strings.Split(raw, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, domain.PublishStatus(part))
		}
	}
	return out
}
