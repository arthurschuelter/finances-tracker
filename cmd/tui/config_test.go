package main

import (
	"testing"

	"github.com/arthurschuelter/plutus/internal/i18n"
)

func TestParseConfig(t *testing.T) {
	cfg, err := parseConfig([]string{"-api", "http://example.test", "-lang", "pt-BR"})
	if err != nil {
		t.Fatalf("parseConfig: %v", err)
	}
	if cfg.apiURL != "http://example.test" {
		t.Errorf("apiURL = %q", cfg.apiURL)
	}
	if cfg.locale != i18n.LocalePTBR {
		t.Errorf("locale = %q, want %q", cfg.locale, i18n.LocalePTBR)
	}
}

func TestParseConfigDefaults(t *testing.T) {
	t.Setenv("LANG", "pt_BR.UTF-8")
	cfg, err := parseConfig(nil)
	if err != nil {
		t.Fatalf("parseConfig: %v", err)
	}
	if cfg.apiURL != "http://localhost:8080" {
		t.Errorf("apiURL = %q", cfg.apiURL)
	}
	if cfg.locale != i18n.LocalePTBR {
		t.Errorf("locale = %q, want %q", cfg.locale, i18n.LocalePTBR)
	}
}
