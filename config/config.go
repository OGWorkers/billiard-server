package config

import (
	"log"
	"os"
	"time"
)

type Config struct {
	JWTSecret  string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

func Load() Config {
	return Config{
		JWTSecret:  os.Getenv("JWT_SECRET"),
		AccessTTL:  parseDuration("JWT_ACCESS_TTL", "15m"),
		RefreshTTL: parseDuration("JWT_REFRESH_TTL", "720h"),
	}
}

func parseDuration(key, fallback string) time.Duration {
	val := os.Getenv(key)
	if val == "" {
		val = fallback
	}

	d, err := time.ParseDuration(val)
	if err != nil {
		log.Fatalf("invalid duration %s: %v", key, err)
	}

	return d
}
