package ui

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// SelectWorktree uses fzf to interactively select a worktree path
func SelectWorktree(worktrees []string) (string, error) {
	if len(worktrees) == 0 {
		return "", fmt.Errorf("no worktrees available")
	}

	if len(worktrees) == 1 {
		return worktrees[0], nil
	}

	// Check if fzf is installed
	if !isFzfInstalled() {
		return "", fmt.Errorf("fzf not found: install it or pipe worktrees manually")
	}

	input := strings.Join(worktrees, "\n")
	cmd := exec.Command("fzf", "--preview", "echo {}", "--height", "50%")
	cmd.Stdin = strings.NewReader(input)

	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		if err.Error() == "exit status 1" {
			return "", fmt.Errorf("no selection made")
		}
		return "", fmt.Errorf("fzf error: %w", err)
	}

	selected := strings.TrimSpace(out.String())
	if selected == "" {
		return "", fmt.Errorf("no selection made")
	}
	return selected, nil
}

func isFzfInstalled() bool {
	cmd := exec.Command("which", "fzf")
	return cmd.Run() == nil
}

