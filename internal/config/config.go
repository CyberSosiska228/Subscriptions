package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DB struct {
		Dbstr string
	}
	Server struct {
		Port        int
		TimeoutSec  int
		Environment string
	}
	App struct {
		ApiPrefix string
		LogLevel  string
	}
	CORS struct {
		AllowedOrigins string
		AllowedMethods string
		AllowedHeaders string
	}
}

func getEnv(key string, def string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return def
}

func getEnvInt(key string, def int) int {
	valueStr := getEnv(key, "")
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return def
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		panic(err)
	}

	cfg := &Config{}
	cfg.DB.Dbstr = getEnv("DBSTING", "host=localhost user=postgres dbname=subscriptions sslmode=disable")

	cfg.Server.Port = getEnvInt("PORT", 8080)
	cfg.Server.TimeoutSec = getEnvInt("TIMEOUT", 60)
	cfg.Server.Environment = getEnv("SERVER_ENVIRONMENT", "production")

	cfg.App.ApiPrefix = getEnv("API_PREFIX", "/api/v1")
	cfg.App.LogLevel = getEnv("LOG_LEVEL", "debug")

	cfg.CORS.AllowedOrigins = getEnv("CORS_ALLOWED_ORIGINS", "*")
	cfg.CORS.AllowedMethods = getEnv("CORS_ALLOWED_METHODS", "GET,POST,PUT,DELETE")
	cfg.CORS.AllowedHeaders = getEnv("CORS_ALLOWED_HEADERS", "Accept,Content-Type")

	return cfg, nil
}
