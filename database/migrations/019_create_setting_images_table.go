package migrations

import (
	"DynamicAdmin/config"
	"log"
)

func createSettingImagesTable() {
	query := `
	CREATE TABLE IF NOT EXISTS setting_images (
		id BIGSERIAL PRIMARY KEY,
		setting_id BIGINT NOT NULL REFERENCES settings (id),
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

	CREATE INDEX IF NOT EXISTS idx_setting_images_setting_id
		ON setting_images (setting_id);

	CREATE INDEX IF NOT EXISTS idx_setting_images_main
		ON setting_images (main);`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Migration failed (setting_images): %v", err)
	}
}
