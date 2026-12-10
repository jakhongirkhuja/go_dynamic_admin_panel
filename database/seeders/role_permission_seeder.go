package seeders

import (
	"DynamicAdmin/config"
	"log"
)

func seedRolePermissions() {
	var count int
	if err := config.DB.QueryRow("SELECT COUNT(*) FROM role_permissions").Scan(&count); err != nil {
		log.Fatalf("Failed to count role_permissions: %v", err)
	}
	if count > 0 {
		return
	}

	query := `
	INSERT INTO role_permissions (role_id, permission_id) VALUES
	-- Admin (role_id = 1) получает все права
	(1, 1),
	(1, 2),
	(1, 3),
	(1, 4),
	(1, 5),
	-- Editor (role_id = 2) получает права на работу с постами
	(2, 3),
	(2, 4);`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Failed to seed role_permissions: %v", err)
	}
}
