package app

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Config is the complete runtime configuration, read once at startup.
type Config struct {
	Addr        string
	PublicURL   string
	DBDriver    string
	DatabaseURL string
	DataDir     string
	MediaDir    string
	SourceFile  string

	AdminName     string
	AdminEmail    string
	AdminPassword string

	EncryptionKey []byte
	SessionTTL    time.Duration
	SecureCookies bool

	MaxUploadBytes int64

	// Social OAuth apps. Upstream reads the same credentials from the
	// operator's environment; a self-hosted instance cannot ship its own.
	FacebookClientID     string
	FacebookClientSecret string
	FacebookRedirect     string

	// InstagramFacebookConfigID selects a Facebook Login for Business
	// configuration. Apps on Unified Login reject an explicit scope list, so
	// the OAuth dialog must carry config_id instead. It is optional: without
	// it the Instagram flow falls back to the classic scope parameter.
	InstagramFacebookConfigID string

	// InstagramClientID / InstagramClientSecret are the "Instagram app ID" and
	// "Instagram app secret" from Instagram API with Instagram Login. They are
	// not the Facebook app credentials: Meta rejects a Facebook-only app ID
	// with "Invalid platform app".
	InstagramClientID     string
	InstagramClientSecret string
	InstagramRedirect     string
	InstagramScopes       string
}

// Load reads configuration from the environment and fails fast on values that
// would silently produce a broken instance.
func Load() (Config, error) {
	cfg := Config{
		Addr:          env("TRYPOST_ADDR", ":8080"),
		PublicURL:     strings.TrimRight(env("TRYPOST_PUBLIC_URL", "http://localhost:8080"), "/"),
		DataDir:       env("TRYPOST_DATA_DIR", "data"),
		AdminName:     env("TRYPOST_ADMIN_NAME", "Admin"),
		AdminEmail:    strings.ToLower(strings.TrimSpace(os.Getenv("TRYPOST_ADMIN_EMAIL"))),
		AdminPassword: os.Getenv("TRYPOST_ADMIN_PASSWORD"),
		// Laravel's default session lifetime, which the upstream instance
		// uses. The cookie and the stored activity slide on every request.
		SessionTTL:     120 * time.Minute,
		MaxUploadBytes: int64(envInt("TRYPOST_MAX_UPLOAD_MB", 64)) << 20,

		FacebookClientID:     strings.TrimSpace(os.Getenv("FACEBOOK_CLIENT_ID")),
		FacebookClientSecret: strings.TrimSpace(os.Getenv("FACEBOOK_CLIENT_SECRET")),
		FacebookRedirect:     strings.TrimSpace(os.Getenv("FACEBOOK_CLIENT_REDIRECT")),

		InstagramFacebookConfigID: strings.TrimSpace(os.Getenv("INSTAGRAM_FACEBOOK_CONFIG_ID")),

		InstagramClientID:     strings.TrimSpace(os.Getenv("INSTAGRAM_CLIENT_ID")),
		InstagramClientSecret: strings.TrimSpace(os.Getenv("INSTAGRAM_CLIENT_SECRET")),
		InstagramRedirect:     strings.TrimSpace(os.Getenv("INSTAGRAM_CLIENT_REDIRECT")),
		InstagramScopes:       strings.TrimSpace(os.Getenv("INSTAGRAM_SCOPES")),
	}

	cfg.MediaDir = env("TRYPOST_MEDIA_DIR", filepath.Join(cfg.DataDir, "media"))
	// AGPL section 13: the deployed instance offers its Corresponding Source
	// from the same server. The Docker image builds this archive from the exact
	// checkout it compiles.
	cfg.SourceFile = env("TRYPOST_SOURCE_ARCHIVE", "/usr/share/trypost/source.tar.gz")
	cfg.SecureCookies = strings.HasPrefix(cfg.PublicURL, "https://")
	if cfg.FacebookRedirect == "" {
		cfg.FacebookRedirect = cfg.PublicURL + "/accounts/facebook/callback"
	}
	if cfg.InstagramRedirect == "" {
		cfg.InstagramRedirect = cfg.PublicURL + "/accounts/instagram/callback"
	}
	if cfg.InstagramScopes == "" {
		cfg.InstagramScopes = instagramLoginScopes
	}

	var err error
	cfg.DBDriver, err = detectDriver(env("TRYPOST_DB", ""), os.Getenv("TRYPOST_DATABASE_URL"))
	if err != nil {
		return cfg, err
	}
	cfg.DatabaseURL = strings.TrimSpace(os.Getenv("TRYPOST_DATABASE_URL"))
	if cfg.DBDriver == "sqlite" {
		if cfg.DatabaseURL == "" {
			cfg.DatabaseURL = filepath.Join(cfg.DataDir, "trypost.db")
		}
	} else if cfg.DatabaseURL == "" {
		return cfg, fmt.Errorf("TRYPOST_DATABASE_URL is required for %s", cfg.DBDriver)
	}

	if key := strings.TrimSpace(os.Getenv("TRYPOST_ENCRYPTION_KEY")); key != "" {
		raw, err := base64.StdEncoding.DecodeString(key)
		if err != nil {
			raw, err = base64.RawStdEncoding.DecodeString(key)
		}
		if err != nil || len(raw) != 32 {
			return cfg, errors.New("TRYPOST_ENCRYPTION_KEY must be base64-encoded 32 bytes")
		}
		cfg.EncryptionKey = raw
	}

	if cfg.AdminEmail == "" {
		cfg.AdminEmail = "admin@localhost"
	}
	if cfg.AdminPassword == "" {
		cfg.AdminPassword = "changeme-changeme-1A!"
	}
	if len(cfg.AdminPassword) < 8 {
		return cfg, errors.New("TRYPOST_ADMIN_PASSWORD must be at least 8 characters")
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
		case strings.HasPrefix(dsn, "mariadb://"):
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
