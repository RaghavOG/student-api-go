package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Config represents runtime application configuration.
type Config struct {
	Port            string
	Env             string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
	RateLimitRPS    float64
	RateLimitBurst  int
	AllowedOrigins  []string
	SeedData        bool
}

// Load reads configuration from environment variables with safe defaults.
func Load() *Config {
	cfg := &Config{
		Port:            getEnv("PORT", "8080"),
		Env:             getEnv("APP_ENV", "development"),
		ReadTimeout:     getDurationEnv("READ_TIMEOUT_SECONDS", 10) * time.Second,
		WriteTimeout:    getDurationEnv("WRITE_TIMEOUT_SECONDS", 15) * time.Second,
		IdleTimeout:     getDurationEnv("IDLE_TIMEOUT_SECONDS", 60) * time.Second,
		ShutdownTimeout: getDurationEnv("SHUTDOWN_TIMEOUT_SECONDS", 10) * time.Second,
		RateLimitRPS:    getFloatEnv("RATE_LIMIT_RPS", 50.0),
		RateLimitBurst:  getIntEnv("RATE_LIMIT_BURST", 100),
		AllowedOrigins:  getStringSliceEnv("CORS_ALLOWED_ORIGINS", []string{"*"}),
		SeedData:        getBoolEnv("SEED_DEMO_DATA", true),
	}

	return cfg
}

func getEnv(key, defaultVal string) string {
	if val, ok := os.LookupEnv(key); ok && strings.TrimSpace(val) != "" {
		return strings.TrimSpace(val)
	}
	return defaultVal
}

func getIntEnv(key string, defaultVal int) int {
	if val, ok := os.LookupEnv(key); ok {
		if parsed, err := strconv.Atoi(strings.TrimSpace(val)); err == nil {
			return parsed
		}
	}
	return defaultVal
}

func getFloatEnv(key string, defaultVal float64) float64 {
	if val, ok := os.LookupEnv(key); ok {
		if parsed, err := strconv.ParseFloat(strings.TrimSpace(val), 64); err == nil {
			return parsed
		}
	}
	return defaultVal
}

func getDurationEnv(key string, defaultSeconds int) time.Duration {
	return time.Duration(getIntEnv(key, defaultSeconds))
}

func getBoolEnv(key string, defaultVal bool) bool {
	if val, ok := os.LookupEnv(key); ok {
		if parsed, err := strconv.ParseBool(strings.TrimSpace(val)); err == nil {
			return parsed
		}
	}
	return defaultVal
}

func getStringSliceEnv(key string, defaultVal []string) []string {
	if val, ok := os.LookupEnv(key); ok && strings.TrimSpace(val) != "" {
		items := strings.Split(val, ",")
		var cleaned []string
		for _, item := range items {
			trimmed := strings.TrimSpace(item)
			if trimmed != "" {
				cleaned = append(cleaned, trimmed)
			}
		}
		if len(cleaned) > 0 {
			return cleaned
		}
	}
	return defaultVal
}
