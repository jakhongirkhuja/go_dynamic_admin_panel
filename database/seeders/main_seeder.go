package seeders

import "log"

func Run() {
	seedRoles()
	seedPermissions()
	seedRolePermissions()
	seedUsers()
	seedPosts()
	seedPostImages()
	seedLangs()
	seedMenuSettings()
	log.Println("All seeders completed successfully!")
}
