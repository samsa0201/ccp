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

	found := envMapOf(t, BuildEnv(p))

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

// envMapOf converts an env slice to a map, dropping entries whose value is
// empty (BuildEnv inherits the test runner's ambient ANTHROPIC_* variables;
// tests neutralise them by setting them to "" via t.Setenv, which leaves the
// key present in os.Environ() but empty — that should read as absent).
func envMapOf(t *testing.T, env []string) map[string]string {
	t.Helper()
	found := map[string]string{}
	for _, e := range env {
		parts := strings.SplitN(e, "=", 2)
		if len(parts) == 2 && parts[1] != "" {
			found[parts[0]] = parts[1]
		}
	}
	return found
}

func TestBuildEnv_AuthTranslation(t *testing.T) {
	tests := []struct {
		name      string
		env       map[string]string
		wantKey   string // expected value of ANTHROPIC_API_KEY; "" + keepKey=false means absent
		wantToken string // expected value of ANTHROPIC_AUTH_TOKEN; "" + keepToken=false means absent
		keepKey   bool
		keepToken bool
	}{
		{
			name: "router base URL translates key to auth token",
			env: map[string]string{
				"ANTHROPIC_API_KEY":  "sk-test-secret",
				"ANTHROPIC_BASE_URL": "http://localhost:20127/v1",
			},
			wantToken: "sk-test-secret", keepToken: true,
		},
		{
			name: "official Anthropic base URL keeps API key",
			env: map[string]string{
				"ANTHROPIC_API_KEY":  "sk-test-secret",
				"ANTHROPIC_BASE_URL": "https://api.anthropic.com",
			},
			wantKey: "sk-test-secret", keepKey: true,
		},
		{
			name: "bare anthropic host keeps API key",
			env: map[string]string{
				"ANTHROPIC_API_KEY":  "sk-test-secret",
				"ANTHROPIC_BASE_URL": "api.anthropic.com",
			},
			wantKey: "sk-test-secret", keepKey: true,
		},
		{
			name: "empty base URL keeps API key",
			env: map[string]string{
				"ANTHROPIC_API_KEY": "sk-test-secret",
			},
			wantKey: "sk-test-secret", keepKey: true,
		},
		{
			name: "explicit auth token wins and keeps API key",
			env: map[string]string{
				"ANTHROPIC_API_KEY":    "sk-test-secret",
				"ANTHROPIC_AUTH_TOKEN": "explicit-token",
				"ANTHROPIC_BASE_URL":   "http://localhost:20127/v1",
			},
			wantKey: "sk-test-secret", keepKey: true,
			wantToken: "explicit-token", keepToken: true,
		},
		{
			name: "no API key, no translation",
			env: map[string]string{
				"ANTHROPIC_BASE_URL": "http://localhost:20127/v1",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Isolate from the test runner's ambient environment: neutralise
			// any inherited ANTHROPIC_* variable, then set each profile key
			// to its profile value.
			for _, k := range []string{
				"ANTHROPIC_API_KEY",
				"ANTHROPIC_AUTH_TOKEN",
				"ANTHROPIC_BASE_URL",
				"ANTHROPIC_MODEL",
				"ANTHROPIC_DEFAULT_HAIKU_MODEL",
				"ANTHROPIC_DEFAULT_OPUS_MODEL",
				"ANTHROPIC_DEFAULT_SONNET_MODEL",
			} {
				t.Setenv(k, "")
			}
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			env := envMapOf(t, BuildEnv(config.Profile{Env: tc.env}))

			gotKey, keyPresent := env["ANTHROPIC_API_KEY"]
			if tc.keepKey {
				if !keyPresent || gotKey != tc.wantKey {
					t.Errorf("ANTHROPIC_API_KEY = %q (present=%v), want %q", gotKey, keyPresent, tc.wantKey)
				}
			} else if keyPresent {
				t.Errorf("ANTHROPIC_API_KEY should be absent, got %q", gotKey)
			}

			gotToken, tokenPresent := env["ANTHROPIC_AUTH_TOKEN"]
			if tc.keepToken {
				if !tokenPresent || gotToken != tc.wantToken {
					t.Errorf("ANTHROPIC_AUTH_TOKEN = %q (present=%v), want %q", gotToken, tokenPresent, tc.wantToken)
				}
			} else if tokenPresent {
				t.Errorf("ANTHROPIC_AUTH_TOKEN should be absent, got %q", gotToken)
			}
		})
	}
}

func TestBuildEnv_TranslationDropsInheritedAPIKey(t *testing.T) {
	// When translation runs, any inherited ANTHROPIC_API_KEY must be dropped
	// from the final env — otherwise Claude Code could still send the
	// x-api-key header (which routers reject with 401) alongside the Bearer
	// token. This is the real-world failure mode the translation exists to
	// prevent.
	t.Setenv("ANTHROPIC_API_KEY", "inherited-key")

	p := config.Profile{
		Env: map[string]string{
			"ANTHROPIC_API_KEY":  "profile-key",
			"ANTHROPIC_BASE_URL": "http://localhost:20127/v1",
		},
	}
	env := envMapOf(t, BuildEnv(p))

	if got := env["ANTHROPIC_AUTH_TOKEN"]; got != "profile-key" {
		t.Errorf("ANTHROPIC_AUTH_TOKEN = %q, want %q (profile key should win over inherited token)", got, "profile-key")
	}
	if _, ok := env["ANTHROPIC_API_KEY"]; ok {
		t.Errorf("ANTHROPIC_API_KEY should be absent after translation, got %q", env["ANTHROPIC_API_KEY"])
	}
}

func TestIsAnthropicBaseURL(t *testing.T) {
	cases := []struct {
		base string
		want bool
	}{
		{"https://api.anthropic.com", true},
		{"https://api.anthropic.com/v1", true},
		{"api.anthropic.com", true},
		{"https://us.api.anthropic.com", true},
		{"", true},
		{"http://localhost:20127/v1", false},
		{"https://openrouter.ai/api/v1", false},
		{"http://llm.binvest.vn/v1", false},
		{"https://api.anthropic.com.evil.com", false},
	}
	for _, c := range cases {
		if got := isAnthropicBaseURL(c.base); got != c.want {
			t.Errorf("isAnthropicBaseURL(%q) = %v, want %v", c.base, got, c.want)
		}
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
