package launcher

import (
	"fmt"
	"os/exec"
	"syscall"
)

func FindClaude() (string, error) {
	path, err := exec.LookPath("claude")
	if err != nil {
		return "", fmt.Errorf("claude not found in PATH — install it from https://docs.anthropic.com/claude-code")
	}
	return path, nil
}

func Launch(claudePath string, args []string, env []string) error {
	return syscall.Exec(claudePath, args, env)
}
