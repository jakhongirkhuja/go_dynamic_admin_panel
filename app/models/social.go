package models

import (
	"DynamicAdmin/config"
	"time"
)

type Social struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Icon        string    `json:"icon"`
	URL         string    `json:"url"`
	Description string    `json:"description"`
	Key         string    `json:"key"`
	Status      bool      `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

const socialColumns = `id, name, COALESCE(icon, ''), url, COALESCE(description, ''), COALESCE(key, ''), status, created_at, updated_at`

func scanSocial(row interface{ Scan(...any) error }) (Social, error) {
	var s Social
	err := row.Scan(&s.ID, &s.Name, &s.Icon, &s.URL, &s.Description, &s.Key, &s.Status, &s.CreatedAt, &s.UpdatedAt)
	return s, err
}

// GetAllSocials returns every social link, newest first.
func GetAllSocials() ([]Social, error) {
	rows, err := config.DB.Query(`SELECT ` + socialColumns + ` FROM socials ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []Social{}
	for rows.Next() {
		s, err := scanSocial(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

func GetSocialByID(id int64) (Social, error) {
	return scanSocial(config.DB.QueryRow(`SELECT `+socialColumns+` FROM socials WHERE id = $1`, id))
}

func CreateSocial(s *Social) (int64, error) {
	err := config.DB.QueryRow(`
		INSERT INTO socials (name, icon, url, description, status)
		VALUES ($1, NULLIF($2, ''), $3, NULLIF($4, ''), $5)
		RETURNING id
	`, s.Name, s.Icon, s.URL, s.Description, s.Status).Scan(&s.ID)
	return s.ID, err
}

func UpdateSocial(s *Social) error {
	res, err := config.DB.Exec(`
		UPDATE socials
		SET name = $1, icon = NULLIF($2, ''), url = $3, description = NULLIF($4, ''), status = $5, updated_at = NOW()
		WHERE id = $6
	`, s.Name, s.Icon, s.URL, s.Description, s.Status, s.ID)
	if err != nil {
		return err
	}
	return mustAffect(res)
}

func UpdateSocialStatus(id int64, status bool) error {
	res, err := config.DB.Exec(`UPDATE socials SET status = $1, updated_at = NOW() WHERE id = $2`, status, id)
	if err != nil {
		return err
	}
	return mustAffect(res)
}

func DeleteSocial(id int64) error {
	res, err := config.DB.Exec(`DELETE FROM socials WHERE id = $1`, id)
	if err != nil {
		return err
	}
	return mustAffect(res)
}
