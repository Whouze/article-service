package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port       string
	DbHost     string
	DbPort     string
	DbUser     string
	DbPassword string
	DbName     string
}

var AppConfig Config

func Settings() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("Info: .env can't be loaded, maybe running in Docker or no .env file present. Using environment variables instead.")
	}

	AppConfig = Config{
		Port:       getEnv("ENV_PORT", "8080"),
		DbHost:     getEnv("ENV_DB_HOST", "localhost"),
		DbPort:     getEnv("ENV_DB_PORT", "5432"), // "5432" saat di Docker
		DbUser:     getEnv("ENV_DB_USER", ""),
		DbPassword: getEnv("ENV_DB_PASSWORD", ""),
		DbName:     getEnv("ENV_DB_NAME", ""),
	}
}

func getEnv(key string, defaultVal string) string {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	return val
}
