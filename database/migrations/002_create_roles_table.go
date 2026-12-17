package migrations

import (
	"DynamicAdmin/config"
	"log"
)

func createRolesTable() {
	query := `
	CREATE TABLE IF NOT EXISTS roles (
		id BIGSERIAL PRIMARY KEY,
		name VARCHAR(255) UNIQUE NOT NULL,
		sort_order INTEGER NOT NULL DEFAULT 0,
		status BOOLEAN NOT NULL DEFAULT TRUE,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Migration failed (roles): %v", err)
	}
}
