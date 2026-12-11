package sqlstore

import (
	"context"
	"io"
	"io/fs"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/neurorune/trypost-go/internal/domain"
	"github.com/neurorune/trypost-go/internal/secret"
	"github.com/neurorune/trypost-go/internal/store/storetest"
)

func testStore(t *testing.T) *Store {
	t.Helper()
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i + 1)
	}
	cipher, err := secret.New(key)
	if err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	dsn := "file:" + filepath.Join(t.TempDir(), "test.db") + "?_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	st, err := Open(context.Background(), SQLite, dsn, cipher, log)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(st.Close)
	if err := st.Migrate(context.Background()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return st
}

func TestSQLiteContract(t *testing.T) {
	st := testStore(t)
	storetest.Run(t, st)
}

func TestMigrateIsIdempotent(t *testing.T) {
	st := testStore(t)
	if err := st.Migrate(context.Background()); err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	var count int
	if err := st.db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	entries, err := fs.ReadDir(migrationsFS, "migrations/sqlite")
	if err != nil {
		t.Fatal(err)
	}
	expected := 0
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			expected++
		}
	}
	if count != expected {
		t.Fatalf("want %d recorded migrations, got %d", expected, count)
	}
}

func TestTokensEncryptedAtRest(t *testing.T) {
	st := testStore(t)
	ctx := context.Background()
	ws, err := st.EnsureWorkspace(ctx, "Enc")
	if err != nil {
		t.Fatal(err)
	}
	ch := domainChannel(ws.ID)
	if err := st.CreateChannel(ctx, ch); err != nil {
		t.Fatal(err)
	}
	var raw []byte
	if err := st.db.QueryRow(`SELECT access_token FROM social_accounts WHERE id = ?`, ch.ID).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	if len(raw) == 0 {
		t.Fatal("stored token is empty")
	}
	if string(raw) == ch.AccessToken {
		t.Fatal("access token was stored in plaintext")
	}
	var plain []byte
	_ = st.db.QueryRow(`SELECT access_token FROM social_accounts WHERE id = ?`, ch.ID).Scan(&plain)
	if string(plain) == ch.AccessToken {
		t.Fatal("access token was stored in plaintext")
	}
}

func TestAPIKeyHashAtRest(t *testing.T) {
	st := testStore(t)
	ctx := context.Background()
	ws, _ := st.EnsureWorkspace(ctx, "Hash")
	plaintext, _, err := st.CreateToken(ctx, ws.ID, "t", []string{"*"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var stored []byte
	if err := st.db.QueryRow(`SELECT token_hash FROM api_tokens LIMIT 1`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if string(stored) == plaintext {
		t.Fatal("token was stored in plaintext")
	}
}

func TestMariaDBDSN(t *testing.T) {
	got, err := mariaDSN("mariadb://root:p%40ss@localhost/trypost?tls=true")
	if err != nil {
		t.Fatal(err)
	}
	want := "root:p@ss@tcp(localhost:3306)/trypost?charset=utf8mb4&parseTime=true&tls=true"
	if got != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}

func TestPlaceholderRebind(t *testing.T) {
	st := &Store{dialect: Postgres}
	got := st.q(`SELECT * FROM t WHERE a = ? AND b = '?' AND c = ?`)
	want := `SELECT * FROM t WHERE a = $1 AND b = '?' AND c = $2`
	if got != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
	maria := &Store{dialect: MariaDB}
	if maria.q("a = ?") != "a = ?" {
		t.Fatal("mariadb placeholders must not be rewritten")
	}
}

func TestSplitStatements(t *testing.T) {
	body := "CREATE TABLE t (a text); -- comment ; inside\nINSERT INTO t VALUES ('a;b');"
	got := splitStatements(body)
	if len(got) != 2 {
		t.Fatalf("want 2 statements, got %d: %#v", len(got), got)
	}
	if got[1] != "INSERT INTO t VALUES ('a;b')" {
		t.Fatalf("quoted semicolon was split: %q", got[1])
	}
}

// domainChannel builds a channel for the encryption-at-rest test.
func domainChannel(wsID string) *domain.Channel {
	return &domain.Channel{
		ID: "44444444-4444-4444-8444-444444444444", WorkspaceID: wsID,
		Platform: domain.PlatformTelegram, PlatformUserID: "tg1", Username: "bot",
		AccessToken: "123456:secret-bot-token",
	}
}
