package config

import (
	"os"
	"path/filepath"
)

func ConfigDir() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "ccp")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "ccp")
}

func ConfigFile() string {
	return filepath.Join(ConfigDir(), "profiles.yaml")
}
