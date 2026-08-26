package tui

import (
	"strings"
	"testing"
)

func values(overrides map[string]string) []string {
	vals := make([]string, len(addFormFields))
	// defaults: name, desc, base URL, key filled
	vals[0] = "myprofile"
	vals[1] = "My profile"
	vals[2] = "http://localhost:20127/v1"
	vals[3] = "sk-test-secret"
	for k, v := range overrides {
		idx := -1
		for i, f := range addFormFields {
			if strings.Contains(strings.ToLower(f.label), k) {
				idx = i
				break
			}
		}
		if idx >= 0 {
			vals[idx] = v
		}
	}
	return vals
}

func TestParseAddForm_Basic(t *testing.T) {
	name, p, err := parseAddForm(values(nil))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name != "myprofile" {
		t.Errorf("name = %q, want %q", name, "myprofile")
	}
	if p.Description != "My profile" {
		t.Errorf("description = %q, want %q", p.Description, "My profile")
	}
	if p.Env["ANTHROPIC_BASE_URL"] != "http://localhost:20127/v1" {
		t.Errorf("base URL = %q", p.Env["ANTHROPIC_BASE_URL"])
	}
	if p.Env["ANTHROPIC_API_KEY"] != "sk-test-secret" {
		t.Errorf("API key = %q", p.Env["ANTHROPIC_API_KEY"])
	}
}

func TestParseAddForm_RequiredMissing(t *testing.T) {
	cases := []struct {
		name string
		key  string
	}{
		{"missing name", "name"},
		{"missing base URL", "base url"},
		{"missing api key", "api key"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, _, err := parseAddForm(values(map[string]string{c.key: ""}))
			if err == nil {
				t.Fatalf("expected error for missing %s", c.key)
			}
			if !strings.Contains(err.Error(), "required") {
				t.Errorf("error %q should mention required", err)
			}
		})
	}
}

func TestParseAddForm_InvalidName(t *testing.T) {
	_, _, err := parseAddForm(values(map[string]string{"name": "has space"}))
	if err == nil {
		t.Fatal("expected error for name with space")
	}
}

func TestParseAddForm_ModelDefaults(t *testing.T) {
	name, p, err := parseAddForm(values(map[string]string{"model": "mymodel"}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name != "myprofile" {
		t.Errorf("name = %q", name)
	}
	// tiers default to main model
	for _, key := range []string{
		"ANTHROPIC_DEFAULT_OPUS_MODEL",
		"ANTHROPIC_DEFAULT_SONNET_MODEL",
		"ANTHROPIC_DEFAULT_HAIKU_MODEL",
	} {
		if p.Env[key] != "mymodel" {
			t.Errorf("%s = %q, want %q", key, p.Env[key], "mymodel")
		}
	}
}

func TestParseAddForm_FlagsAndWorkDir(t *testing.T) {
	_, p, err := parseAddForm(values(map[string]string{
		"flags":       "--effort high --model opus",
		"working dir": "~/projects",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(p.Flags) != 4 || p.Flags[0] != "--effort" || p.Flags[3] != "opus" {
		t.Errorf("flags = %v", p.Flags)
	}
	if p.WorkingDir != "~/projects" {
		t.Errorf("working dir = %q", p.WorkingDir)
	}
}

func TestParseAddForm_OptionalEmpty(t *testing.T) {
	_, p, err := parseAddForm(values(map[string]string{
		"description": "",
		"model":       "",
		"flags":       "",
		"working dir": "",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Description != "" {
		t.Errorf("description = %q, want empty", p.Description)
	}
	if p.WorkingDir != "" {
		t.Errorf("working dir = %q, want empty", p.WorkingDir)
	}
	if len(p.Flags) != 0 {
		t.Errorf("flags = %v, want empty", p.Flags)
	}
	// Env should still have base URL + API key; no model keys.
	if _, ok := p.Env["ANTHROPIC_MODEL"]; ok {
		t.Errorf("ANTHROPIC_MODEL should be absent when empty")
	}
}

func TestParseAddForm_ModelExplicit(t *testing.T) {
	_, p, err := parseAddForm(values(map[string]string{
		"opus":   "opus-model",
		"sonnet": "sonnet-model",
		"haiku":  "haiku-model",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Env["ANTHROPIC_DEFAULT_OPUS_MODEL"] != "opus-model" {
		t.Errorf("opus = %q", p.Env["ANTHROPIC_DEFAULT_OPUS_MODEL"])
	}
	if p.Env["ANTHROPIC_DEFAULT_SONNET_MODEL"] != "sonnet-model" {
		t.Errorf("sonnet = %q", p.Env["ANTHROPIC_DEFAULT_SONNET_MODEL"])
	}
	if p.Env["ANTHROPIC_DEFAULT_HAIKU_MODEL"] != "haiku-model" {
		t.Errorf("haiku = %q", p.Env["ANTHROPIC_DEFAULT_HAIKU_MODEL"])
	}
}
