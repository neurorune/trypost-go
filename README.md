# trypost-go

A one-to-one, self-hosted port of [TryPost](https://github.com/trypostit/trypost) to Go.

The browser runs the **original TryPost Vue/Inertia application**, served as the upstream built assets. The PHP/Laravel backend underneath it has been replaced with a single Go binary: same routes, same Inertia page components and props, same session/CSRF behaviour, same validation and same tables. The language changed underneath; the UI did not.

> TryPost is AGPL-3.0. This port embeds its frontend build and mirrors its backend, so it is licensed **AGPL-3.0-only** as well. See [License and source](#license-and-source).

## What is (and is not) included

Included, end to end:

- Calendar, queue, board, drafts, approvals, sent and failed views; composer create/edit/duplicate/schedule/delete.
- Post notes, labels, signatures, templates, ideas, feeds, repurposes and insights pages.
- Workspace and profile settings, channels, posting schedules, media library and uploads.
- Sessions, CSRF, invites/members, webhooks and API keys.
- PostgreSQL, MariaDB and SQLite through `database/sql`; no ORM and no framework.
- Bluesky connection with an app password. Media storage and the `/storage/...` URLs the frontend expects.
- Facebook Pages connection and publishing (text, photo, video, album) through a Meta developer app you supply.
- Mastodon connection with dynamic app registration, and publishing with media.
- Public JSON API under `/api/v1`, an MCP server at `/mcp/trypost` with OAuth discovery, and API keys.

Deliberately out of scope for this self-hosted finish line:

- Billing, plans, subscriptions and referral/affiliate screens.
- Multi-tenant team administration beyond the workspace member list.
- Vendor admin analytics.
- OAuth app flows that need per-instance client credentials you have not supplied (Google, Canva, LinkedIn, X, TikTok, Pinterest, Threads). Their routes exist and explain what is missing, but do not start an unusable OAuth dance.

Self-hosted OAuth credentials are operator-supplied, exactly as in upstream's `.env.example`. Bluesky, Mastodon and Facebook work once their credentials are present; the rest need those apps created first.

Billing and plan URLs redirect to `/schedule/calendar`, matching a self-hosted upstream instance.

## Run it

Docker is the supported deployment:

```bash
cp .env.example .env
# Generate a 32-byte, base64 encryption key:
docker run --rm golang:1.26-alpine sh -c 'head -c 32 /dev/urandom | base64'
# Fill in TRYPOST_ENCRYPTION_KEY, TRYPOST_ADMIN_EMAIL and TRYPOST_ADMIN_PASSWORD.
docker compose up -d --build
```

The container listens on `:8080` and keeps SQLite plus uploaded media in the `trypost-data-v2` volume. Put a TLS terminator in front (the production instance uses host Caddy), and set `TRYPOST_PUBLIC_URL` to the public origin.

On first boot the app creates the account, workspace and admin user from `TRYPOST_ADMIN_NAME`, `TRYPOST_ADMIN_EMAIL` and `TRYPOST_ADMIN_PASSWORD`. Registration stays invite-only, exactly like self-hosted upstream, so this seeded account is how you get in.

Without Docker:

```bash
go build ./cmd/trypost
TRYPOST_ADMIN_EMAIL=you@example.com \
TRYPOST_ADMIN_PASSWORD='a-long-password' \
TRYPOST_PUBLIC_URL=http://localhost:8080 \
./trypost serve
```

### Configuration

| Variable | Default | Purpose |
|---|---|---|
| `TRYPOST_ADDR` | `:8080` | Listen address |
| `TRYPOST_PUBLIC_URL` | `http://localhost:8080` | Public origin used by Inertia, media and paginators |
| `TRYPOST_DB` | inferred / `sqlite` | `sqlite`, `postgres` or `mariadb` |
| `TRYPOST_DATABASE_URL` | `data/trypost.db` | SQLite path or `file:` URL, PostgreSQL URL, or MariaDB DSN |
| `TRYPOST_DATA_DIR` | `data` | Data directory |
| `TRYPOST_MEDIA_DIR` | `<data>/media` | Uploaded media |
| `TRYPOST_MAX_UPLOAD_MB` | `64` | Per-file upload cap |
| `TRYPOST_ENCRYPTION_KEY` | empty | base64 32 bytes; encrypts stored social credentials |
| `TRYPOST_ADMIN_NAME` | `Admin` | Seeded admin display name |
| `TRYPOST_ADMIN_EMAIL` | `admin@localhost` | Seeded admin login |
| `TRYPOST_ADMIN_PASSWORD` | `changeme-changeme-1A!` | Seeded admin password |

MariaDB is the canonical SQL dialect, and the schema uses its naming. SQLite and PostgreSQL receive the same statements through a thin placeholder rewriter.

### Agents and post maintenance

Agents that generate images must upload them with the MCP `upload-media` tool
and attach the returned `path`/`url` to the post; base64 must not go into
`posts.media`. To empty the post tables (for example after a test batch), run
`./scripts/reset-posts.sh`. Both workflows are documented in
[docs/AGENT_POSTS.md](docs/AGENT_POSTS.md).

## Layout

```
cmd/trypost          serve entrypoint
internal/app         all handlers, sessions, Inertia props, SQL schema and seeding
web/public           upstream TryPost production build, embedded in the binary
web/frontend         upstream Vue/TypeScript sources, kept for reference
compose.yaml         self-hosted SQLite deployment
```

`internal/app` is organised by screen area (`posts.go`, `channels.go`, `settings.go`, `create.go`, `media.go`, `connect.go`, `actions*.go`) with shared Inertia/session/SQL helpers in `props.go`, `session.go`, `inertia.go`, `db.go` and `util.go`.

## License and source

This program is free software: you can redistribute it and/or modify it under the terms of the **GNU Affero General Public License v3.0** as published by the Free Software Foundation. It is distributed without any warranty.

Because the deployed application is AGPL, users interacting with it over a network are entitled to the corresponding source. Every instance offers it at:

`/source`

That endpoint serves `source.tar.gz`, which the Docker image builds from the same checkout it compiles, so it matches the running binary. The repository itself is private; the archive served by the instance is the source offer. Point `TRYPOST_SOURCE_ARCHIVE` at another tarball when running the binary without the image.

The embedded UI assets and the API/database behaviour derive from TryPost (<https://github.com/trypostit/trypost>), also AGPL-3.0. This is an independent reimplementation and is not affiliated with or endorsed by the TryPost maintainers.
