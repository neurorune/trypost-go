package media

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"strings"
	"testing"

	"github.com/neurorune/trypost-go/internal/domain"
	"github.com/neurorune/trypost-go/internal/store/memory"
)

func newTestService(t *testing.T) (*Service, *memory.Store, string) {
	t.Helper()
	st := memory.New()
	ws, err := st.EnsureWorkspace(context.Background(), "Media")
	if err != nil {
		t.Fatal(err)
	}
	svc, err := New(st, t.TempDir(), "https://example.test", 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	return svc, st, ws.ID
}

func pngBytes(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for x := 0; x < width; x++ {
		for y := 0; y < height; y++ {
			img.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 128, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestUploadRoundTrip(t *testing.T) {
	t.Parallel()
	svc, _, wsID := newTestService(t)
	ctx := context.Background()

	raw := pngBytes(t, 12, 7)
	asset, err := svc.Upload(ctx, wsID, "photo.png", "a photo", bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("Upload: %v", err)
	}
	if asset.ID == "" || asset.MIME != "image/png" {
		t.Fatalf("unexpected asset: %+v", asset)
	}
	if asset.Width != 12 || asset.Height != 7 {
		t.Fatalf("wrong dimensions: %dx%d", asset.Width, asset.Height)
	}
	if asset.Size != int64(len(raw)) || asset.Alt != "a photo" {
		t.Fatalf("wrong size/alt: %+v", asset)
	}
	if asset.URL != "https://example.test/media/"+wsID+"/"+asset.ID {
		t.Fatalf("wrong URL: %s", asset.URL)
	}

	path, err := svc.FilePath(asset)
	if err != nil {
		t.Fatalf("FilePath: %v", err)
	}
	stored, err := readFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(stored, raw) {
		t.Fatal("stored bytes differ from upload")
	}

	got, err := svc.Get(ctx, wsID, asset.ID)
	if err != nil || got.Filename != "photo.png" {
		t.Fatalf("Get: %+v %v", got, err)
	}

	page, err := svc.List(ctx, wsID, 10, 0)
	if err != nil || page.Total != 1 || len(page.Assets) != 1 {
		t.Fatalf("List: %+v %v", page, err)
	}

	if err := svc.Delete(ctx, wsID, asset.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := readFile(path); !strings.Contains(err.Error(), "no such file") {
		t.Fatalf("file still exists: %v", err)
	}
	if _, err := svc.Get(ctx, wsID, asset.ID); err == nil {
		t.Fatal("metadata still exists after delete")
	}
}

func TestUploadValidation(t *testing.T) {
	t.Parallel()
	svc, _, wsID := newTestService(t)
	ctx := context.Background()

	if _, err := svc.Upload(ctx, wsID, "empty.png", "", bytes.NewReader(nil)); err == nil {
		t.Fatal("empty upload was accepted")
	}

	big := make([]byte, (1<<20)+1)
	if _, err := svc.Upload(ctx, wsID, "big.png", "", bytes.NewReader(big)); err == nil {
		t.Fatal("oversized upload was accepted")
	}

	if _, err := svc.Upload(ctx, wsID, "script.sh", "", strings.NewReader("#!/bin/sh\necho hi\n")); err == nil {
		t.Fatal("unsupported file was accepted")
	}
}

func TestFilePathRejectsTraversal(t *testing.T) {
	t.Parallel()
	svc, _, wsID := newTestService(t)
	asset := &domain.MediaAsset{ID: "x", WorkspaceID: wsID, StorageKey: "../../etc/passwd"}
	if _, err := svc.FilePath(asset); err == nil {
		t.Fatal("traversal key was accepted")
	}
	asset.StorageKey = "/etc/passwd"
	if _, err := svc.FilePath(asset); err == nil {
		t.Fatal("absolute key was accepted")
	}
}

func readFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}
