package models

import (
	"DynamicAdmin/config"
	"database/sql"
)

type PageSectionImage struct {
	ID        int64  `json:"id"`
	SectionID int64  `json:"page_section_id"`
	Image     string `json:"image"` // path inside ./storage, e.g. page_section_images/abc.jpg
	Type      string `json:"type"`
	Size      int64  `json:"size"`
	Main      bool   `json:"main"`
	Status    bool   `json:"status"`
	SortOrder int64  `json:"sort_order"`
}

func GetPageSectionImages(sectionID int64) ([]PageSectionImage, error) {
	rows, err := config.DB.Query(`
		SELECT id, page_section_id, COALESCE(image, ''), COALESCE(type, ''), COALESCE(size, 0),
			main, status, COALESCE(sort_order, 0)
		FROM page_section_images
		WHERE page_section_id = $1
		ORDER BY main DESC, sort_order ASC, id ASC
	`, sectionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	images := []PageSectionImage{}
	for rows.Next() {
		var img PageSectionImage
		if err := rows.Scan(&img.ID, &img.SectionID, &img.Image, &img.Type, &img.Size,
			&img.Main, &img.Status, &img.SortOrder); err != nil {
			return nil, err
		}
		images = append(images, img)
	}
	return images, rows.Err()
}

// AddPageSectionImage inserts one uploaded file; main makes it the only main image of the section.
func AddPageSectionImage(sectionID int64, path, mime string, size int64, main bool) (int64, error) {
	tx, err := config.DB.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	if main {
		if _, err := tx.Exec(`UPDATE page_section_images SET main = FALSE WHERE page_section_id = $1`, sectionID); err != nil {
			return 0, err
		}
	}

	var id int64
	err = tx.QueryRow(`
		INSERT INTO page_section_images (page_section_id, image, type, size, main, sort_order)
		VALUES ($1, $2, $3, $4, $5,
			COALESCE((SELECT MAX(sort_order) FROM page_section_images WHERE page_section_id = $1), 0) + 1)
		RETURNING id
	`, sectionID, path, mime, size, main).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, tx.Commit()
}

func SetMainPageSectionImage(sectionID, imageID int64) error {
	tx, err := config.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`UPDATE page_section_images SET main = FALSE WHERE page_section_id = $1`, sectionID); err != nil {
		return err
	}
	res, err := tx.Exec(`
		UPDATE page_section_images SET main = TRUE, updated_at = NOW()
		WHERE id = $1 AND page_section_id = $2
	`, imageID, sectionID)
	if err != nil {
		return err
	}
	if err := mustAffect(res); err != nil {
		return err
	}
	return tx.Commit()
}

func ReorderPageSectionImages(sectionID int64, items []MenuSortItem) error {
	tx, err := config.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, item := range items {
		if _, err := tx.Exec(`
			UPDATE page_section_images SET sort_order = $1, updated_at = NOW()
			WHERE id = $2 AND page_section_id = $3
		`, item.SortOrder, item.ID, sectionID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// DeletePageSectionImages deletes the given images of a section; it returns the deleted ids and their files.
func DeletePageSectionImages(sectionID int64, ids []int64) ([]int64, []string, error) {
	deleted := []int64{}
	files := []string{}
	for _, id := range ids {
		var path string
		err := config.DB.QueryRow(`
			DELETE FROM page_section_images WHERE id = $1 AND page_section_id = $2
			RETURNING COALESCE(image, '')
		`, id, sectionID).Scan(&path)
		if err == sql.ErrNoRows {
			continue
		}
		if err != nil {
			return deleted, files, err
		}
		deleted = append(deleted, id)
		files = append(files, path)
	}
	return deleted, files, nil
}
