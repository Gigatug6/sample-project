// Package config loads runtime configuration from environment variables.
// Every secret-like value supports a "<NAME>_FILE" variant so that Docker
// secrets (mounted under /run/secrets) can be used in Swarm.
package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds all runtime settings of the API server.
type Config struct {
	Port         string
	DatabaseURL  string
	JWTSecret    []byte
	JWTTTL       time.Duration
	CookieSecure bool
	CookieName   string
}

// Load reads the configuration from the environment.
func Load() (*Config, error) {
	dbPassword, err := secret("DB_PASSWORD")
	if err != nil {
		return nil, err
	}
	jwtSecret, err := secret("JWT_SECRET")
	if err != nil {
		return nil, err
	}
	if len(jwtSecret) < 16 {
		return nil, fmt.Errorf("JWT_SECRET must be at least 16 characters")
	}

	dbURL := (&url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(getenv("DB_USER", "tutorials"), dbPassword),
		Host:     getenv("DB_HOST", "db") + ":" + getenv("DB_PORT", "5432"),
		Path:     getenv("DB_NAME", "tutorials"),
		RawQuery: "sslmode=" + getenv("DB_SSLMODE", "disable"),
	}).String()

	secure, _ := strconv.ParseBool(getenv("COOKIE_SECURE", "false"))
	ttlHours, err := strconv.Atoi(getenv("JWT_TTL_HOURS", "24"))
	if err != nil || ttlHours <= 0 {
		return nil, fmt.Errorf("JWT_TTL_HOURS must be a positive integer")
	}

	return &Config{
		Port:         getenv("PORT", "8080"),
		DatabaseURL:  dbURL,
		JWTSecret:    []byte(jwtSecret),
		JWTTTL:       time.Duration(ttlHours) * time.Hour,
		CookieSecure: secure,
		CookieName:   "session",
	}, nil
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// secret returns the value of NAME, or the content of the file named by
// NAME_FILE (trailing whitespace trimmed). NAME_FILE wins if both are set.
func secret(name string) (string, error) {
	if path := os.Getenv(name + "_FILE"); path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("reading %s_FILE: %w", name, err)
		}
		return strings.TrimSpace(string(b)), nil
	}
	if v := os.Getenv(name); v != "" {
		return v, nil
	}
	return "", fmt.Errorf("%s or %s_FILE must be set", name, name)
}
