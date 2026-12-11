# Architecture

The server is one binary with five jobs: HTTP API, web client, MCP endpoint,
publishing worker, and migrations. They share a process, a `database/sql`
pool, and one service layer, so the rules cannot drift between clients.

```
 Browser ─────▶ internal/web (embedded HTML/CSS/JS)
  REST  ─────▶ internal/api ──▶ internal/media (local disk)
  MCP   ─────▶ internal/mcp
              └──────────────┬───────────────┘
                             │
                    internal/service
              (validation, state transitions, scopes)
                             │
              ┌──────────────┴───────────────┐
              │ internal/store (interface)   │
              ├──────────────┬───────────────┤
              │ memory       │ sqlstore      │
              └──────────────┴───────┬───────┘
                                     │
                          PostgreSQL / MariaDB / SQLite

  internal/scheduler ──claim──▶ sqlstore ──▶ internal/publish ──▶ providers
             │                    ▲
             └── internal/oauth ──┘  (connect flows and token refresh)
```

## Package boundaries

| Package | Responsibility | Depends on |
|---|---|---|
| `internal/domain` | Post, channel, platform specs, validation, error categories. No I/O. | nothing |
| `internal/store` | `Store` interface and filter types. | domain |
| `internal/store/memory` | Cooperative in-memory implementation for tests and local use. | store |
| `internal/store/sqlstore` | One implementation, three SQL dialects, embedded migrations. | store, secret |
| `internal/service` | Application rules used by both HTTP and MCP. | domain, store |
| `internal/publish` | Provider adapters plus the SSRF-safe HTTP client. | domain |
| `internal/scheduler` | Claim, publish, refresh, record, retry. | store, publish |
| `internal/oauth` | Provider table, signed state, PKCE, exchange, refresh. No storage. | domain |
| `internal/media` | Local upload storage, MIME sniffing, dimensions. | store, domain |
| `internal/api` | `net/http` router, auth, JSON shapes, media serving. | service, store, media |
| `internal/web` | Embedded browser client served from the binary. | nothing |
| `internal/mcp` | JSON-RPC 2.0 server and tool schemas. | service, store, media |
| `internal/secret` | AES-256-GCM envelope for social credentials. | nothing |
| `cmd/trypost` | Wiring and CLI. | all of the above |

`domain` and `secret` are leaf packages. The API and MCP layers never touch
the store for a write; they call the service so that HTTP and MCP cannot
disagree about, for example, whether a published post may be edited.

## The database is the queue

There is no Redis, no Horizon, and no separate worker process.

1. Every scheduler tick runs one `SELECT` for due rows (`status='scheduled'`,
   `publish_status IN ('pending','retrying')`, `scheduled_at <= now`, and
   `retry_at` null or elapsed).
2. Each candidate is claimed with a conditional `UPDATE ... WHERE id = ? AND
   status = 'scheduled' AND publish_status IN (...)`.
3. Only rows whose update affected one row are processed. Two replicas racing
   on the same post cannot both publish it; the loser sees zero affected rows
   and moves on.

This avoids `FOR UPDATE SKIP LOCKED` (not available on SQLite and only
partially useful on MariaDB) and avoids a second datastore. The cost is a short
race window between `SELECT` and `UPDATE`, which the conditional update makes
harmless.

Writes after publishing are also conditional. A process that stalls past the
stale cutoff cannot overwrite a newer claim, because its final update checks
the claimed state.

### Stale claims

A post is `publishing` only while one network call is in flight. Publisher
HTTP timeouts are capped below five minutes. Every minute the scheduler
requeues rows that have been `publishing` for more than six minutes, which is
how a killed container recovers without manual intervention. A post that has
already reached the provider but whose response was lost can be published a
second time; Bluesky avoids this with a deterministic record key, and the
other adapters rely on the provider's own idempotency or accept the rare
duplicate.

### Retries

Failures are categorized by the adapters:

| Category | Retryable | Typical cause |
|---|---|---|
| `rate_limit` | yes, honours `Retry-After` | 429 |
| `server` | yes | 5xx, timeout, DNS, connection reset |
| `auth` | no | 401, revoked token |
| `permission` | no | 403, missing scope |
| `content` | no | 422, text too long, rejected media |
| `unsupported` | no | feature not implemented in this build |
| `unknown` | yes | panic, unclassified |

Backoff is exponential from 30 seconds to one hour. Attempts and the last
error are stored on the post so the API can explain what happened. Once
`attempts >= max_attempts`, a retryable error becomes permanent.

## Authentication and tenancy

API tokens are opaque, randomly generated `tp_...` strings. Only a SHA-256
hash is stored; the plaintext is returned once at creation. Each token belongs
to exactly one workspace and carries a scope list (`posts:read`,
`channels:write`, `tokens:write`, `workspace:read`, or `*`). Lookup hashes the
presented token, finds the row, checks expiry and scope, and injects the
workspace into the request context.

Every query in the service and SQL layers filters by that workspace. There is
no endpoint that accepts a workspace ID from the caller. The MCP HTTP endpoint
is authenticated by the same middleware and binds the session to the token's
workspace.

`last_used_at` is updated at most once per minute per token, in the
background, so a busy agent does not generate one `UPDATE` per request.

## Credential encryption

Social access and refresh tokens are encrypted with AES-256-GCM before they
reach the database. The additional authenticated data is the channel ID, so a
ciphertext copied to another row fails to decrypt. The key is 32 bytes,
base64-encoded in `TRYPOST_ENCRYPTION_KEY`, and is never logged. Channel JSON
responses omit token fields entirely (`json:"-"`).

Rotating the key requires re-encrypting every credential; there is no
multi-key read path in this milestone.

## Outbound HTTP safety

Publishers and media downloads use one shared client with:

- a hard request timeout,
- a dialer that resolves and rejects loopback, private, link-local, CGNAT,
  multicast, and unspecified addresses (including IPv6 forms),
- a response-size cap for downloaded media,
- `Retry-After` parsing for rate limits.

`TRYPOST_ALLOW_PRIVATE_HOSTS=true` disables the address check for self-hosted
providers (for example a Mastodon instance on a LAN). It is off by default and
is the main SSRF boundary.

## Web client

`internal/web` embeds plain HTML, CSS and JavaScript with `go:embed`. There is
no Node toolchain, bundler or CDN at runtime. The client calls the same-origin
`/api/v1` API with the user's bearer token, stored in `localStorage` after a
first-login screen. A CSP restricts scripts to the embedded bundle and permits
remote images for channel avatars.

Unknown extensionless paths fall back to `index.html` so client-side routes
survive a reload. Missing asset files return 404 instead of HTML.

## Media

Uploads are validated by MIME sniffing (not just the filename), measured for
image dimensions, and written to a temporary file before an atomic rename into
`TRYPOST_MEDIA_DIR`. Files are stored under `{workspace}/{id}`; metadata lives
in the `media` table. Public URLs are unguessable and served with immutable
caching, because social networks fetch them without credentials.

Deletion removes the database row and the file. Files are never written to a
path derived from the user-supplied filename, which rules out traversal.

## OAuth

`internal/oauth` is stateless. A connect flow signs a compact payload
containing the workspace, platform, return path, PKCE verifier and issue time
with HMAC-SHA256, and sends it as `state`. The callback verifies the signature
and age before exchanging the code, so no server-side session table is needed
and replicas can share callbacks.

The service layer (`internal/service/oauth.go`) turns the exchanged identity
into a channel: it updates the existing row for that platform/account or
creates one. Tokens are encrypted by the store like manually entered ones. The
scheduler calls `EnsureFresh` before publishing and refreshes tokens that
expire within five minutes, persisting rotated refresh tokens.


`internal/mcp` implements JSON-RPC 2.0 directly: `initialize`, `ping`,
`tools/list`, and `tools/call`. Notifications get no response. Tool handlers
return MCP `content` plus `structuredContent`, and domain errors become
`isError: true` results rather than protocol errors, which is what MCP clients
expect.

Two transports:

- **stdio** (`trypost mcp`) — newline-delimited JSON on stdin/stdout, logs on
  stderr. Intended for local MCP client configuration.
- **HTTP** (`POST /mcp`) — mounted behind bearer authentication; one
  workspace per token.

## Process lifecycle

`trypost serve`:

1. Loads and validates configuration.
2. Opens the database and optionally applies migrations (advisory/table lock
   so concurrent starts are safe).
3. Ensures the bootstrap workspace and token exist (idempotent).
4. Starts the scheduler goroutine.
5. Starts the HTTP server.
6. On `SIGINT`/`SIGTERM`, stops accepting requests, waits for in-flight
   publishes up to a grace period, closes the pool.

## Resource profile

The binary is pure Go (`CGO_ENABLED=0`), including SQLite via
`modernc.org/sqlite`. A stripped build is about 16 MB. An idle server with one
workspace on SQLite measured about 20 MB RSS; it stayed flat after 500 API
requests. There is no PHP worker pool, no Redis, and no queue supervisor.

Memory grows with concurrent publishes (bounded by `TRYPOST_WORKERS`) and
response size, not with the number of connected accounts.
