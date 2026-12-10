package seeders

import (
	"DynamicAdmin/config"
	"log"
)

func seedPosts() {
	var count int
	if err := config.DB.QueryRow("SELECT COUNT(*) FROM posts").Scan(&count); err != nil {
		log.Fatalf("Failed to count posts: %v", err)
	}
	if count > 0 {
		return
	}

	query := `
	INSERT INTO posts (id, title, date, summary, content) VALUES
	(1, 'Вышла новая версия Go', '9 декабря 2026', 'Разработчики улучшили производительность компилятора.', 'Полный текст поста о том, как обновился язык Go.'),
	(2, 'Почему серверный рендеринг снова в моде', '8 декабря 2026', 'Всё больше команд выбирают html/template и htmx.', 'Подробный разбор причин: быстрая загрузка и отличное SEO.');`

	if _, err := config.DB.Exec(query); err != nil {
		log.Fatalf("Failed to seed posts: %v", err)
	}

	if _, err := config.DB.Exec("SELECT setval('posts_id_seq', (SELECT MAX(id) FROM posts))"); err != nil {
		log.Fatalf("Failed to reset posts sequence: %v", err)
	}
}
