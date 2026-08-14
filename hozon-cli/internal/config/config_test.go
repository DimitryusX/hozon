package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/DimitryusX/hozon/hozon-cli/internal/config"
)

func TestNormalizeServerURL(t *testing.T) {
	got, err := config.NormalizeServerURL(" http://localhost:8080/ ")
	if err != nil {
		t.Fatal(err)
	}
	if got != "http://localhost:8080" {
		t.Fatalf("got %q", got)
	}
	if _, err := config.NormalizeServerURL("localhost:8080"); err == nil {
		t.Fatal("expected error without scheme")
	}
}

func TestSetServerURLPreservesToken(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	// UserConfigDir on Linux uses XDG_CONFIG_HOME; on other OS may differ.
	// Force via overriding is hard — write through SaveCLI after chdir trick:
	// Instead call SaveCLI then SetServerURL using real UserConfigDir under temp by setting HOME.
	home := t.TempDir()
	t.Setenv("HOME", home)
	// macOS uses HOME/Library; Linux uses XDG or HOME/.config
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))

	if err := config.SaveCLI(&config.CLIConfig{
		ServerURL: "http://old.example:8080",
		Token:     "hoz_keep",
	}); err != nil {
		t.Fatal(err)
	}
	if err := config.SetServerURL("https://new.example"); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadCLI()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ServerURL != "https://new.example" {
		t.Fatalf("url=%q", cfg.ServerURL)
	}
	if cfg.Token != "hoz_keep" {
		t.Fatalf("token lost: %q", cfg.Token)
	}
	_ = os.RemoveAll(home)
}
