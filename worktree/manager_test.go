package worktree

import (
	"testing"
)

func TestIsGitRepo(t *testing.T) {
	// This should be true when run from GWT directory (which is in git)
	result := IsGitRepo()
	if result == false {
		t.Error("Expected IsGitRepo to return true in git repository")
	}
}

func TestListWorktreesEmpty(t *testing.T) {
	// ListWorktrees should return empty slice or error in repo with no worktrees
	wts, err := ListWorktrees()
	if err != nil {
		t.Logf("ListWorktrees returned error (expected if no worktrees): %v", err)
		return
	}
	if wts == nil {
		t.Error("ListWorktrees returned nil slice")
	}
}
