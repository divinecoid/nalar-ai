package config

import (
	"errors"
	"os"
	"strconv"
)

type Config struct {
	Port             string
	DatabaseURL      string
	JWTSecret        string
	EncryptionKey    string // base64, 32 bytes: encrypts users' Anthropic keys at rest
	AnthropicModel   string
	FastModel        string // ANTHROPIC_MODEL_FAST: cheaper model for analysis+evaluation; empty = tiering off
	PricingJSON      string // NALAR_PRICING_JSON: optional price overrides per 1M tokens
	AnthropicBaseURL string
	AllowedOrigin    string
	TargetScore      int
	MaxRefine        int
	Mock             bool // dev only: offline mock improver, no Anthropic key needed
	TrustProxy       bool // NALAR_TRUST_PROXY: read the client IP from X-Forwarded-For (only behind a proxy that overwrites it)
}

func Load() (Config, error) {
	c := Config{
		Port:             get("PORT", "8080"),
		DatabaseURL:      get("DATABASE_URL", "postgres://nalar:nalar@localhost:5432/nalar?sslmode=disable"),
		JWTSecret:        get("NALAR_JWT_SECRET", ""),
		EncryptionKey:    get("NALAR_ENCRYPTION_KEY", ""),
		AnthropicModel:   get("ANTHROPIC_MODEL", "claude-sonnet-5-5"),
		FastModel:        get("ANTHROPIC_MODEL_FAST", ""),
		PricingJSON:      get("NALAR_PRICING_JSON", ""),
		AnthropicBaseURL: get("ANTHROPIC_BASE_URL", ""),
		AllowedOrigin:    get("ALLOWED_ORIGIN", "http://localhost:5173"),
		TargetScore:      getInt("NALAR_TARGET_SCORE", 90),
		MaxRefine:        getInt("NALAR_MAX_REFINE", 2),
		Mock:             get("NALAR_MOCK", "") == "true",
		TrustProxy:       get("NALAR_TRUST_PROXY", "") == "true",
	}
	if len(c.JWTSecret) < 32 {
		return c, errors.New("NALAR_JWT_SECRET wajib diisi, minimal 32 karakter")
	}
	if c.EncryptionKey == "" {
		return c, errors.New("NALAR_ENCRYPTION_KEY wajib diisi (base64 32 byte; buat dengan: go run ./cmd/keygen)")
	}
	return c, nil
}

func get(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func getInt(k string, def int) int {
	if n, err := strconv.Atoi(os.Getenv(k)); err == nil {
		return n
	}
	return def
}

// LoadStorage returns only what offline tools need to read encrypted data (database URL and the
// master key), without requiring the web server's session secret.
func LoadStorage() (dbURL, encryptionKey string, err error) {
	dbURL = get("DATABASE_URL", "postgres://nalar:nalar@localhost:5432/nalar?sslmode=disable")
	encryptionKey = get("NALAR_ENCRYPTION_KEY", "")
	if encryptionKey == "" {
		return "", "", errors.New("NALAR_ENCRYPTION_KEY wajib diisi (kunci master yang sama dengan server)")
	}
	return dbURL, encryptionKey, nil
}
