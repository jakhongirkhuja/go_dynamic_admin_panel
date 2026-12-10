package seeders

import (
	"DynamicAdmin/config"
	"log"
)

func seedRoles() {
	var count int
	if err := config.DB.QueryRow("SELECT COUNT(*) FROM roles").Scan(&count); err != nil {
		log.Fatalf("Failed to count roles: %v", err)
	}
	if count > 0 {
		return
	}

	query := `
	INSERT INTO roles (id, name, slug, description) VALUES
	(1, 'Administrator', 'admin', 'Полный доступ ко всем разделам системы'),
	(2, 'Editor', 'editor', 'Создание и редактирование публикаций'),
	(3, 'User', 'user', 'Обычный зарегистрированный пользователь');`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Failed to seed roles: %v", err)
	}

	if _, err := config.DB.Exec("SELECT setval('roles_id_seq', (SELECT MAX(id) FROM roles))"); err != nil {
		log.Fatalf("Failed to reset roles sequence: %v", err)
	}
}
