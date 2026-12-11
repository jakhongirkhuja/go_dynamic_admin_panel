package migrations

import (
	"DynamicAdmin/config"
	"log"
)

func createLangsTable() {
	query := `
	CREATE TABLE IF NOT EXISTS langs (
		id BIGSERIAL PRIMARY KEY,
		code VARCHAR(10) UNIQUE NOT NULL,
		name VARCHAR(50) NOT NULL,
		is_default BOOLEAN NOT NULL DEFAULT FALSE,
		status BOOLEAN NOT NULL DEFAULT TRUE,
		locale VARCHAR(10) NULL,
		flag_icon VARCHAR(255) NULL,
		short_name VARCHAR(255) NULL,
		sort_order BIGINT NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	ALTER TABLE langs
		ADD COLUMN IF NOT EXISTS short_name VARCHAR(255) NULL;

	CREATE INDEX IF NOT EXISTS idx_langs_status_sort_order
		ON langs (status, sort_order);`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Migration failed (langs): %v", err)
	}
}
