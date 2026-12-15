package seeders

import (
	"DynamicAdmin/config"
	"log"
)

func seedMenuSettings() {
	var count int
	if err := config.DB.QueryRow("SELECT COUNT(*) FROM menu_settings").Scan(&count); err != nil {
		log.Fatalf("Failed to count menu_settings: %v", err)
	}
	if count > 0 {
		return
	}

	query := `
	INSERT INTO menu_settings (
		"key", label, type, required, is_translatable, options, sort_order, relation, status, created_at, updated_at
	) VALUES
		($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW(), NOW()),
		($10, $11, $12, $13, $14, $15, $16, $17, $18, NOW(), NOW());`

	_, err := config.DB.Exec(
		query,
		"title", "Title", "text", true, true, nil, 1, nil, true,
		"description", "Description", "text", true, true, nil, 1, nil, true,
	)
	if err != nil {
		log.Fatalf("Failed to seed menu_settings: %v", err)
	}

	if _, err := config.DB.Exec(
		"SELECT setval(pg_get_serial_sequence('menu_settings', 'id'), COALESCE((SELECT MAX(id) FROM menu_settings), 1))",
	); err != nil {
		log.Fatalf("Failed to reset menu_settings sequence: %v", err)
	}
}
