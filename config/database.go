package config

import (
	"database/sql"
	"log"
	"net"
	"net/url"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

var DB *sql.DB

func env(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}

func InitDB() {
	if err := godotenv.Load(); err != nil {
		log.Println("Файл .env не найден, используются системные переменные окружения")
	}

	user := env("DB_USERNAME", "postgres")
	pass := env("DB_PASSWORD", "secret")
	host := env("DB_HOST", "127.0.0.1")
	port := env("DB_PORT", "5432")
	dbName := env("DB_DATABASE", "newsDB")
	sslMode := env("DB_SSLMODE", "disable")

	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(user, pass),
		Host:     net.JoinHostPort(host, port),
		Path:     dbName,
		RawQuery: "sslmode=" + sslMode,
	}

	var err error
	DB, err = sql.Open("pgx", u.String())
	if err != nil {
		log.Fatalf("Unable to open database: %v", err)
	}

	if err := DB.Ping(); err != nil {
		log.Fatalf("Database ping failed: %v", err)
	}
}
