package migrations

import (
	"DynamicAdmin/config"
	"log"
)

func createPageSectionsTable() {
	query := `
	CREATE TABLE IF NOT EXISTS page_section_groups (
		id BIGSERIAL PRIMARY KEY,
		menu_id BIGINT NOT NULL REFERENCES menus (id) ON DELETE CASCADE,
		parent_group_id BIGINT NULL REFERENCES page_section_groups (id) ON DELETE CASCADE,
		name TEXT NOT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE UNIQUE INDEX IF NOT EXISTS idx_page_section_groups_unique_name
		ON page_section_groups (menu_id, COALESCE(parent_group_id, 0), LOWER(name));

	CREATE TABLE IF NOT EXISTS page_sections (
		id BIGSERIAL PRIMARY KEY,
		menu_id BIGINT NOT NULL REFERENCES menus (id) ON DELETE CASCADE,
		parent_id BIGINT NULL REFERENCES page_sections (id) ON DELETE CASCADE,
		group_id BIGINT NULL REFERENCES page_section_groups (id) ON DELETE CASCADE,
		slug TEXT NULL,
		sort_order INTEGER NOT NULL DEFAULT 1,
		status BOOLEAN NOT NULL DEFAULT TRUE,
		data JSONB NULL,
		publish_at TIMESTAMPTZ NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_page_sections_menu_status_sort
		ON page_sections (menu_id, status, sort_order);

	CREATE INDEX IF NOT EXISTS idx_page_sections_parent_group
		ON page_sections (parent_id, group_id);

	CREATE INDEX IF NOT EXISTS idx_page_sections_data_gin
		ON page_sections USING GIN (data);`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Migration failed (page_sections): %v", err)
	}
}
