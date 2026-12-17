package models

import (
	"DynamicAdmin/config"
	"database/sql"
)

type ContentImage struct {
	ID        int64  `json:"id"`
	ContentID int64  `json:"content_id"`
	Image     string `json:"image"` // path inside ./storage, e.g. content_images/abc.jpg
	Type      string `json:"type"`
	Size      int64  `json:"size"`
	Main      bool   `json:"main"`
	Status    bool   `json:"status"`
	SortOrder int64  `json:"sort_order"`
}

func GetContentImages(contentID int64) ([]ContentImage, error) {
	rows, err := config.DB.Query(`
		SELECT id, content_id, COALESCE(image, ''), COALESCE(type, ''), COALESCE(size, 0),
			main, status, COALESCE(sort_order, 0)
		FROM content_images
		WHERE content_id = $1
		ORDER BY main DESC, sort_order ASC, id ASC
	`, contentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	images := []ContentImage{}
	for rows.Next() {
		var img ContentImage
		if err := rows.Scan(&img.ID, &img.ContentID, &img.Image, &img.Type, &img.Size,
			&img.Main, &img.Status, &img.SortOrder); err != nil {
			return nil, err
		}
		images = append(images, img)
	}
	return images, rows.Err()
}

// AddContentImage inserts one uploaded file; main makes it the only main image of the item.
func AddContentImage(contentID int64, path, mime string, size int64, main bool) (int64, error) {
	tx, err := config.DB.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	if main {
		if _, err := tx.Exec(`UPDATE content_images SET main = FALSE WHERE content_id = $1`, contentID); err != nil {
			return 0, err
		}
	}

	var id int64
	err = tx.QueryRow(`
		INSERT INTO content_images (content_id, image, type, size, main, sort_order)
		VALUES ($1, $2, $3, $4, $5,
			COALESCE((SELECT MAX(sort_order) FROM content_images WHERE content_id = $1), 0) + 1)
		RETURNING id
	`, contentID, path, mime, size, main).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, tx.Commit()
}

func SetMainContentImage(contentID, imageID int64) error {
	tx, err := config.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`UPDATE content_images SET main = FALSE WHERE content_id = $1`, contentID); err != nil {
		return err
	}
	res, err := tx.Exec(`
		UPDATE content_images SET main = TRUE, updated_at = NOW()
		WHERE id = $1 AND content_id = $2
	`, imageID, contentID)
	if err != nil {
		return err
	}
	if err := mustAffect(res); err != nil {
		return err
	}
	return tx.Commit()
}

func ReorderContentImages(contentID int64, items []MenuSortItem) error {
	tx, err := config.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, item := range items {
		if _, err := tx.Exec(`
			UPDATE content_images SET sort_order = $1, updated_at = NOW()
			WHERE id = $2 AND content_id = $3
		`, item.SortOrder, item.ID, contentID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// DeleteContentImages deletes the given images of a content item; it returns the deleted ids and their files.
func DeleteContentImages(contentID int64, ids []int64) ([]int64, []string, error) {
	deleted := []int64{}
	files := []string{}
	for _, id := range ids {
		var path string
		err := config.DB.QueryRow(`
			DELETE FROM content_images WHERE id = $1 AND content_id = $2
			RETURNING COALESCE(image, '')
		`, id, contentID).Scan(&path)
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
