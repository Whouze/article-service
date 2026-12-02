package config

import (
	"database/sql"
	"fmt"
	"log"
	"log/slog"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // driver "pgx" untuk database/sql
	"github.com/pressly/goose/v3"
)

var DB *sql.DB

func Connection() *sql.DB {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Jakarta",
		AppConfig.DbHost,
		AppConfig.DbUser,
		AppConfig.DbPassword,
		AppConfig.DbName,
		AppConfig.DbPort,
	)

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Default().Fatalf("Error opening database: %v", err)
	}

	// Pengaturan pool: penting untuk read burst
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(30 * time.Minute)

	if err := db.Ping(); err != nil {
		log.Fatalf("ping to PostgreSQL failed: %v", err)
	}
	slog.Info("berhasil konek ke PostgreSQL")

	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatalf("failed to set goose dialect: %v", err)
	}
	if err := goose.Up(db, "migrations"); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}
	slog.Info("migrations successfully run")

	DB = db
	return db
}
