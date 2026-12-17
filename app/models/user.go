package models

import "DynamicAdmin/config"

// User is an admin panel account. The password hash is never loaded into it.
type User struct {
	ID       int64
	Name     string
	Username string
	Status   bool
	RoleID   int64
	RoleName string
}

const userSelect = `
	SELECT u.id, u.name, u.username, u.status, COALESCE(u.role_id, 0), COALESCE(r.name, '')
	FROM users u LEFT JOIN roles r ON r.id = u.role_id`

func scanUser(row interface{ Scan(...any) error }) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Name, &u.Username, &u.Status, &u.RoleID, &u.RoleName)
	return u, err
}

func GetAllUsers() ([]User, error) {
	rows, err := config.DB.Query(userSelect + ` ORDER BY u.id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []User{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func GetUserByID(id int64) (User, error) {
	return scanUser(config.DB.QueryRow(userSelect+` WHERE u.id = $1`, id))
}

// UsernameExists reports whether another user already has the username.
func UsernameExists(username string, exceptID int64) (bool, error) {
	var exists bool
	err := config.DB.QueryRow(`SELECT EXISTS (SELECT 1 FROM users WHERE username = $1 AND id != $2)`, username, exceptID).Scan(&exists)
	return exists, err
}

func CreateUser(u *User, passwordHash string) error {
	return config.DB.QueryRow(`
		INSERT INTO users (name, username, password, status, role_id)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`, u.Name, u.Username, passwordHash, u.Status, u.RoleID).Scan(&u.ID)
}

// UpdateUser keeps the current password when passwordHash is empty.
func UpdateUser(u *User, passwordHash string) error {
	res, err := config.DB.Exec(`
		UPDATE users
		SET name = $1, username = $2, password = COALESCE(NULLIF($3, ''), password),
			status = $4, role_id = $5, updated_at = NOW()
		WHERE id = $6
	`, u.Name, u.Username, passwordHash, u.Status, u.RoleID, u.ID)
	if err != nil {
		return err
	}
	return mustAffect(res)
}

func UpdateUserStatus(id int64, status bool) error {
	res, err := config.DB.Exec(`UPDATE users SET status = $1, updated_at = NOW() WHERE id = $2`, status, id)
	if err != nil {
		return err
	}
	return mustAffect(res)
}

func DeleteUser(id int64) error {
	res, err := config.DB.Exec(`DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return err
	}
	return mustAffect(res)
}
