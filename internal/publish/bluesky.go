package publish

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/neurorune/trypost-go/internal/domain"
)

// Bluesky talks the AT Protocol XRPC API. The channel access token is the
// account's app password; a session is cached for an hour so a queue of posts
// does not log in for every message.
type Bluesky struct {
	client   *Client
	mu       sync.Mutex
	sessions map[string]blueskySession
}

type blueskySession struct {
	JWT     string
	DID     string
	Expires time.Time
}

// NewBluesky builds the Bluesky adapter.
func NewBluesky(c *Client) *Bluesky {
	return &Bluesky{client: c, sessions: map[string]blueskySession{}}
}

func (b *Bluesky) Publish(ctx context.Context, post *domain.Post, account *domain.Channel) (domain.PublishResult, error) {
	service := metaString(account.Meta, "service")
	if service == "" {
		service = "https://bsky.social"
	}
	service = strings.TrimRight(service, "/")
	if strings.Contains(strings.ToLower(post.ContentType), "video") {
		return domain.PublishResult{}, Fail(domain.CategoryUnsupported, false,
			"bluesky: video publishing is not implemented in this build")
	}

	session, err := b.session(ctx, service, account)
	if err != nil {
		return domain.PublishResult{}, err
	}

	record := map[string]any{
		"$type":     "app.bsky.feed.post",
		"text":      post.Content,
		"createdAt": time.Now().UTC().Format("2006-01-02T15:04:05.000Z"),
	}
	if facets := linkFacets(post.Content); len(facets) > 0 {
		record["facets"] = facets
	}
	if len(post.Media) > 0 {
		embed, err := b.imageEmbed(ctx, service, session.JWT, post.Media)
		if err != nil {
			return domain.PublishResult{}, err
		}
		if embed != nil {
			record["embed"] = embed
		}
	}

	payload := map[string]any{
		"repo":       session.DID,
		"collection": "app.bsky.feed.post",
		"record":     record,
		// Using the post UUID as the record key makes a retry overwrite the
		// same record instead of creating a duplicate timeline item.
		"rkey": post.ID,
	}
	var out struct {
		URI string `json:"uri"`
		CID string `json:"cid"`
	}
	headers := map[string]string{"Authorization": "Bearer " + session.JWT}
	if _, err := b.client.Do(ctx, http.MethodPost, service+"/xrpc/com.atproto.repo.createRecord", headers, payload, &out); err != nil {
		if httpErr, ok := err.(*HTTPError); ok && httpErr.Status == http.StatusUnauthorized {
			b.forget(account.ID)
		}
		return domain.PublishResult{}, FailHTTP("bluesky", err)
	}
	rkey := out.URI
	if idx := strings.LastIndex(rkey, "/"); idx >= 0 {
		rkey = rkey[idx+1:]
	}
	handle := account.Username
	if handle == "" {
		handle = session.DID
	}
	return domain.PublishResult{
		PlatformPostID: rkey,
		URL:            fmt.Sprintf("https://bsky.app/profile/%s/post/%s", handle, rkey),
		Meta:           map[string]any{"uri": out.URI, "cid": out.CID},
	}, nil
}

func (b *Bluesky) session(ctx context.Context, service string, account *domain.Channel) (blueskySession, error) {
	b.mu.Lock()
	cached, ok := b.sessions[account.ID]
	b.mu.Unlock()
	if ok && cached.Expires.After(time.Now()) {
		return cached, nil
	}
	if account.Username == "" {
		return blueskySession{}, Fail(domain.CategoryAuth, false, "bluesky: channel username is required")
	}
	payload := map[string]any{"identifier": account.Username, "password": account.AccessToken}
	var out struct {
		JWT string `json:"accessJwt"`
		DID string `json:"did"`
	}
	if _, err := b.client.Do(ctx, http.MethodPost, service+"/xrpc/com.atproto.server.createSession", nil, payload, &out); err != nil {
		return blueskySession{}, FailHTTP("bluesky login", err)
	}
	if out.JWT == "" || out.DID == "" {
		return blueskySession{}, Fail(domain.CategoryAuth, false, "bluesky: login returned no session")
	}
	session := blueskySession{JWT: out.JWT, DID: out.DID, Expires: time.Now().Add(50 * time.Minute)}
	b.mu.Lock()
	b.sessions[account.ID] = session
	b.mu.Unlock()
	return session, nil
}

func (b *Bluesky) forget(accountID string) {
	b.mu.Lock()
	delete(b.sessions, accountID)
	b.mu.Unlock()
}

func (b *Bluesky) imageEmbed(ctx context.Context, service, jwt string, media []domain.Media) (map[string]any, error) {
	images := make([]map[string]any, 0, 4)
	for _, item := range media {
		if len(images) >= 4 {
			break
		}
		if !item.IsImage() {
			continue
		}
		data, contentType, err := b.client.Download(ctx, item.URL)
		if err != nil {
			return nil, Fail(domain.CategoryMedia, true, "bluesky: %v", err)
		}
		if contentType == "" {
			contentType = "image/jpeg"
		}
		blob, err := b.uploadBlob(ctx, service, jwt, data, contentType)
		if err != nil {
			return nil, err
		}
		image := map[string]any{"image": blob}
		if item.Alt != "" {
			image["alt"] = truncateRunes(item.Alt, 2000)
		}
		images = append(images, image)
	}
	if len(images) == 0 {
		return nil, nil
	}
	return map[string]any{
		"$type":  "app.bsky.embed.images",
		"images": images,
	}, nil
}

func (b *Bluesky) uploadBlob(ctx context.Context, service, jwt string, data []byte, contentType string) (map[string]any, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, service+"/xrpc/com.atproto.repo.uploadBlob", bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+jwt)
	req.Header.Set("Content-Type", contentType)
	resp, err := b.client.HTTP.Do(req)
	if err != nil {
		return nil, Fail(domain.CategoryMedia, true, "bluesky: upload failed: %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, FailHTTP("bluesky media", &HTTPError{Status: resp.StatusCode, Body: strings.TrimSpace(string(raw))})
	}
	var out struct {
		Blob map[string]any `json:"blob"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || out.Blob == nil {
		return nil, Fail(domain.CategoryMedia, false, "bluesky: unexpected upload response")
	}
	return out.Blob, nil
}

// linkFacets finds plain URLs and marks them as clickable, the way the
// official client does. Offsets are UTF-8 byte offsets, per the AT Protocol.
func linkFacets(text string) []map[string]any {
	facets := make([]map[string]any, 0)
	searchFrom := 0
	for _, token := range strings.Fields(text) {
		if !strings.HasPrefix(token, "http://") && !strings.HasPrefix(token, "https://") {
			continue
		}
		cleaned := strings.TrimRight(token, ".,;:!?)\"']")
		offset := strings.Index(text[searchFrom:], cleaned)
		if offset < 0 {
			continue
		}
		start := searchFrom + offset
		searchFrom = start + len(cleaned)
		facets = append(facets, map[string]any{
			"index": map[string]any{
				"byteStart": start,
				"byteEnd":   start + len(cleaned),
			},
			"features": []map[string]any{{
				"$type": "app.bsky.richtext.facet#link",
				"uri":   cleaned,
			}},
		})
	}
	return facets
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max])
}
