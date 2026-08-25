package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigDir_XDGSet(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/tmp/test-xdg")
	got := ConfigDir()
	want := "/tmp/test-xdg/ccp"
	if got != want {
		t.Errorf("ConfigDir() = %q, want %q", got, want)
	}
}

func TestConfigDir_XDGUnset(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "")
	home, _ := os.UserHomeDir()
	got := ConfigDir()
	want := filepath.Join(home, ".config", "ccp")
	if got != want {
		t.Errorf("ConfigDir() = %q, want %q", got, want)
	}
}

func TestConfigFile(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/tmp/test-xdg")
	got := ConfigFile()
	want := "/tmp/test-xdg/ccp/profiles.yaml"
	if got != want {
		t.Errorf("ConfigFile() = %q, want %q", got, want)
	}
}

func TestLoadAndSave(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)

	cfg := &Config{
		Profiles: map[string]Profile{
			"default": {Description: "Default Claude"},
			"custom": {
				Description: "Custom model",
				Env:         map[string]string{"ANTHROPIC_BASE_URL": "https://example.com"},
				Flags:       []string{"--effort", "high"},
				WorkingDir:  "~/projects",
			},
		},
	}

	if err := Save(cfg); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	loaded, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if len(loaded.Profiles) != 2 {
		t.Fatalf("expected 2 profiles, got %d", len(loaded.Profiles))
	}

	custom := loaded.Profiles["custom"]
	if custom.Description != "Custom model" {
		t.Errorf("Description = %q, want %q", custom.Description, "Custom model")
	}
	if custom.Env["ANTHROPIC_BASE_URL"] != "https://example.com" {
		t.Errorf("Env ANTHROPIC_BASE_URL = %q, want %q", custom.Env["ANTHROPIC_BASE_URL"], "https://example.com")
	}
	if len(custom.Flags) != 2 || custom.Flags[0] != "--effort" {
		t.Errorf("Flags = %v, want [--effort high]", custom.Flags)
	}
	if custom.WorkingDir != "~/projects" {
		t.Errorf("WorkingDir = %q, want %q", custom.WorkingDir, "~/projects")
	}
}

func TestEnsureDefault_CreatesFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)

	if err := EnsureDefault(); err != nil {
		t.Fatalf("EnsureDefault() error: %v", err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() after EnsureDefault error: %v", err)
	}

	p, ok := cfg.Profiles["default"]
	if !ok {
		t.Fatal("expected 'default' profile to exist")
	}
	if p.Description == "" {
		t.Error("default profile should have a description")
	}
}

func TestEnsureDefault_DoesNotOverwrite(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)

	cfg := &Config{
		Profiles: map[string]Profile{
			"myprofile": {Description: "My custom"},
		},
	}
	if err := Save(cfg); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	if err := EnsureDefault(); err != nil {
		t.Fatalf("EnsureDefault() error: %v", err)
	}

	loaded, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if _, ok := loaded.Profiles["myprofile"]; !ok {
		t.Error("EnsureDefault overwrote existing config")
	}
}
