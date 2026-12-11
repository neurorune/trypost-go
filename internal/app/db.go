package app

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"
)

// DB wraps database/sql with a small dialect-aware surface. The rest of the
// application writes portable `?` placeholders; Postgres receives `$n` ones.
type DB struct {
	*sql.DB
	Dialect string
}

// Open connects to the configured database and verifies the connection.
func Open(driver, dsn string) (*DB, error) {
	var (
		sqlDriver string
		realDSN   string
	)
	switch driver {
	case "sqlite":
		sqlDriver = "sqlite"
		raw, _ := strings.CutPrefix(strings.TrimSpace(dsn), "file:")
		path, query, hasQuery := strings.Cut(raw, "?")
		if path != "" {
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				return nil, fmt.Errorf("create database directory: %w", err)
			}
		}
		realDSN = "file:" + path
		pragmas := "_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
		if hasQuery && query != "" {
			realDSN += "?" + query + "&" + pragmas
		} else {
			realDSN += "?" + pragmas
		}
	case "postgres":
		sqlDriver = "pgx"
		realDSN = dsn
	case "mariadb":
		sqlDriver = "mysql"
		var err error
		realDSN, err = mariadbDSN(dsn)
		if err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("unsupported database driver %q", driver)
	}

	db, err := sql.Open(sqlDriver, realDSN)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", driver, err)
	}
	db.SetMaxOpenConns(12)
	db.SetMaxIdleConns(4)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect %s: %w", driver, err)
	}
	return &DB{DB: db, Dialect: driver}, nil
}

// mariadbDSN accepts both a native go-sql-driver DSN and a mariadb:// URL.
func mariadbDSN(dsn string) (string, error) {
	if !strings.HasPrefix(dsn, "mariadb://") {
		return dsn, nil
	}
	u, err := url.Parse(dsn)
	if err != nil {
		return "", fmt.Errorf("parse mariadb URL: %w", err)
	}
	user := ""
	if u.User != nil {
		user = u.User.Username()
		if pass, ok := u.User.Password(); ok {
			user += ":" + pass
		}
	}
	host := u.Host
	name := strings.TrimPrefix(u.Path, "/")
	query := u.Query()
	query.Set("parseTime", "true")
	return fmt.Sprintf("%s@tcp(%s)/%s?%s", user, host, name, query.Encode()), nil
}

// rebind rewrites portable placeholders for the active dialect. Queries in
// this codebase never contain question marks inside string literals.
func (d *DB) rebind(query string) string {
	if d.Dialect != "postgres" {
		return query
	}
	var b strings.Builder
	n := 0
	for _, r := range query {
		if r == '?' {
			n++
			fmt.Fprintf(&b, "$%d", n)
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func (d *DB) Exec(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return d.DB.ExecContext(ctx, d.rebind(query), args...)
}

func (d *DB) Query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return d.DB.QueryContext(ctx, d.rebind(query), args...)
}

func (d *DB) QueryRow(ctx context.Context, query string, args ...any) *sql.Row {
	return d.DB.QueryRowContext(ctx, d.rebind(query), args...)
}

// migrate applies the portable schema exactly once per version.
func (d *DB) migrate(ctx context.Context) error {
	if _, err := d.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (version VARCHAR(255) NOT NULL PRIMARY KEY)`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}
	for i, stmt := range schemaStatements {
		version := fmt.Sprintf("%03d", i+1)
		var exists int
		err := d.QueryRow(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE version = ?`, version).Scan(&exists)
		if err != nil {
			return fmt.Errorf("check migration %s: %w", version, err)
		}
		if exists > 0 || strings.TrimSpace(stmt) == "" {
			continue
		}
		if _, err := d.Exec(ctx, stmt); err != nil {
			// MariaDB has no CREATE INDEX IF NOT EXISTS; creation failures on
			// an already-present object are safe to ignore there.
			if d.Dialect == "mariadb" && isDuplicateDDL(err) {
				// fall through and record the migration
			} else {
				return fmt.Errorf("migration %s: %w", version, err)
			}
		}
		if _, err := d.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES (?)`, version); err != nil {
			return fmt.Errorf("record migration %s: %w", version, err)
		}
	}
	return nil
}

func isDuplicateDDL(err error) bool {
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "duplicate") || strings.Contains(s, "already exists")
}
