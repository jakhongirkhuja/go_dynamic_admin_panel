package models

import (
	"DynamicAdmin/config"
	"database/sql"
	"errors"
	"time"
)

type Lang struct {
	ID        int64     `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	ShortName string    `json:"short_name"`
	IsDefault bool      `json:"is_default"`
	Status    bool      `json:"status"`
	Locale    string    `json:"locale"`
	FlagIcon  string    `json:"flag_icon"`
	SortOrder int64     `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func GetAllLangs() ([]Lang, error) {
	rows, err := config.DB.Query(`
		SELECT
			id,
			COALESCE(code, ''),
			COALESCE(name, ''),
			COALESCE(short_name, ''),
			COALESCE(is_default, FALSE),
			COALESCE(status, TRUE),
			COALESCE(locale, ''),
			COALESCE(flag_icon, ''),
			COALESCE(sort_order, 0),
			created_at,
			updated_at
		FROM langs
		ORDER BY is_default DESC, sort_order ASC, id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	langs := []Lang{}
	for rows.Next() {
		var l Lang
		if err := rows.Scan(
			&l.ID, &l.Code, &l.Name, &l.ShortName, &l.IsDefault,
			&l.Status, &l.Locale, &l.FlagIcon, &l.SortOrder, &l.CreatedAt, &l.UpdatedAt,
		); err != nil {
			return nil, err
		}
		langs = append(langs, l)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return langs, nil
}

func GetLangByID(id int64) (Lang, error) {
	var l Lang
	err := config.DB.QueryRow(`
		SELECT
			id,
			COALESCE(code, ''),
			COALESCE(name, ''),
			COALESCE(short_name, ''),
			COALESCE(is_default, FALSE),
			COALESCE(status, TRUE),
			COALESCE(locale, ''),
			COALESCE(flag_icon, ''),
			COALESCE(sort_order, 0),
			created_at,
			updated_at
		FROM langs
		WHERE id = $1
	`, id).Scan(
		&l.ID, &l.Code, &l.Name, &l.ShortName, &l.IsDefault,
		&l.Status, &l.Locale, &l.FlagIcon, &l.SortOrder, &l.CreatedAt, &l.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Lang{}, sql.ErrNoRows
		}
		return Lang{}, err
	}

	return l, nil
}

func CreateLang(l *Lang) (int64, error) {
	err := config.DB.QueryRow(`
		INSERT INTO langs (code, name, short_name, is_default, status, locale, flag_icon, sort_order, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`, l.Code, l.Name, l.ShortName, l.IsDefault, l.Status, l.Locale, l.FlagIcon, l.SortOrder).Scan(&l.ID, &l.CreatedAt, &l.UpdatedAt)
	if err != nil {
		return 0, err
	}

	return l.ID, nil
}

func UpdateLang(l *Lang) error {
	res, err := config.DB.Exec(`
		UPDATE langs
		SET
			code = $1,
			name = $2,
			short_name = $3,
			is_default = $4,
			status = $5,
			locale = $6,
			flag_icon = $7,
			sort_order = $8,
			updated_at = NOW()
		WHERE id = $9
	`, l.Code, l.Name, l.ShortName, l.IsDefault, l.Status, l.Locale, l.FlagIcon, l.SortOrder, l.ID)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func DeleteLang(id int64) error {
	res, err := config.DB.Exec(`
		DELETE FROM langs
		WHERE id = $1
	`, id)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func ToggleLangStatus(id int64) (bool, error) {
	var newStatus bool
	err := config.DB.QueryRow(`
		UPDATE langs
		SET status = NOT status, updated_at = NOW()
		WHERE id = $1
		RETURNING status
	`, id).Scan(&newStatus)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, sql.ErrNoRows
		}
		return false, err
	}

	return newStatus, nil
}
