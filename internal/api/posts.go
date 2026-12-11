package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/neurorune/trypost-go/internal/domain"
	"github.com/neurorune/trypost-go/internal/service"
)

type mediaInput struct {
	URL              string         `json:"url"`
	Type             string         `json:"type,omitempty"`
	MIME             string         `json:"mime_type,omitempty"`
	OriginalFilename string         `json:"original_filename,omitempty"`
	Alt              string         `json:"alt,omitempty"`
	Size             int64          `json:"size,omitempty"`
	Meta             map[string]any `json:"meta,omitempty"`
}

type postInput struct {
	ChannelID   string         `json:"channel_id"`
	Content     string         `json:"content"`
	Media       []mediaInput   `json:"media,omitempty"`
	ScheduledAt *time.Time     `json:"scheduled_at,omitempty"`
	Mode        string         `json:"mode,omitempty"`
	ContentType string         `json:"content_type,omitempty"`
	Meta        map[string]any `json:"meta,omitempty"`
}

func (in postInput) toCreate(createdVia domain.CreatedVia) service.CreateInput {
	media := make([]domain.Media, 0, len(in.Media))
	for _, m := range in.Media {
		media = append(media, domain.Media{
			URL: m.URL, Type: m.Type, MIME: m.MIME, OriginalFilename: m.OriginalFilename,
			Alt: m.Alt, Size: m.Size, Meta: m.Meta,
		})
	}
	return service.CreateInput{
		ChannelID: in.ChannelID, Content: in.Content, Media: media,
		ScheduledAt: in.ScheduledAt, Mode: in.Mode, ContentType: in.ContentType,
		Meta: in.Meta, CreatedVia: createdVia,
	}
}

type updatePostInput struct {
	Content     *string        `json:"content"`
	Media       *[]mediaInput  `json:"media"`
	ScheduledAt *time.Time     `json:"scheduled_at"`
	Mode        *string        `json:"mode"`
	ContentType *string        `json:"content_type"`
	Meta        map[string]any `json:"meta"`
}

func (s *Server) handleCreatePost(w http.ResponseWriter, r *http.Request) {
	var in postInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, s.log, err)
		return
	}
	post, err := s.posts.Create(r.Context(), workspaceID(r), in.toCreate(domain.CreatedViaAPI))
	if err != nil {
		writeError(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": post})
}

func (s *Server) handleCreatePosts(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Posts []postInput `json:"posts"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		writeError(w, s.log, err)
		return
	}
	inputs := make([]service.CreateInput, 0, len(body.Posts))
	for _, in := range body.Posts {
		inputs = append(inputs, in.toCreate(domain.CreatedViaAPI))
	}
	posts, err := s.posts.CreateBatch(r.Context(), workspaceID(r), inputs)
	if err != nil {
		writeError(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": posts})
}

func (s *Server) handleGetPost(w http.ResponseWriter, r *http.Request) {
	post, err := s.posts.Get(r.Context(), workspaceID(r), r.PathValue("id"))
	if err != nil {
		writeError(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": post})
}

func (s *Server) handleListPosts(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	filter := domain.PostFilter{
		Status:          parseStatuses(r.URL.Query().Get("status")),
		PublishStatus:   parsePublishStatuses(r.URL.Query().Get("publish_status")),
		SocialAccountID: strings.TrimSpace(r.URL.Query().Get("channel_id")),
		Limit:           limit,
		Offset:          offset,
	}
	page, err := s.posts.List(r.Context(), workspaceID(r), filter)
	if err != nil {
		writeError(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"data": page.Posts,
		"meta": map[string]any{"total": page.Total, "limit": normalizedLimit(limit), "offset": max(offset, 0)},
	})
}

func (s *Server) handleUpdatePost(w http.ResponseWriter, r *http.Request) {
	var body updatePostInput
	if err := decodeJSON(w, r, &body); err != nil {
		writeError(w, s.log, err)
		return
	}
	in := service.UpdateInput{
		Content: body.Content, ScheduledAt: body.ScheduledAt,
		Mode: body.Mode, ContentType: body.ContentType, Meta: body.Meta,
	}
	if body.Media != nil {
		media := make([]domain.Media, 0, len(*body.Media))
		for _, m := range *body.Media {
			media = append(media, domain.Media{
				URL: m.URL, Type: m.Type, MIME: m.MIME, OriginalFilename: m.OriginalFilename,
				Alt: m.Alt, Size: m.Size, Meta: m.Meta,
			})
		}
		in.Media = &media
	}
	post, err := s.posts.Update(r.Context(), workspaceID(r), r.PathValue("id"), in)
	if err != nil {
		writeError(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": post})
}

func (s *Server) handleDeletePost(w http.ResponseWriter, r *http.Request) {
	if err := s.posts.Delete(r.Context(), workspaceID(r), r.PathValue("id")); err != nil {
		writeError(w, s.log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handlePublishPost(w http.ResponseWriter, r *http.Request) {
	post, err := s.posts.PublishNow(r.Context(), workspaceID(r), r.PathValue("id"))
	if err != nil {
		writeError(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"data": post})
}

func workspaceID(r *http.Request) string {
	if tok := tokenFrom(r.Context()); tok != nil {
		return tok.WorkspaceID
	}
	return ""
}

func parseStatuses(raw string) []domain.PostStatus {
	out := make([]domain.PostStatus, 0)
	for _, part := range strings.Split(raw, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, domain.PostStatus(part))
		}
	}
	return out
}

func parsePublishStatuses(raw string) []domain.PublishStatus {
	out := make([]domain.PublishStatus, 0)
	for _, part := range strings.Split(raw, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, domain.PublishStatus(part))
		}
	}
	return out
}

func normalizedLimit(limit int) int {
	if limit <= 0 {
		return 50
	}
	if limit > 200 {
		return 200
	}
	return limit
}
