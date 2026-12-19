package app

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type mediaRow struct {
	ID               string
	WorkspaceID      string
	Collection       string
	Type             string
	Path             string
	OriginalFilename string
	MimeType         string
	Size             int64
	Meta             string
	UploadToken      string
	CreatedAt        string
}

func mediaKindOf(mimeType, name string) string {
	mt := strings.ToLower(strings.TrimSpace(strings.Split(mimeType, ";")[0]))
	switch {
	case strings.HasPrefix(mt, "image/"):
		return "image"
	case strings.HasPrefix(mt, "video/"):
		return "video"
	case mt == "application/pdf":
		return "document"
	}
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(name)), ".")
	switch ext {
	case "jpg", "jpeg", "png", "gif", "webp", "heic", "heif", "avif":
		return "image"
	case "mp4", "mov", "webm", "m4v":
		return "video"
	case "pdf":
		return "document"
	}
	return "document"
}

// corruptMediaError is the one message an agent sees when an upload is
// mangled, so it names the usual cause: base64 that was cut short or pasted
// through something that re-encoded it.
func corruptMediaError(reason error) error {
	if reason != nil {
		return fmt.Errorf("the file is corrupt (%v); upload the original bytes, and do not send truncated or re-encoded base64", reason)
	}
	return fmt.Errorf("the file is corrupt; upload the original bytes, and do not send truncated or re-encoded base64")
}

// validateMediaBytes rejects data that only looks like media. A truncated
// base64 payload keeps a valid PNG header, so a header check passes while the
// pixels are cut off and the platform shows a broken image.
func validateMediaBytes(mimeType string, data []byte) error {
	if len(data) == 0 {
		return fmt.Errorf("the file is empty")
	}
	mimeType = strings.ToLower(strings.TrimSpace(strings.Split(mimeType, ";")[0]))
	switch {
	case strings.HasPrefix(mimeType, "image/"):
		switch mimeType {
		case "image/png", "image/jpeg", "image/gif":
			if _, _, err := image.Decode(bytes.NewReader(data)); err != nil {
				return corruptMediaError(err)
			}
		case "image/webp":
			if !bytes.HasPrefix(data, []byte("RIFF")) || len(data) < 12 || string(data[8:12]) != "WEBP" {
				return corruptMediaError(nil)
			}
		case "image/heic", "image/heif", "image/avif":
			if !isISOBMFF(data) {
				return corruptMediaError(nil)
			}
		}
	case mimeType == "video/mp4" || mimeType == "video/quicktime":
		if !isISOBMFF(data) {
			return corruptMediaError(nil)
		}
	case mimeType == "video/webm":
		if len(data) < 4 || !bytes.Equal(data[:4], []byte{0x1a, 0x45, 0xdf, 0xa3}) {
			return corruptMediaError(nil)
		}
	}
	return nil
}

// validateMediaFile is validateMediaBytes for an upload still on disk. Videos
// only need their header, so a large file is not read twice.
func validateMediaFile(mimeType, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	head := make([]byte, 32)
	n, _ := io.ReadFull(f, head)
	head = head[:n]
	if strings.HasPrefix(strings.ToLower(mimeType), "image/") {
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			return err
		}
		switch mimeType {
		case "image/png", "image/jpeg", "image/gif":
			if _, _, err := image.Decode(f); err != nil {
				return corruptMediaError(err)
			}
			return nil
		}
	}
	return validateMediaBytes(mimeType, head)
}

// isISOBMFF reports whether data starts with an ISO base media file box, which
// MP4, MOV, HEIC and AVIF files all do.
func isISOBMFF(data []byte) bool {
	return len(data) >= 12 && string(data[4:8]) == "ftyp"
}

func mediaMaxBytes(kind string) int64 {
	switch kind {
	case "image":
		return 10 * 1024 * 1024
	case "video":
		return 1024 * 1024 * 1024
	default:
		return 100 * 1024 * 1024
	}
}

func mediaURL(path string) string {
	return "/storage/" + strings.TrimPrefix(path, "/")
}

func (s *Server) mediaJSON(m *mediaRow) map[string]any {
	return map[string]any{
		"id":                m.ID,
		"path":              m.Path,
		"url":               mediaURL(m.Path),
		"type":              m.Type,
		"mime_type":         m.MimeType,
		"original_filename": m.OriginalFilename,
		"size":              m.Size,
		"meta":              jsonText(m.Meta),
		"upload_token":      nullableString(m.UploadToken),
		"created_at":        isoOrNil(m.CreatedAt),
	}
}

func (s *Server) mediaByID(ctx context.Context, id, workspaceID string) (*mediaRow, error) {
	var m mediaRow
	err := s.db.QueryRow(ctx,
		`SELECT id, COALESCE(workspace_id,''), COALESCE(collection,'default'), type, path,
		        original_filename, mime_type, size, COALESCE(meta,''), COALESCE(upload_token,''), COALESCE(created_at,'')
		 FROM medias WHERE id = ? AND workspace_id = ?`, id, workspaceID).
		Scan(&m.ID, &m.WorkspaceID, &m.Collection, &m.Type, &m.Path, &m.OriginalFilename, &m.MimeType, &m.Size, &m.Meta, &m.UploadToken, &m.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// mediaUpload receives one chunk of a chunked upload and, on the final chunk,
// stores the file as a temporary upload the composer adopts on save.
func (s *Server) mediaUpload(w http.ResponseWriter, r *http.Request) {
	_, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	fileName := r.Header.Get("X-File-Name")
	if decoded, err := urlQueryUnescape(fileName); err == nil {
		fileName = decoded
	}
	fileName = strings.ToLower(filepath.Base(strings.TrimSpace(fileName)))
	if fileName == "" || fileName == "." || fileName == "/" {
		fileName = "upload"
	}
	uploadID := strings.TrimSpace(r.Header.Get("X-Upload-Id"))
	if uploadID == "" {
		writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{
			"message": "The upload id field is required.",
			"errors":  map[string]any{"upload_id": []string{"The upload id field is required."}},
		})
		return
	}
	start, end, total, parsed := parseContentRange(r.Header.Get("Content-Range"))
	if !parsed || start < 0 || end < start || total < 1 {
		writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{
			"message": "The upload range is invalid.",
			"errors":  map[string]any{"range_start": []string{"The upload range is invalid."}},
		})
		return
	}
	kind := mediaKindOf("", fileName)
	if total > mediaMaxBytes(kind) {
		writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{
			"message": fmt.Sprintf("The file may not be greater than %d MB.", mediaMaxBytes(kind)/(1024*1024)),
			"errors":  map[string]any{"total_size": []string{fmt.Sprintf("The file may not be greater than %d MB.", mediaMaxBytes(kind)/(1024*1024))}},
		})
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{"message": "The upload could not be read."})
		return
	}
	if int64(len(body)) != end-start+1 {
		writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{
			"message": "The upload chunk length does not match its range.",
			"errors":  map[string]any{"range_start": []string{"The upload chunk length does not match its range."}},
		})
		return
	}

	sum := md5.Sum([]byte(ws.ID + fileName + strconv.FormatInt(total, 10) + uploadID))
	identifier := hex.EncodeToString(sum[:])
	chunkPath := filepath.Join(s.cfg.MediaDir, "chunks", identifier)

	received := int64(0)
	if info, err := os.Stat(chunkPath); err == nil {
		received = info.Size()
	}
	if start > received {
		writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{
			"message": "The upload is out of order.",
			"errors":  map[string]any{"range_start": []string{"The upload is out of order."}},
		})
		return
	}
	if start < received {
		progress := int(float64(received) / float64(total) * 100)
		writeJSON(w, map[string]any{"done": false, "progress": progress})
		return
	}
	if err := os.MkdirAll(filepath.Dir(chunkPath), 0o755); err != nil {
		s.serverError(w, r, err)
		return
	}
	f, err := os.OpenFile(chunkPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	_, writeErr := f.Write(body)
	_ = f.Close()
	if writeErr != nil {
		s.serverError(w, r, writeErr)
		return
	}

	if end+1 < total {
		progress := int(float64(end+1) / float64(total) * 100)
		writeJSON(w, map[string]any{"done": false, "progress": progress})
		return
	}

	mimeType := mime.TypeByExtension(filepath.Ext(fileName))
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	if head, err := os.Open(chunkPath); err == nil {
		buf := make([]byte, 512)
		n, _ := head.Read(buf)
		_ = head.Close()
		if n > 0 {
			sniffed := http.DetectContentType(buf[:n])
			if sniffed != "" && sniffed != "application/octet-stream" {
				mimeType = sniffed
			}
		}
	}
	mimeType = strings.TrimSpace(strings.Split(mimeType, ";")[0])
	kind = mediaKindOf(mimeType, fileName)
	if kind != "image" && kind != "video" {
		_ = os.Remove(chunkPath)
		writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{
			"message": "Only images and videos can be uploaded.",
			"errors":  map[string]any{"file": []string{"Only images and videos can be uploaded."}},
		})
		return
	}
	if err := validateMediaFile(mimeType, chunkPath); err != nil {
		// Do not keep the bad bytes: an incomplete upload would be adopted by
		// the composer and published as a broken image.
		_ = os.Remove(chunkPath)
		writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{
			"message": err.Error(),
			"errors":  map[string]any{"file": []string{err.Error()}},
		})
		return
	}
	meta := map[string]any{}
	if d, err := strconv.ParseFloat(strings.TrimSpace(r.Header.Get("X-Media-Duration")), 64); err == nil && d >= 0 && d <= 86400 {
		meta["duration"] = d
	}
	if kind == "image" {
		if f, err := os.Open(chunkPath); err == nil {
			if cfg, _, err := image.DecodeConfig(f); err == nil {
				meta["width"] = cfg.Width
				meta["height"] = cfg.Height
			}
			_ = f.Close()
		}
	}

	id := newID()
	ext := strings.ToLower(filepath.Ext(fileName))
	if ext == "" || len(ext) > 6 {
		ext = extensionForMime(mimeType)
	}
	path := "medias/" + id + ext
	dst := filepath.Join(s.cfg.MediaDir, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		s.serverError(w, r, err)
		return
	}
	if err := os.Rename(chunkPath, dst); err != nil {
		// A cross-device rename falls back to a copy.
		src, openErr := os.Open(chunkPath)
		if openErr != nil {
			s.serverError(w, r, openErr)
			return
		}
		out, createErr := os.Create(dst)
		if createErr != nil {
			_ = src.Close()
			s.serverError(w, r, createErr)
			return
		}
		_, copyErr := io.Copy(out, src)
		_ = out.Close()
		_ = src.Close()
		if copyErr != nil {
			s.serverError(w, r, copyErr)
			return
		}
		_ = os.Remove(chunkPath)
	}
	size := total
	now := nowISO()
	metaJSON := jsonString(meta)
	uploadToken := newID()
	_, err = s.db.Exec(r.Context(),
		`INSERT INTO medias (id, workspace_id, collection, type, path, original_filename, mime_type, size, order_index, meta, upload_token, created_at, updated_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		id, ws.ID, "uploads", kind, path, fileName, mimeType, size, 0, metaJSON, uploadToken, now, now)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	m := &mediaRow{
		ID: id, WorkspaceID: ws.ID, Collection: "uploads", Type: kind, Path: path,
		OriginalFilename: fileName, MimeType: mimeType, Size: size, Meta: metaJSON,
		UploadToken: uploadToken, CreatedAt: now,
	}
	out := s.mediaJSON(m)
	out["done"] = true
	writeJSON(w, out)
}

func parseContentRange(raw string) (start, end, total int64, ok bool) {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "bytes ")
	if raw == "" {
		return 0, 0, 0, false
	}
	var rangePart, totalPart string
	if i := strings.Index(raw, "/"); i >= 0 {
		rangePart, totalPart = raw[:i], raw[i+1:]
	} else {
		rangePart = raw
	}
	if i := strings.Index(rangePart, "-"); i >= 0 {
		start, _ = strconv.ParseInt(strings.TrimSpace(rangePart[:i]), 10, 64)
		end, _ = strconv.ParseInt(strings.TrimSpace(rangePart[i+1:]), 10, 64)
	}
	total = -1
	if totalPart != "*" && totalPart != "" {
		total, _ = strconv.ParseInt(strings.TrimSpace(totalPart), 10, 64)
	}
	return start, end, total, total > 0
}

func urlQueryUnescape(raw string) (string, error) {
	return url.QueryUnescape(raw)
}

// mediaImport downloads a remote image into a temporary upload so the composer
// can adopt it, and records the import for the polling endpoint.
func (s *Server) mediaImport(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	var in map[string]any
	_ = decodeJSONBody(r, &in)
	remoteURL := stringField(in, "url")
	if remoteURL == "" {
		remoteURL = formValue(r, "url")
	}
	if remoteURL == "" {
		writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{
			"message": "The url field is required.",
			"errors":  map[string]any{"url": []string{"The url field is required."}},
		})
		return
	}
	importID := newID()
	now := nowISO()
	_, _ = s.db.Exec(r.Context(),
		`INSERT INTO media_imports (id, workspace_id, user_id, status, created_at, updated_at) VALUES (?,?,?,?,?,?)`,
		importID, ws.ID, u.ID, "pending", now, now)

	media, reason := s.downloadRemoteMedia(r, ws.ID, remoteURL)
	if media != nil {
		_, _ = s.db.Exec(r.Context(),
			`UPDATE media_imports SET status = 'done', media_id = ?, updated_at = ? WHERE id = ?`,
			media.ID, nowISO(), importID)
	} else {
		if reason == "" {
			reason = "unreachable"
		}
		_, _ = s.db.Exec(r.Context(),
			`UPDATE media_imports SET status = 'failed', reason = ?, updated_at = ? WHERE id = ?`,
			reason, nowISO(), importID)
	}
	writeJSONStatus(w, http.StatusAccepted, map[string]any{
		"import_id":  importID,
		"import_ids": []string{importID},
	})
}

func (s *Server) downloadRemoteMedia(r *http.Request, workspaceID, remoteURL string) (*mediaRow, string) {
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, remoteURL, nil)
	if err != nil {
		return nil, "unreachable"
	}
	req.Header.Set("User-Agent", "TryPost/1.0")
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, "unreachable"
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "unreachable"
	}
	limited := io.LimitReader(resp.Body, mediaMaxBytes("image")+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, "unreachable"
	}
	if int64(len(data)) > mediaMaxBytes("image") {
		return nil, "too_large"
	}
	mimeType := strings.TrimSpace(strings.Split(resp.Header.Get("Content-Type"), ";")[0])
	if mimeType == "" {
		mimeType = http.DetectContentType(data)
	}
	kind := mediaKindOf(mimeType, remoteURL)
	if kind != "image" && kind != "video" {
		return nil, "type_not_allowed"
	}
	if err := validateMediaBytes(mimeType, data); err != nil {
		return nil, "corrupt"
	}
	ext := strings.ToLower(filepath.Ext(remoteURL))
	if ext == "" || len(ext) > 6 {
		ext = extensionForMime(mimeType)
	}
	id := newID()
	path := "medias/" + id + ext
	dst := filepath.Join(s.cfg.MediaDir, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return nil, "unreachable"
	}
	if err := os.WriteFile(dst, data, 0o644); err != nil {
		return nil, "unreachable"
	}
	meta := map[string]any{}
	if kind == "image" {
		if cfg, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil {
			meta["width"] = cfg.Width
			meta["height"] = cfg.Height
		}
	}
	name := filepath.Base(strings.Split(remoteURL, "?")[0])
	if name == "" || name == "." || name == "/" {
		name = id + ext
	}
	now := nowISO()
	metaJSON := jsonString(meta)
	uploadToken := newID()
	_, err = s.db.Exec(r.Context(),
		`INSERT INTO medias (id, workspace_id, collection, type, path, original_filename, mime_type, size, order_index, meta, upload_token, created_at, updated_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		id, workspaceID, "uploads", kind, path, strings.ToLower(name), mimeType, len(data), 0, metaJSON, uploadToken, now, now)
	if err != nil {
		return nil, "unreachable"
	}
	return &mediaRow{
		ID: id, WorkspaceID: workspaceID, Collection: "uploads", Type: kind, Path: path,
		OriginalFilename: strings.ToLower(name), MimeType: mimeType, Size: int64(len(data)),
		Meta: metaJSON, UploadToken: uploadToken, CreatedAt: now,
	}, ""
}

// storeMediaBytes writes already-decoded bytes as an uploads row. The MCP
// upload-media tool uses it for images an agent generated or downloaded, so
// they live under /storage like composer uploads instead of relying on a
// third-party URL that may expire before the post is published.
func (s *Server) storeMediaBytes(ctx context.Context, workspaceID string, data []byte, fileName, mimeType string) (*mediaRow, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("the file is empty")
	}
	dir := filepath.Join(s.cfg.MediaDir, "chunks")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	tmp := filepath.Join(dir, "upload-"+newID())
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return nil, err
	}
	defer os.Remove(tmp)
	return s.storeMediaFile(ctx, workspaceID, tmp, fileName, mimeType)
}

// storeMediaFile adopts a file that already exists on disk as an uploads row
// and moves it under MediaDir. A chat client cannot attach a file to an MCP
// tool call, so upload-media may stream base64 chunks into a temporary file
// and hand the finished file to this function.
func (s *Server) storeMediaFile(ctx context.Context, workspaceID, srcPath, fileName, mimeType string) (*mediaRow, error) {
	fileName = strings.ToLower(filepath.Base(strings.TrimSpace(fileName)))
	if fileName == "" || fileName == "." || fileName == "/" || fileName == ".." {
		fileName = "upload"
	}
	info, err := os.Stat(srcPath)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return nil, fmt.Errorf("the upload is not a file")
	}
	head := make([]byte, 512)
	f, err := os.Open(srcPath)
	if err != nil {
		return nil, err
	}
	n, _ := f.Read(head)
	_ = f.Close()
	sniffed := strings.TrimSpace(strings.Split(http.DetectContentType(head[:n]), ";")[0])
	declared := strings.TrimSpace(strings.Split(mimeType, ";")[0])
	switch {
	case strings.HasPrefix(sniffed, "image/"), strings.HasPrefix(sniffed, "video/"):
		// The bytes win: agents often label a re-encoded file with the wrong
		// extension or MIME type, and a mislabeled file publishes badly.
		mimeType = sniffed
	case declared != "" && declared != "application/octet-stream":
		mimeType = declared
	default:
		mimeType = sniffed
	}
	kind := mediaKindOf(mimeType, fileName)
	if kind != "image" && kind != "video" {
		return nil, fmt.Errorf("only images and videos can be published")
	}
	if info.Size() > mediaMaxBytes(kind) {
		return nil, fmt.Errorf("the file may not be greater than %d MB", mediaMaxBytes(kind)/(1024*1024))
	}
	if err := validateMediaFile(mimeType, srcPath); err != nil {
		return nil, err
	}
	ext := extensionForMime(mimeType)
	if ext == "" || ext == ".bin" {
		ext = strings.ToLower(filepath.Ext(fileName))
	}
	if ext == "" || len(ext) > 6 {
		ext = ".bin"
	}
	id := newID()
	path := "medias/" + id + ext
	dst := filepath.Join(s.cfg.MediaDir, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return nil, err
	}
	if err := moveFile(srcPath, dst); err != nil {
		return nil, err
	}
	meta := map[string]any{}
	if kind == "image" {
		if f, err := os.Open(dst); err == nil {
			if cfg, _, err := image.DecodeConfig(f); err == nil {
				meta["width"] = cfg.Width
				meta["height"] = cfg.Height
			}
			_ = f.Close()
		}
	}
	now := nowISO()
	metaJSON := jsonString(meta)
	uploadToken := newID()
	_, err = s.db.Exec(ctx,
		`INSERT INTO medias (id, workspace_id, collection, type, path, original_filename, mime_type, size, order_index, meta, upload_token, created_at, updated_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		id, workspaceID, "uploads", kind, path, fileName, mimeType, info.Size(), 0, metaJSON, uploadToken, now, now)
	if err != nil {
		_ = os.Remove(dst)
		return nil, err
	}
	return &mediaRow{
		ID: id, WorkspaceID: workspaceID, Collection: "uploads", Type: kind, Path: path,
		OriginalFilename: fileName, MimeType: mimeType, Size: info.Size(),
		Meta: metaJSON, UploadToken: uploadToken, CreatedAt: now,
	}, nil
}

// moveFile renames src to dst and falls back to a copy across devices.
func moveFile(src, dst string) error {
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Remove(src)
}

func (s *Server) mediaImportShow(w http.ResponseWriter, r *http.Request) {
	u, ws, ok := s.workspaceContext(w, r)
	if !ok {
		return
	}
	id := r.PathValue("import")
	var status, reason, mediaID string
	err := s.db.QueryRow(r.Context(),
		`SELECT status, COALESCE(reason,''), COALESCE(media_id,'') FROM media_imports
		 WHERE id = ? AND workspace_id = ? AND user_id = ?`, id, ws.ID, u.ID).
		Scan(&status, &reason, &mediaID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var media any
	if mediaID != "" {
		if m, err := s.mediaByID(r.Context(), mediaID, ws.ID); err == nil {
			media = s.mediaJSON(m)
		}
	}
	writeJSON(w, map[string]any{
		"status":   status,
		"media":    media,
		"reason":   nullableString(reason),
		"replaces": nil,
	})
}

// mediaServe streams stored media from the data directory.
func (s *Server) mediaServe(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/storage/")
	name = strings.TrimPrefix(name, "/")
	if name == "" || strings.Contains(name, "..") {
		http.NotFound(w, r)
		return
	}
	full := filepath.Join(s.cfg.MediaDir, filepath.FromSlash(name))
	info, err := os.Stat(full)
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}
	if ct := mime.TypeByExtension(filepath.Ext(full)); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeFile(w, r, full)
}

func extensionForMime(mimeType string) string {
	switch mimeType {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/gif":
		return ".gif"
	case "image/webp":
		return ".webp"
	case "video/mp4":
		return ".mp4"
	case "video/quicktime":
		return ".mov"
	case "application/pdf":
		return ".pdf"
	}
	if exts, err := mime.ExtensionsByType(mimeType); err == nil && len(exts) > 0 {
		return exts[0]
	}
	return ".bin"
}
