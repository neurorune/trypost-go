# Agent notes

Read [`docs/AGENT_POSTS.md`](docs/AGENT_POSTS.md) before creating or publishing
posts, handling generated images, or clearing post data.

The short version:

- Upload generated media with the MCP `upload-media` tool, then pass the
  returned `path`/`url` in the post's `media` array. Prefer its `url` argument,
  or one `curl` to `POST /api/v1/uploads` when the file is on disk; base64 is
  slow and truncation is rejected as corrupt.
- Never put base64 or `data:` URLs into `posts.media`. Publishers ignore them
  and they bloat SQLite.
- To empty the post tables, run `./scripts/reset-posts.sh` ([options and what
  it keeps](docs/AGENT_POSTS.md#resetting-posts)). Do not hand-write `DELETE`
  statements against the database volume.
- Ask before running the reset: it removes published posts, metrics and
  history permanently.
