package migrations

import (
	"DynamicAdmin/config"
	"log"
)

func createSocialsTable() {
	query := `
	CREATE TABLE IF NOT EXISTS socials (
		id BIGSERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		icon VARCHAR(255) NULL,
		url VARCHAR(255) NOT NULL,
		description TEXT NULL,
		key VARCHAR(255) NULL,
		status BOOLEAN NOT NULL DEFAULT TRUE,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_socials_status
		ON socials (status);`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Migration failed (socials): %v", err)
	}
}
