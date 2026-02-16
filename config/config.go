package config

import (
	"os"
	"strconv"
)

// Config holds application configuration.
type Config struct {
	Port int
}

// Load loads config from environment variables.
func Load() *Config {
	port, _ := strconv.Atoi(getEnv("PORT", "3000"))
	return &Config{Port: port}
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
