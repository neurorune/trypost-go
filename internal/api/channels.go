package api

import (
	"net/http"
	"time"

	"github.com/neurorune/trypost-go/internal/domain"
	"github.com/neurorune/trypost-go/internal/service"
)

type channelInput struct {
	Platform       string         `json:"platform"`
	PlatformUserID string         `json:"platform_user_id"`
	Username       string         `json:"username"`
	DisplayName    string         `json:"display_name"`
	AvatarURL      string         `json:"avatar_url"`
	AccessToken    string         `json:"access_token"`
	RefreshToken   string         `json:"refresh_token"`
	TokenExpiresAt *time.Time     `json:"token_expires_at"`
	Scopes         []string       `json:"scopes"`
	Meta           map[string]any `json:"meta"`
}

func (s *Server) handleListChannels(w http.ResponseWriter, r *http.Request) {
	channels, err := s.channels.List(r.Context(), workspaceID(r))
	if err != nil {
		writeError(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": channels})
}

func (s *Server) handleGetChannel(w http.ResponseWriter, r *http.Request) {
	channel, err := s.channels.Get(r.Context(), workspaceID(r), r.PathValue("id"))
	if err != nil {
		writeError(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": channel})
}

func (s *Server) handleCreateChannel(w http.ResponseWriter, r *http.Request) {
	var in channelInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, s.log, err)
		return
	}
	channel, err := s.channels.Create(r.Context(), workspaceID(r), service.CreateChannelInput{
		Platform: domain.Platform(in.Platform), PlatformUserID: in.PlatformUserID,
		Username: in.Username, DisplayName: in.DisplayName, AvatarURL: in.AvatarURL,
		AccessToken: in.AccessToken, RefreshToken: in.RefreshToken,
		TokenExpiresAt: in.TokenExpiresAt, Scopes: in.Scopes, Meta: in.Meta,
	})
	if err != nil {
		writeError(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": channel})
}

func (s *Server) handleUpdateChannel(w http.ResponseWriter, r *http.Request) {
	var in service.UpdateChannelInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, s.log, err)
		return
	}
	channel, err := s.channels.Update(r.Context(), workspaceID(r), r.PathValue("id"), in)
	if err != nil {
		writeError(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": channel})
}

func (s *Server) handleDeleteChannel(w http.ResponseWriter, r *http.Request) {
	if err := s.channels.Delete(r.Context(), workspaceID(r), r.PathValue("id")); err != nil {
		writeError(w, s.log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
