package ui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/kironono/ccpilot/internal/claude"
	"github.com/kironono/ccpilot/internal/config"
	"github.com/kironono/ccpilot/internal/git"
	"github.com/kironono/ccpilot/internal/github"
	"github.com/kironono/ccpilot/internal/task"
	"github.com/kironono/ccpilot/internal/ui/components"
)

type Model struct {
	config     config.Config
	ghClient   *github.Client
	tasks      []*task.Task
	processing map[int]struct{}
	processed  map[int]struct{}

	issueList  components.IssueList
	taskDetail components.TaskDetail
	spinner    spinner.Model

	activePane int
	width      int
	height     int
	lastErr    error
	lastPoll   time.Time
	quitting   bool
	showHelp   bool

	cancelFuncs   map[int]context.CancelFunc
	claudeEvents  map[int]<-chan claude.StreamEvent
	claudeErrors  map[int]<-chan error
}

func NewModel(cfg config.Config) Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))

	return Model{
		config:      cfg,
		ghClient:    github.NewClient(cfg.Repo),
		tasks:       make([]*task.Task, 0),
		processing:  make(map[int]struct{}),
		processed:   make(map[int]struct{}),
		issueList:   components.NewIssueList(),
		taskDetail:  components.NewTaskDetail(),
		spinner:     s,
		cancelFuncs:  make(map[int]context.CancelFunc),
		claudeEvents: make(map[int]<-chan claude.StreamEvent),
		claudeErrors: make(map[int]<-chan error),
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		tickCmd(),
		fetchIssuesCmd(m.ghClient, m.config.Label),
		m.spinner.Tick,
	)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keys.Quit):
			m.quitting = true
			for _, cancel := range m.cancelFuncs {
				cancel()
			}
			return m, tea.Quit

		case key.Matches(msg, keys.Tab):
			m.activePane = (m.activePane + 1) % 2

		case key.Matches(msg, keys.Help):
			m.showHelp = !m.showHelp

		case key.Matches(msg, keys.Refresh):
			cmds = append(cmds, fetchIssuesCmd(m.ghClient, m.config.Label))

		case key.Matches(msg, keys.Up):
			if m.activePane == 0 {
				m.issueList.MoveUp()
				if t := m.issueList.TaskAtCursor(); t != nil {
					m.taskDetail.SetTask(t)
				}
			} else {
				m.taskDetail.ScrollUp()
			}

		case key.Matches(msg, keys.Down):
			if m.activePane == 0 {
				m.issueList.MoveDown()
				if t := m.issueList.TaskAtCursor(); t != nil {
					m.taskDetail.SetTask(t)
				}
			} else {
				m.taskDetail.ScrollDown()
			}

		case key.Matches(msg, keys.PageUp):
			if m.activePane == 1 {
				m.taskDetail.PageUp()
			}

		case key.Matches(msg, keys.PageDown):
			if m.activePane == 1 {
				m.taskDetail.PageDown()
			}

		case key.Matches(msg, keys.Enter):
			if m.activePane == 0 {
				idx := m.issueList.Select()
				if idx >= 0 && idx < len(m.tasks) {
					m.taskDetail.SetTask(m.tasks[idx])
				}
			}
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.updateLayout()

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		cmds = append(cmds, cmd)

	case tickMsg:
		m.lastPoll = time.Now()
		cmds = append(cmds,
			tea.Tick(m.config.PollInterval, func(time.Time) tea.Msg { return tickMsg{} }),
			fetchIssuesCmd(m.ghClient, m.config.Label),
		)

	case issuesMsg:
		if msg.err != nil {
			m.lastErr = msg.err
		} else {
			m.lastErr = nil
			cmds = append(cmds, m.processNewIssues(msg.issues)...)
		}
		m.issueList.SetTasks(m.tasks)

	case worktreeReadyMsg:
		t := m.findTask(msg.issueNumber)
		if t == nil {
			break
		}
		if msg.err != nil {
			t.Status = task.Failed
			t.Error = msg.err
			t.Log = append(t.Log, fmt.Sprintf("Worktree setup failed: %s", msg.err))
			delete(m.processing, msg.issueNumber)
			m.processed[msg.issueNumber] = struct{}{}
			cmds = append(cmds, m.startNextPending()...)
		} else {
			t.WorkDir = msg.workDir
			t.Status = task.Running
			t.Log = append(t.Log, "Starting Claude Code...")
			cmds = append(cmds, m.runClaude(t))
		}
		m.issueList.SetTasks(m.tasks)

	case claudeOutputMsg:
		t := m.findTask(msg.issueNumber)
		if t == nil {
			break
		}
		line, _ := claude.ExtractDisplayText(msg.event)
		if line != "" {
			t.Log = append(t.Log, line)
			m.taskDetail.AppendLog(msg.issueNumber, line)
		}
		if ch, ok := m.claudeEvents[msg.issueNumber]; ok {
			cmds = append(cmds, listenClaudeCmd(msg.issueNumber, ch, m.claudeErrors[msg.issueNumber]))
		}

	case claudeDoneMsg:
		delete(m.claudeEvents, msg.issueNumber)
		delete(m.claudeErrors, msg.issueNumber)
		t := m.findTask(msg.issueNumber)
		if t == nil {
			break
		}
		if msg.err != nil {
			t.Status = task.Failed
			t.Error = msg.err
			t.Log = append(t.Log, fmt.Sprintf("Claude failed: %s", msg.err))
			delete(m.processing, msg.issueNumber)
			m.processed[msg.issueNumber] = struct{}{}
			delete(m.cancelFuncs, msg.issueNumber)
			cmds = append(cmds, m.startNextPending()...)
		} else {
			t.Status = task.Committing
			t.Log = append(t.Log, "Claude done. Checking for uncommitted changes...")
			cmds = append(cmds, m.commitAndPush(t))
		}
		m.issueList.SetTasks(m.tasks)

	case pushCompleteMsg:
		t := m.findTask(msg.issueNumber)
		if t == nil {
			break
		}
		if msg.err != nil {
			t.Status = task.Failed
			t.Error = msg.err
			t.Log = append(t.Log, fmt.Sprintf("Push failed: %s", msg.err))
			delete(m.processing, msg.issueNumber)
			m.processed[msg.issueNumber] = struct{}{}
			cmds = append(cmds, m.startNextPending()...)
		} else {
			t.Status = task.CreatingPR
			t.Log = append(t.Log, "Creating pull request...")
			cmds = append(cmds, m.createPR(t))
		}
		m.issueList.SetTasks(m.tasks)

	case prCreatedMsg:
		t := m.findTask(msg.issueNumber)
		if t == nil {
			break
		}
		if msg.err != nil {
			t.Status = task.Failed
			t.Error = msg.err
			t.Log = append(t.Log, fmt.Sprintf("PR creation failed: %s", msg.err))
		} else {
			t.Status = task.Completed
			t.PRURL = msg.prURL
			t.CompletedAt = time.Now()
			t.Log = append(t.Log, fmt.Sprintf("PR created: %s", msg.prURL))
		}
		delete(m.processing, msg.issueNumber)
		m.processed[msg.issueNumber] = struct{}{}
		delete(m.cancelFuncs, msg.issueNumber)
		m.issueList.SetTasks(m.tasks)
		cmds = append(cmds, m.startNextPending()...)

	case taskStatusMsg:
		t := m.findTask(msg.issueNumber)
		if t != nil {
			t.Status = msg.newStatus
			if msg.err != nil {
				t.Error = msg.err
			}
			if msg.info != "" {
				t.Log = append(t.Log, msg.info)
			}
			m.issueList.SetTasks(m.tasks)
		}
	}

	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	if m.quitting {
		return "Shutting down...\n"
	}

	if m.width == 0 || m.height == 0 {
		return "Initializing..."
	}

	header := m.viewHeader()
	statusBar := m.viewStatusBar()
	help := ""
	if m.showHelp {
		help = m.viewHelp()
	}

	mainHeight := m.height - 3
	if m.showHelp {
		mainHeight -= 2
	}
	if mainHeight < 3 {
		mainHeight = 3
	}

	leftWidth := m.width * 2 / 5
	if leftWidth < 20 {
		leftWidth = 20
	}
	rightWidth := m.width - leftWidth

	m.issueList.SetSize(leftWidth-2, mainHeight-2)
	m.taskDetail.SetSize(rightWidth-2, mainHeight-2)

	leftContent := m.issueList.View()
	rightContent := m.taskDetail.View()

	var leftPane, rightPane string
	if m.activePane == 0 {
		leftPane = activePaneStyle.Width(leftWidth - 2).Height(mainHeight - 2).Render(leftContent)
		rightPane = paneStyle.Width(rightWidth - 2).Height(mainHeight - 2).Render(rightContent)
	} else {
		leftPane = paneStyle.Width(leftWidth - 2).Height(mainHeight - 2).Render(leftContent)
		rightPane = activePaneStyle.Width(rightWidth - 2).Height(mainHeight - 2).Render(rightContent)
	}

	mainArea := lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)

	parts := []string{header, mainArea, statusBar}
	if help != "" {
		parts = append(parts, help)
	}

	return lipgloss.JoinVertical(lipgloss.Left, parts...)
}

func (m *Model) updateLayout() {
	leftWidth := m.width * 2 / 5
	rightWidth := m.width - leftWidth
	mainHeight := m.height - 3
	m.issueList.SetSize(leftWidth-2, mainHeight-2)
	m.taskDetail.SetSize(rightWidth-2, mainHeight-2)
}

func (m Model) viewHeader() string {
	hasRunning := false
	for _, t := range m.tasks {
		if t.Status == task.Running || t.Status == task.Preparing ||
			t.Status == task.Committing || t.Status == task.CreatingPR {
			hasRunning = true
			break
		}
	}

	var indicator string
	if hasRunning {
		indicator = m.spinner.View() + " "
	}

	title := fmt.Sprintf("%sccpilot - monitoring %s", indicator, m.config.Repo)
	return headerStyle.Width(m.width).Render(title)
}

func (m Model) viewStatusBar() string {
	summary := m.issueList.Summary()

	var pollInfo string
	if !m.lastPoll.IsZero() {
		elapsed := time.Since(m.lastPoll)
		remaining := m.config.PollInterval - elapsed
		if remaining < 0 {
			remaining = 0
		}
		pollInfo = fmt.Sprintf("Next poll: %ds", int(remaining.Seconds()))
	} else {
		pollInfo = "Polling..."
	}

	var errInfo string
	if m.lastErr != nil {
		errInfo = fmt.Sprintf(" | Error: %s", m.lastErr)
	}

	status := fmt.Sprintf("%s | %s%s", pollInfo, summary, errInfo)
	return statusBarStyle.Width(m.width).Render(status)
}

func (m Model) viewHelp() string {
	help := "↑/↓: navigate | tab: switch pane | r: refresh | enter: select | pgup/pgdn: scroll | q: quit | ?: toggle help"
	return helpStyle.Render(help)
}

func (m *Model) processNewIssues(issues []github.Issue) []tea.Cmd {
	var cmds []tea.Cmd
	for _, issue := range issues {
		if _, ok := m.processed[issue.Number]; ok {
			continue
		}
		if _, ok := m.processing[issue.Number]; ok {
			continue
		}
		found := false
		for _, t := range m.tasks {
			if t.Issue.Number == issue.Number {
				found = true
				break
			}
		}
		if found {
			continue
		}

		t := task.NewTask(issue)
		m.tasks = append(m.tasks, t)

		runningCount := len(m.processing)
		if runningCount < m.config.MaxConcurrent {
			m.processing[issue.Number] = struct{}{}
			t.Status = task.Preparing
			t.StartedAt = time.Now()
			t.Log = append(t.Log, fmt.Sprintf("Starting task for issue #%d: %s", issue.Number, issue.Title))
			cmds = append(cmds, m.prepareWorktree(t))
		}
	}

	if len(m.tasks) > 0 && m.issueList.SelectedIndex() == -1 {
		m.issueList.Select()
		m.taskDetail.SetTask(m.tasks[0])
	}

	return cmds
}

func (m *Model) startNextPending() []tea.Cmd {
	var cmds []tea.Cmd
	if len(m.processing) >= m.config.MaxConcurrent {
		return cmds
	}
	for _, t := range m.tasks {
		if t.Status == task.Pending {
			m.processing[t.Issue.Number] = struct{}{}
			t.Status = task.Preparing
			t.StartedAt = time.Now()
			t.Log = append(t.Log, fmt.Sprintf("Starting task for issue #%d: %s", t.Issue.Number, t.Issue.Title))
			cmds = append(cmds, m.prepareWorktree(t))
			if len(m.processing) >= m.config.MaxConcurrent {
				break
			}
		}
	}
	return cmds
}

func (m *Model) findTask(issueNumber int) *task.Task {
	for _, t := range m.tasks {
		if t.Issue.Number == issueNumber {
			return t
		}
	}
	return nil
}

func tickCmd() tea.Cmd {
	return func() tea.Msg {
		return tickMsg{}
	}
}

func fetchIssuesCmd(client *github.Client, label string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		issues, err := client.FetchIssues(ctx, label)
		return issuesMsg{issues: issues, err: err}
	}
}

func (m *Model) prepareWorktree(t *task.Task) tea.Cmd {
	issueNumber := t.Issue.Number
	repoDir := m.config.RepoDir
	return func() tea.Msg {
		workDir := filepath.Join(m.config.WorkDir, fmt.Sprintf("issue-%d", issueNumber))
		if err := os.MkdirAll(m.config.WorkDir, 0o755); err != nil {
			return worktreeReadyMsg{issueNumber: issueNumber, err: err}
		}

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()

		// Clean up existing worktree if present
		_ = git.WorktreeRemove(ctx, repoDir, workDir)

		branch := fmt.Sprintf("ai/issue-%d", issueNumber)
		if err := git.WorktreeAdd(ctx, repoDir, workDir, branch); err != nil {
			return worktreeReadyMsg{issueNumber: issueNumber, err: err}
		}
		t.Branch = branch

		return worktreeReadyMsg{issueNumber: issueNumber, workDir: workDir}
	}
}

func (m *Model) runClaude(t *task.Task) tea.Cmd {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	m.cancelFuncs[t.Issue.Number] = cancel

	prompt := claude.BuildPrompt(t.Issue.Number, t.Issue.Title, t.Issue.Body)
	runner := claude.NewRunner(t.WorkDir, prompt)
	events, errCh := runner.Run(ctx)

	m.claudeEvents[t.Issue.Number] = events
	m.claudeErrors[t.Issue.Number] = errCh

	return listenClaudeCmd(t.Issue.Number, events, errCh)
}

func listenClaudeCmd(issueNumber int, events <-chan claude.StreamEvent, errCh <-chan error) tea.Cmd {
	return func() tea.Msg {
		for {
			select {
			case event, ok := <-events:
				if !ok {
					// Channel closed, process is done
					select {
					case err := <-errCh:
						return claudeDoneMsg{issueNumber: issueNumber, err: err}
					default:
						return claudeDoneMsg{issueNumber: issueNumber}
					}
				}
				line, _ := claude.ExtractDisplayText(event)
				if line != "" {
					return claudeOutputMsg{issueNumber: issueNumber, event: event}
				}
				// Skip non-displayable events and continue reading
			case err := <-errCh:
				// Error received, drain remaining events
				for range events {
				}
				return claudeDoneMsg{issueNumber: issueNumber, err: err}
			}
		}
	}
}

func (m *Model) commitAndPush(t *task.Task) tea.Cmd {
	issueNumber := t.Issue.Number
	workDir := t.WorkDir
	branch := t.Branch
	issueTitle := t.Issue.Title

	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()

		hasChanges, err := git.HasUncommittedChanges(ctx, workDir)
		if err != nil {
			return pushCompleteMsg{issueNumber: issueNumber, err: err}
		}

		if hasChanges {
			msg := fmt.Sprintf("feat: %s (fixes #%d)", issueTitle, issueNumber)
			if err := git.CommitAll(ctx, workDir, msg); err != nil {
				return pushCompleteMsg{issueNumber: issueNumber, err: err}
			}
		}

		if err := git.Push(ctx, workDir, branch); err != nil {
			return pushCompleteMsg{issueNumber: issueNumber, err: err}
		}

		return pushCompleteMsg{issueNumber: issueNumber}
	}
}

func (m *Model) createPR(t *task.Task) tea.Cmd {
	issueNumber := t.Issue.Number
	branch := t.Branch
	title := fmt.Sprintf("feat: %s", t.Issue.Title)
	body := fmt.Sprintf("Resolves #%d\n\nAutonomously generated by ccpilot using Claude Code.", issueNumber)

	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
		defer cancel()
		prURL, err := m.ghClient.CreatePullRequest(ctx, branch, title, body)
		return prCreatedMsg{issueNumber: issueNumber, prURL: prURL, err: err}
	}
}

func (m Model) hasRunningTasks() bool {
	for _, t := range m.tasks {
		s := t.Status
		if s == task.Running || s == task.Preparing || s == task.Committing || s == task.CreatingPR {
			return true
		}
	}
	return false
}
