package migrations

import (
	"DynamicAdmin/config"
	"log"
)

func createMenusTable() {
	query := `
	CREATE TABLE IF NOT EXISTS menus (
		id BIGSERIAL PRIMARY KEY,
		type VARCHAR(20) NOT NULL DEFAULT 'category' CHECK (type IN ('category', 'page', 'url', 'section')),
		slug TEXT NULL,
		url TEXT NULL,
		data JSONB NULL,
		test BOOLEAN NOT NULL DEFAULT FALSE,
		show_admin BOOLEAN NOT NULL DEFAULT TRUE,
		sort_order INTEGER NOT NULL DEFAULT 1,
		icon VARCHAR(255) NULL,
		status BOOLEAN NOT NULL DEFAULT TRUE,
		parent_id BIGINT NULL REFERENCES menus (id),
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_menus_type_slug_status_sort_order
		ON menus (type, slug, status, sort_order);

	CREATE INDEX IF NOT EXISTS idx_menus_data_gin
		ON menus USING GIN (data);`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Migration failed (menus): %v", err)
	}
}
