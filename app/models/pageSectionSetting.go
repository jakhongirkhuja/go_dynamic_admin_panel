package models

import (
	"DynamicAdmin/config"
	"database/sql"
	"encoding/json"
	"strconv"
	"strings"
)

// A relation field points at the sections of a page menu, or at the items of a content category.
const (
	RelationTypeMenu    = "menu"
	RelationTypeContent = "content"

	// ContentRelationPrefix marks a content category in MenuSettingInput.Relation ("content:list").
	ContentRelationPrefix = "content:"
)

// GetPageSectionSettings returns the form fields of one menu (page), ordered by sort_order.
// It reuses MenuSettingInput: the columns are the same (key, label, type, options, flags),
// plus relation (menu slug) and selection_type for fields of type "relation".
func GetPageSectionSettings(menuID int64) ([]MenuSettingInput, error) {
	rows, err := config.DB.Query(`
		SELECT id, key, label, type, sort_order, COALESCE(options::text, ''), required, is_translatable,
			COALESCE(CASE WHEN relation_table_name = 'content' THEN 'content:' || relation ELSE relation END, ''),
			COALESCE(selection_type, '')
		FROM page_section_settings
		WHERE menu_id = $1
		ORDER BY sort_order ASC, id ASC
	`, menuID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []MenuSettingInput{}
	for rows.Next() {
		var s MenuSettingInput
		var rawOptions string
		if err := rows.Scan(&s.ID, &s.Key, &s.Label, &s.Type, &s.SortOrder, &rawOptions,
			&s.Required, &s.IsTranslatable, &s.Relation, &s.SelectionType); err != nil {
			return nil, err
		}
		if rawOptions != "" {
			_ = json.Unmarshal([]byte(rawOptions), &s.Options)
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// SavePageSectionSettings makes the settings of one menu match the submitted list:
// rows with an ID are updated, rows without are inserted, the others are deleted.
func SavePageSectionSettings(menuID int64, items []MenuSettingInput) error {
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

		// relation columns are only filled for fields of type "relation"
		var relation, relationTable, selection any
		if it.Type == "relation" {
			relation, relationTable, selection = it.Relation, RelationTypeMenu, it.SelectionType
			if category, ok := strings.CutPrefix(it.Relation, ContentRelationPrefix); ok {
				relation, relationTable = category, RelationTypeContent
			}
		}

		if it.ID > 0 {
			if _, err := tx.Exec(`
				UPDATE page_section_settings
				SET key=$1, label=$2, type=$3, sort_order=$4, options=$5::jsonb,
					required=$6, is_translatable=$7,
					relation=$10, relation_table_name=$11, selection_type=$12, updated_at=NOW()
				WHERE id=$8 AND menu_id=$9
			`, it.Key, it.Label, it.Type, it.SortOrder, opts, it.Required, it.IsTranslatable, it.ID, menuID,
				relation, relationTable, selection); err != nil {
				return err
			}
			keep = append(keep, strconv.FormatInt(it.ID, 10))
			continue
		}

		var id int64
		if err := tx.QueryRow(`
			INSERT INTO page_section_settings
				(menu_id, key, label, type, sort_order, options, required, is_translatable, relation, relation_table_name, selection_type)
			VALUES ($1,$2,$3,$4,$5,$6::jsonb,$7,$8,$9,$10,$11)
			RETURNING id
		`, menuID, it.Key, it.Label, it.Type, it.SortOrder, opts, it.Required, it.IsTranslatable,
			relation, relationTable, selection).Scan(&id); err != nil {
			return err
		}
		keep = append(keep, strconv.FormatInt(id, 10))
	}

	if len(keep) == 0 {
		if _, err := tx.Exec(`DELETE FROM page_section_settings WHERE menu_id = $1`, menuID); err != nil {
			return err
		}
	} else if _, err := tx.Exec(`DELETE FROM page_section_settings WHERE menu_id = $1 AND id NOT IN (`+strings.Join(keep, ",")+`)`, menuID); err != nil {
		return err
	}

	return tx.Commit()
}

// createDefaultSectionSettingsTx gives a menu its first section fields (title, description, content).
// It does nothing when the menu already has settings, so it is safe to call on every save.
func createDefaultSectionSettingsTx(tx *sql.Tx, menuID int64) error {
	var count int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM page_section_settings WHERE menu_id = $1`, menuID).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	defaults := []struct{ key, label, typ string }{
		{"title", "Title", "text"},
		{"description", "Description", "textarea"},
		{"content", "Content", "textarea-editor"},
	}
	for i, d := range defaults {
		_, err := tx.Exec(`
			INSERT INTO page_section_settings (menu_id, key, label, type, required, is_translatable, sort_order, status, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, TRUE, $6, TRUE, NOW(), NOW())
		`, menuID, d.key, d.label, d.typ, d.key == "title", i+1)
		if err != nil {
			return err
		}
	}
	return nil
}

// hasSectionSettings: menu types that own page sections.
func hasSectionSettings(menuType string) bool {
	return menuType == "page" || menuType == "section"
}
