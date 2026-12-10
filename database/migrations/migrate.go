package migrations

import (
	"DynamicAdmin/config"
	"log"
)

func Refresh() {
	query := `
	DROP TABLE IF EXISTS 
		post_images,
		posts,
		role_permissions,
		permissions,
		users,
		roles
	CASCADE;`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Failed to drop tables during Refresh: %v", err)
	}

	log.Println("All tables dropped successfully!")
}
func Run() {
	createUsersTable()
	createRolesTable()
	createPermissionsTable()
	createRolePermissionsTable()
	createPostTable()
	createPostImagesTable()

	log.Println("All migrations completed successfully!")
}
