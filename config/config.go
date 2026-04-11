package config

import (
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
		AccessTTL:  15 * time.Minute,
		RefreshTTL: 24 * 30 * time.Hour,
	}
}
