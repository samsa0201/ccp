package profile

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/samsa0201/ccp/internal/config"
)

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

	for k, v := range p.Env {
		envMap[k] = v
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
