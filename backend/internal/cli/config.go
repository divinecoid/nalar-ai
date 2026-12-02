// Package cli implements the `nalar` command-line tool: install Skills from the NALAR
// library into Claude Code's skills directory, safely and verifiably.
package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	Server string `json:"server"`
	Token  string `json:"token"`
}

func configPath() (string, error) {
	d, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "nalar", "config.json"), nil
}

// LoadConfig reads the config file; NALAR_SERVER / NALAR_TOKEN override it.
func LoadConfig() (Config, error) {
	var c Config
	if p, err := configPath(); err == nil {
		if b, err := os.ReadFile(p); err == nil {
			_ = json.Unmarshal(b, &c)
		}
	}
	if v := os.Getenv("NALAR_SERVER"); v != "" {
		c.Server = v
	}
	if v := os.Getenv("NALAR_TOKEN"); v != "" {
		c.Token = v
	}
	if c.Server == "" || c.Token == "" {
		return c, errors.New("belum login. Jalankan: nalar login --server <url>")
	}
	srv, err := NormalizeServer(c.Server)
	if err != nil {
		return c, err
	}
	c.Server = srv
	return c, nil
}

// SaveConfig stores credentials with owner-only permissions (0600; on Windows the user profile ACL applies).
func SaveConfig(c Config) error {
	p, err := configPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(c, "", "  ")
	return os.WriteFile(p, b, 0o600)
}

func DeleteConfig() error {
	p, err := configPath()
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// NormalizeServer rejects URLs that would send the token insecurely: plain http is allowed
// only for loopback hosts. Credentials in the URL and non-http(s) schemes are refused.
func NormalizeServer(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("URL server tidak valid: %q", raw)
	}
	if u.User != nil {
		return "", errors.New("URL server tidak boleh memuat user/password")
	}
	switch u.Scheme {
	case "https":
	case "http":
		h := u.Hostname()
		if h != "localhost" && h != "127.0.0.1" && h != "::1" {
			return "", errors.New("http hanya diizinkan untuk localhost; gunakan https agar token tidak terkirim tanpa enkripsi")
		}
	default:
		return "", errors.New("URL server harus http(s)")
	}
	return strings.TrimRight(u.Scheme+"://"+u.Host+u.Path, "/"), nil
}
