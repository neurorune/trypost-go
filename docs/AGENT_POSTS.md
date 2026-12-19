# Agents, generated media and resetting posts

This is the runbook for two recurring tasks:

1. an agent (MCP or REST) publishes a post, usually with an image it generated;
2. someone asks to clear the posts that agents created.

It exists because both tasks have one trap: an image must live as a file under
`/storage`, not as base64 inside SQLite.

## Publishing a generated image

### Do not put base64 in a post

`create-post`, `create-posts`, `update-post` and the REST create/update
endpoints store the `media` array exactly as received. A payload such as

```json
{"type": "image", "data": "iVBORw0KGgoAAAANSUhEUg..."}
```

ends up in the `posts.media` column. Publishers only read `path` and `url`;
they never look at `data`. The result is a large SQLite row and no image in the
post.

Agents must upload the bytes first and attach the returned media object.

### 1. Upload with the MCP tool

The MCP server exposes `upload-media`. Send **one** of `url` or `data`.

Prefer `url` when the image already has a public link. It is one HTTP fetch on
the server, and the base64 never has to pass through the model:

```json
{
  "name": "upload-media",
  "arguments": {
    "url": "https://example.com/generated/glow-oil.png",
    "file_name": "glow-oil.png"
  }
}
```

Base64 also works (a `data:` URL is accepted), but it is slow: a 3 KB image is
about 4,000 characters that the model must emit token by token, which can take
tens of seconds, and a cut-off payload stores a file whose pixels are missing.
The server now fully decodes every image before storing it and rejects corrupt
bytes instead of publishing a broken picture:

```
the file is corrupt (unexpected EOF); upload the original bytes,
and do not send truncated or re-encoded base64
```

```json
{
  "name": "upload-media",
  "arguments": {
    "data": "data:image/png;base64,iVBORw0KGgoAAAANSUhEUg...",
    "file_name": "glow-oil.png"
  }
}
```

If the file is on the server or a machine with network access, skip base64
entirely and use the single-request upload in [Fast upload from a
file](#fast-upload-from-a-file).

The tool downloads or decodes the file, writes it to
`<media>/medias/<id>.<ext>`, inserts a `medias` metadata row, and returns:

```json
{
  "path": "medias/abc123.png",
  "url": "/storage/medias/abc123.png",
  "type": "image",
  "mime_type": "image/png",
  "original_filename": "glow-oil.png",
  "size": 48213,
  "done": true
}
```

The bytes are on disk. SQLite only holds the path, type and size.

### 2. Attach that object to the post

Pass the returned fields in the `media` array. Reuse the same object for every
channel:

```json
{
  "name": "create-posts",
  "arguments": {
    "social_account_ids": ["instagram-channel-id", "facebook-channel-id"],
    "content": "Golden-hour glow, all day.",
    "status": "scheduled",
    "scheduled_at": "2026-12-14T18:42:00Z",
    "content_type": "instagram_feed",
    "media": [{
      "path": "medias/abc123.png",
      "url": "/storage/medias/abc123.png",
      "type": "image",
      "mime_type": "image/png"
    }]
  }
}
```

`create-posts` creates one post per channel ID. There is no automatic
cross-posting: if the post should appear on Instagram and Facebook, both
channel IDs must be listed. Get them from `list-channels`, and get
`content_type` from `list-content-types`.

What each publisher does with the media:

| Channel | Media handling |
|---|---|
| Instagram | Sends the public `https://<TRYPOST_PUBLIC_URL>/storage/...` URL to Meta |
| Facebook | Reads the file from `MediaDir` and uploads the bytes |
| Bluesky / Mastodon | Reads the file and uploads the bytes |

A direct external URL also works for Instagram and is downloaded on demand for
Facebook, but many image hosts return temporary links. Uploading copies the
image under `/storage` and keeps scheduled posts working.

### Size limits

The MCP HTTP endpoint caps request bodies at **4 MB**, so inline base64 is
roughly **3 MB** of file. For larger images or videos use the `url` argument, or
the chunked REST endpoint:

```http
POST /api/v1/uploads
Authorization: Bearer tp_...
X-File-Name: generated.png
X-Upload-Id: <uuid>
Content-Range: bytes 0-<last>/<total>
```

It returns the same media shape (`path`, `url`, ...) to put in the post.
`TRYPOST_MAX_UPLOAD_MB` (default 64) controls the upload cap.

### Fast upload from a file

A single chunk is a complete upload, so one `curl` sends the whole file in
milliseconds and no base64 is involved. Use it whenever the bytes are already
on disk:

```bash
f=glow-oil.png
size=$(stat -c %s "$f")
curl -sS -X POST "https://your-host/api/v1/uploads" \
  -H "Authorization: Bearer tp_..." \
  -H "Content-Type: application/octet-stream" \
  -H "X-File-Name: $f" \
  -H "X-Upload-Id: $(uuidgen)" \
  -H "Content-Range: bytes 0-$((size-1))/$size" \
  --data-binary @"$f"
```

`Content-Type: application/octet-stream` matters: without it curl sends
`application/x-www-form-urlencoded`, the framework parses the request as a
form, and the upload fails with "The upload chunk length does not match its
range." The web composer sends the same header.

The response is the same object as `upload-media` returns; use it as the post's
`media` entry. This is the recommended path for agents that can reach the
server, and it is also what the web composer uses.

## Where the image actually lives

- Files: `TRYPOST_MEDIA_DIR/medias/<id>.<ext>` (inside the container,
  `/data/media/medias/...`).
- Database: a row in `medias` with the relative `path`, filename, MIME type and
  size. There is no `BLOB` column.
- `posts.media`: a small JSON descriptor, typically under 200 bytes.
- A remote URL is downloaded at publish time into memory only. It is never
  written to the database.

So a post pointing at `/storage/medias/...` does not enlarge SQLite. A post
containing base64 does.

## Resetting posts

Use the script. Do not hand-write `DELETE` statements against the volume.

```bash
./scripts/reset-posts.sh              # asks for confirmation
./scripts/reset-posts.sh --yes        # unattended
./scripts/reset-posts.sh --keep-media # empty posts, keep uploaded files
./scripts/reset-posts.sh --no-build   # reuse the current image
```

The script rebuilds the API image (so `reset-posts` is available), stops the
API, runs the command in a one-off container, then starts the API again.

What it deletes:

- `posts` (draft, scheduled, publishing, published and failed)
- `post_workspace_label`
- `post_notes`
- `post_note_reactions`
- `medias` rows with `collection = 'uploads'`, plus their files, unless a
  surviving idea or feed item still references them

What it keeps:

- channels / connected accounts
- workspaces, users, members and API keys
- workspace labels
- ideas, templates, signatures and feeds
- workspace logos and other non-upload media

It deletes the database rows in a transaction, removes the unused files only
after that transaction commits, then runs `PRAGMA wal_checkpoint(TRUNCATE)` and
`VACUUM` so the SQLite file and its WAL actually shrink. The API is restarted
by a trap even when the command fails.

**This is irreversible.** Published posts disappear from Sent, along with their
metrics and history. Posts that are already published or failed cannot be
deleted individually through the UI or API; this script is the supported way to
clear them.

### Running it without Docker

Stop the server first so SQLite has a single writer, then run:

```bash
TRYPOST_DB=sqlite \
TRYPOST_DATABASE_URL=/path/to/trypost.db \
TRYPOST_MEDIA_DIR=/path/to/media \
./bin/trypost reset-posts --yes
```

With PostgreSQL or MariaDB, point `TRYPOST_DATABASE_URL` at that database
instead. PostgreSQL is vacuumed; MariaDB is left to its own maintenance.

### When to run it

- after a batch of test posts or agent experiments;
- when the posts list should start empty;
- as an occasional monthly cleanup, if published-post history is not needed.

There is no automatic retention job. Resetting is manual on purpose.

## Checklist when asked to publish with an agent

1. Generate or locate the image.
2. Call `upload-media` with `data` or `url`; keep the returned `path` and `url`.
3. Call `list-channels` and `list-content-types` if the channel ID or content
   type is not known.
4. Call `create-posts` with **all** target channel IDs and the uploaded media
   object.
5. Never put `data:` URLs or base64 in a post's `media` array.
6. After testing, run `./scripts/reset-posts.sh` if the posts should be cleared.
