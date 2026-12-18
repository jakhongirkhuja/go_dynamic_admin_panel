package models

import (
	"DynamicAdmin/config"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"time"
)

// AdminSessionTTL is how long a login lives; it is extended while the user keeps working.
const AdminSessionTTL = 2 * time.Hour

// SessionUser is the user behind a valid session.
type SessionUser struct {
	User
	RoleActive bool
	ExpiresAt  time.Time
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// LoginUser finds an account by username for signing in: the password hash and whether the role is active.
func LoginUser(username string) (u SessionUser, hash string, err error) {
	err = config.DB.QueryRow(`
		SELECT u.id, u.name, u.username, u.status, COALESCE(u.role_id, 0), COALESCE(r.name, ''), u.password, COALESCE(r.status, FALSE)
		FROM users u LEFT JOIN roles r ON r.id = u.role_id
		WHERE LOWER(u.username) = LOWER($1)`, username).
		Scan(&u.ID, &u.Name, &u.Username, &u.Status, &u.RoleID, &u.RoleName, &hash, &u.RoleActive)
	return
}

// CreateAdminSession stores a new login and returns the secret token for the cookie.
func CreateAdminSession(userID int64, ip string) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	config.DB.Exec(`DELETE FROM admin_sessions WHERE expires_at < NOW()`)
	_, err := config.DB.Exec(`INSERT INTO admin_sessions (token_hash, user_id, ip, expires_at) VALUES ($1, $2, $3, $4)`,
		hashToken(token), userID, ip, time.Now().Add(AdminSessionTTL))
	return token, err
}

// GetSessionUser returns the user of a live session. The session is extended when less than half is left.
func GetSessionUser(token string) (SessionUser, error) {
	var u SessionUser
	h := hashToken(token)
	err := config.DB.QueryRow(`
		SELECT u.id, u.name, u.username, u.status, COALESCE(u.role_id, 0), COALESCE(r.name, ''), COALESCE(r.status, FALSE), s.expires_at
		FROM admin_sessions s
		JOIN users u ON u.id = s.user_id
		LEFT JOIN roles r ON r.id = u.role_id
		WHERE s.token_hash = $1 AND s.expires_at > NOW()`, h).
		Scan(&u.ID, &u.Name, &u.Username, &u.Status, &u.RoleID, &u.RoleName, &u.RoleActive, &u.ExpiresAt)
	if err != nil {
		return u, err
	}
	if time.Until(u.ExpiresAt) < AdminSessionTTL/2 {
		config.DB.Exec(`UPDATE admin_sessions SET expires_at = $2 WHERE token_hash = $1`, h, time.Now().Add(AdminSessionTTL))
	}
	return u, nil
}

// DeleteAdminSession ends one login.
func DeleteAdminSession(token string) {
	config.DB.Exec(`DELETE FROM admin_sessions WHERE token_hash = $1`, hashToken(token))
}

// IsAdmin tells whether the user is an administrator: an active role named "admin" has every right everywhere.
func (u SessionUser) IsAdmin() bool {
	return u.Status && u.RoleActive && u.RoleName == "admin"
}
