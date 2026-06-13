package worktree

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// ListWorktrees runs git worktree list and returns worktree paths
func ListWorktrees() ([]string, error) {
	cmd := exec.Command("git", "worktree", "list", "--porcelain")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Dir = getGitDir()

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("failed to list worktrees: %w", err)
	}

	var worktrees []string
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	for i := 0; i < len(lines); i += 3 {
		if i >= len(lines) {
			break
		}
		parts := strings.Fields(lines[i])
		if len(parts) >= 2 && parts[0] == "worktree" {
			worktrees = append(worktrees, parts[1])
		}
	}
	return worktrees, nil
}

// AddWorktree creates a new git worktree
func AddWorktree(name, branch string) error {
	cmd := exec.Command("git", "worktree", "add", name, branch)
	cmd.Dir = getGitDir()
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to add worktree: %w", err)
	}
	return nil
}

// DeleteWorktree removes a git worktree
func DeleteWorktree(name string) error {
	cmd := exec.Command("git", "worktree", "remove", name)
	cmd.Dir = getGitDir()
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to delete worktree: %w", err)
	}
	return nil
}

// IsGitRepo checks if we're in a git repository
func IsGitRepo() bool {
	cmd := exec.Command("git", "rev-parse", "--git-dir")
	return cmd.Run() == nil
}

// getGitDir returns the git directory where gwt is invoked
func getGitDir() string {
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	if err := cmd.Run(); err != nil {
		return "."
	}
	return strings.TrimSpace(out.String())
}
