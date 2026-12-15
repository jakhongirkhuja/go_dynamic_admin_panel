package migrations

import (
	"DynamicAdmin/config"
	"log"
)

func Refresh() {
	query := `
	DROP TABLE IF EXISTS 
		socials,
		page_section_images,
		page_section_settings,
		page_sections,
		settings,
		langs,
		menu_settings,
		menu_images,
		menus,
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
	createMenusTable()
	createMenuImagesTable()
	createMenuSettingsTable()
	createLangsTable()
	createSettingsTable()
	createPageSectionsTable()
	createPageSectionSettingsTable()
	createPageSectionImagesTable()
	createSocialsTable()
	log.Println("All migrations completed successfully!")
}
