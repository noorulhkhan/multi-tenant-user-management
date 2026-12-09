package config

import (
	"os"
	"time"
)

type Config struct {
	HTTPAddr, DatabaseURL, AccessSecret, RefreshSecret string
	AccessTTL, RefreshTTL                              time.Duration
}

func Load() Config {
	return Config{
		HTTPAddr:      env("HTTP_ADDR", ":8080"),
		DatabaseURL:   env("DATABASE_URL", "postgres://app:appsecret@localhost:5432/multitenant?sslmode=disable"),
		AccessSecret:  env("JWT_ACCESS_SECRET", "development-access-secret-change-me-32"),
		RefreshSecret: env("JWT_REFRESH_SECRET", "development-refresh-secret-change-me-32"),
		AccessTTL:     duration("ACCESS_TOKEN_TTL", 15*time.Minute),
		RefreshTTL:    duration("REFRESH_TOKEN_TTL", 7*24*time.Hour),
	}
}
func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func duration(k string, d time.Duration) time.Duration {
	v := os.Getenv(k)
	if v == "" {
		return d
	}
	x, e := time.ParseDuration(v)
	if e != nil {
		return d
	}
	return x
}
