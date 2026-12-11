# Importing an existing TryPost instance

This is a data-migration guide, not an automatic converter. The schemas are
close enough that a one-off script is practical, but you should expect to
write and review it. Always migrate into a fresh database and keep the
original untouched.

## What lines up

The Go schema follows TryPost's final model rather than its original one:

| TryPost | trypost-go | Notes |
|---|---|---|
| `workspaces.id/name` | `workspaces.id/name` | UUIDs preserved. |
| `social_accounts.*` | `social_accounts.*` | Tokens must be re-encrypted (below). |
| `posts` + `post_platforms` | `posts` | One row per target channel. |
| `posts.content` | `posts.content` | Empty content becomes `''`. |
| `posts.media` | `posts.media` | JSON array copied as-is. |
| `post_platforms.meta` | `posts.meta` | JSON object copied as-is. |
| `post_platforms.status` | `posts.publish_status` | Mapped, see below. |
| `post_platforms.platform_post_id` | `posts.platform_post_id` | Preserved for idempotency checks. |
| `post_platforms.platform_url` | `posts.platform_url` | Preserved. |
| `post_platforms.error_message` | `posts.error_message` | Preserved. |

If a workspace has a post with several targets, it becomes several Go posts
that share content and media but have distinct IDs (or keep the
`post_platforms.id` as the new post ID — recommended, because it stays unique
and preserves links). Calendar grouping by shared content is a UI concern.

## What does not exist

These columns/tables have no destination and can be dropped:

- `user_id`, `account_id`, billing and subscription tables.
- Brand fields (`brand_website`, `brand_tone`, …) and workspace colors.
- `pending_approval` workflow columns and approval tables.
- Webhooks, activity log, notifications, analytics, templates, RSS,
  repurposing, invoices, offers, notes.
- `post_platforms.enabled`, `error_context`, `connection_warning_sent_at`.
  Disabled targets should simply not be imported.

`workspaces.timezone` is required in the Go schema. Use the user's time zone,
or `UTC`, when importing.

## Status mapping

Editorial `status`:

| Upstream | Go |
|---|---|
| `draft` | `draft` |
| `pending_approval` | `draft` (workflow is not implemented) |
| `scheduled` | `scheduled` |
| `publishing` | `scheduled` with `publish_status='pending'` |
| `published` | `published` |
| `failed` | `failed` |

Network `publish_status`:

| Upstream `post_platforms.status` | Go |
|---|---|
| `pending` | `pending` |
| `publishing` / `processing` | `pending` (safe to retry) |
| `published` | `published` |
| `failed` | `failed` |
| `rejected` | `rejected` |

For scheduled rows set `schedule_mode='custom'`, `attempts=0`,
`max_attempts=5`, and `created_via` to `web`, `api`, or `mcp` as appropriate.
`retry_at` should be `NULL`.

## Credentials must be re-encrypted

The Laravel app encrypts tokens with its own key and envelope format. The Go
port uses AES-256-GCM with the channel ID as additional authenticated data.
Ciphertext cannot be copied.

Options, in order of preference:

1. **Reconnect accounts** through `POST /api/v1/channels` after the import.
   This is the least error-prone and refreshes metadata at the same time.
2. **Decrypt with Laravel, encrypt with Go.** Write a short Artisan command
   that emits `id,platform_user_id,access_token,refresh_token` to a protected
   file, then a Go importer that calls `internal/secret` and updates the rows.
   Do not leave plaintext on disk longer than necessary.
3. **Insert with a null token and fix later.** The schema requires ciphertext,
   so this needs a placeholder that the worker treats as an auth failure; not
   recommended.

After any token import, verify with a draft post on a test channel before
enabling the scheduler (`TRYPOST_WORKERS=0` is not allowed; instead run with a
single worker and a long poll interval, or import into a staging database).

## Suggested procedure

1. Stop the Laravel scheduler and queue workers so nothing changes mid-copy.
2. Take a database dump and verify it restores.
3. Create the Go database and run `trypost migrate`.
4. Copy workspaces, preserving IDs and setting `timezone`.
5. Copy social accounts, preserving IDs and metadata. Leave tokens for step 6.
6. Re-encrypt or reconnect credentials.
7. Copy posts/targets using the mapping above, one row per target.
8. Spot-check counts:
   `SELECT count(*) FROM posts WHERE workspace_id = ...`
   against `SELECT count(*) FROM post_platforms ...`.
9. Start `trypost serve` with a long `TRYPOST_POLL_INTERVAL` (for example
   `1h`), inspect the queue via `GET /api/v1/posts?status=scheduled`, then
   restore the normal interval.
10. Publish one post manually, confirm the platform URL, then let the worker
    run.

## Schema differences to watch

- `content` is `NOT NULL` in Go; convert `NULL` to `''`.
- `media` and `meta` are `NOT NULL`; use `[]` and `{}`.
- `social_accounts` has a unique `(workspace_id, platform, platform_user_id)`
  constraint. Deduplicate connected accounts before importing.
- `posts.social_account_id` is nullable with `ON DELETE SET NULL`; a post whose
  channel was deleted should be imported as failed rather than scheduled.
- MariaDB has no partial unique index, so the application checks duplicate
  `platform_post_id` values. Do not rely on the database alone there.
- Timestamps are UTC. Convert any local-time columns during import.

## Rollback

Keep the Laravel database and the Go database side by side until you have
published from Go successfully. Rolling back is then a matter of pointing the
old deployment at its original database; no data is written back to it.
