-- PostgreSQL schema. IDs are text so the same schema and queries work on
-- SQLite and MariaDB; the cost is negligible and it keeps the portability
-- layer honest.

CREATE TABLE IF NOT EXISTS workspaces (
    id          text PRIMARY KEY,
    name        varchar(255) NOT NULL UNIQUE,
    timezone    varchar(64) NOT NULL,
    created_at  timestamptz NOT NULL,
    updated_at  timestamptz NOT NULL
);

CREATE TABLE IF NOT EXISTS api_tokens (
    id           text PRIMARY KEY,
    workspace_id text NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    name         varchar(255) NOT NULL,
    token_hash   bytea NOT NULL UNIQUE,
    scopes       jsonb NOT NULL,
    last_used_at timestamptz,
    expires_at   timestamptz,
    created_at   timestamptz NOT NULL
);

CREATE INDEX IF NOT EXISTS api_tokens_workspace_idx ON api_tokens (workspace_id);

CREATE TABLE IF NOT EXISTS social_accounts (
    id               text PRIMARY KEY,
    workspace_id     text NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    platform         varchar(32) NOT NULL,
    platform_user_id varchar(255) NOT NULL,
    username         varchar(255) NOT NULL,
    display_name     varchar(255) NOT NULL,
    avatar_url       text NOT NULL,
    access_token     bytea NOT NULL,
    refresh_token    bytea,
    token_expires_at timestamptz,
    scopes           jsonb NOT NULL,
    meta             jsonb NOT NULL,
    status           varchar(32) NOT NULL,
    error_message    text NOT NULL,
    disabled         boolean NOT NULL,
    last_used_at     timestamptz,
    created_at       timestamptz NOT NULL,
    updated_at       timestamptz NOT NULL,
    UNIQUE (workspace_id, platform, platform_user_id)
);

CREATE INDEX IF NOT EXISTS social_accounts_workspace_idx ON social_accounts (workspace_id, platform);

CREATE TABLE IF NOT EXISTS posts (
    id                text PRIMARY KEY,
    workspace_id      text NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    social_account_id text REFERENCES social_accounts(id) ON DELETE SET NULL,
    platform          varchar(32) NOT NULL,
    platform_name     varchar(255) NOT NULL,
    platform_username varchar(255) NOT NULL,
    content           text NOT NULL,
    media             jsonb NOT NULL,
    status            varchar(32) NOT NULL,
    publish_status    varchar(32) NOT NULL,
    schedule_mode     varchar(32) NOT NULL,
    content_type      varchar(64) NOT NULL,
    meta              jsonb NOT NULL,
    scheduled_at      timestamptz,
    published_at      timestamptz,
    platform_post_id  varchar(512) NOT NULL,
    platform_url      text NOT NULL,
    error_message     text NOT NULL,
    error_category    varchar(64) NOT NULL,
    attempts          integer NOT NULL,
    max_attempts      integer NOT NULL,
    retry_at          timestamptz,
    created_via       varchar(32) NOT NULL,
    created_at        timestamptz NOT NULL,
    updated_at        timestamptz NOT NULL
);

CREATE INDEX IF NOT EXISTS posts_workspace_created_idx ON posts (workspace_id, created_at DESC);
CREATE INDEX IF NOT EXISTS posts_workspace_status_scheduled_idx ON posts (workspace_id, status, scheduled_at);
CREATE INDEX IF NOT EXISTS posts_channel_status_scheduled_idx ON posts (social_account_id, status, scheduled_at);
CREATE INDEX IF NOT EXISTS posts_due_idx ON posts (publish_status, scheduled_at);
CREATE UNIQUE INDEX IF NOT EXISTS posts_platform_post_idx
    ON posts (social_account_id, platform_post_id) WHERE platform_post_id <> '';
