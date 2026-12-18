package migrations

import (
	"DynamicAdmin/config"
	"log"
)

// form_images are the files attached to a form; they go away with the form.
func createFormImagesTable() {
	query := `
	CREATE TABLE IF NOT EXISTS form_images (
		id BIGSERIAL PRIMARY KEY,
		form_id BIGINT NULL REFERENCES forms (id) ON DELETE CASCADE,
		type VARCHAR(255) NULL,
		size BIGINT NULL,
		image TEXT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_form_images_form_id
		ON form_images (form_id);`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Migration failed (form_images): %v", err)
	}
}
