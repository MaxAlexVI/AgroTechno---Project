package config

import (
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	cfg, err := load(func(key string) string {
		if key == "DATABASE_URL" {
			return " postgres://agrotechno:secret@postgres:5432/agrotechno "
		}
		return ""
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DatabaseURL != "postgres://agrotechno:secret@postgres:5432/agrotechno" {
		t.Fatalf("database url: %q", cfg.DatabaseURL)
	}
	if cfg.AppPort != "8080" {
		t.Fatalf("port: %s", cfg.AppPort)
	}
	if cfg.Timezone != "Europe/Moscow" || cfg.Location.String() != "Europe/Moscow" {
		t.Fatalf("tz: %s %v", cfg.Timezone, cfg.Location)
	}
	if !cfg.CookieSecure {
		t.Fatal("cookie secure default")
	}
	if cfg.SessionTTL != 12*time.Hour {
		t.Fatalf("ttl: %s", cfg.SessionTTL)
	}
	if cfg.SeedManagerPassword != "" || cfg.SeedWorkerPassword != "" {
		t.Fatal("seed passwords should be empty")
	}
}

func TestLoadExplicit(t *testing.T) {
	cfg, err := load(mapGetenv{
		"DATABASE_URL":          "postgres://localhost/agrotechno",
		"APP_PORT":              "9090",
		"APP_TIMEZONE":          "Europe/Moscow",
		"COOKIE_SECURE":         "false",
		"SESSION_TTL_HOURS":     "2",
		"SEED_MANAGER_PASSWORD": " manager-secret ",
		"SEED_WORKER_PASSWORD":  "worker-secret",
	}.get)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AppPort != "9090" || cfg.CookieSecure || cfg.SessionTTL != 2*time.Hour {
		t.Fatalf("%+v", cfg)
	}
	if cfg.SeedManagerPassword != "manager-secret" || cfg.SeedWorkerPassword != "worker-secret" {
		t.Fatalf("passwords: %q %q", cfg.SeedManagerPassword, cfg.SeedWorkerPassword)
	}
}

func TestLoadRejectsInvalid(t *testing.T) {
	base := map[string]string{"DATABASE_URL": "postgres://localhost/db"}
	cases := []map[string]string{
		{"DATABASE_URL": "   "},
		{"APP_PORT": "0"},
		{"APP_PORT": "abc"},
		{"APP_PORT": "70000"},
		{"APP_TIMEZONE": "Not/AZone"},
		{"COOKIE_SECURE": "yes"},
		{"SESSION_TTL_HOURS": "0"},
		{"SESSION_TTL_HOURS": "-1"},
		{"SESSION_TTL_HOURS": "12h"},
	}
	for _, override := range cases {
		env := map[string]string{}
		for k, v := range base {
			env[k] = v
		}
		for k, v := range override {
			env[k] = v
		}
		if _, err := load(mapGetenv(env).get); err == nil {
			t.Fatalf("expected error for %v", override)
		}
	}
}

type mapGetenv map[string]string

func (m mapGetenv) get(key string) string { return m[key] }
