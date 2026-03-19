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
		"--json", "number,title,body,url,labels,state,author,createdAt",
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

func (c *Client) HasLinkedPullRequests(ctx context.Context, issueNumber int) (bool, error) {
	parts := strings.SplitN(c.repo, "/", 2)
	if len(parts) != 2 {
		return false, fmt.Errorf("invalid repo format: %s", c.repo)
	}
	owner, name := parts[0], parts[1]

	query := `query($owner: String!, $repo: String!, $number: Int!) {
		repository(owner: $owner, name: $repo) {
			issue(number: $number) {
				closedByPullRequestsReferences(first: 1) {
					totalCount
				}
			}
		}
	}`

	cmd := exec.CommandContext(ctx, "gh", "api", "graphql",
		"-F", fmt.Sprintf("owner=%s", owner),
		"-F", fmt.Sprintf("repo=%s", name),
		"-F", fmt.Sprintf("number=%d", issueNumber),
		"-f", fmt.Sprintf("query=%s", query),
	)
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return false, fmt.Errorf("gh api graphql failed: %s", string(exitErr.Stderr))
		}
		return false, fmt.Errorf("gh api graphql failed: %w", err)
	}

	var result struct {
		Data struct {
			Repository struct {
				Issue struct {
					ClosedByPullRequestsReferences struct {
						TotalCount int `json:"totalCount"`
					} `json:"closedByPullRequestsReferences"`
				} `json:"issue"`
			} `json:"repository"`
		} `json:"data"`
	}
	if err := json.Unmarshal(output, &result); err != nil {
		return false, fmt.Errorf("parsing graphql response: %w", err)
	}

	return result.Data.Repository.Issue.ClosedByPullRequestsReferences.TotalCount > 0, nil
}

func (c *Client) CreatePullRequest(ctx context.Context, base, branch, title, body string) (string, error) {
	cmd := exec.CommandContext(ctx, "gh", "pr", "create",
		"--repo", c.repo,
		"--base", base,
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
