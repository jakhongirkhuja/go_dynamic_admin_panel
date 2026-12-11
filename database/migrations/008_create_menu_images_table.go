package migrations

import (
	"DynamicAdmin/config"
	"log"
)

func createMenuImagesTable() {
	query := `
	CREATE TABLE IF NOT EXISTS menu_images (
		id BIGSERIAL PRIMARY KEY,
		menu_id BIGINT NOT NULL REFERENCES menus (id),
		image TEXT NULL,
		compressed TEXT NULL,
		type VARCHAR(255) NULL,
		size BIGINT NULL,
		main BOOLEAN NOT NULL DEFAULT FALSE,
		status BOOLEAN NOT NULL DEFAULT TRUE,
		sort_order BIGINT NULL CHECK (sort_order >= 0),
		poster TEXT NULL,
		converted TEXT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_menu_images_menu_id
		ON menu_images (menu_id);

	CREATE INDEX IF NOT EXISTS idx_menu_images_status
		ON menu_images (status);

	CREATE INDEX IF NOT EXISTS idx_menu_images_main
		ON menu_images (main);`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Migration failed (menu_images): %v", err)
	}
}
