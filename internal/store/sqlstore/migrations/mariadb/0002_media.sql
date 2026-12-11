-- MariaDB media library.
CREATE TABLE IF NOT EXISTS media_assets (
    id           char(36) PRIMARY KEY,
    workspace_id char(36) NOT NULL,
    filename     varchar(255) NOT NULL,
    mime_type    varchar(128) NOT NULL,
    size_bytes   bigint NOT NULL,
    width        int NOT NULL,
    height       int NOT NULL,
    alt          text NOT NULL,
    url          text NOT NULL,
    storage_key  varchar(512) NOT NULL UNIQUE,
    created_at   datetime(6) NOT NULL,
    CONSTRAINT media_assets_workspace_fk FOREIGN KEY (workspace_id)
        REFERENCES workspaces(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE INDEX media_assets_workspace_created_idx
    ON media_assets (workspace_id, created_at);
