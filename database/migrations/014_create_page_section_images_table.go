package migrations

import (
	"DynamicAdmin/config"
	"log"
)

func createPageSectionImagesTable() {
	query := `
	CREATE TABLE IF NOT EXISTS page_section_images (
		id BIGSERIAL PRIMARY KEY,
		page_section_id BIGINT NOT NULL REFERENCES page_sections (id) ON DELETE CASCADE,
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

	CREATE INDEX IF NOT EXISTS idx_page_section_images_section_main
		ON page_section_images (page_section_id, main, status);`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Migration failed (page_section_images): %v", err)
	}
}
