# Parity with TryPost

Upstream TryPost is a full product: Laravel backend, Vue SPA, 80+ MCP tools,
OAuth for every network, media library, analytics, approvals, billing, and
team management. This repository is a backend-core milestone, not a drop-in
replacement. This page states exactly what exists so nothing is implied.

Legend: **Yes** — implemented and tested; **Partial** — usable subset;
**No** — not in this build.

## Core backend

| Area | Status | Notes |
|---|---|---|
| Workspaces | Partial | Create/read via bootstrap and `/workspace`; no workspace CRUD UI. |
| API tokens | Yes | Opaque `tp_` tokens, SHA-256 at rest, scopes, expiry, `last_used_at`. |
| Channels | Yes | Create/list/get/update/delete; tokens encrypted; per-workspace isolation. |
| Posts | Yes | Draft, schedule, publish-now, edit, reschedule, delete, batch create. |
| Scheduling worker | Yes | In-process, bounded concurrency, conditional-claim queue. |
| Retries | Yes | Categorized errors, exponential backoff, `Retry-After`, max attempts. |
| Crash recovery | Yes | Stale `publishing` rows requeued after six minutes. |
| REST API | Yes | See the table in the README. |
| MCP server | Partial | stdio + HTTP, 10 tools; upstream has 80+. |
| Health/readiness | Yes | `/healthz`, `/readyz`. |
| Migrations | Yes | Embedded per dialect, lock-protected, idempotent. |
| Graceful shutdown | Yes | Stops HTTP, drains publishes, closes the pool. |

## Publishers

| Platform | Status | Notes |
|---|---|---|
| Mastodon | Yes | Text + image upload, alt text, custom instance. |
| Bluesky | Yes | Text + link facets, image uploads, cached session, deterministic record key. |
| Telegram | Yes | Text; `chat_id` from channel metadata. |
| Discord | Yes | Text + image embeds; `meta.channel_id` required. |
| X | Partial | Text only; media returns `unsupported`. |
| LinkedIn / LinkedIn Page | Partial | Text only; media returns `unsupported`. |
| Instagram / Facebook / Threads | No | Recognized and validated, but no publisher. |
| TikTok / YouTube / Pinterest | No | Recognized and validated, but no publisher. |
| Google Business | No | Recognized and validated, but no publisher. |

Unknown or unimplemented platforms fail with a permanent `unsupported` error
instead of silently dropping content. Posts are fully supported data-wise on
every platform; only the network call is missing.

## Product features

| Feature | Status |
|---|---|
| Web UI / SPA | No — API and MCP only |
| OAuth connect flows | No — credentials are supplied to `POST /channels` |
| Token refresh | No — expired tokens surface as `auth` errors |
| Media library / uploads | No — media is referenced by public URL |
| Multi-image / video publishing | Partial — Mastodon and Bluesky handle images |
| Approvals and `pending_approval` | Model only — no workflow endpoints |
| Teams, roles, invitations | No |
| Analytics and insights | No |
| Post templates, RSS, repurposing | No |
| Webhooks and activity log | No |
| Billing, plans, invoices | No |
| Notifications and email | No |
| AI drafting / MCP prompts | No — MCP exposes tools only |
| Queue slots / `schedule_mode=queue` | Model only — custom times are used |

## Deliberate differences

- **No ORM.** Explicit SQL, one schema shared by three dialects.
- **No Redis/Horizon.** The database is the queue. This is the main reason the
  process stays around 20 MB.
- **No PHP/Vue.** The API is the product surface; any UI can be built on it.
- **Posts merged with targets.** Upstream's `posts` + `post_platforms` become
  one `posts` row per target channel, which matches its final data model and
  simplifies scheduling.
- **IDs are text UUIDs everywhere.** Portable across dialects and compatible
  with imported UUIDs.

## Suggested next milestones

1. OAuth connect/callback and encrypted refresh-token rotation.
2. Media upload/storage and video adapters.
3. Remaining first-party publishers (Facebook, Instagram, Threads).
4. Approval workflow and team roles.
5. Web UI or a separate frontend consuming `/api/v1`.
6. MCP parity for the upstream tool catalog.

Contributions should keep the domain/service split: HTTP and MCP handlers are
thin, rules live in `internal/service`, and every store implementation must
pass `internal/store/storetest`.
