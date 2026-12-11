package sqlstore

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"time"
)

//go:embed migrations/*/*.sql
var migrationsFS embed.FS

// Migrate applies the dialect's migrations once, guarded by a database-level
// lock where the engine has one.
func (s *Store) Migrate(ctx context.Context) error {
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	unlock, err := s.lockMigrations(ctx, conn)
	if err != nil {
		return err
	}
	defer unlock()

	const create = `CREATE TABLE IF NOT EXISTS schema_migrations (
		version varchar(255) PRIMARY KEY,
		applied_at timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`
	if _, err := conn.ExecContext(ctx, create); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	dir := "migrations/" + string(s.dialect)
	entries, err := fs.ReadDir(migrationsFS, dir)
	if err != nil {
		return err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)

	for _, name := range names {
		var exists int
		err := conn.QueryRowContext(ctx,
			s.q(`SELECT COUNT(*) FROM schema_migrations WHERE version = ?`), name).Scan(&exists)
		if err != nil {
			return fmt.Errorf("check migration %s: %w", name, err)
		}
		if exists > 0 {
			continue
		}
		body, err := migrationsFS.ReadFile(dir + "/" + name)
		if err != nil {
			return err
		}
		tx, err := conn.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		for _, stmt := range splitStatements(string(body)) {
			if _, err := tx.ExecContext(ctx, stmt); err != nil {
				_ = tx.Rollback()
				return fmt.Errorf("apply %s/%s: %w", s.dialect, name, err)
			}
		}
		if _, err := tx.ExecContext(ctx,
			s.q(`INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)`), name, nowUTC()); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("record migration %s: %w", name, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %s: %w", name, err)
		}
		s.log.Info("applied migration", "dialect", s.dialect, "version", name)
	}
	return nil
}

func (s *Store) lockMigrations(ctx context.Context, conn *sql.Conn) (func(), error) {
	switch s.dialect {
	case Postgres:
		if _, err := conn.ExecContext(ctx, `SELECT pg_advisory_lock(hashtext('trypost_go_migrations'))`); err != nil {
			return nil, err
		}
		return func() {
			_, _ = conn.ExecContext(context.Background(), `SELECT pg_advisory_unlock(hashtext('trypost_go_migrations'))`)
		}, nil
	case MariaDB:
		var got int
		if err := conn.QueryRowContext(ctx, `SELECT GET_LOCK('trypost_go_migrations', 60)`).Scan(&got); err != nil {
			return nil, err
		}
		if got != 1 {
			return nil, fmt.Errorf("could not acquire migration lock")
		}
		return func() {
			_, _ = conn.ExecContext(context.Background(), `SELECT RELEASE_LOCK('trypost_go_migrations')`)
		}, nil
	default:
		// SQLite serializes writers, so the migration transaction is the lock.
		return func() {}, nil
	}
}

func splitStatements(body string) []string {
	out := make([]string, 0, 8)
	var b strings.Builder
	inSingle, inDouble, inBacktick, inLineComment, inBlockComment := false, false, false, false, false
	for i := 0; i < len(body); i++ {
		c := body[i]
		if inLineComment {
			if c == '\n' {
				inLineComment = false
				b.WriteByte(c)
			}
			continue
		}
		if inBlockComment {
			if c == '*' && i+1 < len(body) && body[i+1] == '/' {
				inBlockComment = false
				i++
			}
			continue
		}
		if !inSingle && !inDouble && !inBacktick {
			if c == '-' && i+1 < len(body) && body[i+1] == '-' {
				inLineComment = true
				i++
				continue
			}
			if c == '/' && i+1 < len(body) && body[i+1] == '*' {
				inBlockComment = true
				i++
				continue
			}
		}
		switch c {
		case '\'':
			if !inDouble && !inBacktick {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle && !inBacktick {
				inDouble = !inDouble
			}
		case '`':
			if !inSingle && !inDouble {
				inBacktick = !inBacktick
			}
		case ';':
			if !inSingle && !inDouble && !inBacktick {
				if stmt := strings.TrimSpace(b.String()); stmt != "" {
					out = append(out, stmt)
				}
				b.Reset()
				continue
			}
		}
		b.WriteByte(c)
	}
	if stmt := strings.TrimSpace(b.String()); stmt != "" {
		out = append(out, stmt)
	}
	return out
}

func nowUTC() time.Time { return time.Now().UTC() }
