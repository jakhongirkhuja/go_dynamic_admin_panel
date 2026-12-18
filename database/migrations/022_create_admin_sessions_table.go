package migrations

import (
	"DynamicAdmin/config"
	"log"
)

// admin_sessions are the logins of the admin panel. Only the SHA-256 of the cookie token is stored,
// so a leaked table cannot be used to sign in. Sessions go away with their user.
func createAdminSessionsTable() {
	query := `
	CREATE TABLE IF NOT EXISTS admin_sessions (
		token_hash CHAR(64) PRIMARY KEY,
		user_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
		ip VARCHAR(64) NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		expires_at TIMESTAMPTZ NOT NULL
	);

	CREATE INDEX IF NOT EXISTS idx_admin_sessions_user_id ON admin_sessions (user_id);
	CREATE INDEX IF NOT EXISTS idx_admin_sessions_expires_at ON admin_sessions (expires_at);`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Migration failed (admin_sessions): %v", err)
	}
}
