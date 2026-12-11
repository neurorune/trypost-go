package domain

import "time"

// MediaAsset is an uploaded file owned by a workspace. Publishers fetch it
// over HTTP using URL; StorageKey is an internal detail and never serialized.
type MediaAsset struct {
	ID          string    `json:"id"`
	WorkspaceID string    `json:"workspace_id"`
	Filename    string    `json:"filename"`
	MIME        string    `json:"mime_type"`
	Size        int64     `json:"size"`
	Width       int       `json:"width"`
	Height      int       `json:"height"`
	Alt         string    `json:"alt"`
	URL         string    `json:"url"`
	StorageKey  string    `json:"-"`
	CreatedAt   time.Time `json:"created_at"`
}

// MediaPage is one page of the media library.
type MediaPage struct {
	Assets []MediaAsset `json:"assets"`
	Total  int          `json:"total"`
}
