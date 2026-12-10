package models

import (
	"DynamicAdmin/config"
	"database/sql"
	"errors"
)

type Post struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Date    string `json:"date"`
	Summary string `json:"summary"`
	Content string `json:"content"`
	Poster  string `json:"poster"`
}

func GetAllPosts() ([]Post, error) {
	rows, err := config.DB.Query(`
		SELECT
			id,
			COALESCE(title, ''),
			COALESCE(date, ''),
			COALESCE(summary, ''),
			COALESCE(content, '')
		FROM posts
		ORDER BY id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	posts := []Post{}
	for rows.Next() {
		var p Post
		if err := rows.Scan(&p.ID, &p.Title, &p.Date, &p.Summary, &p.Content); err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return posts, nil
}

func GetPostByID(id int) (Post, error) {
	var p Post
	err := config.DB.QueryRow(`
		SELECT
			id,
			COALESCE(title, ''),
			COALESCE(date, ''),
			COALESCE(summary, ''),
			COALESCE(content, '')
		FROM posts
		WHERE id = $1
	`, id).Scan(&p.ID, &p.Title, &p.Date, &p.Summary, &p.Content)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Post{}, sql.ErrNoRows
		}
		return Post{}, err
	}

	return p, nil
}

func CreatePost(p *Post) (int64, error) {
	err := config.DB.QueryRow(`
		INSERT INTO posts (title, date, summary, content)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`, p.Title, p.Date, p.Summary, p.Content).Scan(&p.ID)
	if err != nil {
		return 0, err
	}

	return int64(p.ID), nil
}

func UpdatePost(p *Post) error {
	res, err := config.DB.Exec(`
		UPDATE posts
		SET title = $1, date = $2, summary = $3, content = $4
		WHERE id = $5
	`, p.Title, p.Date, p.Summary, p.Content, p.ID)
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

func DeletePost(id int) error {
	res, err := config.DB.Exec(`
		DELETE FROM posts
		WHERE id = $1
	`, id)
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
