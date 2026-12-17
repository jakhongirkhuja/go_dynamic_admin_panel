package seeders

import (
	"DynamicAdmin/config"
	"log"
)

// seedAdminPermissions gives the "admin" role full access to every menu that already exists.
// New menus are granted to it when they are created.
func seedAdminPermissions() {
	_, err := config.DB.Exec(`
		INSERT INTO role_menu_permissions (role_id, menu_id, can_read, can_create, can_update, can_delete)
		SELECT r.id, m.id, TRUE, TRUE, TRUE, TRUE FROM roles r CROSS JOIN menus m WHERE r.name = 'admin'
		ON CONFLICT DO NOTHING`)
	if err != nil {
		log.Fatalf("Failed to seed admin permissions: %v", err)
	}
}
