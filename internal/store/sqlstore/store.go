// Package sqlstore is the single SQL persistence layer. It runs on
// PostgreSQL, MariaDB and SQLite through database/sql, with only the
// DDL and a couple of query shapes varying per dialect.
package sqlstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"

	"github.com/neurorune/trypost-go/internal/domain"
	"github.com/neurorune/trypost-go/internal/secret"
	"github.com/neurorune/trypost-go/internal/store"
)

// Dialect selects the SQL flavor.
type Dialect string

const (
	Postgres Dialect = "postgres"
	MariaDB  Dialect = "mariadb"
	SQLite   Dialect = "sqlite"
)

// ParseDialect normalizes TRYPOST_DB.
func ParseDialect(raw string) (Dialect, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "sqlite", "sqlite3":
		return SQLite, nil
	case "postgres", "postgresql", "pg", "pgsql":
		return Postgres, nil
	case "mariadb":
		return MariaDB, nil
	default:
		return "", fmt.Errorf("unsupported database %q: use postgres, mariadb or sqlite", raw)
	}
}

// Store implements store.Store on any of the supported databases.
type Store struct {
	db      *sql.DB
	dialect Dialect
	cipher  *secret.Cipher
	log     *slog.Logger
}

var _ store.Store = (*Store)(nil)

// Open connects and configures the pool. dsn uses the native format of the
// driver; mariadb:// URLs are accepted as a convenience.
func Open(ctx context.Context, dialect Dialect, dsn string, cipher *secret.Cipher, log *slog.Logger) (*Store, error) {
	driver := "sqlite"
	normalized := dsn
	switch dialect {
	case Postgres:
		driver = "pgx"
		if normalized == "" {
			return nil, errors.New("TRYPOST_DATABASE_URL is required for postgres")
		}
	case MariaDB:
		// MariaDB speaks the MySQL wire protocol; this is the
		// protocol driver name registered by go-sql-driver/mysql.
		driver = "mysql"
		if normalized == "" {
			return nil, errors.New("TRYPOST_DATABASE_URL is required for mariadb")
		}
		var err error
		normalized, err = mariaDSN(normalized)
		if err != nil {
			return nil, err
		}
	case SQLite:
		if normalized == "" {
			normalized = "file:trypost.db?_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
		}
	default:
		return nil, fmt.Errorf("unsupported dialect %q", dialect)
	}

	db, err := sql.Open(driver, normalized)
	if err != nil {
		return nil, err
	}
	if dialect == SQLite {
		// SQLite has one writer; a small pool plus WAL keeps readers moving
		// without a pile of connections waiting on the write lock.
		db.SetMaxOpenConns(4)
	} else {
		db.SetMaxOpenConns(10)
	}
	db.SetMaxIdleConns(2)
	db.SetConnMaxIdleTime(5 * time.Minute)

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("connect %s: %w", dialect, err)
	}
	return &Store{db: db, dialect: dialect, cipher: cipher, log: log}, nil
}

// mariaDSN converts a mariadb:// URL to go-sql-driver's DSN format and forces
// parseTime so DATETIME columns scan into time.Time.
func mariaDSN(dsn string) (string, error) {
	if !strings.HasPrefix(dsn, "mariadb://") {
		if !strings.Contains(dsn, "parseTime=") {
			if strings.Contains(dsn, "?") {
				dsn += "&parseTime=true"
			} else {
				dsn += "?parseTime=true"
			}
		}
		return dsn, nil
	}
	u, err := url.Parse(dsn)
	if err != nil {
		return "", fmt.Errorf("parse mariadb url: %w", err)
	}
	host := u.Host
	if !strings.Contains(host, ":") {
		host += ":3306"
	}
	pass, _ := u.User.Password()
	creds := u.User.Username()
	if pass != "" {
		creds += ":" + pass
	}
	q := u.Query()
	q.Set("parseTime", "true")
	if !q.Has("charset") {
		q.Set("charset", "utf8mb4")
	}
	return fmt.Sprintf("%s@tcp(%s)/%s?%s", creds, host, strings.TrimPrefix(u.Path, "/"), q.Encode()), nil
}

func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }
func (s *Store) Close()                         { _ = s.db.Close() }

// q rebinds ? placeholders for Postgres. Every query is written once with ?.
func (s *Store) q(query string) string {
	if s.dialect != Postgres {
		return query
	}
	var b strings.Builder
	b.Grow(len(query) + 8)
	n := 0
	inSingle, inDouble := false, false
	for i := 0; i < len(query); i++ {
		c := query[i]
		switch {
		case c == '\'' && !inDouble:
			inSingle = !inSingle
		case c == '"' && !inSingle:
			inDouble = !inDouble
		case c == '?' && !inSingle && !inDouble:
			n++
			b.WriteString("$")
			b.WriteString(fmt.Sprint(n))
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

func mapError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "unique constraint") || strings.Contains(msg, "duplicate entry") ||
		strings.Contains(msg, "unique violation") {
		return domain.ErrConflict
	}
	return err
}
