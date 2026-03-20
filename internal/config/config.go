package config

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type Config struct {
	Repo          string
	RepoDir       string
	DefaultBranch string
	PollInterval  time.Duration
	Label         string
	WorkDir       string
	MaxConcurrent int
}

func Load(pollInterval time.Duration, label string, maxConcurrent int) (*Config, error) {
	cfg := &Config{
		PollInterval:  pollInterval,
		Label:         label,
		MaxConcurrent: maxConcurrent,
	}

	repoDir, err := detectGitRoot()
	if err != nil {
		return nil, fmt.Errorf("not a git repository: %w", err)
	}
	cfg.RepoDir = repoDir

	repo, err := detectRepoName(repoDir)
	if err != nil {
		return nil, fmt.Errorf("cannot detect GitHub repository: %w", err)
	}
	cfg.Repo = repo

	defaultBranch, err := detectDefaultBranch(repoDir)
	if err != nil {
		return nil, fmt.Errorf("cannot detect default branch: %w", err)
	}
	cfg.DefaultBranch = defaultBranch

	cfg.WorkDir = filepath.Join(repoDir, ".ccpilot-workspaces")

	return cfg, nil
}

func detectGitRoot() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git rev-parse failed: %w", err)
	}
	root := strings.TrimSpace(string(output))
	if root == "" {
		return "", fmt.Errorf("empty git root")
	}
	return root, nil
}

func detectDefaultBranch(repoDir string) (string, error) {
	cmd := exec.Command("gh", "repo", "view", "--json", "defaultBranchRef", "-q", ".defaultBranchRef.name")
	cmd.Dir = repoDir
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to detect default branch: %w", err)
	}
	branch := strings.TrimSpace(string(output))
	if branch == "" {
		return "main", nil
	}
	return branch, nil
}

func detectRepoName(repoDir string) (string, error) {
	cmd := exec.Command("gh", "repo", "view", "--json", "nameWithOwner", "-q", ".nameWithOwner")
	cmd.Dir = repoDir
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to detect repository: %w", err)
	}
	repo := strings.TrimSpace(string(output))
	if repo == "" {
		return "", fmt.Errorf("empty repository name")
	}
	return repo, nil
}
