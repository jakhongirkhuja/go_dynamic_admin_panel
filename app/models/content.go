package models

import (
	"DynamicAdmin/config"
	"encoding/json"
	"time"
)

// Content is one item of a category (list, country, ...). Translations live in Data, like menus and page sections.
type Content struct {
	ID        int64          `json:"id"`
	Category  string         `json:"category"`
	SortOrder int64          `json:"sort_order"`
	Status    bool           `json:"status"`
	ShowAdmin bool           `json:"show_admin"`
	Data      map[string]any `json:"data"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

const contentColumns = `id, category, sort_order, status, show_admin, data::text, created_at, updated_at`

func scanContent(row interface{ Scan(...any) error }) (Content, error) {
	var c Content
	var raw string
	if err := row.Scan(&c.ID, &c.Category, &c.SortOrder, &c.Status, &c.ShowAdmin, &raw, &c.CreatedAt, &c.UpdatedAt); err != nil {
		return c, err
	}
	_ = json.Unmarshal([]byte(raw), &c.Data)
	return c, nil
}

// GetContents returns the items of one category, newest first. search matches any language's title or the key.
func GetContents(category, search string) ([]Content, error) {
	rows, err := config.DB.Query(`
		SELECT `+contentColumns+`
		FROM contents
		WHERE category = $1 AND (
			$2 = ''
			OR data->>'key' ILIKE '%' || $2 || '%'
			OR EXISTS (
				SELECT 1 FROM jsonb_each(
					CASE WHEN jsonb_typeof(data->'translation') = 'object' THEN data->'translation' ELSE '{}'::jsonb END
				) t WHERE t.value->>'title' ILIKE '%' || $2 || '%'
			)
		)
		ORDER BY id DESC
	`, category, search)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []Content{}
	for rows.Next() {
		c, err := scanContent(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

func GetContentByID(category string, id int64) (Content, error) {
	return scanContent(config.DB.QueryRow(`SELECT `+contentColumns+` FROM contents WHERE id = $1 AND category = $2`, id, category))
}

// ContentKeyExists reports whether another item of the category already uses the key.
func ContentKeyExists(category, key string, exceptID int64) (bool, error) {
	var exists bool
	err := config.DB.QueryRow(`
		SELECT EXISTS (SELECT 1 FROM contents WHERE category = $1 AND data->>'key' = $2 AND id != $3)
	`, category, key, exceptID).Scan(&exists)
	return exists, err
}

// GetContentCategories lists every category that has settings or items (used by relation fields).
func GetContentCategories() ([]string, error) {
	rows, err := config.DB.Query(`SELECT category FROM content_settings UNION SELECT category FROM contents ORDER BY 1`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []string{}
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

func CreateContent(c *Content, data map[string]any) (int64, error) {
	b, err := json.Marshal(data)
	if err != nil {
		return 0, err
	}
	err = config.DB.QueryRow(`
		INSERT INTO contents (category, status, show_admin, data)
		VALUES ($1, $2, $3, $4::jsonb)
		RETURNING id
	`, c.Category, c.Status, c.ShowAdmin, string(b)).Scan(&c.ID)
	return c.ID, err
}

func UpdateContent(c *Content, data map[string]any) error {
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}
	res, err := config.DB.Exec(`
		UPDATE contents
		SET status = $1, show_admin = $2, data = data || $3::jsonb, updated_at = NOW()
		WHERE id = $4 AND category = $5
	`, c.Status, c.ShowAdmin, string(b), c.ID, c.Category)
	if err != nil {
		return err
	}
	return mustAffect(res)
}

func UpdateContentStatus(category string, id int64, status bool) error {
	res, err := config.DB.Exec(`UPDATE contents SET status = $1, updated_at = NOW() WHERE id = $2 AND category = $3`, status, id, category)
	if err != nil {
		return err
	}
	return mustAffect(res)
}

// DeleteContent removes the item (its image rows cascade) and returns the image files to delete from disk.
func DeleteContent(category string, id int64) ([]string, error) {
	images, err := GetContentImages(id)
	if err != nil {
		return nil, err
	}
	res, err := config.DB.Exec(`DELETE FROM contents WHERE id = $1 AND category = $2`, id, category)
	if err != nil {
		return nil, err
	}
	if err := mustAffect(res); err != nil {
		return nil, err
	}

	files := []string{}
	for _, img := range images {
		files = append(files, img.Image)
	}
	return files, nil
}
