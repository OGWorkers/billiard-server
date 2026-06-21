package config

import (
	"log"
	"os"
	"strconv"
	"strings"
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

	// TrustedProxies — список доверенных reverse-proxy (CSV в TRUSTED_PROXIES).
	// Пусто (nil) — не доверять X-Forwarded-For, ClientIP = реальный peer.
	TrustedProxies []string

	// Настройки пула соединений к БД. Без них database/sql держит idle=2 и
	// неограниченное число открытых соединений — под нагрузкой это либо упирается
	// в max_connections Postgres, либо постоянно переоткрывает соединения.
	DBMaxOpenConns    int
	DBMaxIdleConns    int
	DBConnMaxLifetime time.Duration
	DBConnMaxIdleTime time.Duration
}

func Load() Config {
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET не задан: запуск с пустым ключом подписи небезопасен")
	}

	return Config{
		DatabaseDSN: envOr("DATABASE_DSN", "host=localhost user=postgres password=admin dbname=billiardb port=5432 sslmode=disable"),

		JWTSecret:  jwtSecret,
		AccessTTL:  parseDuration("JWT_ACCESS_TTL", "15m"),
		RefreshTTL: parseDuration("JWT_REFRESH_TTL", "336h"),

		CookieSecure: parseBool("COOKIE_SECURE", false),

		UploadsDir:       envOr("UPLOADS_DIR", "data/uploads"),
		UploadsURLPrefix: envOr("UPLOADS_URL_PREFIX", "/static/uploads"),
		MaxUploadSize:    parseInt64("MAX_UPLOAD_SIZE", 10*1024*1024),

		GeocodingUserAgent: envOr("GEOCODING_USER_AGENT", ""),

		TrustedProxies: parseCSV("TRUSTED_PROXIES"),

		DBMaxOpenConns:    int(parseInt64("DB_MAX_OPEN_CONNS", 25)),
		DBMaxIdleConns:    int(parseInt64("DB_MAX_IDLE_CONNS", 25)),
		DBConnMaxLifetime: parseDuration("DB_CONN_MAX_LIFETIME", "5m"),
		DBConnMaxIdleTime: parseDuration("DB_CONN_MAX_IDLE_TIME", "5m"),
	}
}

func parseCSV(key string) []string {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return nil
	}
	parts := strings.Split(val, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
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
