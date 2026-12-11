package api

import (
	"net/http"
	"strconv"
	"strings"
)

func (s *Server) handleListMedia(w http.ResponseWriter, r *http.Request) {
	if s.media == nil {
		writeAPIError(w, http.StatusServiceUnavailable, "media_disabled", "media library is not configured", "")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	page, err := s.media.List(r.Context(), workspaceID(r), limit, offset)
	if err != nil {
		writeError(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"data": page.Assets,
		"meta": map[string]any{"total": page.Total, "limit": normalizedLimit(limit), "offset": max(offset, 0)},
	})
}

func (s *Server) handleUploadMedia(w http.ResponseWriter, r *http.Request) {
	if s.media == nil {
		writeAPIError(w, http.StatusServiceUnavailable, "media_disabled", "media library is not configured", "")
		return
	}
	maxBody := s.media.MaxBytes() + (4 << 20)
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		writeAPIError(w, http.StatusUnprocessableEntity, "validation_error", "invalid multipart upload: "+err.Error(), "file")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeAPIError(w, http.StatusUnprocessableEntity, "validation_error", "file is required", "file")
		return
	}
	defer file.Close()
	asset, err := s.media.Upload(r.Context(), workspaceID(r), header.Filename, r.FormValue("alt"), file)
	if err != nil {
		writeError(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": asset})
}

func (s *Server) handleGetMedia(w http.ResponseWriter, r *http.Request) {
	if s.media == nil {
		writeAPIError(w, http.StatusServiceUnavailable, "media_disabled", "media library is not configured", "")
		return
	}
	asset, err := s.media.Get(r.Context(), workspaceID(r), r.PathValue("id"))
	if err != nil {
		writeError(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": asset})
}

func (s *Server) handleDeleteMedia(w http.ResponseWriter, r *http.Request) {
	if s.media == nil {
		writeAPIError(w, http.StatusServiceUnavailable, "media_disabled", "media library is not configured", "")
		return
	}
	if err := s.media.Delete(r.Context(), workspaceID(r), r.PathValue("id")); err != nil {
		writeError(w, s.log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handlePublicMedia serves uploaded files without an API token. The path
// contains an unguessable UUID; social networks must be able to fetch it.
func (s *Server) handlePublicMedia(w http.ResponseWriter, r *http.Request) {
	if s.media == nil {
		http.NotFound(w, r)
		return
	}
	workspace := strings.TrimSpace(r.PathValue("workspace"))
	id := strings.TrimSpace(r.PathValue("id"))
	asset, err := s.media.Get(r.Context(), workspace, id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	path, err := s.media.FilePath(asset)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", asset.MIME)
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeFile(w, r, path)
}
