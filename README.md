# GWT - Git Worktree Manager

A small Bash CLI for managing git worktrees with interactive selection and easy installation.

## Features

- List all available worktrees
- Interactively select worktrees with `fzf` and see the worktree name and path
- Create new worktrees
- Delete worktrees
- Single portable script

## Installation

### Install with the installer script

Install GWT with the installer script:

```bash
curl -fsSL https://raw.githubusercontent.com/mderuiter/gwt/main/install.sh | GWT_REPO=mderuiter/gwt bash
```

To pin a specific release:

```bash
curl -fsSL https://raw.githubusercontent.com/mderuiter/gwt/main/install.sh | GWT_REPO=mderuiter/gwt GWT_VERSION=v1.0.0 bash
```

The installer downloads GWT into `~/.local/bin/gwt` by default.

Requires Bash 3.2+, `git`, and `fzf`.

## Usage

```bash
gwt                             # Select a worktree interactively (default)
gwt list                        # List all worktrees
gwt select                      # Explicitly open selector
gwt add <name>                  # Create a new worktree and branch
gwt delete [name]               # Delete a worktree, or choose interactively if omitted
```

## How It Works

- Runs `git worktree` commands in the repository where `gwt` is invoked
- Detects the git root automatically
- Pipes worktree list to `fzf` for interactive selection
- Shows a clear error if `fzf` is not installed
