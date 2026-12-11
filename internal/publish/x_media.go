package publish

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"

	"github.com/neurorune/trypost-go/internal/domain"
)

// UploadXMedia uploads each media item through the X v2 media endpoint and
// returns the media ids in the same order. It is a helper so the existing
// text-only X adapter can attach media without duplicating the multipart
// plumbing.
func UploadXMedia(ctx context.Context, client *Client, token string, media []domain.Media) ([]string, error) {
	if token == "" {
		return nil, Fail(domain.CategoryAuth, false, "x: access token is missing")
	}
	ids := make([]string, 0, len(media))
	for idx, item := range media {
		id, err := uploadXMediaItem(ctx, client, token, item)
		if err != nil {
			if pubErr, ok := err.(*domain.PublishError); ok {
				return nil, pubErr
			}
			return nil, Fail(domain.CategoryMedia, false, "x: media[%d]: %v", idx, err)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func uploadXMediaItem(ctx context.Context, client *Client, token string, item domain.Media) (string, error) {
	data, contentType, err := client.Download(ctx, item.URL)
	if err != nil {
		return "", Fail(domain.CategoryMedia, true, "x: %v", err)
	}
	if contentType == "" {
		contentType = item.MIME
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	filename := item.OriginalFilename
	if filename == "" {
		filename = "media"
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	partHeader := make(textproto.MIMEHeader)
	partHeader.Set("Content-Disposition", `form-data; name="media"; filename="`+escapeMultipartName(filename)+`"`)
	partHeader.Set("Content-Type", contentType)
	part, err := writer.CreatePart(partHeader)
	if err != nil {
		return "", Fail(domain.CategoryMedia, false, "x: %v", err)
	}
	if _, err := part.Write(data); err != nil {
		return "", Fail(domain.CategoryMedia, false, "x: %v", err)
	}
	if err := writer.Close(); err != nil {
		return "", Fail(domain.CategoryMedia, false, "x: %v", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.x.com/2/media/upload", &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("User-Agent", "trypost-go/0.1")
	resp, err := client.HTTP.Do(req)
	if err != nil {
		return "", Fail(domain.CategoryMedia, true, "upload failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", failHTTPResponse("x media", resp)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", Fail(domain.CategoryMedia, true, "reading upload response: %v", err)
	}
	var out struct {
		Data struct {
			ID       string `json:"id"`
			MediaKey string `json:"media_key"`
		} `json:"data"`
		MediaIDString string `json:"media_id_string"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", Fail(domain.CategoryMedia, false, "decoding upload response: %v", err)
	}
	id := out.Data.ID
	if id == "" {
		id = out.MediaIDString
	}
	if id == "" {
		return "", Fail(domain.CategoryMedia, false, "response did not include a media id")
	}
	return id, nil
}

// escapeMultipartName keeps quotes and backslashes from breaking the
// Content-Disposition header. Filenames are cosmetic; the bytes are what
// matters.
func escapeMultipartName(name string) string {
	name = strings.ReplaceAll(name, `\`, `\\`)
	return strings.ReplaceAll(name, `"`, `\"`)
}
