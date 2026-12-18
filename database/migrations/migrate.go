package migrations

import (
	"DynamicAdmin/config"
	"log"
)

func Refresh() {
	query := `
	DROP TABLE IF EXISTS 
		content_images,
		content_settings,
		contents,
		socials,
		page_section_images,
		page_section_settings,
		page_sections,
		page_section_groups,
		admin_sessions,
		form_images,
		forms,
		setting_images,
		settings,
		langs,
		menu_settings,
		menu_images,
		menus,
		post_images,
		posts,
		role_menu_permissions,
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
	createRolesTable()
	createUsersTable()
	createAdminSessionsTable()
	createPostTable()
	createPostImagesTable()
	createMenusTable()
	createRoleMenuPermissionsTable()
	createMenuImagesTable()
	createMenuSettingsTable()
	createLangsTable()
	createSettingsTable()
	createSettingImagesTable()
	createFormsTable()
	createFormImagesTable()
	createPageSectionsTable()
	createPageSectionSettingsTable()
	createPageSectionImagesTable()
	createSocialsTable()
	createContentsTable()
	createContentSettingsTable()
	createContentImagesTable()
	log.Println("All migrations completed successfully!")
}
