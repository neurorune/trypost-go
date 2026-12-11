package sqlstore

import (
	"context"
	"io"
	"log/slog"
	"os"
	"testing"

	"github.com/neurorune/trypost-go/internal/secret"
	"github.com/neurorune/trypost-go/internal/store/storetest"
)

// The external-database tests only run when a disposable database URL is
// provided. They are how the Postgres and MariaDB dialects stay verified
// without making `go test ./...` require Docker.
//
//	TRYPOST_TEST_POSTGRES_URL=postgres://postgres:postgres@localhost:55432/trypost?sslmode=disable
//	TRYPOST_TEST_MARIADB_URL=root:root@tcp(localhost:53306)/trypost?parseTime=true
func TestPostgresContract(t *testing.T) {
	dsn := os.Getenv("TRYPOST_TEST_POSTGRES_URL")
	if dsn == "" {
		t.Skip("set TRYPOST_TEST_POSTGRES_URL to run the PostgreSQL contract")
	}
	runExternal(t, Postgres, dsn)
}

func TestMariaDBContract(t *testing.T) {
	dsn := os.Getenv("TRYPOST_TEST_MARIADB_URL")
	if dsn == "" {
		t.Skip("set TRYPOST_TEST_MARIADB_URL to run the MariaDB contract")
	}
	runExternal(t, MariaDB, dsn)
}

func runExternal(t *testing.T, dialect Dialect, dsn string) {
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
	st, err := Open(context.Background(), dialect, dsn, cipher, log)
	if err != nil {
		t.Fatalf("open %s: %v", dialect, err)
	}
	t.Cleanup(st.Close)

	if dialect == MariaDB {
		if _, err := st.db.Exec(`SET FOREIGN_KEY_CHECKS = 0`); err != nil {
			t.Fatal(err)
		}
	}
	for _, table := range []string{"media_assets", "posts", "social_accounts", "api_tokens", "workspaces", "schema_migrations"} {
		if _, err := st.db.Exec(`DROP TABLE IF EXISTS ` + table); err != nil {
			t.Fatalf("drop %s: %v", table, err)
		}
	}
	if dialect == MariaDB {
		if _, err := st.db.Exec(`SET FOREIGN_KEY_CHECKS = 1`); err != nil {
			t.Fatal(err)
		}
	}

	if err := st.Migrate(context.Background()); err != nil {
		t.Fatalf("migrate %s: %v", dialect, err)
	}
	storetest.Run(t, st)

	// Migrations must be idempotent on a real server too.
	if err := st.Migrate(context.Background()); err != nil {
		t.Fatalf("second migrate %s: %v", dialect, err)
	}
}
