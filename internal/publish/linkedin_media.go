package publish

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strconv"

	"github.com/neurorune/trypost-go/internal/domain"
)

// UploadLinkedInImage runs LinkedIn's initialize-and-upload image flow and
// returns the image URN that a post can reference. It is a helper so the
// existing posts adapter can attach images without duplicating the two-step
// protocol.
func UploadLinkedInImage(ctx context.Context, client *Client, token, ownerURN string, item domain.Media) (string, error) {
	if ownerURN == "" {
		return "", Fail(domain.CategoryAuth, false, "linkedin: owner URN is missing")
	}
	if token == "" {
		return "", Fail(domain.CategoryAuth, false, "linkedin: access token is missing")
	}
	if !item.IsImage() {
		return "", Fail(domain.CategoryUnsupported, false,
			"linkedin: only images can be uploaded with this helper")
	}
	data, downloadType, err := client.Download(ctx, item.URL)
	if err != nil {
		return "", Fail(domain.CategoryMedia, true, "linkedin: %v", err)
	}

	initPayload := struct {
		InitializeUploadRequest struct {
			Owner string `json:"owner"`
		} `json:"initializeUploadRequest"`
	}{}
	initPayload.InitializeUploadRequest.Owner = ownerURN
	headers := map[string]string{
		"Authorization":             "Bearer " + token,
		"X-Restli-Protocol-Version": "2.0.0",
		"LinkedIn-Version":          "202401",
	}
	var out struct {
		Value struct {
			UploadURL string `json:"uploadUrl"`
			Image     string `json:"image"`
		} `json:"value"`
	}
	if _, err := client.Do(ctx, http.MethodPost,
		"https://api.linkedin.com/rest/images?action=initializeUpload",
		headers, initPayload, &out); err != nil {
		return "", FailHTTP("linkedin media", err)
	}
	if out.Value.UploadURL == "" || out.Value.Image == "" {
		return "", Fail(domain.CategoryUnknown, false,
			"linkedin: initialize upload response is missing uploadUrl or image")
	}

	contentType := downloadType
	if contentType == "" {
		contentType = item.MIME
	}
	if contentType == "" {
		contentType = "image/jpeg"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, out.Value.UploadURL, bytes.NewReader(data))
	if err != nil {
		return "", Fail(domain.CategoryUnknown, false, "linkedin: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Content-Length", strconv.Itoa(len(data)))
	resp, err := client.HTTP.Do(req)
	if err != nil {
		return "", Fail(domain.CategoryMedia, true, "linkedin: upload failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", failHTTPResponse("linkedin media", resp)
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
	return out.Value.Image, nil
}
