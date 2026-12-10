package seeders

import "log"

func Run() {
	seedRoles()
	seedPermissions()
	seedRolePermissions()
	seedUsers()
	seedPosts()
	seedPostImages()

	log.Println("All seeders completed successfully!")
}
