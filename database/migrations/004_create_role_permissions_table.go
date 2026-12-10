package migrations

import (
	"DynamicAdmin/config"
	"log"
)

func createRolePermissionsTable() {
	query := `
	CREATE TABLE IF NOT EXISTS role_permissions (
		id BIGSERIAL PRIMARY KEY,
		role_id BIGINT NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
		permission_id BIGINT NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		UNIQUE (role_id, permission_id)
	);

	CREATE INDEX IF NOT EXISTS idx_role_permissions_role_id
		ON role_permissions (role_id);
	CREATE INDEX IF NOT EXISTS idx_role_permissions_permission_id
		ON role_permissions (permission_id);`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Migration 007 failed (role_permissions): %v", err)
	}
}
