package config

import (
	"strings"
	"testing"
)

func TestDefaultDatabaseAndUTC(t *testing.T) {
	t.Setenv("DB_NAME", "")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DBName != "cyberguard" {
		t.Fatalf("database = %q", cfg.DBName)
	}
	if !strings.Contains(cfg.DSN(), "loc=UTC") {
		t.Fatalf("DSN must use UTC: %s", cfg.DSN())
	}
}
