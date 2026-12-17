package seeders

import (
	"DynamicAdmin/config"
	"log"
	"os"

	"golang.org/x/crypto/bcrypt"
)

// seedUsers creates the first users. Their password comes from SEED_USER_PASSWORD (.env), never from the code.
func seedUsers() {
	var count int
	if err := config.DB.QueryRow("SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		log.Fatalf("Failed to count users: %v", err)
	}
	if count > 0 {
		return
	}

	password := os.Getenv("SEED_USER_PASSWORD")
	if len(password) < 8 {
		log.Println("Users were not seeded: set SEED_USER_PASSWORD (at least 8 characters) in .env")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("Failed to hash the seed password: %v", err)
	}

	users := []struct {
		name, username, role string
		status               bool
	}{
		{"Admin", "admin", "admin", true},
		{"Moderator", "moderator", "moderator", true},
		{"Editor", "editor", "moderator", false},
	}
	for _, u := range users {
		_, err := config.DB.Exec(`
			INSERT INTO users (name, username, password, status, role_id)
			VALUES ($1, $2, $3, $4, (SELECT id FROM roles WHERE name = $5))
		`, u.name, u.username, string(hash), u.status, u.role)
		if err != nil {
			log.Fatalf("Failed to seed users: %v", err)
		}
	}
}
