-- MariaDB / MySQL schema. JSON columns are NOT NULL without defaults because
-- defaults on JSON/TEXT are not portable across MariaDB and MySQL versions;
-- every INSERT writes a value.

CREATE TABLE IF NOT EXISTS workspaces (
    id          char(36) PRIMARY KEY,
    name        varchar(255) NOT NULL UNIQUE,
    timezone    varchar(64) NOT NULL,
    created_at  datetime(6) NOT NULL,
    updated_at  datetime(6) NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS api_tokens (
    id           char(36) PRIMARY KEY,
    workspace_id char(36) NOT NULL,
    name         varchar(255) NOT NULL,
    token_hash   varbinary(32) NOT NULL UNIQUE,
    scopes       json NOT NULL,
    last_used_at datetime(6) NULL,
    expires_at   datetime(6) NULL,
    created_at   datetime(6) NOT NULL,
    KEY api_tokens_workspace_idx (workspace_id),
    CONSTRAINT api_tokens_workspace_fk FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS social_accounts (
    id               char(36) PRIMARY KEY,
    workspace_id     char(36) NOT NULL,
    platform         varchar(32) NOT NULL,
    platform_user_id varchar(255) NOT NULL,
    username         varchar(255) NOT NULL,
    display_name     varchar(255) NOT NULL,
    avatar_url       text NOT NULL,
    access_token     mediumblob NOT NULL,
    refresh_token    mediumblob NULL,
    token_expires_at datetime(6) NULL,
    scopes           json NOT NULL,
    meta             json NOT NULL,
    status           varchar(32) NOT NULL,
    error_message    text NOT NULL,
    disabled         tinyint(1) NOT NULL,
    last_used_at     datetime(6) NULL,
    created_at       datetime(6) NOT NULL,
    updated_at       datetime(6) NOT NULL,
    UNIQUE KEY social_accounts_identity_unique (workspace_id, platform, platform_user_id),
    KEY social_accounts_workspace_idx (workspace_id, platform),
    CONSTRAINT social_accounts_workspace_fk FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS posts (
    id                char(36) PRIMARY KEY,
    workspace_id      char(36) NOT NULL,
    social_account_id char(36) NULL,
    platform          varchar(32) NOT NULL,
    platform_name     varchar(255) NOT NULL,
    platform_username varchar(255) NOT NULL,
    content           mediumtext NOT NULL,
    media             json NOT NULL,
    status            varchar(32) NOT NULL,
    publish_status    varchar(32) NOT NULL,
    schedule_mode     varchar(32) NOT NULL,
    content_type      varchar(64) NOT NULL,
    meta              json NOT NULL,
    scheduled_at      datetime(6) NULL,
    published_at      datetime(6) NULL,
    platform_post_id  varchar(512) NOT NULL,
    platform_url      text NOT NULL,
    error_message     text NOT NULL,
    error_category    varchar(64) NOT NULL,
    attempts          integer NOT NULL,
    max_attempts      integer NOT NULL,
    retry_at          datetime(6) NULL,
    created_via       varchar(32) NOT NULL,
    created_at        datetime(6) NOT NULL,
    updated_at        datetime(6) NOT NULL,
    KEY posts_workspace_created_idx (workspace_id, created_at),
    KEY posts_workspace_status_scheduled_idx (workspace_id, status, scheduled_at),
    KEY posts_channel_status_scheduled_idx (social_account_id, status, scheduled_at),
    KEY posts_due_idx (publish_status, scheduled_at),
    KEY posts_platform_post_idx (social_account_id, platform_post_id),
    CONSTRAINT posts_workspace_fk FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE,
    CONSTRAINT posts_channel_fk FOREIGN KEY (social_account_id) REFERENCES social_accounts(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
