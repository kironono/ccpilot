# CCPilot

A CLI tool that automatically processes GitHub Issues. It monitors GitHub Issues and uses Claude Code to automatically implement solutions and create PRs.

## Project Stack

- **Language:** Go 1.26.1
- **Module:** `github.com/kironono/ccpilot`
- **Main dependencies:** bubbletea (TUI), bubbles (UI components), lipgloss (styling), go-runewidth (character width calculation), cobra (CLI framework)
- **External CLI dependencies:** `gh` (GitHub CLI), `claude` (Claude Code CLI)

## Directory Structure

```
main.go                        # Entry point (delegates to cmd.Execute)
internal/
  cmd/root.go                  # Cobra root command, flag definitions, prerequisites
  config/config.go             # Configuration loading and git repository detection
  claude/                      # Claude Code CLI execution and stream processing
    claude.go                  # Runner: execute claude CLI with prompts
    stream.go                  # JSON stream event extraction and formatting
    types.go                   # Data structure definitions
  github/                      # GitHub API (via gh CLI)
    github.go                  # Issue fetching, PR creation
    types.go                   # Issue/PR data structures
  git/git.go                   # Git operations (worktree create/remove, commit, push)
  task/types.go                # Task state management (Pending -> Running -> Completed/Failed)
  ui/                          # BubbleTea-based terminal UI
    app.go                     # Main Model (Init/Update/View)
    keys.go                    # Key binding definitions
    messages.go                # BubbleTea message types
    styles.go                  # lipgloss style definitions
    components/
      colors.go                # Shared color constants for UI components
      issuedetail.go           # Issue detail display panel
      issuetable.go            # Issue list table
      scrollbar.go             # Scrollbar component
      submenu.go               # Submenu component
      taskdetail.go            # Task detail and log panel
```

## Build and Run

```bash
# Build
go build -o ccpilot .

# Build with version injection
go build -ldflags "-X github.com/kironono/ccpilot/internal/cmd.Version=v0.1.0 \
  -X github.com/kironono/ccpilot/internal/cmd.Commit=$(git rev-parse --short HEAD) \
  -X github.com/kironono/ccpilot/internal/cmd.Date=$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  -o ccpilot .

# Run (inside a GitHub repository)
./ccpilot
./ccpilot --interval 30s --label "ai-ready" --concurrency 2
./ccpilot -i 30s -l "ai-ready" -c 2   # Short flags
./ccpilot --version                     # Show version
./ccpilot --help                        # Show help
```

## Prerequisites

- `gh` CLI must be installed and authenticated
- `claude` CLI (Claude Code) must be installed

## Workflow

1. Verify `gh` and `claude` are available
2. Auto-detect git repository root and GitHub repository name
3. Periodically poll for Issues with the specified label (default: `ai-ready`)
4. Create a git worktree for each new Issue (branch: `ai/issue-{number}`)
5. Run Claude Code CLI to implement the Issue
6. Commit, push changes, and create a PR
7. Display real-time progress in TUI

## Coding Conventions

- Wrap and return errors with `fmt.Errorf`
- Use `os/exec` for external command execution
- Follow BubbleTea's Cmd pattern for UI messaging
