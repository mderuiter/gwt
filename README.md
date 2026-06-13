# GWT - Git Worktree Manager

A fast, portable CLI tool for managing git worktrees with interactive selection and easy installation.

## Features

- 📋 List all available worktrees
- 🎯 Interactively select worktrees with fuzzy search (fzf)
- ✨ Create new worktrees
- 🗑️ Delete worktrees
- 🚀 Single portable binary

## Installation

### Prerequisites

- Go 1.19+
- `fzf` (for interactive selection)

### Option 1: Install to Home Directory (Recommended)

```bash
make install
```

This builds and installs to `~/bin/gwt`. Make sure `~/bin` is in your PATH:

```bash
# Add to ~/.zshrc or ~/.bashrc if not already present
export PATH="$HOME/bin:$PATH"
```

Then reload your shell:
```bash
source ~/.zshrc  # or source ~/.bashrc
gwt list
```

### Option 2: Install to System Directory

```bash
make build
sudo cp bin/gwt /usr/local/bin/gwt
```

## Usage

```bash
gwt                             # Select a worktree interactively (default)
gwt list                        # List all worktrees
gwt select                      # Explicitly open selector
gwt add <name> <branch>         # Create a new worktree
gwt delete <name>               # Delete a worktree
```

### Shell Integration

```bash
# Bash/Zsh - Simple usage
cd $(gwt)

# Or create an alias
alias cw='cd $(gwt)'
```

## Shell Alias Conflict

If you have an existing alias `alias gwt='git worktree'` in your shell config, either:
1. Remove the alias from `~/.zshrc` or `~/.bashrc`
2. Use the full path: `~/bin/gwt`
3. Rename the alias to something else: `alias gw='git worktree'`

## How It Works

- Runs `git worktree` commands in the directory where `gwt` is invoked
- Detects git root directory automatically
- Pipes worktree list to `fzf` for interactive selection
- Graceful error handling if fzf not installed
