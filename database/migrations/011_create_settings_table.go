package migrations

import (
	"DynamicAdmin/config"
	"log"
)

func createSettingsTable() {
	query := `
	CREATE TABLE IF NOT EXISTS settings (
		id BIGSERIAL PRIMARY KEY,
		title JSONB NOT NULL,
		meta_description JSONB NULL,
		meta_keywords JSONB NULL,
		week_short JSONB NULL,
		week_long JSONB NULL,
		month_long JSONB NULL,
		month_short JSONB NULL,
		default_lang VARCHAR(255) NULL,
		email VARCHAR(255) NULL,
		status BOOLEAN NOT NULL DEFAULT FALSE,
		main_page_id BIGINT NULL CHECK (main_page_id >= 0),
		admin_ips VARCHAR(255) NULL,
		search_ids JSONB NULL,
		sorting_ids JSONB NULL,
		bot_token TEXT NULL,
		chat_id TEXT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_settings_status_default_lang
		ON settings (status, default_lang);`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Migration failed (settings): %v", err)
	}
}
