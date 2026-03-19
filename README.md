# ccpilot

A CLI tool that automatically resolves GitHub Issues. It monitors Issues with a specified label and uses Claude Code to automatically implement, commit, and create PRs.

## Prerequisites

- [Go](https://golang.org/) 1.26.1 or later
- [gh](https://cli.github.com/) (GitHub CLI) - must be authenticated
- [claude](https://claude.ai/claude-code) (Claude Code CLI)

## Installation

```bash
go build -o ccpilot ./
```

## Usage

```bash
./ccpilot [options]
```

### Options

| Flag | Default | Description |
|---|---|---|
| `-label` | `ai-ready` | GitHub Issue label to monitor |
| `-interval` | `60s` | Polling interval for Issues |
| `-concurrency` | `1` | Maximum number of concurrent tasks |

### Examples

```bash
# Run with default settings
./ccpilot

# Run with custom settings
./ccpilot -label "ai-ready" -interval 30s -concurrency 2
```

## How It Works

1. Periodically fetches GitHub Issues with the specified label
2. Creates a git worktree for each Issue under `.ccpilot-workspaces/`
3. Runs Claude Code with the Issue content as the prompt
4. If changes are made, commits, pushes, and automatically creates a PR

### Task Statuses

| Status | Description |
|---|---|
| Pending | Waiting to be processed |
| Preparing | Creating worktree |
| Running | Executing Claude Code |
| Committing | Committing changes |
| CreatingPR | Creating a pull request |
| Completed | Successfully finished |
| Failed | An error occurred |
| Skipped | Skipped because a PR already exists |

## TUI

A terminal UI is displayed while running.

- **Left pane**: Issue list and statuses
- **Right pane**: Execution log for the selected task

### Key Bindings

| Key | Action |
|---|---|
| `↑` / `k` | Move cursor up |
| `↓` / `j` | Move cursor down |
| `Tab` | Switch pane |
| `Enter` | Open actions |
| `Esc` | Close |
| `r` | Refresh |
| `PgUp` / `PgDn` | Page up / Page down |
| `?` | Help |
| `q` / `Ctrl+C` | Quit |

## License

MIT
