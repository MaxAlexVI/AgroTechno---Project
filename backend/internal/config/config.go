// Package config читает параметры бэкенда из переменных окружения.
// POSTGRES_* и NGINX_CONF из .env.example использует Docker Compose, не процесс Go.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
)

const (
	defaultPort    = "8080"
	defaultTZ      = "Europe/Moscow"
	defaultTTLHour = 12
)

// Config — проверенные настройки процесса.
type Config struct {
	DatabaseURL         string
	AppPort             string
	Timezone            string
	Location            *time.Location
	CookieSecure        bool
	SessionTTL          time.Duration
	SeedManagerPassword string
	SeedWorkerPassword  string
}

// Load читает окружение процесса.
func Load() (Config, error) {
	return load(os.Getenv)
}

func load(getenv func(string) string) (Config, error) {
	databaseURL := strings.TrimSpace(getenv("DATABASE_URL"))
	if databaseURL == "" {
		return Config{}, fmt.Errorf("не задана переменная окружения DATABASE_URL")
	}

	port := strings.TrimSpace(getenv("APP_PORT"))
	if port == "" {
		port = defaultPort
	} else if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return Config{}, fmt.Errorf("неверное значение APP_PORT: %q", port)
	}

	tz := strings.TrimSpace(getenv("APP_TIMEZONE"))
	if tz == "" {
		tz = defaultTZ
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return Config{}, fmt.Errorf("неверный часовой пояс APP_TIMEZONE %q: %w", tz, err)
	}

	secure, err := parseBoolDefault(strings.TrimSpace(getenv("COOKIE_SECURE")), true)
	if err != nil {
		return Config{}, fmt.Errorf("неверное значение COOKIE_SECURE: ожидается true или false")
	}

	ttlHours, err := parsePositiveIntDefault(strings.TrimSpace(getenv("SESSION_TTL_HOURS")), defaultTTLHour)
	if err != nil {
		return Config{}, fmt.Errorf("неверное значение SESSION_TTL_HOURS: ожидается положительное целое число")
	}
	ttl := time.Duration(ttlHours) * time.Hour
	if ttl <= 0 {
		return Config{}, fmt.Errorf("неверное значение SESSION_TTL_HOURS: ожидается положительное целое число")
	}

	return Config{
		DatabaseURL:         databaseURL,
		AppPort:             port,
		Timezone:            tz,
		Location:            loc,
		CookieSecure:        secure,
		SessionTTL:          ttl,
		SeedManagerPassword: strings.TrimSpace(getenv("SEED_MANAGER_PASSWORD")),
		SeedWorkerPassword:  strings.TrimSpace(getenv("SEED_WORKER_PASSWORD")),
	}, nil
}

func parseBoolDefault(raw string, fallback bool) (bool, error) {
	if raw == "" {
		return fallback, nil
	}
	switch strings.ToLower(raw) {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, fmt.Errorf("invalid bool")
	}
}

func parsePositiveIntDefault(raw string, fallback int) (int, error) {
	if raw == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("invalid int")
	}
	return n, nil
}
