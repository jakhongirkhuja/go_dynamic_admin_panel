package migrations

import (
	"DynamicAdmin/config"
	"log"
)

func createPostTable() {
	query := `
	CREATE TABLE IF NOT EXISTS posts (
		id SERIAL PRIMARY KEY,
		title TEXT NOT NULL,
		date TEXT NOT NULL,
		summary TEXT NOT NULL,
		content TEXT NOT NULL
	);`
	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Migration 001 failed (articles): %v", err)
	}
}
