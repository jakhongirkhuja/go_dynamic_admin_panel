package migrations

import (
	"DynamicAdmin/config"
	"log"
)

func createPageSectionSettingsTable() {
	query := `
	CREATE TABLE IF NOT EXISTS page_section_settings (
		id BIGSERIAL PRIMARY KEY,
		menu_id BIGINT NOT NULL REFERENCES menus (id) ON DELETE CASCADE,
		group_id BIGINT NULL REFERENCES page_section_groups (id) ON DELETE CASCADE,
		key VARCHAR(255) NOT NULL,
		label VARCHAR(255) NOT NULL,
		type VARCHAR(255) NOT NULL,
		required BOOLEAN NOT NULL DEFAULT TRUE,
		is_translatable BOOLEAN NOT NULL DEFAULT TRUE,
		options JSONB NULL,
		relation TEXT NULL,             -- relation fields: menu slug or content category
		relation_table_name TEXT NULL,  -- relation fields: "menu" or "content"
		selection_type TEXT NULL,       -- relation fields: "single" or "multiple"
		sort_order INTEGER NOT NULL DEFAULT 0,
		status BOOLEAN NOT NULL DEFAULT TRUE,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_page_section_settings_menu_sort
		ON page_section_settings (menu_id, group_id, status, sort_order);`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Migration failed (page_section_settings): %v", err)
	}
}
