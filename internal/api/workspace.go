package api

import (
	"net/http"
	"time"

	"github.com/neurorune/trypost-go/internal/domain"
)

func (s *Server) handleGetWorkspace(w http.ResponseWriter, r *http.Request) {
	id := workspaceID(r)
	workspace, err := s.store.GetWorkspace(r.Context(), id)
	if err != nil {
		writeError(w, s.log, err)
		return
	}
	channels, err := s.store.ListChannels(r.Context(), id)
	if err != nil {
		writeError(w, s.log, err)
		return
	}
	page, err := s.store.ListPosts(r.Context(), id, domain.PostFilter{Limit: 1})
	if err != nil {
		writeError(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"data": map[string]any{
			"workspace": workspace,
			"stats": map[string]any{
				"channels": len(channels),
				"posts":    page.Total,
			},
		},
	})
}

func (s *Server) handleCreateToken(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name      string     `json:"name"`
		Scopes    []string   `json:"scopes"`
		ExpiresAt *time.Time `json:"expires_at"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		writeError(w, s.log, err)
		return
	}
	plaintext, token, err := s.tokens.Create(r.Context(), workspaceID(r), body.Name, body.Scopes, body.ExpiresAt)
	if err != nil {
		writeError(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"data": map[string]any{
			"token":  plaintext,
			"id":     token.ID,
			"name":   token.Name,
			"scopes": token.Scopes,
		},
	})
}
