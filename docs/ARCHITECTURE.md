# Architecture

The browser runs the original TryPost Vue/Inertia application. Only the backend
is different.

```
browser
  │  HTML shell + Inertia JSON + XHR
  ▼
internal/app  (net/http)
  ├─ session + CSRF + auth
  ├─ route table and page/action handlers
  ├─ Inertia prop builders
  ├─ publishing worker and scheduler
  └─ database/sql  ──▶ SQLite | PostgreSQL | MariaDB
```

## Request model

Every page is an Inertia page. The server sends the same component name and
props the Laravel application sent, so the upstream client code needs no
changes. `X-Inertia` requests receive JSON; normal requests receive the HTML
shell with the page object in `data-page`.

Flash messages, validation errors and the authenticated user live in the
server-side session and are shared into every response. CSRF uses the
`XSRF-TOKEN` cookie and `X-XSRF-TOKEN` header, as Laravel did.

## Files

| Path | Purpose |
|---|---|
| `cmd/trypost` | entrypoint and configuration |
| `internal/app/server.go` | route table, bootstrap, seeding |
| `internal/app/posts.go` | calendar, board, queue, post CRUD |
| `internal/app/notes.go` | post notes, mentions, reactions |
| `internal/app/channels.go` | channels, posting schedules, insights |
| `internal/app/create.go` | ideas, templates, feeds |
| `internal/app/settings.go` | profile, workspace, members, webhooks, API keys |
| `internal/app/media.go` | chunked uploads, imports, `/storage/...` |
| `internal/app/connect.go` | Bluesky connect flow |
| `internal/app/source.go` | AGPL source archive at `/source` |
| `internal/app/publisher.go` | due-post worker, platform publishing, recurrence |
| `internal/app/actions*.go` | smaller action endpoints |
| `internal/app/props.go`, `models.go` | shared Inertia resources |
| `internal/app/inertia.go`, `session.go` | shell, props, sessions, CSRF |
| `internal/app/db.go`, `schema.go` | dialect layer and schema |
| `web/public` | upstream production build, embedded |
| `web/frontend` | upstream Vue sources, reference only |

## Database

The schema mirrors the upstream tables and uses MariaDB naming. Queries are
plain `database/sql` with `?` placeholders; PostgreSQL statements are rebased to
`$n` by the wrapper. Schema migrations are recorded in `schema_migrations`.

SQLite runs with WAL, a busy timeout and foreign keys. Uploaded media is stored
under `<media>/medias/<uuid>.<ext>` and served at `/storage/medias/...`.

## Background work

A small in-process worker polls for due posts, publishes them through the
platform adapters, records the result and schedules the next occurrence of a
recurring post. There is no Redis or separate queue process. A post that
cannot be published is marked failed with the platform's message.

## Scope

Billing, plans, subscriptions, vendor admin analytics and team administration
beyond workspace membership are out of scope. Their routes exist and redirect
or answer cleanly where the original UI links to them.
