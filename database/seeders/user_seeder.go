package seeders

import (
	"DynamicAdmin/config"
	"log"
)

func seedUsers() {
	var count int
	if err := config.DB.QueryRow("SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		log.Fatalf("Failed to count users: %v", err)
	}
	if count > 0 {
		return
	}

	query := `
	INSERT INTO users (id, name, email, password, role_id) VALUES
	(1, 'Super Admin', 'admin@example.com', 'secret123', 1),
	(2, 'Content Editor', 'editor@example.com', 'secret123', 2),
	(3, 'Regular User', 'user@example.com', 'secret123', 3);`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Failed to seed users: %v", err)
	}

	if _, err := config.DB.Exec("SELECT setval('users_id_seq', (SELECT MAX(id) FROM users))"); err != nil {
		log.Fatalf("Failed to reset users sequence: %v", err)
	}
}
