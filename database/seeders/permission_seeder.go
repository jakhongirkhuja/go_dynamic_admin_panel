package seeders

import (
	"DynamicAdmin/config"
	"log"
)

func seedPermissions() {
	var count int
	if err := config.DB.QueryRow("SELECT COUNT(*) FROM permissions").Scan(&count); err != nil {
		log.Fatalf("Failed to count permissions: %v", err)
	}
	if count > 0 {
		return
	}

	query := `
	INSERT INTO permissions (id, name, key, description) VALUES
	(1, 'Управление пользователями', 'users.manage', 'Просмотр, создание и редактирование пользователей'),
	(2, 'Назначение ролей', 'roles.assign', 'Изменение ролей и прав доступа'),
	(3, 'Создание постов', 'posts.create', 'Добавление новых постов'),
	(4, 'Редактирование постов', 'posts.edit', 'Изменение существующих постов'),
	(5, 'Удаление постов', 'posts.delete', 'Удаление постов из базы');`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Failed to seed permissions: %v", err)
	}

	if _, err := config.DB.Exec("SELECT setval('permissions_id_seq', (SELECT MAX(id) FROM permissions))"); err != nil {
		log.Fatalf("Failed to reset permissions sequence: %v", err)
	}
}
