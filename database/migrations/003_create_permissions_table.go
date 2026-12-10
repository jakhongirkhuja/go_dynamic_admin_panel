package migrations

import (
	"DynamicAdmin/config"
	"log"
)

func createPermissionsTable() {
	query := `
	CREATE TABLE IF NOT EXISTS permissions (
		id BIGSERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		key VARCHAR(255) UNIQUE NOT NULL,
		description TEXT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_permissions_key
		ON permissions (key);`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Migration 006 failed (permissions): %v", err)
	}
}
