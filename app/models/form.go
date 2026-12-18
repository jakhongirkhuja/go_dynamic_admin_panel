package models

import (
	"DynamicAdmin/config"
	"encoding/json"
	"time"
)

type Form struct {
	ID        int64
	Type      string
	Data      map[string]any
	Read      bool
	CreatedAt time.Time
}

var tashkent = time.FixedZone("Asia/Tashkent", 5*60*60)

func (s Form) Date() string {
	return s.CreatedAt.In(tashkent).Format("2006-01-02 15:04")
}

func (s Form) Name() string {
	if name, ok := s.Data["name"].(string); ok && name != "" {
		return name
	}
	return "no name"
}

func GetForms(kind string) ([]Form, error) {
	query := `SELECT id, COALESCE(type, ''), data::text, user_id IS NOT NULL, created_at FROM forms`
	args := []any{}
	switch kind {
	case "form", "application", "participation":
		query += ` WHERE type = $1`
		args = append(args, kind)
	}
	rows, err := config.DB.Query(query+` ORDER BY created_at DESC, id DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []Form{}
	for rows.Next() {
		s, err := scanForm(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

func GetFormByID(id int64) (Form, error) {
	return scanForm(config.DB.QueryRow(
		`SELECT id, COALESCE(type, ''), data::text, user_id IS NOT NULL, created_at FROM forms WHERE id = $1`, id))
}

func scanForm(row interface{ Scan(...any) error }) (Form, error) {
	var s Form
	var raw string
	if err := row.Scan(&s.ID, &s.Type, &raw, &s.Read, &s.CreatedAt); err != nil {
		return s, err
	}
	_ = json.Unmarshal([]byte(raw), &s.Data)
	return s, nil
}

func CreateForm(kind string, data map[string]any) (int64, error) {
	raw, _ := json.Marshal(data)
	var id int64
	err := config.DB.QueryRow(`INSERT INTO forms (data, type) VALUES ($1::jsonb, $2) RETURNING id`, string(raw), kind).Scan(&id)
	return id, err
}

func MarkFormRead(id, userID int64) error {
	_, err := config.DB.Exec(`UPDATE forms SET user_id = COALESCE(user_id, $1) WHERE id = $2`, userID, id)
	return err
}

func DeleteForm(id int64) ([]string, error) {
	tx, err := config.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	rows, err := tx.Query(`SELECT COALESCE(image, '') FROM form_images WHERE form_id = $1`, id)
	if err != nil {
		return nil, err
	}
	files := []string{}
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			rows.Close()
			return nil, err
		}
		files = append(files, p)
	}
	rows.Close()

	res, err := tx.Exec(`DELETE FROM forms WHERE id = $1`, id)
	if err != nil {
		return nil, err
	}
	if err := mustAffect(res); err != nil {
		return nil, err
	}
	return files, tx.Commit()
}
