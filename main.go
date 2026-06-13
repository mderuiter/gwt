package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/milanderuiter/gwt/ui"
	"github.com/milanderuiter/gwt/worktree"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)

	switch cmd {
	case "list":
		handleList()
	case "select":
		handleSelect()
	case "add":
		if len(os.Args) < 4 {
			fmt.Fprintf(os.Stderr, "Usage: gwt add <name> <branch>\n")
			os.Exit(1)
		}
		handleAdd(os.Args[2], os.Args[3])
	case "delete":
		if len(os.Args) < 3 {
			fmt.Fprintf(os.Stderr, "Usage: gwt delete <name>\n")
			os.Exit(1)
		}
		handleDelete(os.Args[2])
	case "help", "-h", "--help":
		printUsage()
		os.Exit(0)
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", cmd)
		printUsage()
		os.Exit(1)
	}

	_ = fs
}

func handleList() {
	if !worktree.IsGitRepo() {
		fmt.Fprintf(os.Stderr, "Error: not in a git repository\n")
		os.Exit(1)
	}
	wts, err := worktree.ListWorktrees()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing worktrees: %v\n", err)
		os.Exit(1)
	}
	if len(wts) == 0 {
		fmt.Println("No worktrees found")
		return
	}
	for _, wt := range wts {
		fmt.Println(wt)
	}
}

func handleSelect() {
	if !worktree.IsGitRepo() {
		fmt.Fprintf(os.Stderr, "Error: not in a git repository\n")
		os.Exit(1)
	}
	wts, err := worktree.ListWorktrees()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing worktrees: %v\n", err)
		os.Exit(1)
	}

	selected, err := ui.SelectWorktree(wts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(selected)
}

func handleAdd(name, branch string) {
	if !worktree.IsGitRepo() {
		fmt.Fprintf(os.Stderr, "Error: not in a git repository\n")
		os.Exit(1)
	}
	err := worktree.AddWorktree(name, branch)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✓ Created worktree: %s\n", name)
}

func handleDelete(name string) {
	if !worktree.IsGitRepo() {
		fmt.Fprintf(os.Stderr, "Error: not in a git repository\n")
		os.Exit(1)
	}
	err := worktree.DeleteWorktree(name)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✓ Deleted worktree: %s\n", name)
}

func printUsage() {
	fmt.Fprintf(os.Stderr, `GWT - Git Worktree Manager

Usage:
  gwt list                        List all worktrees
  gwt select                      Select a worktree (with fzf)
  gwt add <name> <branch>         Create a new worktree
  gwt delete <name>               Delete a worktree
`)
}
