package models

import (
	"DynamicAdmin/config"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

type Menu struct {
	ID        int64     `json:"id"`
	ParentID  *int64    `json:"parent_id"`
	Type      string    `json:"type"`
	Slug      string    `json:"slug"`
	URL       string    `json:"url"`
	Icon      string    `json:"icon"`
	SortOrder int64     `json:"sort_order"`
	Status    bool      `json:"status"`
	ShowAdmin bool      `json:"show_admin"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	// Data is menus.data (JSONB): {"translation": {"uz": {"title": ...}}, ...}. Loaded by GetAllMenus.
	Data     map[string]any `json:"data,omitempty"`
	Children []Menu         `json:"children,omitempty"`
}

type MenuSetting struct {
	ID        int64  `json:"id"`
	Key       string `json:"key"`
	Value     string `json:"value"`
	Type      string `json:"type"`
	SortOrder int64  `json:"sort_order"`

	Label          string   `json:"label"`
	IsTranslatable bool     `json:"is_translatable"`
	Options        []string `json:"options,omitempty"`
}

type MenuSortItem struct {
	ID        int64 `json:"id" binding:"required"`
	SortOrder int64 `json:"sort_order"`
}

func (m Menu) ParentIDValue() int64 {
	if m.ParentID == nil {
		return 0
	}
	return *m.ParentID
}
func GetAllMenus() ([]Menu, error) {
	rows, err := config.DB.Query(`
		SELECT
			id,
			parent_id,
			COALESCE(type, ''),
			COALESCE(url, ''),
			COALESCE(icon, ''),
			COALESCE(sort_order, 0),
			COALESCE(status, TRUE),
			created_at,
			updated_at,
			COALESCE(data::text, '{}'),
			COALESCE(slug, ''),
			COALESCE(show_admin, TRUE)
		FROM menus
		ORDER BY sort_order ASC, id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	menus := []Menu{}
	for rows.Next() {
		var m Menu
		var rawData string
		if err := rows.Scan(
			&m.ID, &m.ParentID, &m.Type, &m.URL, &m.Icon,
			&m.SortOrder, &m.Status, &m.CreatedAt, &m.UpdatedAt, &rawData,
			&m.Slug, &m.ShowAdmin,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(rawData), &m.Data)
		menus = append(menus, m)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return menus, nil
}

func BuildMenuTree(flat []Menu) []Menu {
	if len(flat) == 0 {
		return []Menu{}
	}

	childrenMap := make(map[int64][]Menu)
	for _, item := range flat {
		item.Children = []Menu{}
		if item.ParentID != nil && *item.ParentID > 0 {
			childrenMap[*item.ParentID] = append(childrenMap[*item.ParentID], item)
		}
	}

	var attach func(nodes []Menu) []Menu
	attach = func(nodes []Menu) []Menu {
		result := make([]Menu, 0, len(nodes))
		for _, node := range nodes {
			if kids, ok := childrenMap[node.ID]; ok {
				node.Children = attach(kids)
			} else {
				node.Children = []Menu{}
			}
			result = append(result, node)
		}
		return result
	}

	roots := []Menu{}
	for _, item := range flat {
		if item.ParentID == nil || *item.ParentID == 0 {
			roots = append(roots, item)
		}
	}

	return attach(roots)
}

func GetMenuByID(id int64) (Menu, error) {
	var m Menu
	var rawData string
	err := config.DB.QueryRow(`
		SELECT
			id,
			parent_id,
			COALESCE(type, ''),
			COALESCE(url, ''),
			COALESCE(icon, ''),
			COALESCE(sort_order, 0),
			COALESCE(status, TRUE),
			created_at,
			updated_at,
			COALESCE(slug, ''),
			COALESCE(data::text, '{}')
		FROM menus
		WHERE id = $1
	`, id).Scan(
		&m.ID, &m.ParentID, &m.Type, &m.URL, &m.Icon,
		&m.SortOrder, &m.Status, &m.CreatedAt, &m.UpdatedAt, &m.Slug, &rawData,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Menu{}, sql.ErrNoRows
		}
		return Menu{}, err
	}

	_ = json.Unmarshal([]byte(rawData), &m.Data)
	return m, nil
}

func CreateMenu(m *Menu, data map[string]any) (int64, error) {
	tx, err := config.DB.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	err = tx.QueryRow(`
		INSERT INTO menus (parent_id, type, slug, url, icon, sort_order, status, created_at, updated_at)
		VALUES ($1, $2, NULLIF($3, ''), $4, $5, $6, $7, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`, m.ParentID, m.Type, m.Slug, m.URL, m.Icon, m.SortOrder, m.Status).Scan(&m.ID, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		return 0, err
	}

	// the admin role may do everything in a new menu
	if err := grantAdminMenuTx(tx, m.ID); err != nil {
		return 0, err
	}

	if err := saveMenuDataTx(tx, m.ID, data); err != nil {
		return 0, err
	}

	// page and section menus start with the default section fields (title, description, content)
	if hasSectionSettings(m.Type) {
		if err := createDefaultSectionSettingsTx(tx, m.ID); err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return m.ID, nil
}

func UpdateMenu(m *Menu, data map[string]any) error {
	tx, err := config.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.Exec(`
		UPDATE menus
		SET
			parent_id = $1,
			type = $2,
			slug = NULLIF($3, ''),
			url = $4,
			icon = $5,
			sort_order = $6,
			status = $7,
			updated_at = NOW()
		WHERE id = $8
	`, m.ParentID, m.Type, m.Slug, m.URL, m.Icon, m.SortOrder, m.Status, m.ID)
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

	if err := saveMenuDataTx(tx, m.ID, data); err != nil {
		return err
	}

	// changing a menu to page/section creates its default section fields once; nothing is ever deleted here
	if hasSectionSettings(m.Type) {
		if err := createDefaultSectionSettingsTx(tx, m.ID); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func UpdateMenuSortOrder(id int64, sortOrder int64) error {
	res, err := config.DB.Exec(`
		UPDATE menus
		SET sort_order = $1, updated_at = NOW()
		WHERE id = $2
	`, sortOrder, id)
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

func UpdateMenuStatus(id int64, status bool) error {
	res, err := config.DB.Exec(`
		UPDATE menus
		SET status = $1, updated_at = NOW()
		WHERE id = $2
	`, status, id)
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

func ReorderMenus(items []MenuSortItem) error {
	tx, err := config.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, item := range items {
		if _, err := tx.Exec(`
			UPDATE menus
			SET sort_order = $1, updated_at = NOW()
			WHERE id = $2
		`, item.SortOrder, item.ID); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// ErrMenuHasContent is returned when a menu (or one of its children) still has page sections.
var ErrMenuHasContent = errors.New("menu has page content")

func GetMenuSettings(excludeSection bool) ([]MenuSetting, error) {
	query := `
		SELECT
			id,
			COALESCE(key, ''),
			'' AS value,
			COALESCE(type, ''),
			COALESCE(sort_order, 0),
			COALESCE(label, ''),
			COALESCE(is_translatable, TRUE),
			COALESCE(options::text, '')
		FROM menu_settings
	`
	if excludeSection {
		query += ` WHERE COALESCE(type, '') != 'section'`
	}
	query += ` ORDER BY sort_order ASC, id ASC`

	rows, err := config.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	settings := []MenuSetting{}
	for rows.Next() {
		var s MenuSetting
		var rawOptions string
		if err := rows.Scan(&s.ID, &s.Key, &s.Value, &s.Type, &s.SortOrder,
			&s.Label, &s.IsTranslatable, &rawOptions); err != nil {
			return nil, err
		}
		if rawOptions != "" {
			_ = json.Unmarshal([]byte(rawOptions), &s.Options)
		}
		settings = append(settings, s)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return settings, nil
}

// saveMenuDataTx merges data into menus.data (JSONB), keeping keys that are not submitted:
//
//	{"translation": {"ru": {"title": "..."}, "uz": {...}}, "<common key>": "<value>"}
func saveMenuDataTx(tx *sql.Tx, menuID int64, data map[string]any) error {
	if len(data) == 0 {
		return nil
	}
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}
	_, err = tx.Exec(`
		UPDATE menus
		SET data = COALESCE(data, '{}'::jsonb) || $1::jsonb
		WHERE id = $2
	`, string(b), menuID)
	return err
}

// GetMenuFieldValues reads menus.data: translation.<locale>.<key> and the root-level common values.
func GetMenuFieldValues(menuID int64) (map[string]map[string]string, map[string]string, error) {
	tr := map[string]map[string]string{}
	common := map[string]string{}

	var raw sql.NullString
	if err := config.DB.QueryRow(`SELECT data::text FROM menus WHERE id = $1`, menuID).Scan(&raw); err != nil {
		return tr, common, err
	}
	if !raw.Valid || raw.String == "" {
		return tr, common, nil
	}

	var data map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw.String), &data); err != nil {
		return tr, common, err
	}
	for key, val := range data {
		if key == "translation" {
			_ = json.Unmarshal(val, &tr)
			continue
		}
		var s string
		if json.Unmarshal(val, &s) == nil {
			common[key] = s
		}
	}
	return tr, common, nil
}

// DeleteMenu deletes a menu with its images and returns the image files to remove from disk.
func DeleteMenu(id int64) ([]string, error) {
	var count int
	err := config.DB.QueryRow(`
		WITH RECURSIVE tree AS (
			SELECT id FROM menus WHERE id = $1
			UNION ALL
			SELECT m.id FROM menus m JOIN tree t ON m.parent_id = t.id
		)
		SELECT COUNT(*) FROM page_sections WHERE menu_id IN (SELECT id FROM tree)
	`, id).Scan(&count)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, ErrMenuHasContent
	}

	tx, err := config.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// menu_images has no ON DELETE CASCADE, so remove the rows first
	files := []string{}
	rows, err := tx.Query(`DELETE FROM menu_images WHERE menu_id = $1 RETURNING COALESCE(image, '')`, id)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var path string
		if err := rows.Scan(&path); err != nil {
			rows.Close()
			return nil, err
		}
		files = append(files, path)
	}
	rows.Close()

	res, err := tx.Exec(`DELETE FROM menus WHERE id = $1`, id)
	if err != nil {
		return nil, err
	}
	if err := mustAffect(res); err != nil {
		return nil, err
	}
	return files, tx.Commit()
}

// GetMenuOptions returns the menus that can be chosen as a parent (sections excluded, excludeID left out).
func GetMenuOptions(excludeID int64) ([]Menu, error) {
	rows, err := config.DB.Query(`
		SELECT
			id,
			parent_id,
			COALESCE(type, ''),
			COALESCE(url, ''),
			COALESCE(icon, ''),
			COALESCE(sort_order, 0),
			COALESCE(status, TRUE),
			created_at,
			updated_at,
			COALESCE(data::text, '{}')
		FROM menus
		WHERE id != $1 AND COALESCE(type, '') != 'section'
		ORDER BY sort_order ASC, id ASC
	`, excludeID) // excludeID = 0 on the create form: nothing is excluded
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	menus := []Menu{}
	for rows.Next() {
		var m Menu
		var rawData string
		if err := rows.Scan(
			&m.ID, &m.ParentID, &m.Type, &m.URL, &m.Icon,
			&m.SortOrder, &m.Status, &m.CreatedAt, &m.UpdatedAt, &rawData,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(rawData), &m.Data)
		menus = append(menus, m)
	}
	return menus, rows.Err()
}

// GetMenuIDBySlug finds a menu by its slug (used by relation fields); sql.ErrNoRows when there is none.
func GetMenuIDBySlug(slug string) (int64, error) {
	var id int64
	err := config.DB.QueryRow(`SELECT id FROM menus WHERE slug = $1 ORDER BY id LIMIT 1`, slug).Scan(&id)
	return id, err
}
