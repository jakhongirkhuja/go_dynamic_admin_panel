package migrations

import (
	"DynamicAdmin/config"
	"log"
)

func createContentSettingsTable() {
	query := `
	CREATE TABLE IF NOT EXISTS content_settings (
		id BIGSERIAL PRIMARY KEY,
		category VARCHAR(255) NOT NULL,
		key VARCHAR(255) NOT NULL,
		label VARCHAR(255) NOT NULL,
		type VARCHAR(255) NOT NULL,
		required BOOLEAN NOT NULL DEFAULT TRUE,
		is_translatable BOOLEAN NOT NULL DEFAULT TRUE,
		options JSONB NULL,
		sort_order INTEGER NOT NULL DEFAULT 0,
		status BOOLEAN NOT NULL DEFAULT TRUE,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_content_settings_category
		ON content_settings (category, sort_order);`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Migration failed (content_settings): %v", err)
	}
}
