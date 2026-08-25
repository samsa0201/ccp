package profile

import (
	"os"
	"strings"
	"testing"

	"github.com/samsa0201/ccp/internal/config"
)

func TestBuildEnv_OverlaysProfileEnv(t *testing.T) {
	t.Setenv("EXISTING_VAR", "original")

	p := config.Profile{
		Env: map[string]string{
			"EXISTING_VAR":       "overridden",
			"ANTHROPIC_BASE_URL": "https://example.com",
		},
	}

	env := BuildEnv(p)

	found := map[string]string{}
	for _, e := range env {
		parts := strings.SplitN(e, "=", 2)
		if len(parts) == 2 {
			found[parts[0]] = parts[1]
		}
	}

	if found["EXISTING_VAR"] != "overridden" {
		t.Errorf("EXISTING_VAR = %q, want %q", found["EXISTING_VAR"], "overridden")
	}
	if found["ANTHROPIC_BASE_URL"] != "https://example.com" {
		t.Errorf("ANTHROPIC_BASE_URL = %q, want %q", found["ANTHROPIC_BASE_URL"], "https://example.com")
	}
}

func TestBuildEnv_EmptyProfile(t *testing.T) {
	p := config.Profile{}
	env := BuildEnv(p)
	osEnv := os.Environ()
	if len(env) != len(osEnv) {
		t.Errorf("expected %d env vars, got %d", len(osEnv), len(env))
	}
}

func TestBuildArgs_WithFlags(t *testing.T) {
	p := config.Profile{
		Flags: []string{"--effort", "high", "--model", "opus"},
	}
	args := BuildArgs(p, []string{"-p", "hello"})
	want := []string{"claude", "--effort", "high", "--model", "opus", "-p", "hello"}
	if len(args) != len(want) {
		t.Fatalf("args len = %d, want %d: %v", len(args), len(want), args)
	}
	for i, a := range args {
		if a != want[i] {
			t.Errorf("args[%d] = %q, want %q", i, a, want[i])
		}
	}
}

func TestBuildArgs_NoFlags(t *testing.T) {
	p := config.Profile{}
	args := BuildArgs(p, nil)
	if len(args) != 1 || args[0] != "claude" {
		t.Errorf("args = %v, want [claude]", args)
	}
}

func TestResolveWorkingDir_ExpandsTilde(t *testing.T) {
	home, _ := os.UserHomeDir()
	got, err := ResolveWorkingDir("~/")
	if err != nil {
		t.Fatalf("ResolveWorkingDir error: %v", err)
	}
	if got != home {
		t.Errorf("got %q, want %q", got, home)
	}
}

func TestResolveWorkingDir_InvalidDir(t *testing.T) {
	_, err := ResolveWorkingDir("/nonexistent/path/that/doesnt/exist")
	if err == nil {
		t.Error("expected error for nonexistent dir")
	}
}

func TestResolveWorkingDir_Empty(t *testing.T) {
	got, err := ResolveWorkingDir("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "" {
		t.Errorf("got %q, want empty", got)
	}
}
