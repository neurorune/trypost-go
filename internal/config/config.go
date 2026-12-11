package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config is the complete runtime configuration, read once at startup.
type Config struct {
	Addr           string
	DBDriver       string // postgres, mariadb or sqlite
	DatabaseURL    string
	EncryptionKey  []byte
	BootstrapToken string
	BootstrapName  string
	Workers        int
	PollInterval   time.Duration
	HTTPTimeout    time.Duration
	MaxAttempts    int
	LogLevel       string
	AutoMigrate    bool
	MCPWorkspaceID string

	// Media library and browser-facing URLs.
	PublicURL      string
	MediaDir       string
	MaxUploadBytes int64
}

// Load reads configuration from the environment. It fails fast on malformed
// values. Database selection: TRYPOST_DB=postgres|mariadb|sqlite, inferred
// from the URL scheme when omitted, SQLite by default.
func Load() (Config, error) {
	cfg := Config{
		Addr:           env("TRYPOST_ADDR", ":8080"),
		DatabaseURL:    strings.TrimSpace(os.Getenv("TRYPOST_DATABASE_URL")),
		BootstrapToken: os.Getenv("TRYPOST_BOOTSTRAP_TOKEN"),
		BootstrapName:  env("TRYPOST_BOOTSTRAP_WORKSPACE", "Default"),
		Workers:        envInt("TRYPOST_WORKERS", 4),
		PollInterval:   envDuration("TRYPOST_POLL_INTERVAL", 2*time.Second),
		HTTPTimeout:    envDuration("TRYPOST_HTTP_TIMEOUT", 45*time.Second),
		MaxAttempts:    envInt("TRYPOST_MAX_ATTEMPTS", 5),
		LogLevel:       env("TRYPOST_LOG_LEVEL", "info"),
		AutoMigrate:    envBool("TRYPOST_AUTO_MIGRATE", true),
		MCPWorkspaceID: os.Getenv("TRYPOST_WORKSPACE_ID"),
		PublicURL:      strings.TrimRight(env("TRYPOST_PUBLIC_URL", "http://localhost:8080"), "/"),
		MediaDir:       env("TRYPOST_MEDIA_DIR", "data/media"),
		MaxUploadBytes: int64(envInt("TRYPOST_MAX_UPLOAD_MB", 64)) << 20,
	}

	var err error
	cfg.DBDriver, err = detectDriver(env("TRYPOST_DB", ""), cfg.DatabaseURL)
	if err != nil {
		return cfg, err
	}
	if cfg.DBDriver != "sqlite" && cfg.DatabaseURL == "" {
		return cfg, fmt.Errorf("TRYPOST_DATABASE_URL is required for %s", cfg.DBDriver)
	}
	if cfg.DBDriver == "sqlite" && cfg.DatabaseURL == "" {
		cfg.DatabaseURL = "file:trypost.db?_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	}

	if cfg.Workers < 1 || cfg.Workers > 256 {
		return cfg, fmt.Errorf("TRYPOST_WORKERS must be between 1 and 256, got %d", cfg.Workers)
	}
	if cfg.MaxAttempts < 1 {
		cfg.MaxAttempts = 1
	}
	if cfg.PollInterval < 100*time.Millisecond {
		cfg.PollInterval = 100 * time.Millisecond
	}

	keyValue := os.Getenv("TRYPOST_ENCRYPTION_KEY")
	if keyValue != "" {
		key, err := base64.StdEncoding.DecodeString(keyValue)
		if err != nil {
			key, err = base64.RawStdEncoding.DecodeString(keyValue)
		}
		if err != nil {
			return cfg, errors.New("TRYPOST_ENCRYPTION_KEY must be base64-encoded 32 bytes")
		}
		if len(key) != 32 {
			return cfg, fmt.Errorf("TRYPOST_ENCRYPTION_KEY must decode to 32 bytes, got %d", len(key))
		}
		cfg.EncryptionKey = key
	}
	if len(cfg.EncryptionKey) == 0 {
		return cfg, errors.New("TRYPOST_ENCRYPTION_KEY is required (generate one with `trypost keygen`)")
	}

	return cfg, nil
}

func detectDriver(raw, dsn string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "sqlite", "sqlite3":
		return "sqlite", nil
	case "postgres", "postgresql", "pg", "pgsql":
		return "postgres", nil
	case "mariadb":
		return "mariadb", nil
	case "":
		switch {
		case strings.HasPrefix(dsn, "postgres://"), strings.HasPrefix(dsn, "postgresql://"):
			return "postgres", nil
		case strings.HasPrefix(dsn, "mariadb://"), strings.Contains(dsn, "@tcp("), strings.Contains(dsn, "@unix("):
			return "mariadb", nil
		default:
			return "sqlite", nil
		}
	default:
		return "", fmt.Errorf("unsupported TRYPOST_DB %q: use postgres, mariadb or sqlite", raw)
	}
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func envBool(key string, fallback bool) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func envDuration(key string, fallback time.Duration) time.Duration {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return d
}
