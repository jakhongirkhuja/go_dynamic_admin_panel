package models

import (
	"DynamicAdmin/config"
	"database/sql"
	"errors"
)

type Role struct {
	ID     int64
	Name   string
	Status bool
}

// ErrRoleHasUsers is returned when a role that users still have is deleted.
var ErrRoleHasUsers = errors.New("role has users")

func GetAllRoles() ([]Role, error) {
	rows, err := config.DB.Query(`SELECT id, name, status FROM roles ORDER BY sort_order, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	roles := []Role{}
	for rows.Next() {
		var r Role
		if err := rows.Scan(&r.ID, &r.Name, &r.Status); err != nil {
			return nil, err
		}
		roles = append(roles, r)
	}
	return roles, rows.Err()
}

func GetRoleByID(id int64) (Role, error) {
	var r Role
	err := config.DB.QueryRow(`SELECT id, name, status FROM roles WHERE id = $1`, id).Scan(&r.ID, &r.Name, &r.Status)
	return r, err
}

func RoleNameExists(name string, exceptID int64) (bool, error) {
	var exists bool
	err := config.DB.QueryRow(`SELECT EXISTS (SELECT 1 FROM roles WHERE name = $1 AND id != $2)`, name, exceptID).Scan(&exists)
	return exists, err
}

// Permission is what a role may do in one menu.
type Permission struct {
	Read, Create, Update, Delete bool
}

func (p Permission) Any() bool { return p.Read || p.Create || p.Update || p.Delete }

// GetRolePermissions returns the role's permissions by menu id.
func GetRolePermissions(roleID int64) (map[int64]Permission, error) {
	rows, err := config.DB.Query(`
		SELECT menu_id, can_read, can_create, can_update, can_delete
		FROM role_menu_permissions WHERE role_id = $1`, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	perms := map[int64]Permission{}
	for rows.Next() {
		var id int64
		var p Permission
		if err := rows.Scan(&id, &p.Read, &p.Create, &p.Update, &p.Delete); err != nil {
			return nil, err
		}
		perms[id] = p
	}
	return perms, rows.Err()
}

// SaveRole creates (ID == 0) or renames a role and replaces its permissions.
func SaveRole(r *Role, perms map[int64]Permission) error {
	tx, err := config.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if r.ID == 0 {
		err = tx.QueryRow(`
			INSERT INTO roles (name, sort_order)
			VALUES ($1, (SELECT COALESCE(MAX(sort_order), 0) + 1 FROM roles))
			RETURNING id
		`, r.Name).Scan(&r.ID)
		if err != nil {
			r.ID = 0
			return err
		}
	} else {
		res, err := tx.Exec(`UPDATE roles SET name = $1, updated_at = NOW() WHERE id = $2`, r.Name, r.ID)
		if err != nil {
			return err
		}
		if err := mustAffect(res); err != nil {
			return err
		}
	}

	if _, err := tx.Exec(`DELETE FROM role_menu_permissions WHERE role_id = $1`, r.ID); err != nil {
		return err
	}
	for menuID, p := range perms {
		if !p.Any() {
			continue
		}
		_, err := tx.Exec(`
			INSERT INTO role_menu_permissions (role_id, menu_id, can_read, can_create, can_update, can_delete)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, r.ID, menuID, p.Read, p.Create, p.Update, p.Delete)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func UpdateRoleStatus(id int64, status bool) error {
	res, err := config.DB.Exec(`UPDATE roles SET status = $1, updated_at = NOW() WHERE id = $2`, status, id)
	if err != nil {
		return err
	}
	return mustAffect(res)
}

func DeleteRole(id int64) error {
	var used bool
	if err := config.DB.QueryRow(`SELECT EXISTS (SELECT 1 FROM users WHERE role_id = $1)`, id).Scan(&used); err != nil {
		return err
	}
	if used {
		return ErrRoleHasUsers
	}
	res, err := config.DB.Exec(`DELETE FROM roles WHERE id = $1`, id)
	if err != nil {
		return err
	}
	return mustAffect(res)
}

// grantAdminMenuTx gives the "admin" role full access to a menu (used when a menu is created).
func grantAdminMenuTx(tx *sql.Tx, menuID int64) error {
	_, err := tx.Exec(`
		INSERT INTO role_menu_permissions (role_id, menu_id, can_read, can_create, can_update, can_delete)
		SELECT id, $1, TRUE, TRUE, TRUE, TRUE FROM roles WHERE name = 'admin'
		ON CONFLICT DO NOTHING
	`, menuID)
	return err
}
