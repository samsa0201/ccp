package profile

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/samsa0201/ccp/internal/config"
)

// isAnthropicBaseURL reports whether baseURL points at the official Anthropic
// API. Everything else (OpenRouter, 9router, self-hosted proxies, Ollama, …)
// is treated as a router that only understands Authorization: Bearer. (The
// official API also accepts Bearer, so misclassifying an official endpoint
// as a router still works — the translation is only a fallback.)
func isAnthropicBaseURL(baseURL string) bool {
	if baseURL == "" {
		return true
	}
	// Bare hosts ("api.anthropic.com") parse as a path with no scheme.
	u, err := url.Parse(baseURL)
	if err != nil || u.Host == "" {
		u, err = url.Parse("https://" + baseURL)
		if err != nil {
			return false
		}
	}
	host := u.Hostname()
	return host == "api.anthropic.com" || strings.HasSuffix(host, ".api.anthropic.com")
}

// translateAPIKey converts a profile-set ANTHROPIC_API_KEY into the
// ANTHROPIC_AUTH_TOKEN form most non-Anthropic routers require.
//
// Claude Code sends ANTHROPIC_API_KEY as the "x-api-key" header (the official
// Anthropic scheme), but OpenRouter-style gateways — 9router, llm.binvest.vn,
// self-hosted proxies — only accept "Authorization: Bearer", which is what
// ANTHROPIC_AUTH_TOKEN produces. Sending x-api-key to such a gateway gets a
// 401 "Unauthorized" that Claude Code surfaces as "apikey invalid".
//
// A profile that sets ANTHROPIC_API_KEY with a non-Anthropic base URL gets
// ANTHROPIC_AUTH_TOKEN set to the same value and ANTHROPIC_API_KEY removed,
// so Claude Code authenticates with the Bearer header instead. An explicit
// ANTHROPIC_AUTH_TOKEN in the profile always wins. Only profile-set keys are
// rewritten; keys inherited from the shell are untouched (though the caller
// drops ANTHROPIC_API_KEY from the inherited env when translation happens,
// since it would otherwise conflict with the Bearer token).
//
// It reports whether a translation was performed.
func translateAPIKey(profileEnv, inherited map[string]string) bool {
	apiKey := profileEnv["ANTHROPIC_API_KEY"]
	if apiKey == "" {
		return false
	}
	if _, hasToken := profileEnv["ANTHROPIC_AUTH_TOKEN"]; hasToken {
		return false
	}
	baseURL := profileEnv["ANTHROPIC_BASE_URL"]
	if baseURL == "" {
		baseURL = inherited["ANTHROPIC_BASE_URL"]
	}
	if isAnthropicBaseURL(baseURL) {
		return false
	}
	profileEnv["ANTHROPIC_AUTH_TOKEN"] = apiKey
	delete(profileEnv, "ANTHROPIC_API_KEY")
	return true
}

func BuildEnv(p config.Profile) []string {
	if len(p.Env) == 0 {
		return os.Environ()
	}

	envMap := map[string]string{}
	for _, e := range os.Environ() {
		parts := strings.SplitN(e, "=", 2)
		if len(parts) == 2 {
			envMap[parts[0]] = parts[1]
		}
	}

	profileEnv := make(map[string]string, len(p.Env))
	for k, v := range p.Env {
		profileEnv[k] = v
	}
	translated := translateAPIKey(profileEnv, envMap)

	for k, v := range profileEnv {
		envMap[k] = v
	}
	if translated {
		// The profile deliberately targets a router with a Bearer token;
		// drop any inherited ANTHROPIC_API_KEY so Claude Code can't fall
		// back to the x-api-key header and get 401'd.
		delete(envMap, "ANTHROPIC_API_KEY")
	}

	env := make([]string, 0, len(envMap))
	for k, v := range envMap {
		env = append(env, k+"="+v)
	}
	return env
}

func BuildArgs(p config.Profile, extraArgs []string) []string {
	args := []string{"claude"}
	args = append(args, p.Flags...)
	args = append(args, extraArgs...)
	return args
}

func ResolveWorkingDir(dir string) (string, error) {
	if dir == "" {
		return "", nil
	}

	if strings.HasPrefix(dir, "~/") || dir == "~" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("expanding ~: %w", err)
		}
		dir = filepath.Join(home, dir[1:])
	}

	dir = filepath.Clean(dir)

	info, err := os.Stat(dir)
	if err != nil {
		return "", fmt.Errorf("working_dir %q: %w", dir, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("working_dir %q is not a directory", dir)
	}

	return dir, nil
}
