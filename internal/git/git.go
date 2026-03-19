package git

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

func WorktreeAdd(ctx context.Context, repoDir, worktreeDir, branch string) error {
	cmd := exec.CommandContext(ctx, "git", "worktree", "add", worktreeDir, "-b", branch)
	cmd.Dir = repoDir
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git worktree add failed: %s: %w", string(output), err)
	}
	return nil
}

func WorktreeRemove(ctx context.Context, repoDir, worktreeDir string) error {
	cmd := exec.CommandContext(ctx, "git", "worktree", "remove", worktreeDir, "--force")
	cmd.Dir = repoDir
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git worktree remove failed: %s: %w", string(output), err)
	}
	return nil
}

func HasUncommittedChanges(ctx context.Context, workDir string) (bool, error) {
	cmd := exec.CommandContext(ctx, "git", "status", "--porcelain")
	cmd.Dir = workDir
	output, err := cmd.Output()
	if err != nil {
		return false, fmt.Errorf("git status failed: %w", err)
	}
	return strings.TrimSpace(string(output)) != "", nil
}

func CommitAll(ctx context.Context, workDir, message string) error {
	addCmd := exec.CommandContext(ctx, "git", "add", "-A")
	addCmd.Dir = workDir
	if output, err := addCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git add failed: %s: %w", string(output), err)
	}

	commitCmd := exec.CommandContext(ctx, "git", "commit", "-m", message)
	commitCmd.Dir = workDir
	if output, err := commitCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git commit failed: %s: %w", string(output), err)
	}
	return nil
}

func HasCommitsAhead(ctx context.Context, workDir, base string) (bool, error) {
	cmd := exec.CommandContext(ctx, "git", "log", base+"..HEAD", "--oneline")
	cmd.Dir = workDir
	output, err := cmd.Output()
	if err != nil {
		return false, fmt.Errorf("git log failed: %w", err)
	}
	return strings.TrimSpace(string(output)) != "", nil
}

func Push(ctx context.Context, workDir, branch string) error {
	cmd := exec.CommandContext(ctx, "git", "push", "origin", branch)
	cmd.Dir = workDir
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git push failed: %s: %w", string(output), err)
	}
	return nil
}
