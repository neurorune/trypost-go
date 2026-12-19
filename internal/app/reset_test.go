package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func writeTestMedia(t *testing.T, dir, rel, body string) string {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
	return full
}

func TestResetPostsClearsPostTablesAndUnusedMedia(t *testing.T) {
	s := testServer(t)
	ctx := context.Background()

	orphan := writeTestMedia(t, s.cfg.MediaDir, "medias/orphan.png", "orphan")
	kept := writeTestMedia(t, s.cfg.MediaDir, "medias/kept.png", "kept")
	logo := writeTestMedia(t, s.cfg.MediaDir, "medias/logo.png", "logo")

	if _, err := s.db.Exec(ctx,
		`INSERT INTO posts (id, workspace_id, content, media, status, publish_status)
		 VALUES (?,?,?,?,?,?), (?,?,?,?,?,?)`,
		"p1", "ws1", "first", `[{"path":"medias/orphan.png"}]`, "published", "published",
		"p2", "ws1", "second", `[{"path":"medias/kept.png"}]`, "draft", "pending"); err != nil {
		t.Fatalf("insert posts: %v", err)
	}
	if _, err := s.db.Exec(ctx, `INSERT INTO post_workspace_label (post_id, workspace_label_id) VALUES ('p1','l1')`); err != nil {
		t.Fatalf("insert label: %v", err)
	}
	if _, err := s.db.Exec(ctx, `INSERT INTO post_notes (id, post_id, body) VALUES ('n1','p1','note')`); err != nil {
		t.Fatalf("insert note: %v", err)
	}
	if _, err := s.db.Exec(ctx, `INSERT INTO post_note_reactions (id, post_note_id, user_id, emoji) VALUES ('r1','n1','u1','+1')`); err != nil {
		t.Fatalf("insert reaction: %v", err)
	}
	if _, err := s.db.Exec(ctx,
		`INSERT INTO ideas (id, workspace_id, title, body, media) VALUES ('i1','ws1','idea','body',?)`,
		`[{"path":"medias/kept.png","url":"/storage/medias/kept.png"}]`); err != nil {
		t.Fatalf("insert idea: %v", err)
	}
	for _, row := range []struct {
		id, collection, path string
	}{
		{"m-orphan", "uploads", "medias/orphan.png"},
		{"m-kept", "uploads", "medias/kept.png"},
		{"m-logo", "logo", "medias/logo.png"},
	} {
		if _, err := s.db.Exec(ctx,
			`INSERT INTO medias (id, workspace_id, collection, type, path, original_filename, mime_type, size)
			 VALUES (?,?,?,?,?,?,?,?)`,
			row.id, "ws1", row.collection, "image", row.path, "file.png", "image/png", 1); err != nil {
			t.Fatalf("insert media %s: %v", row.id, err)
		}
	}

	summary, err := ResetPosts(ctx, s.db, s.cfg, ResetPostsOptions{})
	if err != nil {
		t.Fatalf("reset: %v", err)
	}
	if summary.Posts != 2 || summary.PostLabels != 1 || summary.PostNotes != 1 || summary.PostNoteReactions != 1 {
		t.Fatalf("summary = %+v", summary)
	}
	if summary.MediaRows != 1 || summary.MediaFiles != 1 || summary.MediaBytes != int64(len("orphan")) {
		t.Fatalf("media summary = %+v", summary)
	}
	if !summary.Vacuumed {
		t.Fatalf("expected the sqlite database to be vacuumed: %q", summary.VacuumError)
	}

	for _, table := range []string{"posts", "post_workspace_label", "post_notes", "post_note_reactions"} {
		var count int
		if err := s.db.QueryRow(ctx, `SELECT COUNT(*) FROM `+table).Scan(&count); err != nil {
			t.Fatalf("count %s: %v", table, err)
		}
		if count != 0 {
			t.Fatalf("%s still has %d rows", table, count)
		}
	}
	if _, err := os.Stat(orphan); !os.IsNotExist(err) {
		t.Fatalf("orphan media still exists: %v", err)
	}
	if _, err := os.Stat(kept); err != nil {
		t.Fatalf("idea media was removed: %v", err)
	}
	if _, err := os.Stat(logo); err != nil {
		t.Fatalf("logo media was removed: %v", err)
	}
	var ideaMedia string
	if err := s.db.QueryRow(ctx, `SELECT media FROM ideas WHERE id = 'i1'`).Scan(&ideaMedia); err != nil || ideaMedia == "" {
		t.Fatalf("idea was changed: %q %v", ideaMedia, err)
	}
}

func TestResetPostsKeepMedia(t *testing.T) {
	s := testServer(t)
	ctx := context.Background()
	file := writeTestMedia(t, s.cfg.MediaDir, "medias/keep.png", "keep")
	if _, err := s.db.Exec(ctx,
		`INSERT INTO posts (id, workspace_id, content, media) VALUES ('p1','ws1','x',?)`,
		`[{"path":"medias/keep.png"}]`); err != nil {
		t.Fatalf("insert post: %v", err)
	}
	if _, err := s.db.Exec(ctx,
		`INSERT INTO medias (id, workspace_id, collection, type, path, original_filename, mime_type, size)
		 VALUES ('m1','ws1','uploads','image','medias/keep.png','keep.png','image/png',1)`); err != nil {
		t.Fatalf("insert media: %v", err)
	}

	summary, err := ResetPosts(ctx, s.db, s.cfg, ResetPostsOptions{KeepMedia: true})
	if err != nil {
		t.Fatalf("reset: %v", err)
	}
	if summary.Posts != 1 || summary.MediaRows != 0 || summary.MediaFiles != 0 {
		t.Fatalf("summary = %+v", summary)
	}
	if _, err := os.Stat(file); err != nil {
		t.Fatalf("media should have been kept: %v", err)
	}
	var count int
	if err := s.db.QueryRow(ctx, `SELECT COUNT(*) FROM medias`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("media rows = %d, %v", count, err)
	}
}

func TestNormalizeMediaRelPath(t *testing.T) {
	cfg := Config{PublicURL: "https://trypost.example"}
	cases := map[string]string{
		"medias/a.png":          "medias/a.png",
		"/storage/medias/a.png": "medias/a.png",
		"https://trypost.example/storage/medias/a.png?x=1": "medias/a.png",
		"../secret":   "",
		"/etc/passwd": "",
		"":            "",
	}
	for in, want := range cases {
		if got := normalizeMediaRelPath(cfg, in); got != want {
			t.Errorf("normalize(%q) = %q, want %q", in, got, want)
		}
	}
}
