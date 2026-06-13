# GWT - Git Worktree Manager

A small Bash CLI for managing git worktrees with interactive selection and easy installation.

## Features

- List all available worktrees
- Interactively select worktrees with `fzf` and see the worktree name and path
- Create new worktrees
- Delete worktrees
- Single portable script

## Installation

### Prerequisites

- Bash 3.2+
- `git`
- `fzf` for interactive selection

### Option 1: Install to Home Directory (Recommended)

```bash
make install
```

This installs the script to `~/.local/bin/gwt`. Make sure `~/.local/bin` is in your PATH:

```bash
# Add to ~/.zshrc or ~/.bashrc if not already present
export PATH="$HOME/.local/bin:$PATH"
```

Then reload your shell:

```bash
source ~/.zshrc  # or source ~/.bashrc
gwt list
```

### Option 2: Install to System Directory

```bash
sudo install -m 755 gwt /usr/local/bin/gwt
```

## Usage

```bash
gwt                             # Select a worktree interactively (default)
gwt list                        # List all worktrees
gwt select                      # Explicitly open selector
gwt add <name>                  # Create a new worktree and branch
gwt delete [name]               # Delete a worktree, or choose interactively if omitted
```

### Shell Integration

```bash
# Bash/Zsh - Simple usage
cd "$(gwt)"

# Or create an alias
alias cw='cd "$(gwt)"'
```

## Shell Alias Conflict

If you have an existing alias `alias gwt='git worktree'` in your shell config, either:
1. Remove the alias from `~/.zshrc` or `~/.bashrc`
2. Use the full path: `~/.local/bin/gwt`
3. Rename the alias to something else: `alias gw='git worktree'`

## How It Works

- Runs `git worktree` commands in the repository where `gwt` is invoked
- Detects the git root automatically
- Pipes worktree list to `fzf` for interactive selection
- Shows a clear error if `fzf` is not installed
