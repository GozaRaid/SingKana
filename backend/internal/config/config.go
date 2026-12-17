// Package config loads and validates the backend configuration from
// environment variables. Nothing is hard-coded to localhost: every URL the
// app needs comes from the environment.
package config

import (
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// Config holds all runtime settings.
type Config struct {
	AppEnv              string // "dev" | "prod"
	Port                string
	PublicBaseURL       string
	SpotifyClientID     string
	SpotifyClientSecret string
	SpotifyRedirectURI  string
	RedisURL            string
	SessionSecret       []byte
	TokenEncKey         []byte // 32 bytes, AES-256-GCM
	TrustProxy          bool
	LRCLIBUserAgent     string
	LRCLIBBaseURL       string
}

// IsProd reports whether the app runs in production mode.
func (c *Config) IsProd() bool { return c.AppEnv == "prod" }

// Load reads the configuration from the process environment.
func Load() (*Config, error) { return LoadFrom(os.Getenv) }

// LoadFrom reads the configuration using the given lookup function, which
// makes it testable without touching the real environment.
func LoadFrom(getenv func(string) string) (*Config, error) {
	get := func(k string) string { return strings.TrimSpace(getenv(k)) }

	cfg := &Config{
		AppEnv:              strings.ToLower(get("APP_ENV")),
		Port:                get("PORT"),
		PublicBaseURL:       strings.TrimRight(get("PUBLIC_BASE_URL"), "/"),
		SpotifyClientID:     get("SPOTIFY_CLIENT_ID"),
		SpotifyClientSecret: get("SPOTIFY_CLIENT_SECRET"),
		SpotifyRedirectURI:  get("SPOTIFY_REDIRECT_URI"),
		RedisURL:            get("REDIS_URL"),
		LRCLIBUserAgent:     get("LRCLIB_USER_AGENT"),
		LRCLIBBaseURL:       strings.TrimRight(get("LRCLIB_BASE_URL"), "/"),
	}
	if cfg.AppEnv == "" {
		cfg.AppEnv = "dev"
	}
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	if cfg.LRCLIBUserAgent == "" {
		cfg.LRCLIBUserAgent = "SingKana/1.0"
	}
	if cfg.LRCLIBBaseURL == "" {
		cfg.LRCLIBBaseURL = "https://lrclib.net"
	}

	var errs []error
	if cfg.AppEnv != "dev" && cfg.AppEnv != "prod" {
		errs = append(errs, fmt.Errorf("APP_ENV must be \"dev\" or \"prod\", got %q", cfg.AppEnv))
	}
	if _, err := strconv.Atoi(cfg.Port); err != nil {
		errs = append(errs, fmt.Errorf("PORT must be a number, got %q", cfg.Port))
	}
	required := map[string]string{
		"PUBLIC_BASE_URL":       cfg.PublicBaseURL,
		"SPOTIFY_CLIENT_ID":     cfg.SpotifyClientID,
		"SPOTIFY_CLIENT_SECRET": cfg.SpotifyClientSecret,
		"SPOTIFY_REDIRECT_URI":  cfg.SpotifyRedirectURI,
		"REDIS_URL":             cfg.RedisURL,
	}
	for _, k := range []string{"PUBLIC_BASE_URL", "SPOTIFY_CLIENT_ID", "SPOTIFY_CLIENT_SECRET", "SPOTIFY_REDIRECT_URI", "REDIS_URL"} {
		if required[k] == "" {
			errs = append(errs, fmt.Errorf("%s is required", k))
		}
	}
	for _, k := range []string{"PUBLIC_BASE_URL", "SPOTIFY_REDIRECT_URI"} {
		if v := required[k]; v != "" {
			if u, err := url.Parse(v); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
				errs = append(errs, fmt.Errorf("%s must be an absolute http(s) URL, got %q", k, v))
			}
		}
	}

	var err error
	if cfg.SessionSecret, err = decodeKey("SESSION_SECRET", get("SESSION_SECRET"), 32); err != nil {
		errs = append(errs, err)
	}
	if cfg.TokenEncKey, err = decodeKey("TOKEN_ENC_KEY", get("TOKEN_ENC_KEY"), 32); err != nil {
		errs = append(errs, err)
	}

	if v := strings.ToLower(get("TRUST_PROXY")); v != "" {
		b, perr := strconv.ParseBool(v)
		if perr != nil {
			errs = append(errs, fmt.Errorf("TRUST_PROXY must be true or false, got %q", v))
		}
		cfg.TrustProxy = b
	}

	if len(errs) > 0 {
		return nil, fmt.Errorf("invalid configuration:\n  - %w", joinErrs(errs))
	}
	return cfg, nil
}

// decodeKey decodes a hex key and checks it has exactly n bytes.
func decodeKey(name, v string, n int) ([]byte, error) {
	if v == "" {
		return nil, fmt.Errorf("%s is required (generate with: openssl rand -hex %d)", name, n)
	}
	b, err := hex.DecodeString(v)
	if err != nil || len(b) != n {
		return nil, fmt.Errorf("%s must be %d bytes of hex (%d hex chars; generate with: openssl rand -hex %d)", name, n, n*2, n)
	}
	return b, nil
}

func joinErrs(errs []error) error {
	msgs := make([]string, len(errs))
	for i, e := range errs {
		msgs[i] = e.Error()
	}
	return errors.New(strings.Join(msgs, "\n  - "))
}
