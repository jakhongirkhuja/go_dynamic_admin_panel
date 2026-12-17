package migrations

import (
	"DynamicAdmin/config"
	"log"
)

// One row per role and menu: which of read / create / update / delete the role may do there.
func createRoleMenuPermissionsTable() {
	query := `
	CREATE TABLE IF NOT EXISTS role_menu_permissions (
		role_id BIGINT NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
		menu_id BIGINT NOT NULL REFERENCES menus (id) ON DELETE CASCADE,
		can_read BOOLEAN NOT NULL DEFAULT FALSE,
		can_create BOOLEAN NOT NULL DEFAULT FALSE,
		can_update BOOLEAN NOT NULL DEFAULT FALSE,
		can_delete BOOLEAN NOT NULL DEFAULT FALSE,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		PRIMARY KEY (role_id, menu_id)
	);`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Migration failed (role_menu_permissions): %v", err)
	}
}
