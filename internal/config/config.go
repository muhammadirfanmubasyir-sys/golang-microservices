package config

import "os"

func Env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func DatabaseURL() string {
	return Env("DATABASE_URL", "host=localhost user=app password=app dbname=microservices port=5432 sslmode=disable")
}

func JWTSecret() string {
	return Env("JWT_SECRET", "local-dev-secret-change-me")
}
