package migrations

import (
	"DynamicAdmin/config"
	"log"
)

func createContentsTable() {
	query := `
	CREATE TABLE IF NOT EXISTS contents (
		id BIGSERIAL PRIMARY KEY,
		category VARCHAR(255) NOT NULL,       -- word from the URL: list, country, ...
		sort_order INTEGER NOT NULL DEFAULT 1,
		status BOOLEAN NOT NULL DEFAULT TRUE,
		show_admin BOOLEAN NOT NULL DEFAULT TRUE,
		data JSONB NOT NULL DEFAULT '{}'::jsonb, -- {"translation": {"uz": {...}}, "<common key>": "..."}
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_contents_category
		ON contents (category, status);
	CREATE INDEX IF NOT EXISTS idx_contents_data
		ON contents USING GIN (data);`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Migration failed (contents): %v", err)
	}
}
