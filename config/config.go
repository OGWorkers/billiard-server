package config

import (
	"log"
	"os"
	"strconv"
	"time"
)

type Config struct {
	DatabaseDSN string

	JWTSecret  string
	AccessTTL  time.Duration
	RefreshTTL time.Duration

	// CookieSecure — флаг Secure у refresh-cookie. true для прода (HTTPS), false для dev (HTTP).
	CookieSecure bool

	UploadsDir       string
	UploadsURLPrefix string
	MaxUploadSize    int64

	// User-Agent для Nominatim (обязателен по правилам использования OSM).
	GeocodingUserAgent string
}

func Load() Config {
	return Config{
		DatabaseDSN: envOr("DATABASE_DSN", "host=localhost user=postgres password=admin dbname=billiardb port=5432 sslmode=disable"),

		JWTSecret:  os.Getenv("JWT_SECRET"),
		AccessTTL:  parseDuration("JWT_ACCESS_TTL", "15m"),
		RefreshTTL: parseDuration("JWT_REFRESH_TTL", "336h"),

		CookieSecure: parseBool("COOKIE_SECURE", false),

		UploadsDir:       envOr("UPLOADS_DIR", "data/uploads"),
		UploadsURLPrefix: envOr("UPLOADS_URL_PREFIX", "/static/uploads"),
		MaxUploadSize:    parseInt64("MAX_UPLOAD_SIZE", 10*1024*1024),

		GeocodingUserAgent: envOr("GEOCODING_USER_AGENT", ""),
	}
}

func envOr(key, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return val
}

func parseInt64(key string, fallback int64) int64 {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}

	n, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		log.Fatalf("invalid int64 %s: %v", key, err)
	}
	return n
}

func parseBool(key string, fallback bool) bool {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}

	b, err := strconv.ParseBool(val)
	if err != nil {
		log.Fatalf("invalid bool %s: %v", key, err)
	}
	return b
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
