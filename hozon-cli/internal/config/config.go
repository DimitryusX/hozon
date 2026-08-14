package config

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// CLIConfig is stored on disk after server / login / register.
type CLIConfig struct {
	ServerURL string `json:"server_url"`
	Token     string `json:"token"`
}

func ConfigDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "hozon"), nil
}

func ConfigPath() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

func LoadCLI() (*CLIConfig, error) {
	path, err := ConfigPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg CLIConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// LoadOrEmpty returns config or an empty config if the file does not exist.
func LoadOrEmpty() (*CLIConfig, error) {
	cfg, err := LoadCLI()
	if err != nil {
		if os.IsNotExist(err) {
			return &CLIConfig{}, nil
		}
		return nil, err
	}
	return cfg, nil
}

func SaveCLI(cfg *CLIConfig) error {
	dir, err := ConfigDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	path := filepath.Join(dir, "config.json")
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// NormalizeServerURL trims trailing slashes and validates http(s) URL.
func NormalizeServerURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimRight(raw, "/")
	if raw == "" {
		return "", fmt.Errorf("server URL is required")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", fmt.Errorf("server URL must look like https://hozon.cloud or http://localhost:8080")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("server URL scheme must be http or https")
	}
	return raw, nil
}

// SetServerURL writes server_url, preserving an existing token.
func SetServerURL(serverURL string) error {
	normalized, err := NormalizeServerURL(serverURL)
	if err != nil {
		return err
	}
	cfg, err := LoadOrEmpty()
	if err != nil {
		return err
	}
	cfg.ServerURL = normalized
	return SaveCLI(cfg)
}

func ClearToken() error {
	cfg, err := LoadCLI()
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	cfg.Token = ""
	return SaveCLI(cfg)
}
