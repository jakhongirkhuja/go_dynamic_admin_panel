package seeders

import (
	"DynamicAdmin/config"
	"log"
)

func seedPostImages() {
	var count int
	if err := config.DB.QueryRow("SELECT COUNT(*) FROM post_images").Scan(&count); err != nil {
		log.Fatalf("Failed to count post_images: %v", err)
	}
	if count > 0 {
		return
	}

	query := `
	INSERT INTO post_images (post_id, path, sort_order) VALUES
	(1, 'storage/posts/go-release-1.jpg', 1),
	(1, 'storage/posts/go-release-2.jpg', 2),
	(2, 'storage/posts/ssr-htmx.jpg', 1);`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Failed to seed post_images: %v", err)
	}
}
