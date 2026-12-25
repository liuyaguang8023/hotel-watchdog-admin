package config

import "os"

type Config struct {
	ServerAddr string
	JWTSecret  string
	DBPath     string
}

func Load() *Config {
	if os.Getenv("JWT_SECRET") == "" {
		panic("JWT_SECRET environment variable is required")
	}
	return &Config{
		ServerAddr: getEnv("SERVER_ADDR", ":8080"),
		JWTSecret:  os.Getenv("JWT_SECRET"),
		DBPath:     getEnv("DB_PATH", "data/hotel-watchdog.db"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
