// Package api exposes the REST surface used by agents, scripts and the web
// client. Routes are plain net/http; there is no framework in the request
// path.
package api

import (
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/neurorune/trypost-go/internal/domain"
	"github.com/neurorune/trypost-go/internal/publish"
	"github.com/neurorune/trypost-go/internal/service"
	"github.com/neurorune/trypost-go/internal/store"
)

// Server bundles the services and middleware.
type Server struct {
	store    store.Store
	posts    *service.Posts
	channels *service.Channels
	tokens   *service.Tokens
	registry *publish.Registry
	log      *slog.Logger
	version  string
	now      func() time.Time

	touchMu   sync.Mutex
	lastTouch map[string]time.Time
}

// New builds the API server.
func New(st store.Store, posts *service.Posts, channels *service.Channels, tokens *service.Tokens, registry *publish.Registry, log *slog.Logger, version string) *Server {
	return &Server{
		store: st, posts: posts, channels: channels, tokens: tokens, registry: registry,
		log: log, version: version, now: time.Now,
		lastTouch: map[string]time.Time{},
	}
}

// Handler returns the complete HTTP handler.
func (s *Server) Handler() http.Handler {
	api := http.NewServeMux()
	api.HandleFunc("GET /workspace", s.auth("workspace:read", s.handleGetWorkspace))
	api.HandleFunc("GET /platforms", s.auth("workspace:read", s.handlePlatforms))

	api.HandleFunc("GET /channels", s.auth("channels:read", s.handleListChannels))
	api.HandleFunc("POST /channels", s.auth("channels:write", s.handleCreateChannel))
	api.HandleFunc("GET /channels/{id}", s.auth("channels:read", s.handleGetChannel))
	api.HandleFunc("PATCH /channels/{id}", s.auth("channels:write", s.handleUpdateChannel))
	api.HandleFunc("DELETE /channels/{id}", s.auth("channels:write", s.handleDeleteChannel))

	api.HandleFunc("GET /posts", s.auth("posts:read", s.handleListPosts))
	api.HandleFunc("POST /posts", s.auth("posts:write", s.handleCreatePost))
	api.HandleFunc("POST /posts/batch", s.auth("posts:write", s.handleCreatePosts))
	api.HandleFunc("GET /posts/{id}", s.auth("posts:read", s.handleGetPost))
	api.HandleFunc("PATCH /posts/{id}", s.auth("posts:write", s.handleUpdatePost))
	api.HandleFunc("DELETE /posts/{id}", s.auth("posts:write", s.handleDeletePost))
	api.HandleFunc("POST /posts/{id}/publish", s.auth("posts:write", s.handlePublishPost))
	api.HandleFunc("POST /posts/{id}/retry", s.auth("posts:write", s.handlePublishPost))

	api.HandleFunc("POST /tokens", s.auth("tokens:write", s.handleCreateToken))

	root := http.NewServeMux()
	root.HandleFunc("GET /healthz", s.handleHealth)
	root.HandleFunc("GET /readyz", s.handleReady)
	root.Handle("GET /api/v1/", http.StripPrefix("/api/v1", s.authenticate(api)))
	root.Handle("/api/v1/", http.StripPrefix("/api/v1", s.authenticate(api)))

	return s.recover(s.requestLog(root))
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"status": "ok", "version": s.version}})
}

func (s *Server) handleReady(w http.ResponseWriter, r *http.Request) {
	if err := s.store.Ping(r.Context()); err != nil {
		writeError(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"status": "ready"}})
}

func (s *Server) handlePlatforms(w http.ResponseWriter, _ *http.Request) {
	type platform struct {
		domain.PlatformSpec
		Implemented bool `json:"implemented"`
	}
	out := make([]platform, 0, len(domain.AllPlatforms()))
	for _, p := range domain.AllPlatforms() {
		out = append(out, platform{PlatformSpec: p.Spec(), Implemented: s.registry.Implemented(p)})
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": out})
}
