package seeders

import (
	"DynamicAdmin/config"
	"log"
)

func seedLangs() {
	var count int
	if err := config.DB.QueryRow("SELECT COUNT(*) FROM langs").Scan(&count); err != nil {
		log.Fatalf("Failed to count langs: %v", err)
	}
	if count > 0 {
		return
	}

	query := `
	INSERT INTO langs (id, code, name, short_name, is_default, status, locale, flag_icon, sort_order, created_at, updated_at) VALUES
	(1, 'en', 'English', 'EN', FALSE, FALSE, 'en_US', '/public/assets/flags/us.svg', 3, NOW(), NOW()),
	(2, 'uz', 'Uzbek', 'UZ', TRUE, TRUE, 'uz_UZ', '/public/assets/flags/uz.svg', 1, NOW(), NOW()),
	(3, 'ru', 'Russian', 'RU', FALSE, TRUE, 'ru_RU', '/public/assets/flags/ru.svg', 2, NOW(), NOW());`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Failed to seed langs: %v", err)
	}

	if _, err := config.DB.Exec("SELECT setval(pg_get_serial_sequence('langs', 'id'), COALESCE((SELECT MAX(id) FROM langs), 1))"); err != nil {
		log.Fatalf("Failed to reset langs sequence: %v", err)
	}
}
