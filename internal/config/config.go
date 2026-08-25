package config

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Profile struct {
	Description string            `yaml:"description"`
	Env         map[string]string `yaml:"env,omitempty"`
	Flags       []string          `yaml:"flags,omitempty"`
	WorkingDir  string            `yaml:"working_dir,omitempty"`
}

type Config struct {
	Profiles map[string]Profile `yaml:"profiles"`
}

func Load() (*Config, error) {
	data, err := os.ReadFile(ConfigFile())
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	if cfg.Profiles == nil {
		cfg.Profiles = make(map[string]Profile)
	}

	return &cfg, nil
}

func Save(cfg *Config) error {
	dir := ConfigDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("creating config dir: %w", err)
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshaling config: %w", err)
	}

	if err := os.WriteFile(ConfigFile(), data, 0600); err != nil {
		return fmt.Errorf("writing config: %w", err)
	}

	return nil
}

func EnsureDefault() error {
	path := ConfigFile()
	if _, err := os.Stat(path); err == nil {
		return nil
	}

	cfg := &Config{
		Profiles: map[string]Profile{
			"default": {Description: "Default Claude (current subscription)"},
		},
	}

	return Save(cfg)
}

func ProfileNames(cfg *Config) []string {
	names := make([]string, 0, len(cfg.Profiles))
	for name := range cfg.Profiles {
		names = append(names, name)
	}
	return names
}

func (c *Config) AddProfile(name string, p Profile) error {
	if _, exists := c.Profiles[name]; exists {
		return fmt.Errorf("profile %q already exists, use edit instead", name)
	}
	c.Profiles[name] = p
	return nil
}

func (c *Config) RemoveProfile(name string) error {
	if _, exists := c.Profiles[name]; !exists {
		return fmt.Errorf("profile %q not found", name)
	}
	delete(c.Profiles, name)
	return nil
}

func (c *Config) HasProfile(name string) bool {
	_, ok := c.Profiles[name]
	return ok
}

func ValidateProfileName(name string) error {
	if name == "" {
		return fmt.Errorf("profile name cannot be empty")
	}
	for _, c := range name {
		if c == ' ' || c == '/' || c == '\\' {
			return fmt.Errorf("profile name cannot contain spaces or slashes")
		}
	}
	return nil
}

func OpenInEditor(path string) error {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "vi"
	}
	cmd := exec.Command(editor, path)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func WriteProfileToTemp(name string, p Profile) (string, error) {
	data, err := yaml.Marshal(map[string]Profile{name: p})
	if err != nil {
		return "", err
	}

	tmpFile := filepath.Join(os.TempDir(), fmt.Sprintf("ccp-edit-%s.yaml", name))
	if err := os.WriteFile(tmpFile, data, 0644); err != nil {
		return "", err
	}
	return tmpFile, nil
}

func ReadProfileFromFile(path string) (string, Profile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", Profile{}, err
	}

	var profiles map[string]Profile
	if err := yaml.Unmarshal(data, &profiles); err != nil {
		return "", Profile{}, fmt.Errorf("parsing profile: %w", err)
	}

	if len(profiles) != 1 {
		return "", Profile{}, fmt.Errorf("expected exactly one profile in file, found %d", len(profiles))
	}

	for name, p := range profiles {
		return name, p, nil
	}
	return "", Profile{}, fmt.Errorf("no profile found in file")
}
