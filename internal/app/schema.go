package app

// schemaStatements is the portable schema. Each statement is applied once and
// recorded in schema_migrations, so it must also be safe to run against a
// database created by an earlier version of the application.
//
// Column types are deliberately conservative (VARCHAR/TEXT/SMALLINT/BIGINT) so
// the same DDL runs on SQLite, PostgreSQL and MariaDB. Timestamps are ISO-8601
// strings: they sort correctly and need no driver-specific scanning.
var schemaStatements = []string{
	`CREATE TABLE IF NOT EXISTS users (
		id VARCHAR(36) NOT NULL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		email VARCHAR(255) NOT NULL UNIQUE,
		email_verified_at VARCHAR(35),
		password VARCHAR(255),
		google_id VARCHAR(255),
		github_id VARCHAR(255),
		account_id VARCHAR(36),
		current_workspace_id VARCHAR(36),
		locale VARCHAR(10) NOT NULL DEFAULT 'en',
		timezone VARCHAR(255) NOT NULL DEFAULT 'UTC',
		theme VARCHAR(16) NOT NULL DEFAULT 'system',
		time_format VARCHAR(8) NOT NULL DEFAULT '12h',
		week_starts_on VARCHAR(16) NOT NULL DEFAULT 'monday',
		default_post_action VARCHAR(16) NOT NULL DEFAULT 'next',
		referral_source VARCHAR(255),
		created_at VARCHAR(35),
		updated_at VARCHAR(35)
	)`,

	`CREATE TABLE IF NOT EXISTS accounts (
		id VARCHAR(36) NOT NULL PRIMARY KEY,
		owner_id VARCHAR(36),
		name VARCHAR(255) NOT NULL,
		plan_id VARCHAR(36),
		created_at VARCHAR(35),
		updated_at VARCHAR(35)
	)`,

	`CREATE TABLE IF NOT EXISTS workspaces (
		id VARCHAR(36) NOT NULL PRIMARY KEY,
		account_id VARCHAR(36) NOT NULL,
		user_id VARCHAR(36),
		name VARCHAR(255) NOT NULL,
		created_at VARCHAR(35),
		updated_at VARCHAR(35)
	)`,

	`CREATE TABLE IF NOT EXISTS user_workspace (
		user_id VARCHAR(36) NOT NULL,
		workspace_id VARCHAR(36) NOT NULL,
		is_admin SMALLINT NOT NULL DEFAULT 0,
		requires_approval SMALLINT NOT NULL DEFAULT 0,
		created_at VARCHAR(35),
		updated_at VARCHAR(35),
		PRIMARY KEY (user_id, workspace_id)
	)`,

	`CREATE TABLE IF NOT EXISTS sessions (
		id VARCHAR(255) NOT NULL PRIMARY KEY,
		user_id VARCHAR(36),
		ip_address VARCHAR(45),
		user_agent TEXT,
		payload TEXT NOT NULL,
		last_activity BIGINT NOT NULL
	)`,

	`CREATE TABLE IF NOT EXISTS password_reset_tokens (
		email VARCHAR(255) NOT NULL PRIMARY KEY,
		token VARCHAR(255) NOT NULL,
		created_at VARCHAR(35)
	)`,

	`CREATE TABLE IF NOT EXISTS social_accounts (
		id VARCHAR(36) NOT NULL PRIMARY KEY,
		workspace_id VARCHAR(36) NOT NULL,
		platform VARCHAR(255) NOT NULL,
		platform_user_id VARCHAR(255) NOT NULL,
		username VARCHAR(255),
		display_name VARCHAR(255),
		avatar_url TEXT,
		access_token TEXT NOT NULL,
		refresh_token TEXT,
		token_expires_at VARCHAR(35),
		scopes TEXT,
		meta TEXT,
		status VARCHAR(255) NOT NULL DEFAULT 'connected',
		error_message TEXT,
		disconnected_at VARCHAR(35),
		last_used_at VARCHAR(35),
		last_verified_at VARCHAR(35),
		timezone VARCHAR(255) NOT NULL DEFAULT 'UTC',
		posting_goal SMALLINT,
		posting_schedule TEXT,
		position INTEGER NOT NULL DEFAULT 0,
		created_at VARCHAR(35),
		updated_at VARCHAR(35)
	)`,

	`CREATE TABLE IF NOT EXISTS posts (
		id VARCHAR(36) NOT NULL PRIMARY KEY,
		workspace_id VARCHAR(36) NOT NULL,
		user_id VARCHAR(36),
		content TEXT,
		media TEXT,
		status VARCHAR(255) NOT NULL DEFAULT 'draft',
		scheduled_at VARCHAR(35),
		published_at VARCHAR(35),
		created_at VARCHAR(35),
		updated_at VARCHAR(35),
		created_via VARCHAR(255),
		repurpose_item_id VARCHAR(36),
		schedule_mode VARCHAR(255),
		post_group_id VARCHAR(36),
		recurrence_interval SMALLINT,
		recurrence_frequency VARCHAR(255),
		recurrence_remaining INTEGER,
		recurrence_anchor_at VARCHAR(35),
		recurrence_origin_at VARCHAR(35),
		origin VARCHAR(16) NOT NULL DEFAULT 'trypost',
		approval_requested_at VARCHAR(35),
		approval_requested_by VARCHAR(36),
		approved_at VARCHAR(35),
		approved_by VARCHAR(36),
		approval_queue_position VARCHAR(255),
		social_account_id VARCHAR(36),
		publish_status VARCHAR(255) NOT NULL DEFAULT 'pending',
		platform VARCHAR(255),
		content_type VARCHAR(255),
		platform_name VARCHAR(255),
		platform_username VARCHAR(255),
		platform_avatar TEXT,
		meta TEXT,
		platform_post_id VARCHAR(255),
		platform_url TEXT,
		error_message TEXT,
		error_context TEXT,
		thread_reply_ids TEXT,
		submitted_at VARCHAR(35),
		last_reconciled_at VARCHAR(35),
		connection_warning_sent_at VARCHAR(35),
		retry_at VARCHAR(35),
		publication_updated_at VARCHAR(35),
		scheduled_before_media_checks SMALLINT NOT NULL DEFAULT 0
	)`,

	`CREATE TABLE IF NOT EXISTS medias (
		id VARCHAR(36) NOT NULL PRIMARY KEY,
		group_id VARCHAR(36),
		workspace_id VARCHAR(36),
		post_id VARCHAR(36),
		idea_id VARCHAR(36),
		rss_feed_item_id VARCHAR(36),
		collection VARCHAR(255) NOT NULL DEFAULT 'default',
		type VARCHAR(255) NOT NULL,
		path VARCHAR(255) NOT NULL,
		original_filename VARCHAR(255) NOT NULL,
		mime_type VARCHAR(255) NOT NULL,
		size BIGINT NOT NULL,
		order_index INTEGER NOT NULL DEFAULT 0,
		meta TEXT,
		upload_token VARCHAR(36),
		created_at VARCHAR(35),
		updated_at VARCHAR(35)
	)`,

	`CREATE TABLE IF NOT EXISTS media_imports (
		id VARCHAR(36) NOT NULL PRIMARY KEY,
		workspace_id VARCHAR(36) NOT NULL,
		user_id VARCHAR(36) NOT NULL,
		status VARCHAR(16) NOT NULL,
		media_id VARCHAR(36),
		reason VARCHAR(255),
		replaces VARCHAR(36),
		created_at VARCHAR(35),
		updated_at VARCHAR(35)
	)`,

	`CREATE TABLE IF NOT EXISTS workspace_labels (
		id VARCHAR(36) NOT NULL PRIMARY KEY,
		workspace_id VARCHAR(36) NOT NULL,
		name VARCHAR(255) NOT NULL,
		color VARCHAR(7) NOT NULL,
		created_at VARCHAR(35),
		updated_at VARCHAR(35)
	)`,

	`CREATE TABLE IF NOT EXISTS post_workspace_label (
		post_id VARCHAR(36) NOT NULL,
		workspace_label_id VARCHAR(36) NOT NULL,
		PRIMARY KEY (post_id, workspace_label_id)
	)`,

	`CREATE TABLE IF NOT EXISTS idea_workspace_label (
		idea_id VARCHAR(36) NOT NULL,
		workspace_label_id VARCHAR(36) NOT NULL,
		PRIMARY KEY (idea_id, workspace_label_id)
	)`,

	`CREATE TABLE IF NOT EXISTS post_templates (
		id VARCHAR(36) NOT NULL PRIMARY KEY,
		workspace_id VARCHAR(36) NOT NULL,
		user_id VARCHAR(36),
		visibility VARCHAR(16) NOT NULL,
		emoji VARCHAR(16),
		title VARCHAR(120) NOT NULL,
		description VARCHAR(255),
		body TEXT NOT NULL,
		created_at VARCHAR(35),
		updated_at VARCHAR(35)
	)`,

	`CREATE TABLE IF NOT EXISTS idea_stages (
		id VARCHAR(36) NOT NULL PRIMARY KEY,
		workspace_id VARCHAR(36) NOT NULL,
		name VARCHAR(60) NOT NULL,
		sort_position INTEGER NOT NULL DEFAULT 0,
		created_at VARCHAR(35),
		updated_at VARCHAR(35)
	)`,

	`CREATE TABLE IF NOT EXISTS ideas (
		id VARCHAR(36) NOT NULL PRIMARY KEY,
		workspace_id VARCHAR(36) NOT NULL,
		user_id VARCHAR(36),
		idea_stage_id VARCHAR(36),
		title VARCHAR(255),
		body TEXT,
		media TEXT,
		sort_position INTEGER NOT NULL DEFAULT 0,
		created_at VARCHAR(35),
		updated_at VARCHAR(35)
	)`,

	`CREATE TABLE IF NOT EXISTS post_notes (
		id VARCHAR(36) NOT NULL PRIMARY KEY,
		post_id VARCHAR(36) NOT NULL,
		user_id VARCHAR(36),
		body TEXT NOT NULL,
		created_at VARCHAR(35),
		updated_at VARCHAR(35)
	)`,

	`CREATE TABLE IF NOT EXISTS notification_preferences (
		id VARCHAR(36) NOT NULL PRIMARY KEY,
		user_id VARCHAR(36) NOT NULL UNIQUE,
		post_published SMALLINT NOT NULL DEFAULT 1,
		post_failed SMALLINT NOT NULL DEFAULT 1,
		account_disconnected SMALLINT NOT NULL DEFAULT 1,
		post_note_added SMALLINT NOT NULL DEFAULT 1,
		collaboration SMALLINT NOT NULL DEFAULT 1,
		created_at VARCHAR(35),
		updated_at VARCHAR(35)
	)`,

	`CREATE TABLE IF NOT EXISTS workspace_signatures (
		id VARCHAR(36) NOT NULL PRIMARY KEY,
		workspace_id VARCHAR(36) NOT NULL,
		name VARCHAR(255) NOT NULL,
		content TEXT NOT NULL,
		created_at VARCHAR(35),
		updated_at VARCHAR(35)
	)`,

	`CREATE TABLE IF NOT EXISTS webhooks (
		id VARCHAR(36) NOT NULL PRIMARY KEY,
		workspace_id VARCHAR(36) NOT NULL,
		endpoint VARCHAR(255) NOT NULL,
		events TEXT NOT NULL,
		status VARCHAR(255) NOT NULL DEFAULT 'enabled',
		signing_secret TEXT NOT NULL,
		consecutive_failures INTEGER NOT NULL DEFAULT 0,
		paused_at VARCHAR(35),
		last_sent_at VARCHAR(35),
		created_at VARCHAR(35),
		updated_at VARCHAR(35)
	)`,

	`CREATE TABLE IF NOT EXISTS webhook_logs (
		id VARCHAR(36) NOT NULL PRIMARY KEY,
		webhook_id VARCHAR(36) NOT NULL,
		event VARCHAR(255) NOT NULL,
		status VARCHAR(255) NOT NULL,
		status_code INTEGER,
		error TEXT,
		created_at VARCHAR(35)
	)`,

	`CREATE TABLE IF NOT EXISTS api_tokens (
		id VARCHAR(36) NOT NULL PRIMARY KEY,
		workspace_id VARCHAR(36) NOT NULL,
		user_id VARCHAR(36) NOT NULL,
		name VARCHAR(255) NOT NULL,
		token_hash VARCHAR(64) NOT NULL UNIQUE,
		abilities TEXT,
		last_used_at VARCHAR(35),
		expires_at VARCHAR(35),
		created_at VARCHAR(35),
		updated_at VARCHAR(35)
	)`,

	`CREATE TABLE IF NOT EXISTS rss_feed_collections (
		id VARCHAR(36) NOT NULL PRIMARY KEY,
		workspace_id VARCHAR(36) NOT NULL,
		name VARCHAR(60) NOT NULL,
		sort_position INTEGER NOT NULL DEFAULT 0,
		created_at VARCHAR(35),
		updated_at VARCHAR(35)
	)`,

	`CREATE TABLE IF NOT EXISTS rss_feeds (
		id VARCHAR(36) NOT NULL PRIMARY KEY,
		workspace_id VARCHAR(36) NOT NULL,
		rss_feed_collection_id VARCHAR(36),
		url VARCHAR(2048) NOT NULL,
		url_hash VARCHAR(64) NOT NULL,
		format VARCHAR(16) NOT NULL,
		title VARCHAR(255) NOT NULL,
		custom_title VARCHAR(255),
		site_url VARCHAR(2048),
		icon_url VARCHAR(2048),
		last_fetched_at VARCHAR(35),
		last_succeeded_at VARCHAR(35),
		next_fetch_at VARCHAR(35),
		refresh_requested_at VARCHAR(35),
		consecutive_failures SMALLINT NOT NULL DEFAULT 0,
		last_error VARCHAR(255),
		created_at VARCHAR(35),
		updated_at VARCHAR(35)
	)`,

	`CREATE TABLE IF NOT EXISTS rss_feed_items (
		id VARCHAR(36) NOT NULL PRIMARY KEY,
		rss_feed_id VARCHAR(36) NOT NULL,
		guid_hash VARCHAR(64) NOT NULL,
		title VARCHAR(255) NOT NULL,
		url VARCHAR(2048),
		excerpt TEXT,
		image_url VARCHAR(2048),
		image_checked_at VARCHAR(35),
		author VARCHAR(255),
		published_at VARCHAR(35) NOT NULL,
		created_at VARCHAR(35),
		updated_at VARCHAR(35)
	)`,

	`CREATE TABLE IF NOT EXISTS repurposes (
		id VARCHAR(36) NOT NULL PRIMARY KEY,
		workspace_id VARCHAR(36) NOT NULL,
		user_id VARCHAR(36),
		source_social_account_id VARCHAR(36),
		source_format VARCHAR(255) NOT NULL DEFAULT 'reel',
		publish_mode VARCHAR(255) NOT NULL DEFAULT 'publish',
		destinations TEXT NOT NULL,
		status VARCHAR(255) NOT NULL,
		paused_reason VARCHAR(255),
		activated_at VARCHAR(35),
		last_polled_at VARCHAR(35),
		next_poll_at VARCHAR(35),
		last_error TEXT,
		created_at VARCHAR(35),
		updated_at VARCHAR(35)
	)`,

	`CREATE TABLE IF NOT EXISTS repurpose_items (
		id VARCHAR(36) NOT NULL PRIMARY KEY,
		repurpose_id VARCHAR(36) NOT NULL,
		source_media_id VARCHAR(255) NOT NULL,
		source_permalink TEXT,
		source_created_at VARCHAR(35),
		status VARCHAR(255) NOT NULL,
		reason VARCHAR(255),
		error TEXT,
		created_at VARCHAR(35),
		updated_at VARCHAR(35)
	)`,

	`CREATE TABLE IF NOT EXISTS changelog_entries (
		id VARCHAR(36) NOT NULL PRIMARY KEY,
		slug VARCHAR(255) NOT NULL UNIQUE,
		title VARCHAR(255) NOT NULL,
		tags TEXT,
		body TEXT NOT NULL,
		published_on VARCHAR(10) NOT NULL,
		created_at VARCHAR(35),
		updated_at VARCHAR(35)
	)`,

	`CREATE TABLE IF NOT EXISTS changelog_entry_views (
		id VARCHAR(36) NOT NULL PRIMARY KEY,
		changelog_entry_id VARCHAR(36) NOT NULL,
		user_id VARCHAR(36) NOT NULL,
		reaction VARCHAR(255),
		created_at VARCHAR(35),
		updated_at VARCHAR(35)
	)`,

	`CREATE TABLE IF NOT EXISTS post_note_reactions (
		id VARCHAR(36) NOT NULL PRIMARY KEY,
		post_note_id VARCHAR(36) NOT NULL,
		user_id VARCHAR(36) NOT NULL,
		emoji VARCHAR(64) NOT NULL,
		created_at VARCHAR(35),
		updated_at VARCHAR(35),
		UNIQUE (post_note_id, user_id, emoji)
	)`,

	// The MCP settings page groups access tokens by the OAuth client that
	// created them so a person can disconnect one AI without revoking others.
	`ALTER TABLE api_tokens ADD COLUMN client_id VARCHAR(64)`,

	// OAuth clients and authorization codes let MCP connectors sign in through
	// the browser, the way Laravel Passport did upstream.
	`CREATE TABLE IF NOT EXISTS oauth_clients (
		id VARCHAR(64) NOT NULL PRIMARY KEY,
		secret VARCHAR(64) NOT NULL,
		name VARCHAR(255) NOT NULL,
		redirect_uris TEXT NOT NULL,
		created_at VARCHAR(35)
	)`,

	`CREATE TABLE IF NOT EXISTS oauth_codes (
		code_hash VARCHAR(64) NOT NULL PRIMARY KEY,
		client_id VARCHAR(64) NOT NULL,
		user_id VARCHAR(36) NOT NULL,
		workspace_id VARCHAR(36) NOT NULL,
		redirect_uri TEXT NOT NULL,
		code_challenge VARCHAR(255),
		code_challenge_method VARCHAR(16),
		expires_at VARCHAR(35) NOT NULL,
		used SMALLINT NOT NULL DEFAULT 0,
		created_at VARCHAR(35)
	)`,
}
