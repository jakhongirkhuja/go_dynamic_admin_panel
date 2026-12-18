package seeders

import "log"

func Run() {
	seedRoles()
	seedUsers()
	seedPosts()
	seedPostImages()
	seedLangs()
	seedSettings()
	seedMenuSettings()
	seedContentSettings()
	seedCountries()
	seedAdminPermissions()
	log.Println("All seeders completed successfully!")
}
