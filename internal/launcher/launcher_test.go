package launcher

import (
	"testing"
)

func TestFindClaude_Found(t *testing.T) {
	path, err := FindClaude()
	if err != nil {
		t.Skipf("claude not in PATH, skipping: %v", err)
	}
	if path == "" {
		t.Error("FindClaude returned empty path")
	}
}

func TestFindClaude_NotFound(t *testing.T) {
	t.Setenv("PATH", "/nonexistent")
	_, err := FindClaude()
	if err == nil {
		t.Error("expected error when claude not in PATH")
	}
}
