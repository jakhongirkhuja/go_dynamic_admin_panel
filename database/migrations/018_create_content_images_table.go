package migrations

import (
	"DynamicAdmin/config"
	"log"
)

func createContentImagesTable() {
	query := `
	CREATE TABLE IF NOT EXISTS content_images (
		id BIGSERIAL PRIMARY KEY,
		content_id BIGINT NOT NULL REFERENCES contents (id) ON DELETE CASCADE,
		image TEXT NULL,
		compressed TEXT NULL,
		type VARCHAR(255) NULL,
		size BIGINT NULL,
		main BOOLEAN NOT NULL DEFAULT FALSE,
		status BOOLEAN NOT NULL DEFAULT TRUE,
		sort_order BIGINT NULL,
		poster TEXT NULL,
		converted TEXT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_content_images_content_id
		ON content_images (content_id);`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Migration failed (content_images): %v", err)
	}
}
