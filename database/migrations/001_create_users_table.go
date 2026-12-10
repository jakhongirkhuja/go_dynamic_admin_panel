package migrations

import (
	"DynamicAdmin/config"
	"log"
)

func createUsersTable() {
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id BIGSERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		email VARCHAR(255) UNIQUE NOT NULL,
		email_verified_at TIMESTAMPTZ NULL,
		password VARCHAR(255) NOT NULL,
		remember_token VARCHAR(100) NULL,
		role_id BIGINT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_users_role_id
		ON users (role_id);`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Migration 005 failed (users): %v", err)
	}
}
