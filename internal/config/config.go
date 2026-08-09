package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds process configuration (12-factor env).
type Config struct {
	HTTPAddr    string
	DatabaseURL string
	LogLevel    string
	// AuthEnabled is false until Keycloak is wired.
	AuthEnabled bool
	// KeycloakJWKSURL reserved for future OIDC validation.
	KeycloakJWKSURL string
	KeycloakIssuer  string
}

func Load() (Config, error) {
	cfg := Config{
		HTTPAddr:        getEnv("HTTP_ADDR", ":8080"),
		DatabaseURL:     getEnv("DATABASE_URL", "postgres://expense:expense@localhost:5432/expense_share?sslmode=disable"),
		LogLevel:        getEnv("LOG_LEVEL", "info"),
		AuthEnabled:     getEnvBool("AUTH_ENABLED", false),
		KeycloakJWKSURL: getEnv("KEYCLOAK_JWKS_URL", ""),
		KeycloakIssuer:  getEnv("KEYCLOAK_ISSUER", ""),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	return cfg, nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvBool(key string, def bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}
