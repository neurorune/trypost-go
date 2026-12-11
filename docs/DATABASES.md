# Databases

One schema, three dialects. `TRYPOST_DB` selects the dialect; when omitted it
is inferred from the DSN scheme, and SQLite is the default.

| Mode | `TRYPOST_DB` | DSN example |
|---|---|---|
| SQLite | `sqlite` (default) | `file:/data/trypost.db?_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)` |
| PostgreSQL | `postgres` | `postgres://user:pass@db:5432/trypost?sslmode=disable` |
| MariaDB | `mariadb` | `user:pass@tcp(db:3306)/trypost?parseTime=true&charset=utf8mb4` |

The `mariadb://` URL form is also accepted and converted to the driver's
DSN format. PostgreSQL URLs are passed to `pgx` unchanged.

MariaDB uses the MySQL wire protocol, so the Go driver package is
`github.com/go-sql-driver/mysql`. That is an implementation detail: the only
supported MariaDB-protocol server is MariaDB.

## Schema

Created on first `migrate` or `serve` (when `TRYPOST_AUTO_MIGRATE=true`):

- `workspaces`
- `api_tokens` — SHA-256 token hashes, JSON scopes
- `social_accounts` — encrypted tokens, provider metadata
- `media_assets` — uploaded file metadata, dimensions, alt text, storage key
- `posts` — one row per target channel (the original's `posts` +
  `post_platforms` merged)
- `schema_migrations` — applied migration versions

IDs are `text` UUIDs in every dialect. This deliberately trades a few bytes for
one schema and one set of queries; it also makes imports from the Laravel
schema straightforward. JSON columns are `jsonb` on PostgreSQL, `json` on
MariaDB, and `text` on SQLite.

Migrations are embedded in the binary and applied in lexicographic order under
a lock:

- PostgreSQL: `pg_advisory_lock`
- MariaDB: `GET_LOCK`
- SQLite: an immediate transaction plus `busy_timeout`

Running `trypost migrate` from two replicas at once is safe: one waits, then
observes the version already applied.

## Choosing a mode

**SQLite** is the default for a single instance — a homelab, a small team, or
a local MCP setup. It needs no service, and the pure-Go driver means no CGO
and no libsqlite. Use WAL and a busy timeout (the default DSN does both).
Do not share one SQLite file between replicas or across a network filesystem.
Back up by copying the database after `PRAGMA wal_checkpoint(TRUNCATE)`, or use
`sqlite3 trypost.db ".backup backup.db"`.

**PostgreSQL** is the recommended multi-replica backend. It has the strictest
constraints (including the partial unique index that prevents two rows for the
same provider post) and the best concurrent behavior.

**MariaDB** is supported for existing deployments. Two dialect differences
matter:

- MariaDB has no partial indexes, so the `(social_account_id, platform_post_id)`
  uniqueness is enforced by the application rather than the database.
- `datetime(6)` has microsecond precision; timestamps are stored in UTC.

## Pool behavior

The SQL store uses `database/sql` with conservative defaults and honors the
driver's own pool settings where the DSN supports them. For PostgreSQL, pin
`statement_cache_capacity` only if you use a transaction pooler such as
PgBouncer in transaction mode. For MariaDB, `parseTime=true` is required and
is added automatically for URL-form DSNs.

## Operations

- **Backups.** Encrypt database backups: `social_accounts` contains
  ciphertext, but losing `TRYPOST_ENCRYPTION_KEY` still makes it useless.
- **Key rotation.** Re-encrypt `access_token` and `refresh_token` for every
  channel with the old key, then restart with the new key. A helper is on the
  roadmap; until then this is a short Go program against `internal/secret`.
- **Time zones.** Store UTC. The API accepts RFC 3339 timestamps and returns
  UTC; workspace display time zones are a UI concern.
- **Connection loss.** The scheduler logs a failed tick and retries on the
  next interval; it does not exit.
- **Vertical scale.** Raise `TRYPOST_WORKERS` only after checking provider
  rate limits. Each worker may hold one in-flight HTTP request.

## Verifying a dialect

The shared contract suite (`internal/store/storetest`) runs against the memory
store, SQLite, PostgreSQL, and MariaDB:

```bash
docker run -d --name trypost-pg -e POSTGRES_PASSWORD=postgres -p 55432:5432 postgres:16-alpine
docker run -d --name trypost-mariadb -e MARIADB_ROOT_PASSWORD=root -e MARIADB_DATABASE=trypost -p 53306:3306 mariadb:11

TRYPOST_TEST_POSTGRES_URL='postgres://postgres:postgres@localhost:55432/trypost?sslmode=disable' \
TRYPOST_TEST_MARIADB_URL='root:root@tcp(localhost:53306)/trypost' \
go test ./internal/store/sqlstore -run 'Contract' -v
```

The test drops and recreates the tables, so point it at a disposable database.
