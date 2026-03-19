package config

import (
	"flag"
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

func Load() (*Config, error) {
	cfg := &Config{
		Label:         "ai-ready",
		PollInterval:  60 * time.Second,
		MaxConcurrent: 1,
	}

	flag.DurationVar(&cfg.PollInterval, "interval", cfg.PollInterval, "Polling interval")
	flag.StringVar(&cfg.Label, "label", cfg.Label, "Issue label to monitor")
	flag.IntVar(&cfg.MaxConcurrent, "concurrency", cfg.MaxConcurrent, "Max concurrent tasks")
	flag.Parse()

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
