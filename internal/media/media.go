// Package media stores uploaded files on local disk and records them in the
// database. Files are served from an unguessable workspace/id path so social
// networks can fetch them without an API token.
package media

import (
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/neurorune/trypost-go/internal/domain"
	"github.com/neurorune/trypost-go/internal/store"
)

// Service owns the media directory and its metadata.
type Service struct {
	store     store.Store
	dir       string
	publicURL string
	maxBytes  int64
}

// New creates the directory and returns a media service.
func New(st store.Store, dir, publicURL string, maxBytes int64) (*Service, error) {
	if strings.TrimSpace(dir) == "" {
		dir = "data/media"
	}
	if maxBytes <= 0 {
		maxBytes = 64 << 20
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create media directory: %w", err)
	}
	return &Service{
		store:     st,
		dir:       dir,
		publicURL: strings.TrimRight(publicURL, "/"),
		maxBytes:  maxBytes,
	}, nil
}

// MaxBytes is the upload limit exposed to HTTP handlers.
func (s *Service) MaxBytes() int64 { return s.maxBytes }

// Upload copies src into the library. The returned asset URL is absolute when
// a public base URL is configured.
func (s *Service) Upload(ctx context.Context, workspaceID, filename, alt string, src io.Reader) (*domain.MediaAsset, error) {
	id := uuid.NewString()
	tmp, err := os.CreateTemp(s.dir, ".upload-*")
	if err != nil {
		return nil, fmt.Errorf("create upload file: %w", err)
	}
	tmpName := tmp.Name()
	defer func() {
		tmp.Close()
		_ = os.Remove(tmpName)
	}()

	written, err := io.Copy(tmp, io.LimitReader(src, s.maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("store upload: %w", err)
	}
	if written > s.maxBytes {
		return nil, domain.Invalid("file", fmt.Sprintf("file exceeds %d MiB", s.maxBytes>>20))
	}
	if written == 0 {
		return nil, domain.Invalid("file", "file is empty")
	}
	if err := tmp.Sync(); err != nil {
		return nil, fmt.Errorf("flush upload: %w", err)
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	head := make([]byte, 512)
	n, _ := io.ReadFull(tmp, head)
	head = head[:n]
	mimeType := detectMIME(head, filename)
	ext, ok := extensionFor(mimeType)
	if !ok {
		return nil, domain.Invalid("file", "unsupported file type "+mimeType+"; upload an image, video or PDF")
	}
	width, height := imageSize(tmp)

	storageKey := filepath.Join(safeSegment(workspaceID), id+ext)
	finalPath := filepath.Join(s.dir, storageKey)
	if err := os.MkdirAll(filepath.Dir(finalPath), 0o755); err != nil {
		return nil, fmt.Errorf("create media workspace: %w", err)
	}
	if err := os.Rename(tmpName, finalPath); err != nil {
		return nil, fmt.Errorf("finalize upload: %w", err)
	}
	asset := &domain.MediaAsset{
		ID:          id,
		WorkspaceID: workspaceID,
		Filename:    cleanFilename(filename),
		MIME:        mimeType,
		Size:        written,
		Width:       width,
		Height:      height,
		Alt:         strings.TrimSpace(alt),
		URL:         s.publicURL + "/media/" + workspaceID + "/" + id,
		StorageKey:  storageKey,
		CreatedAt:   time.Now().UTC(),
	}
	if err := s.store.CreateMedia(ctx, asset); err != nil {
		_ = os.Remove(finalPath)
		return nil, err
	}
	return asset, nil
}

// List returns a page of the workspace library.
func (s *Service) List(ctx context.Context, workspaceID string, limit, offset int) (domain.MediaPage, error) {
	return s.store.ListMedia(ctx, workspaceID, limit, offset)
}

// Get returns one asset.
func (s *Service) Get(ctx context.Context, workspaceID, id string) (*domain.MediaAsset, error) {
	return s.store.GetMedia(ctx, workspaceID, id)
}

// Delete removes metadata first, then the file. A missing file is not an
// error: the database is the source of truth.
func (s *Service) Delete(ctx context.Context, workspaceID, id string) error {
	asset, err := s.store.GetMedia(ctx, workspaceID, id)
	if err != nil {
		return err
	}
	if err := s.store.DeleteMedia(ctx, workspaceID, id); err != nil {
		return err
	}
	if path, err := s.FilePath(asset); err == nil {
		_ = os.Remove(path)
	}
	return nil
}

// FilePath resolves an asset to a file inside the media directory, refusing
// any key that could escape it.
func (s *Service) FilePath(asset *domain.MediaAsset) (string, error) {
	key := filepath.Clean(asset.StorageKey)
	if key == "." || filepath.IsAbs(key) || strings.HasPrefix(key, "..") {
		return "", errors.New("invalid media storage key")
	}
	path := filepath.Join(s.dir, key)
	root, err := filepath.Abs(s.dir)
	if err != nil {
		return "", err
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if abs != root && !strings.HasPrefix(abs, root+string(os.PathSeparator)) {
		return "", errors.New("media path escapes storage directory")
	}
	return abs, nil
}

func safeSegment(value string) string {
	value = filepath.Base(strings.TrimSpace(value))
	if value == "." || value == string(os.PathSeparator) || value == "" {
		return "unknown"
	}
	return value
}

func cleanFilename(name string) string {
	name = filepath.Base(strings.TrimSpace(name))
	name = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, name)
	if name == "" || name == "." {
		return "upload"
	}
	if len(name) > 180 {
		name = name[:180]
	}
	return name
}

func detectMIME(head []byte, filename string) string {
	if len(head) > 0 {
		if detected := http.DetectContentType(head); detected != "" && detected != "application/octet-stream" {
			return detected
		}
	}
	if byExt := mime.TypeByExtension(strings.ToLower(filepath.Ext(filename))); byExt != "" {
		if semi := strings.IndexByte(byExt, ';'); semi >= 0 {
			byExt = byExt[:semi]
		}
		return byExt
	}
	return "application/octet-stream"
}

func extensionFor(mimeType string) (string, bool) {
	switch mimeType {
	case "image/jpeg":
		return ".jpg", true
	case "image/png":
		return ".png", true
	case "image/gif":
		return ".gif", true
	case "image/webp":
		return ".webp", true
	case "video/mp4":
		return ".mp4", true
	case "video/quicktime":
		return ".mov", true
	case "video/webm":
		return ".webm", true
	case "application/pdf":
		return ".pdf", true
	default:
		return "", false
	}
}

func imageSize(r io.ReadSeeker) (int, int) {
	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return 0, 0
	}
	cfg, _, err := image.DecodeConfig(r)
	if err != nil {
		return 0, 0
	}
	return cfg.Width, cfg.Height
}
