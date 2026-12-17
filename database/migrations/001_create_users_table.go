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
		username VARCHAR(100) UNIQUE NOT NULL,
		email VARCHAR(255) NULL,
		password VARCHAR(255) NOT NULL, -- bcrypt hash
		status BOOLEAN NOT NULL DEFAULT TRUE,
		role_id BIGINT NULL REFERENCES roles (id),
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_users_role_id
		ON users (role_id);`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Migration failed (users): %v", err)
	}
}
