package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

// ServerConfig comes from environment variables.
type ServerConfig struct {
	Addr          string
	DatabasePath  string
	DataDir       string
	MaxUploadSize int64
	TokenTTL      int64 // seconds; 0 = no expiry
}

func LoadServer() ServerConfig {
	return ServerConfig{
		Addr:          envOr("HOZON_SERVER_ADDR", ":8080"),
		DatabasePath:  envOr("HOZON_DATABASE_PATH", "./data/hozon.db"),
		DataDir:       envOr("HOZON_DATA_DIR", "./data"),
		MaxUploadSize: envInt64("HOZON_MAX_UPLOAD_SIZE", 10*1024*1024*1024),
		TokenTTL:      envInt64("HOZON_TOKEN_TTL", 0),
	}
}

func (c ServerConfig) SnapshotDir(userID, snapshotID string) string {
	return filepath.Join(c.DataDir, "users", userID, "snapshots", snapshotID+".tar.gz")
}

func (c ServerConfig) EnsureDirs() error {
	if err := os.MkdirAll(c.DataDir, 0o755); err != nil {
		return fmt.Errorf("create data dir: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(c.DatabasePath), 0o755); err != nil {
		return fmt.Errorf("create database dir: %w", err)
	}
	return nil
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envInt64(key string, def int64) int64 {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return def
	}
	return n
}
