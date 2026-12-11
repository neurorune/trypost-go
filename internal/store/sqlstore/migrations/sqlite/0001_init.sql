-- SQLite schema. Timestamps use the `timestamp` declared type so the pure-Go
-- modernc driver scans them into time.Time directly.

CREATE TABLE IF NOT EXISTS workspaces (
    id          text PRIMARY KEY,
    name        text NOT NULL UNIQUE,
    timezone    text NOT NULL,
    created_at  timestamp NOT NULL,
    updated_at  timestamp NOT NULL
);

CREATE TABLE IF NOT EXISTS api_tokens (
    id           text PRIMARY KEY,
    workspace_id text NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    name         text NOT NULL,
    token_hash   blob NOT NULL UNIQUE,
    scopes       text NOT NULL,
    last_used_at timestamp,
    expires_at   timestamp,
    created_at   timestamp NOT NULL
);

CREATE INDEX IF NOT EXISTS api_tokens_workspace_idx ON api_tokens (workspace_id);

CREATE TABLE IF NOT EXISTS social_accounts (
    id               text PRIMARY KEY,
    workspace_id     text NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    platform         text NOT NULL,
    platform_user_id text NOT NULL,
    username         text NOT NULL,
    display_name     text NOT NULL,
    avatar_url       text NOT NULL,
    access_token     blob NOT NULL,
    refresh_token    blob,
    token_expires_at timestamp,
    scopes           text NOT NULL,
    meta             text NOT NULL,
    status           text NOT NULL,
    error_message    text NOT NULL,
    disabled         integer NOT NULL,
    last_used_at     timestamp,
    created_at       timestamp NOT NULL,
    updated_at       timestamp NOT NULL,
    UNIQUE (workspace_id, platform, platform_user_id)
);

CREATE INDEX IF NOT EXISTS social_accounts_workspace_idx ON social_accounts (workspace_id, platform);

CREATE TABLE IF NOT EXISTS posts (
    id                text PRIMARY KEY,
    workspace_id      text NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    social_account_id text REFERENCES social_accounts(id) ON DELETE SET NULL,
    platform          text NOT NULL,
    platform_name     text NOT NULL,
    platform_username text NOT NULL,
    content           text NOT NULL,
    media             text NOT NULL,
    status            text NOT NULL,
    publish_status    text NOT NULL,
    schedule_mode     text NOT NULL,
    content_type      text NOT NULL,
    meta              text NOT NULL,
    scheduled_at      timestamp,
    published_at      timestamp,
    platform_post_id  text NOT NULL,
    platform_url      text NOT NULL,
    error_message     text NOT NULL,
    error_category    text NOT NULL,
    attempts          integer NOT NULL,
    max_attempts      integer NOT NULL,
    retry_at          timestamp,
    created_via       text NOT NULL,
    created_at        timestamp NOT NULL,
    updated_at        timestamp NOT NULL
);

CREATE INDEX IF NOT EXISTS posts_workspace_created_idx ON posts (workspace_id, created_at);
CREATE INDEX IF NOT EXISTS posts_workspace_status_scheduled_idx ON posts (workspace_id, status, scheduled_at);
CREATE INDEX IF NOT EXISTS posts_channel_status_scheduled_idx ON posts (social_account_id, status, scheduled_at);
CREATE INDEX IF NOT EXISTS posts_due_idx ON posts (publish_status, scheduled_at);
CREATE UNIQUE INDEX IF NOT EXISTS posts_platform_post_idx
    ON posts (social_account_id, platform_post_id) WHERE platform_post_id <> '';
