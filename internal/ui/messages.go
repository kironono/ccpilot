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

type issuesCheckedMsg struct {
	issues       []github.Issue // PRなし → タスク作成対象
	withPR       []int          // PRあり → processed に入れる
	withPRIssues []github.Issue // PRあり → Skippedタスク作成対象
	candidates   []int          // 全候補（エラー時のロールバック用）
	err          error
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

type submenuActionMsg struct {
	action      string
	issueNumber int
}

type openBrowserMsg struct {
	err error
}

type fetchDoneDisplayMsg struct{}
