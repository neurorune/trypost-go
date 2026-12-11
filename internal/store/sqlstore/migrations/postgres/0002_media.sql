-- PostgreSQL media library.
CREATE TABLE IF NOT EXISTS media_assets (
    id           text PRIMARY KEY,
    workspace_id text NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    filename     varchar(255) NOT NULL,
    mime_type    varchar(128) NOT NULL,
    size_bytes   bigint NOT NULL,
    width        integer NOT NULL,
    height       integer NOT NULL,
    alt          text NOT NULL,
    url          text NOT NULL,
    storage_key  text NOT NULL UNIQUE,
    created_at   timestamptz NOT NULL
);

CREATE INDEX IF NOT EXISTS media_assets_workspace_created_idx
    ON media_assets (workspace_id, created_at DESC);
