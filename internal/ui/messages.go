package ui

import (
	"github.com/kironono/ccpilot/internal/claude"
	"github.com/kironono/ccpilot/internal/github"
	"github.com/kironono/ccpilot/internal/task"
)

type tickMsg struct{}

type issuesMsg struct {
	issues []github.Issue
	err    error
}

type taskStatusMsg struct {
	issueNumber int
	newStatus   task.Status
	err         error
	info        string
}

type claudeOutputMsg struct {
	issueNumber int
	event       claude.StreamEvent
}

type claudeDoneMsg struct {
	issueNumber int
	err         error
}

type prCreatedMsg struct {
	issueNumber int
	prURL       string
	err         error
}

type worktreeReadyMsg struct {
	issueNumber int
	workDir     string
	err         error
}

type pushCompleteMsg struct {
	issueNumber int
	err         error
}
