package models

import (
	"DynamicAdmin/config"
	"encoding/json"
	"strconv"
	"strings"
)

// GetContentSettings returns the form fields of one content category, ordered by sort_order.
func GetContentSettings(category string) ([]MenuSettingInput, error) {
	rows, err := config.DB.Query(`
		SELECT id, key, label, type, sort_order, COALESCE(options::text, ''), required, is_translatable
		FROM content_settings
		WHERE category = $1
		ORDER BY sort_order ASC, id ASC
	`, category)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []MenuSettingInput{}
	for rows.Next() {
		var s MenuSettingInput
		var rawOptions string
		if err := rows.Scan(&s.ID, &s.Key, &s.Label, &s.Type, &s.SortOrder, &rawOptions,
			&s.Required, &s.IsTranslatable); err != nil {
			return nil, err
		}
		if rawOptions != "" {
			_ = json.Unmarshal([]byte(rawOptions), &s.Options)
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// SaveContentSettings makes the settings of one category match the submitted list:
// rows with an ID are updated, rows without are inserted, the others are deleted.
func SaveContentSettings(category string, items []MenuSettingInput) error {
	tx, err := config.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	keep := []string{}
	for _, it := range items {
		var opts any // nil = SQL NULL (no options)
		if len(it.Options) > 0 {
			b, err := json.Marshal(it.Options)
			if err != nil {
				return err
			}
			opts = string(b)
		}

		if it.ID > 0 {
			if _, err := tx.Exec(`
				UPDATE content_settings
				SET key=$1, label=$2, type=$3, sort_order=$4, options=$5::jsonb,
					required=$6, is_translatable=$7, updated_at=NOW()
				WHERE id=$8 AND category=$9
			`, it.Key, it.Label, it.Type, it.SortOrder, opts, it.Required, it.IsTranslatable, it.ID, category); err != nil {
				return err
			}
			keep = append(keep, strconv.FormatInt(it.ID, 10))
			continue
		}

		var id int64
		if err := tx.QueryRow(`
			INSERT INTO content_settings (category, key, label, type, sort_order, options, required, is_translatable)
			VALUES ($1,$2,$3,$4,$5,$6::jsonb,$7,$8)
			RETURNING id
		`, category, it.Key, it.Label, it.Type, it.SortOrder, opts, it.Required, it.IsTranslatable).Scan(&id); err != nil {
			return err
		}
		keep = append(keep, strconv.FormatInt(id, 10))
	}

	query := `DELETE FROM content_settings WHERE category = $1`
	if len(keep) > 0 {
		query += ` AND id NOT IN (` + strings.Join(keep, ",") + `)`
	}
	if _, err := tx.Exec(query, category); err != nil {
		return err
	}
	return tx.Commit()
}
