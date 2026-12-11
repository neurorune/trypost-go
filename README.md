# trypost-go

A lightweight, single-binary reimplementation of the [TryPost](https://github.com/trypostit/trypost) social media scheduler backend, written in plain Go.

TryPost is a Laravel + Vue application for planning and publishing social media posts. This project ports the backend core — scheduling, the REST API, the MCP server, and the publishing worker — to Go with no PHP runtime, no Redis/Horizon, and no ORM. It keeps the same scheduling concepts and a schema shaped for a straightforward data import.

> **Status: backend milestone.** The original is roughly 226k lines including the Vue UI and 86 MCP tools. This repository implements the production core and six publishers. The web UI, OAuth app registration flows, media library, and approval/team features are on the roadmap, not in this build. See [docs/PARITY.md](docs/PARITY.md) for the exact surface.

## Why a Go port

| | TryPost (Laravel) | trypost-go |
|---|---|---|
| Runtime | PHP-FPM + nginx/Caddy | one static binary |
| Queue | Redis + Horizon supervisor | database-backed worker in the same process |
| Data access | Eloquent ORM | `database/sql`, explicit SQL |
| Memory | PHP workers + Redis + app container | ~20 MB RSS measured for the whole server |
| Deploy | app, queue, scheduler, Redis, database | binary + database |

The measured figure above is an idle `trypost serve` on SQLite with one workspace (Linux, Go 1.27, RSS from `ps`). It stayed around 20 MB after 500 API requests. The stripped binary is 16 MB. Memory scales with concurrency and response size, not with the number of PHP workers; there is no separate queue process to keep warm.

No benchmark is asserted against Laravel — the point is architectural: one process instead of a PHP worker pool plus Redis plus a queue supervisor.

## Features

- **Scheduling** — drafts, immediate posts, scheduled posts, retries with exponential backoff, and a crash-safe database queue.
- **REST API** — workspace, channels, posts, batch creation, publish/retry, platforms, tokens, health/readiness.
- **MCP server** — stdio and streamable HTTP, with tools for the same operations (`list_channels`, `create_post`, `create_posts`, `publish_post`, …).
- **Three database modes** — PostgreSQL, MariaDB/MySQL, and SQLite (pure Go driver, no CGO).
- **Publishers** — Mastodon, Bluesky, Telegram, Discord, X (text), and LinkedIn (text). Other platforms return an explicit, permanent `unsupported` error.
- **Security** — opaque workspace-scoped bearer tokens hashed at rest, AES-256-GCM encrypted social tokens bound to their channel, SSRF-safe media fetches, bounded request bodies, and no secret logging.

## Quick start

Requirements: Go 1.26+ (the pure-Go SQLite driver requires it). SQLite is the default; nothing else is needed.

```bash
git clone https://github.com/neurorune/trypost-go.git
cd trypost-go

export TRYPOST_ENCRYPTION_KEY="$(go run ./cmd/trypost keygen)"
export TRYPOST_BOOTSTRAP_TOKEN="tp_change_me_to_a_long_random_value"
go run ./cmd/trypost migrate
go run ./cmd/trypost serve
```

The server listens on `:8080` by default. Check it:

```bash
curl -s localhost:8080/healthz
curl -s localhost:8080/readyz
```

Mint a token (the bootstrap token is only for the first setup; tokens are shown once):

```bash
go run ./cmd/trypost token create --name local --scopes '*'
# token: tp_...
```

Connect a channel. Credentials are obtained by you (or a future OAuth flow) and stored encrypted:

```bash
TOKEN=tp_...

curl -s localhost:8080/api/v1/channels \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "platform": "mastodon",
    "platform_user_id": "42",
    "username": "alice",
    "display_name": "Alice",
    "access_token": "mastodon-access-token",
    "meta": {"instance": "https://mastodon.social"}
  }'
```

Create and publish a post:

```bash
CHANNEL=...

curl -s localhost:8080/api/v1/posts \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d "{
    \"channel_id\": \"$CHANNEL\",
    \"content\": \"Hello from trypost-go\",
    \"mode\": \"now\"
  }"
```

## Configuration

All configuration is environment based.

| Variable | Default | Purpose |
|---|---|---|
| `TRYPOST_ADDR` | `:8080` | HTTP listen address |
| `TRYPOST_DB` | inferred, else `sqlite` | `postgres`, `mariadb`/`mysql`, or `sqlite` |
| `TRYPOST_DATABASE_URL` | `file:trypost.db?...` | driver DSN; required for PostgreSQL and MariaDB |
| `TRYPOST_ENCRYPTION_KEY` | — (required) | base64 32-byte key from `trypost keygen` |
| `TRYPOST_BOOTSTRAP_TOKEN` | — | fixed initial bearer token, idempotently stored |
| `TRYPOST_BOOTSTRAP_WORKSPACE` | `Default` | workspace created on first start |
| `TRYPOST_WORKERS` | `4` | publishing concurrency |
| `TRYPOST_POLL_INTERVAL` | `2s` | queue polling interval |
| `TRYPOST_HTTP_TIMEOUT` | `45s` | publisher HTTP timeout |
| `TRYPOST_MAX_ATTEMPTS` | `5` | attempts before a retryable failure becomes permanent |
| `TRYPOST_AUTO_MIGRATE` | `true` | apply migrations on startup |
| `TRYPOST_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `TRYPOST_ALLOW_PRIVATE_HOSTS` | `false` | allow publisher/media calls to private IPs (self-hosted networks) |
| `TRYPOST_WORKSPACE_ID` | first workspace | workspace used by `trypost mcp` over stdio |

See [docs/DATABASES.md](docs/DATABASES.md) for PostgreSQL and MariaDB examples and operational notes.

## REST API

Base path: `/api/v1`. Every request needs `Authorization: Bearer tp_...`.

| Method | Path | Scope | Description |
|---|---|---|---|
| `GET` | `/workspace` | `workspace:read` | workspace and counts |
| `GET` | `/platforms` | `workspace:read` | limits and publisher availability |
| `GET` | `/channels` | `channels:read` | list connected accounts |
| `POST` | `/channels` | `channels:write` | connect an account |
| `GET` | `/channels/{id}` | `channels:read` | one account |
| `PATCH` | `/channels/{id}` | `channels:write` | edit account metadata or rotate tokens |
| `DELETE` | `/channels/{id}` | `channels:write` | disconnect |
| `GET` | `/posts` | `posts:read` | list with `status`, `publish_status`, `channel_id`, `limit`, `offset` |
| `POST` | `/posts` | `posts:write` | create one post |
| `POST` | `/posts/batch` | `posts:write` | create up to 100 posts atomically |
| `GET` | `/posts/{id}` | `posts:read` | one post |
| `PATCH` | `/posts/{id}` | `posts:write` | edit, reschedule, or move back to draft |
| `DELETE` | `/posts/{id}` | `posts:write` | delete a non-published post |
| `POST` | `/posts/{id}/publish` | `posts:write` | make due now (worker publishes) |
| `POST` | `/posts/{id}/retry` | `posts:write` | alias for publish |
| `POST` | `/tokens` | `tokens:write` | mint another token |

Responses use `{"data": ...}`; lists add `meta.limit`, `meta.offset`, and `meta.total`. Errors use:

```json
{"error":{"code":"validation_error","message":"content: X allows at most 280 characters","field":"content"}}
```

`mode` is `draft` (default), `schedule` (requires `scheduled_at`), or `now`. Sending only `scheduled_at` infers `mode: schedule`.

### Status model

`status` is the editorial state: `draft`, `scheduled`, `publishing`, `published`, `failed`.
`publish_status` tracks the network side: `pending`, `publishing`, `retrying`, `published`, `failed`.

A successful publish records `platform_post_id` and `platform_url`. A retryable failure is requeued with `retry_at`; an authentication, permission, content, or unsupported error fails permanently.

## MCP

MCP clients get the same rules as the REST API because both call the same service layer.

### stdio

`trypost mcp` speaks newline-delimited JSON-RPC on stdin/stdout. Logs go to stderr. It selects the first workspace unless `TRYPOST_WORKSPACE_ID` is set.

```json
{
  "mcpServers": {
    "trypost": {
      "command": "/usr/local/bin/trypost",
      "args": ["mcp"],
      "env": {
        "TRYPOST_DB": "sqlite",
        "TRYPOST_DATABASE_URL": "file:/data/trypost.db",
        "TRYPOST_ENCRYPTION_KEY": "..."
      }
    }
  }
}
```

### Streamable HTTP

`POST /mcp` with the same bearer token as the REST API. The MCP session is bound to the token's workspace, so HTTP clients cannot cross tenants.

Tools: `get_workspace`, `list_channels`, `list_platforms`, `list_posts`, `get_post`, `create_post`, `create_posts`, `update_post`, `publish_post`, `delete_post`.

## Deployment

```bash
docker build -t trypost-go .
docker run -p 8080:8080 -v trypost-data:/data \
  -e TRYPOST_ENCRYPTION_KEY="$(go run ./cmd/trypost keygen)" \
  -e TRYPOST_BOOTSTRAP_TOKEN="tp_replace_me" \
  trypost-go
```

Or use Compose:

```bash
cp .env.example .env   # then fill in the key and bootstrap token
docker compose up -d
```

The default container uses SQLite under `/data`; no database service is required. Put a reverse proxy in front for TLS. The server already sets conservative HTTP timeouts and bounded request bodies.

### Before production

- Generate a fresh `TRYPOST_ENCRYPTION_KEY` and back it up. Losing it makes stored social tokens unrecoverable.
- Use a long random bootstrap token, then mint scoped tokens and remove the bootstrap variable.
- Set `TRYPOST_ALLOW_PRIVATE_HOSTS=false` unless you intentionally publish to a LAN service; it is the SSRF boundary.
- For multiple replicas, use PostgreSQL or MariaDB. SQLite is intended for a single instance.

## Development

```bash
make test          # unit + SQLite contract tests
make test-race
make build         # bin/trypost
make lint          # gofmt check + go vet
```

The SQLite contract and all unit tests run with no external services. PostgreSQL and MariaDB contract tests are opt-in:

```bash
docker run -d --name trypost-pg -e POSTGRES_PASSWORD=postgres -p 55432:5432 postgres:16-alpine
docker run -d --name trypost-mariadb -e MARIADB_ROOT_PASSWORD=root -e MARIADB_DATABASE=trypost -p 53306:3306 mariadb:11

TRYPOST_TEST_POSTGRES_URL='postgres://postgres:postgres@localhost:55432/trypost?sslmode=disable' \
TRYPOST_TEST_MYSQL_URL='root:root@tcp(localhost:53306)/trypost' \
go test ./internal/store/sqlstore -run 'Contract' -v
```

The same contract (`internal/store/storetest`) runs against the in-memory store, SQLite, PostgreSQL, and MariaDB. That suite is what keeps the three database modes honest.

## How it fits together

```
cmd/trypost          serve | migrate | mcp | token create | keygen
internal/api         net/http router, auth, scopes, JSON mapping
internal/mcp         JSON-RPC server and tool definitions
internal/service     application rules shared by HTTP and MCP
internal/domain      posts, channels, limits, errors (no I/O)
internal/scheduler   claim → publish → update, retries and backoff
internal/publish     one adapter per network + SSRF-safe HTTP client
internal/store       Store interface, memory store, SQL store
internal/secret      AES-256-GCM for social tokens
```

More detail: [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Importing an existing TryPost instance

The schema intentionally tracks TryPost's final model (posts merged with `post_platforms`), so an import is mostly column mapping. Social tokens cannot be copied as ciphertext because the key scheme is different; re-encrypt them during import. See [docs/MIGRATION.md](docs/MIGRATION.md).

## License

AGPL-3.0-only, matching upstream TryPost. This is an independent Go reimplementation and is not affiliated with the TryPost maintainers.
