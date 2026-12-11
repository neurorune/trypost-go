# Parity with TryPost

Upstream TryPost is a full product: Laravel backend, Vue SPA, 80+ MCP tools,
OAuth for every network, media library, analytics, approvals, billing, and
team management. This repository is a **complete self-hosted scheduling app**
for a single operator or small team, not a drop-in SaaS replacement. This page
states exactly what exists so nothing is implied.

Legend: **Yes** — implemented and tested; **Partial** — usable subset;
**No** — not in this build.

## Core backend

| Area | Status | Notes |
|---|---|---|
| Workspaces | Partial | Bootstrap/first workspace, read and counts; no workspace CRUD. |
| API tokens | Yes | Opaque `tp_` tokens, SHA-256 at rest, scopes, expiry, `last_used_at`. |
| Channels | Yes | Create/list/get/update/delete; tokens encrypted; per-workspace isolation. |
| Posts | Yes | Draft, schedule, publish-now, edit, reschedule, delete, batch create. |
| Scheduling worker | Yes | In-process, bounded concurrency, conditional-claim queue. |
| Retries | Yes | Categorized errors, exponential backoff, `Retry-After`, max attempts. |
| Crash recovery | Yes | Stale `publishing` rows requeued after six minutes. |
| Token refresh | Yes | Refreshes tokens within five minutes of expiry before publishing. |
| REST API | Yes | See the table in the README. |
| MCP server | Yes | stdio + HTTP, 19 tools for posts, channels, media and connect URLs. |
| Web UI | Yes | Embedded single-page client, no build step, no CDN. |
| Media library | Yes | Local disk storage, image dimensions, alt text, public immutable URLs. |
| OAuth connect | Yes | X, LinkedIn, Instagram, Facebook, Threads, TikTok, YouTube, Google Business, Pinterest, Mastodon. |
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
| X | Yes | Text + up to 4 images (v2 media upload). Video is unsupported. |
| LinkedIn / LinkedIn Page | Yes | Text + images; page connect selects the first administered organisation. |
| Facebook Page | Yes | Text, one photo or one video. |
| Instagram Business | Yes | Text + image/video, single post or carousel. Requires media. |
| Threads | Yes | Text, image or video. |
| Pinterest | Yes | Image pin; `meta.board_id` required. |
| YouTube | Yes | One video via resumable upload (Shorts-compatible). |
| TikTok | Yes | One video via pull-from-URL direct post. |
| Google Business Profile | Yes | Text and one image/video; account and location ids in metadata. |

Platforms that reject the supplied content fail with a categorized, explicit
error instead of silently dropping media. Video uploads are only implemented
where the provider has a stable public upload API (YouTube, TikTok, Instagram,
Threads, Facebook, Pinterest); X receives a clear `unsupported` error for video.

## Product features

| Feature | Status |
|---|---|
| Web UI / SPA | Yes — dashboard, calendar, posts, composer, channels, media, settings |
| OAuth connect flows | Yes — signed stateless state, PKCE, callback, token refresh |
| Token refresh | Yes — scheduler refreshes before publish; manual rotation via API |
| Media library / uploads | Yes — images, MP4/MOV/WebM, PDFs; 64 MiB default |
| Multi-image / video publishing | Yes — per-platform limits and adapters |
| Approvals and `pending_approval` | No — model only |
| Teams, roles, invitations | No |
| Analytics and insights | No |
| Post templates, RSS, repurposing | No |
| Webhooks and activity log | No |
| Billing, plans, invoices | No |
| Notifications and email | No |
| AI drafting / MCP prompts | Partial — MCP tools only, no prompt templates |
| Queue slots / `schedule_mode=queue` | No — custom times and drafts only |
| Multiple workspaces in one UI | No — token is bound to one workspace |

## Deliberate differences

- **No ORM.** Explicit SQL, one schema shared by three dialects.
- **No Redis/Horizon.** The database is the queue. This is the main reason the
  process stays around 20 MB.
- **No Node build.** The web client is plain HTML/CSS/JS embedded in the
  binary, so a deployment is still one file plus a database.
- **Posts merged with targets.** Upstream's `posts` + `post_platforms` become
  one `posts` row per target channel, which matches its final data model and
  simplifies scheduling.
- **IDs are text UUIDs everywhere.** Portable across dialects and compatible
  with imported UUIDs.

## Known limits

- The **Instagram** flow connects the first Facebook page with a linked
  Instagram Business account. Multi-account selection is not implemented.
- **LinkedIn Page** connect picks the first organisation the member
  administers; override `meta.author_urn` to target another page.
- **Mastodon** dynamic app registration is cached in memory. Use a global
  `TRYPOST_MASTODON_CLIENT_ID` when running multiple replicas so callbacks can
  land on any instance.
- **Google Business** leaves `account_id` and `location_id` for the operator to
  fill when discovery is unavailable.
- **Media URLs** must be publicly reachable for Instagram, Threads, Pinterest
  and TikTok. Set `TRYPOST_PUBLIC_URL` to the instance's public origin.
- **Web UI** supports one workspace per token and does not include team
  management, analytics, billing or approval workflows.

## Deliberately out of scope

Those product areas need external services (Stripe, email, object storage
vendors) or organisation-level permissions that a single-operator scheduler
does not need. They are listed above rather than left ambiguous.

Contributions should keep the domain/service split: HTTP and MCP handlers are
thin, rules live in `internal/service`, and every store implementation must
pass `internal/store/storetest`.
