package migrations

import (
	"DynamicAdmin/config"
	"log"
)

func createPostImagesTable() {
	query := `
	CREATE TABLE IF NOT EXISTS post_images (
		id SERIAL PRIMARY KEY,
		post_id INT NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
		path TEXT NOT NULL,
		sort_order INT NOT NULL DEFAULT 0
	);`
	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Migration 004 failed (article_images): %v", err)
	}
}
