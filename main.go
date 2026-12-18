package main

import (
	"DynamicAdmin/config"
	"DynamicAdmin/database/migrations"
	"DynamicAdmin/database/seeders"
	"DynamicAdmin/routes"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Файл .env не найден, используются системные переменные окружения")
	}

	config.InitDB()
	defer config.DB.Close()

	if os.Getenv("DB_REFRESH") == "true" {
		log.Println("DB_REFRESH=true: база пересоздаётся")
		migrations.Refresh()
	}

	// migrations.Run()

	if os.Getenv("DB_SEED") == "true" {
		log.Println("DB_SEED=true: запуск сидеров")
		seeders.Run()
	}

	r := routes.SetupRouter()

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8000"
	}

	log.Printf("Сервер запущен на http://localhost:%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Ошибка запуска сервера: %v", err)
	}
}
