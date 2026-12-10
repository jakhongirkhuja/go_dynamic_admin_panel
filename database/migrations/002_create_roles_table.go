package migrations

import (
	"DynamicAdmin/config"
	"log"
)

func createRolesTable() {
	query := `
	CREATE TABLE IF NOT EXISTS roles (
		id BIGSERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		slug VARCHAR(255) UNIQUE NOT NULL,
		description TEXT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Migration 004 failed (roles): %v", err)
	}
}
