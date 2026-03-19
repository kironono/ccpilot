package github

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

type Client struct {
	repo string
}

func NewClient(repo string) *Client {
	return &Client{repo: repo}
}

func (c *Client) FetchIssues(ctx context.Context, label string) ([]Issue, error) {
	cmd := exec.CommandContext(ctx, "gh", "issue", "list",
		"--repo", c.repo,
		"--label", label,
		"--state", "open",
		"--json", "number,title,body,url,labels,state",
		"--limit", "100",
	)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("gh issue list failed: %w", err)
	}
	var issues []Issue
	if err := json.Unmarshal(output, &issues); err != nil {
		return nil, fmt.Errorf("parsing issues: %w", err)
	}
	return issues, nil
}

func (c *Client) CreatePullRequest(ctx context.Context, branch, title, body string) (string, error) {
	cmd := exec.CommandContext(ctx, "gh", "pr", "create",
		"--repo", c.repo,
		"--head", branch,
		"--title", title,
		"--body", body,
	)
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("gh pr create failed: %s", string(exitErr.Stderr))
		}
		return "", fmt.Errorf("gh pr create failed: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}
