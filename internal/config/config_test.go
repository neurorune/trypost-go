package config

import (
	"encoding/base64"
	"strings"
	"testing"
)

func validKey() string {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}
	return base64.StdEncoding.EncodeToString(key)
}

func clearEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"TRYPOST_ADDR", "TRYPOST_DATABASE_URL", "TRYPOST_ENCRYPTION_KEY",
		"TRYPOST_BOOTSTRAP_TOKEN", "TRYPOST_BOOTSTRAP_WORKSPACE", "TRYPOST_WORKERS",
		"TRYPOST_POLL_INTERVAL", "TRYPOST_HTTP_TIMEOUT", "TRYPOST_MAX_ATTEMPTS",
		"TRYPOST_LOG_LEVEL", "TRYPOST_AUTO_MIGRATE", "TRYPOST_DB", "TRYPOST_WORKSPACE_ID",
		"TRYPOST_PUBLIC_URL", "TRYPOST_MEDIA_DIR", "TRYPOST_MAX_UPLOAD_MB",
	} {
		t.Setenv(key, "")
	}
}

func TestDefaultsToSQLite(t *testing.T) {
	clearEnv(t)
	t.Setenv("TRYPOST_ENCRYPTION_KEY", validKey())
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DBDriver != "sqlite" {
		t.Fatalf("want sqlite, got %q", cfg.DBDriver)
	}
	if !strings.Contains(cfg.DatabaseURL, "trypost.db") {
		t.Fatalf("unexpected default DSN: %q", cfg.DatabaseURL)
	}
	if cfg.Workers != 4 || cfg.MaxAttempts != 5 {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if cfg.PublicURL != "http://localhost:8080" || cfg.MediaDir != "data/media" {
		t.Fatalf("unexpected media defaults: %+v", cfg)
	}
	if cfg.MaxUploadBytes != 64<<20 {
		t.Fatalf("unexpected upload limit: %d", cfg.MaxUploadBytes)
	}
}

func TestInfersDriverFromURL(t *testing.T) {
	clearEnv(t)
	t.Setenv("TRYPOST_ENCRYPTION_KEY", validKey())
	t.Setenv("TRYPOST_DATABASE_URL", "postgres://user:pass@db:5432/trypost")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DBDriver != "postgres" {
		t.Fatalf("want postgres, got %q", cfg.DBDriver)
	}

	t.Setenv("TRYPOST_DATABASE_URL", "mariadb://user:pass@db/trypost")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DBDriver != "mariadb" {
		t.Fatalf("want mariadb, got %q", cfg.DBDriver)
	}
}

func TestExplicitDriverWins(t *testing.T) {
	clearEnv(t)
	t.Setenv("TRYPOST_ENCRYPTION_KEY", validKey())
	t.Setenv("TRYPOST_DB", "mariadb")
	t.Setenv("TRYPOST_DATABASE_URL", "user:pass@tcp(db:3306)/trypost")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DBDriver != "mariadb" {
		t.Fatalf("want mariadb, got %q", cfg.DBDriver)
	}
}

func TestValidationErrors(t *testing.T) {
	clearEnv(t)
	t.Setenv("TRYPOST_ENCRYPTION_KEY", validKey())
	t.Setenv("TRYPOST_DB", "oracle")
	if _, err := Load(); err == nil {
		t.Fatal("unsupported database must fail")
	}

	clearEnv(t)
	t.Setenv("TRYPOST_ENCRYPTION_KEY", "")
	if _, err := Load(); err == nil {
		t.Fatal("missing encryption key must fail")
	}

	clearEnv(t)
	t.Setenv("TRYPOST_ENCRYPTION_KEY", base64.StdEncoding.EncodeToString(make([]byte, 16)))
	if _, err := Load(); err == nil {
		t.Fatal("short encryption key must fail")
	}

	clearEnv(t)
	t.Setenv("TRYPOST_ENCRYPTION_KEY", validKey())
	t.Setenv("TRYPOST_DB", "postgres")
	if _, err := Load(); err == nil {
		t.Fatal("postgres without a URL must fail")
	}

	clearEnv(t)
	t.Setenv("TRYPOST_ENCRYPTION_KEY", validKey())
	t.Setenv("TRYPOST_WORKERS", "1024")
	if _, err := Load(); err == nil {
		t.Fatal("unreasonable worker count must fail")
	}
}
