package config

import "os"

type Config struct {
	ServerAddr string
	JWTSecret  string
	DBPath     string
}

func Load() *Config {
	return &Config{
		ServerAddr: getEnv("SERVER_ADDR", ":8080"),
		JWTSecret:  getEnv("JWT_SECRET", "hotel-watchdog-secret-key-2024"),
		DBPath:     getEnv("DB_PATH", "data/hotel-watchdog.db"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
