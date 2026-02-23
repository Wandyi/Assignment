package config

import (
	"os"
)

type Config struct {
	DatabaseURL       string
	RedisURL          string
	LLMApiKey         string
	ServerPort        string
	DefaultUserRadius float64
	CacheExpiry       int
}

func Load() *Config {
	return &Config{
		DatabaseURL:       getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5532/newsdb?sslmode=disable"),
		RedisURL:          getEnv("REDIS_URL", "localhost:6379"),
		LLMApiKey:         getEnv("OLLAMA_API_KEY", "e37762807188419eb53cf1221dcb0df1.y-p5CcQ-6ZJW_Ou19pqMysRM"),
		ServerPort:        getEnv("SERVER_PORT", "8090"),
		DefaultUserRadius: 10.0, // km
		CacheExpiry:       300,
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
