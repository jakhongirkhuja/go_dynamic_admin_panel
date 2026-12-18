package migrations

import (
	"DynamicAdmin/config"
	"log"
)

// forms holds the forms sent from the site (contact form, applications, participation).
func createFormsTable() {
	query := `
	CREATE TABLE IF NOT EXISTS forms (
		id BIGSERIAL PRIMARY KEY,
		data JSONB NOT NULL,
		type TEXT NULL DEFAULT 'form',
		user_id BIGINT NULL, -- who opened it first; NULL = not read yet
		chat_id TEXT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_forms_type
		ON forms (type);`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Migration failed (forms): %v", err)
	}
}
