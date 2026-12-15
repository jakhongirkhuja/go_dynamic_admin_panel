package models

import (
	"DynamicAdmin/config"
	"encoding/json"
	"strconv"
	"strings"
)

// MenuSettingInput is one row of the menu settings form.
type MenuSettingInput struct {
	ID             int64
	Key            string
	Label          string
	Type           string
	SortOrder      int64
	Options        []string
	Relation       string
	SelectionType  string // page-section relation fields: "single" (pick sections) or "multiple" (link the whole menu)
	Required       bool
	IsTranslatable bool
}

// GetMenuSettingRows returns every menu_settings row with all editable columns.
func GetMenuSettingRows() ([]MenuSettingInput, error) {
	rows, err := config.DB.Query(`
		SELECT id, key, label, type, sort_order, COALESCE(options::text, ''),
			COALESCE(relation, ''), required, is_translatable
		FROM menu_settings
		ORDER BY sort_order ASC, id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []MenuSettingInput{}
	for rows.Next() {
		var s MenuSettingInput
		var rawOptions string
		if err := rows.Scan(&s.ID, &s.Key, &s.Label, &s.Type, &s.SortOrder, &rawOptions,
			&s.Relation, &s.Required, &s.IsTranslatable); err != nil {
			return nil, err
		}
		if rawOptions != "" {
			_ = json.Unmarshal([]byte(rawOptions), &s.Options)
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// SaveMenuSettings makes menu_settings match the submitted list: rows with an ID are
// updated, rows without are inserted, and existing rows that were not submitted are deleted.
func SaveMenuSettings(items []MenuSettingInput) error {
	tx, err := config.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	keep := []int64{}
	for _, it := range items {
		var opts any // nil = SQL NULL (no options)
		if len(it.Options) > 0 {
			b, err := json.Marshal(it.Options)
			if err != nil {
				return err
			}
			opts = string(b)
		}
		relation := strings.TrimSpace(it.Relation)

		if it.ID > 0 {
			if _, err := tx.Exec(`
				UPDATE menu_settings
				SET key=$1, label=$2, type=$3, sort_order=$4, options=$5::jsonb,
					relation=NULLIF($6,''), required=$7, is_translatable=$8, updated_at=NOW()
				WHERE id=$9
			`, it.Key, it.Label, it.Type, it.SortOrder, opts, relation, it.Required, it.IsTranslatable, it.ID); err != nil {
				return err
			}
			keep = append(keep, it.ID)
			continue
		}

		var id int64
		if err := tx.QueryRow(`
			INSERT INTO menu_settings (key, label, type, sort_order, options, relation, required, is_translatable)
			VALUES ($1,$2,$3,$4,$5::jsonb,NULLIF($6,''),$7,$8)
			RETURNING id
		`, it.Key, it.Label, it.Type, it.SortOrder, opts, relation, it.Required, it.IsTranslatable).Scan(&id); err != nil {
			return err
		}
		keep = append(keep, id)
	}

	if len(keep) == 0 {
		if _, err := tx.Exec(`DELETE FROM menu_settings`); err != nil {
			return err
		}
	} else {
		ids := make([]string, len(keep))
		for i, id := range keep {
			ids[i] = strconvItoa(id)
		}
		if _, err := tx.Exec(`DELETE FROM menu_settings WHERE id NOT IN (` + strings.Join(ids, ",") + `)`); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func strconvItoa(n int64) string { return strconv.FormatInt(n, 10) }
