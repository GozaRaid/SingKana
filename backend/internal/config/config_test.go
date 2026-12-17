package config

import (
	"strings"
	"testing"
)

func validEnv() map[string]string {
	return map[string]string{
		"APP_ENV":               "dev",
		"PORT":                  "8080",
		"PUBLIC_BASE_URL":       "http://127.0.0.1:3000/",
		"SPOTIFY_CLIENT_ID":     "id",
		"SPOTIFY_CLIENT_SECRET": "secret",
		"SPOTIFY_REDIRECT_URI":  "http://127.0.0.1:3000/api/auth/callback",
		"REDIS_URL":             "redis://redis:6379/0",
		"SESSION_SECRET":        strings.Repeat("ab", 32),
		"TOKEN_ENC_KEY":         strings.Repeat("cd", 32),
		"TRUST_PROXY":           "false",
	}
}

func TestLoadValid(t *testing.T) {
	env := validEnv()
	cfg, err := LoadFrom(func(k string) string { return env[k] })
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.PublicBaseURL != "http://127.0.0.1:3000" {
		t.Errorf("trailing slash not trimmed: %q", cfg.PublicBaseURL)
	}
	if len(cfg.TokenEncKey) != 32 || cfg.IsProd() {
		t.Errorf("bad parsed config: %+v", cfg)
	}
	if cfg.LRCLIBBaseURL != "https://lrclib.net" {
		t.Errorf("default LRCLIB base URL not applied: %q", cfg.LRCLIBBaseURL)
	}
}

func TestLoadMissingAndInvalid(t *testing.T) {
	env := validEnv()
	delete(env, "SPOTIFY_CLIENT_ID")
	env["TOKEN_ENC_KEY"] = "tooshort"
	env["APP_ENV"] = "staging"
	_, err := LoadFrom(func(k string) string { return env[k] })
	if err == nil {
		t.Fatal("expected error")
	}
	for _, want := range []string{"SPOTIFY_CLIENT_ID is required", "TOKEN_ENC_KEY must be 32 bytes", "APP_ENV must be"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
}
