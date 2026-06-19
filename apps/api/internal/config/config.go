package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Port     string
	Env      string
	AdminKey string

	// JWTSecret signs pseudonymous-account access tokens (HMAC-SHA256).
	// Must be >= 32 bytes in production (validated in Load).
	JWTSecret string

	DatabaseURL string

	ValkeyURL string

	MinioEndpoint  string
	MinioAccessKey string
	MinioSecretKey string
	MinioBucket    string
	MinioUseSSL    bool

	ScrapeUserAgent   string
	ScrapeRateLimitMS int

	// Comma-separated trusted proxy CIDRs, e.g. "127.0.0.1/32,10.0.0.0/8"
	// Empty = never trust forwarding headers (safe default for direct exposure).
	TrustedProxyCIDRs string
}

func Load() (*Config, error) {
	c := &Config{
		Port:              getenv("PORT", "8080"),
		Env:               getenv("ENV", "development"),
		AdminKey:          getenv("ADMIN_KEY", ""),
		JWTSecret:         getenv("JWT_SECRET", ""),
		DatabaseURL:       getenv("DATABASE_URL", ""),
		ValkeyURL:         getenv("VALKEY_URL", "redis://localhost:6379"),
		MinioEndpoint:     getenv("MINIO_ENDPOINT", "localhost:9000"),
		MinioAccessKey:    getenv("MINIO_ACCESS_KEY", ""),
		MinioSecretKey:    getenv("MINIO_SECRET_KEY", ""),
		MinioBucket:       getenv("MINIO_BUCKET", "dr-toke"),
		MinioUseSSL:       getenvBool("MINIO_USE_SSL", false),
		ScrapeUserAgent:   getenv("SCRAPE_USER_AGENT", "DrToke/1.0 (+https://drtoke.in/about)"),
		ScrapeRateLimitMS: getenvInt("SCRAPE_RATE_LIMIT_MS", 2000),
		TrustedProxyCIDRs: getenv("TRUSTED_PROXY_CIDRS", ""),
	}

	var missing []string
	if c.DatabaseURL == "" {
		missing = append(missing, "DATABASE_URL")
	}
	if c.AdminKey == "" && c.Env == "production" {
		missing = append(missing, "ADMIN_KEY")
	}
	if c.Env == "production" {
		if len(c.JWTSecret) < 32 {
			missing = append(missing, "JWT_SECRET (>=32 bytes)")
		}
	} else if c.JWTSecret == "" {
		// Dev-only fallback so local auth works without extra setup.
		// Never used in production (the length check above is enforced there).
		c.JWTSecret = "dev-insecure-jwt-secret-change-me-in-production-0001"
	}
	if c.MinioAccessKey == "" {
		missing = append(missing, "MINIO_ACCESS_KEY")
	}
	if c.MinioSecretKey == "" {
		missing = append(missing, "MINIO_SECRET_KEY")
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("missing required env vars: %v", missing)
	}

	return c, nil
}

func (c *Config) IsDev() bool { return c.Env == "development" }

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getenvBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func getenvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}
