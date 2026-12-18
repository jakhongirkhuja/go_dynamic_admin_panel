package models

import (
	"DynamicAdmin/config"
	"database/sql"
	"encoding/json"
	"time"
)

type PageSection struct {
	ID        int64          `json:"id"`
	MenuID    int64          `json:"menu_id"`
	ParentID  int64          `json:"parent_id"`
	GroupID   int64          `json:"group_id"`
	Slug      string         `json:"slug"`
	SortOrder int64          `json:"sort_order"`
	Status    bool           `json:"status"`
	PublishAt time.Time      `json:"publish_at"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	Data      map[string]any `json:"data,omitempty"`
}

const pageSectionColumns = `
	id,
	menu_id,
	COALESCE(slug, ''),
	COALESCE(sort_order, 0),
	COALESCE(status, TRUE),
	COALESCE(publish_at, created_at),
	created_at,
	updated_at,
	COALESCE(data::text, '{}'),
	COALESCE(parent_id, 0),
	COALESCE(group_id, 0)`

func scanPageSection(row interface{ Scan(...any) error }) (PageSection, error) {
	var s PageSection
	var rawData string
	err := row.Scan(&s.ID, &s.MenuID, &s.Slug, &s.SortOrder, &s.Status,
		&s.PublishAt, &s.CreatedAt, &s.UpdatedAt, &rawData, &s.ParentID, &s.GroupID)
	if err != nil {
		return PageSection{}, err
	}
	_ = json.Unmarshal([]byte(rawData), &s.Data)
	return s, nil
}

func GetPageSections(menuID int64) ([]PageSection, error) {
	rows, err := config.DB.Query(`
		SELECT `+pageSectionColumns+`
		FROM page_sections
		WHERE menu_id = $1 AND parent_id IS NULL
		ORDER BY sort_order DESC, id DESC
	`, menuID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sections := []PageSection{}
	for rows.Next() {
		s, err := scanPageSection(rows)
		if err != nil {
			return nil, err
		}
		sections = append(sections, s)
	}
	return sections, rows.Err()
}

func GetPageSectionByID(id int64) (PageSection, error) {
	return scanPageSection(config.DB.QueryRow(`
		SELECT `+pageSectionColumns+`
		FROM page_sections
		WHERE id = $1
	`, id))
}

func CreatePageSection(s *PageSection, data map[string]any) (int64, error) {
	b, err := json.Marshal(data)
	if err != nil {
		return 0, err
	}

	err = config.DB.QueryRow(`
		INSERT INTO page_sections (menu_id, parent_id, group_id, slug, status, data, publish_at, sort_order)
		VALUES ($1, NULLIF($6::bigint, 0), NULLIF($7::bigint, 0), NULLIF($2, ''), $3, $4::jsonb, $5, 0)
		RETURNING id
	`, s.MenuID, s.Slug, s.Status, string(b), s.PublishAt, s.ParentID, s.GroupID).Scan(&s.ID)
	if err != nil {
		return 0, err
	}

	_, err = config.DB.Exec(`UPDATE page_sections SET sort_order = id WHERE id = $1`, s.ID)
	return s.ID, err
}

func UpdatePageSection(s *PageSection, data map[string]any) error {
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}

	res, err := config.DB.Exec(`
		UPDATE page_sections
		SET slug = NULLIF($1, ''),
			status = $2,
			publish_at = $3,
			data = COALESCE(data, '{}'::jsonb) || $4::jsonb,
			updated_at = NOW()
		WHERE id = $5
	`, s.Slug, s.Status, s.PublishAt, string(b), s.ID)
	if err != nil {
		return err
	}
	return mustAffect(res)
}

func UpdatePageSectionStatus(id int64, status bool) error {
	res, err := config.DB.Exec(`
		UPDATE page_sections SET status = $1, updated_at = NOW() WHERE id = $2
	`, status, id)
	if err != nil {
		return err
	}
	return mustAffect(res)
}

func UpdatePageSectionSortOrder(id int64, sortOrder int64) error {
	res, err := config.DB.Exec(`
		UPDATE page_sections SET sort_order = $1, updated_at = NOW() WHERE id = $2
	`, sortOrder, id)
	if err != nil {
		return err
	}
	return mustAffect(res)
}

func DeletePageSection(id int64) ([]string, error) {
	rows, err := config.DB.Query(`
		WITH RECURSIVE tree AS (
			SELECT id FROM page_sections WHERE id = $1
			UNION ALL
			SELECT s.id FROM page_sections s JOIN tree t ON s.parent_id = t.id
		)
		SELECT COALESCE(i.image, '')
		FROM page_section_images i
		WHERE i.page_section_id IN (SELECT id FROM tree)
	`, id)
	if err != nil {
		return nil, err
	}
	files := []string{}
	for rows.Next() {
		var f string
		if err := rows.Scan(&f); err != nil {
			rows.Close()
			return nil, err
		}
		if f != "" {
			files = append(files, f)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	res, err := config.DB.Exec(`DELETE FROM page_sections WHERE id = $1`, id)
	if err != nil {
		return nil, err
	}
	if err := mustAffect(res); err != nil {
		return nil, err
	}
	return files, nil
}

func GetChildPageSections(parentID, groupID int64) ([]PageSection, error) {
	rows, err := config.DB.Query(`
		SELECT `+pageSectionColumns+`
		FROM page_sections
		WHERE parent_id = $1 AND group_id = $2
		ORDER BY sort_order DESC, id DESC
	`, parentID, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sections := []PageSection{}
	for rows.Next() {
		s, err := scanPageSection(rows)
		if err != nil {
			return nil, err
		}
		sections = append(sections, s)
	}
	return sections, rows.Err()
}

func PageSectionAncestors(id int64) ([]PageSection, error) {
	rows, err := config.DB.Query(`
		WITH RECURSIVE up AS (
			SELECT id, parent_id, 0 AS depth FROM page_sections WHERE id = $1
			UNION ALL
			SELECT s.id, s.parent_id, u.depth + 1 FROM page_sections s JOIN up u ON s.id = u.parent_id
		)
		SELECT `+pageSectionColumns+`
		FROM page_sections
		WHERE id IN (SELECT id FROM up WHERE depth > 0)
		ORDER BY id ASC
	`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	chain := []PageSection{}
	for rows.Next() {
		s, err := scanPageSection(rows)
		if err != nil {
			return nil, err
		}
		chain = append(chain, s)
	}
	return chain, rows.Err()
}

func mustAffect(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}
