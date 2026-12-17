package seeders

import (
	"DynamicAdmin/config"
	"log"
)

// seedRoles creates the two roles of the Laravel seeder; "admin" is the administrator.
func seedRoles() {
	var count int
	if err := config.DB.QueryRow("SELECT COUNT(*) FROM roles").Scan(&count); err != nil {
		log.Fatalf("Failed to count roles: %v", err)
	}
	if count > 0 {
		return
	}

	if _, err := config.DB.Exec(`INSERT INTO roles (name, sort_order) VALUES ('admin', 1), ('moderator', 2)`); err != nil {
		log.Fatalf("Failed to seed roles: %v", err)
	}
}
