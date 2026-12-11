package migrations

import (
	"DynamicAdmin/config"
	"log"
)

func createMenuSettingsTable() {
	query := `
	CREATE TABLE IF NOT EXISTS menu_settings (
		id BIGSERIAL PRIMARY KEY,
		key VARCHAR(255) NOT NULL,
		label VARCHAR(255) NOT NULL,
		type VARCHAR(255) NOT NULL,
		required BOOLEAN NOT NULL DEFAULT TRUE,
		is_translatable BOOLEAN NOT NULL DEFAULT TRUE,
		options JSONB NULL,
		sort_order INTEGER NOT NULL DEFAULT 0,
		relation TEXT NULL,
		status BOOLEAN NOT NULL DEFAULT TRUE,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_menu_settings_key_translatable_status_sort
		ON menu_settings (key, is_translatable, status, sort_order);`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Migration failed (menu_settings): %v", err)
	}
}
