package ui

import (
	"context"
	"crypto/rand"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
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

	issueTable  components.IssueTable
	issueDetail components.IssueDetail
	taskDetail  components.TaskDetail
	submenu     components.Submenu
	spinner     spinner.Model

	activePane        int // 0: table, 1: issue detail, 2: claude log
	submenuTargetTask *task.Task
	width      int
	height     int
	lastErr     error
	lastPoll    time.Time
	fetching    bool
	fetchDoneAt time.Time
	quitting    bool
	showHelp    bool

	cancelFuncs  map[int]context.CancelFunc
	claudeEvents map[int]<-chan claude.StreamEvent
	claudeErrors map[int]<-chan error
}

func NewModel(cfg config.Config) Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(components.ColorWarning)

	return Model{
		config:       cfg,
		ghClient:     github.NewClient(cfg.Repo),
		tasks:        make([]*task.Task, 0),
		processing:   make(map[int]struct{}),
		processed:    make(map[int]struct{}),
		issueTable:   components.NewIssueTable(),
		issueDetail:  components.NewIssueDetail(),
		taskDetail:   components.NewTaskDetail(),
		submenu:      components.NewSubmenu(),
		spinner:      s,
		fetching:     true,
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
		// When submenu is visible, handle submenu-specific keys
		if m.submenu.IsVisible() {
			switch {
			case key.Matches(msg, keys.Up):
				m.submenu.MoveUp()
			case key.Matches(msg, keys.Down):
				m.submenu.MoveDown()
			case key.Matches(msg, keys.Enter):
				item := m.submenu.Selected()
				targetTask := m.submenuTargetTask
				m.submenu.Hide()
				m.submenuTargetTask = nil
				if targetTask != nil {
					cmds = append(cmds, m.execSubmenuAction(item.Action, targetTask))
				}
			case key.Matches(msg, keys.Escape), key.Matches(msg, keys.Quit):
				m.submenu.Hide()
				m.submenuTargetTask = nil
			}
			return m, tea.Batch(cmds...)
		}

		switch {
		case key.Matches(msg, keys.Quit):
			m.quitting = true
			for _, cancel := range m.cancelFuncs {
				cancel()
			}
			return m, tea.Quit

		case key.Matches(msg, keys.Tab):
			m.activePane = (m.activePane + 1) % 3

		case key.Matches(msg, keys.Help):
			m.showHelp = !m.showHelp
			m.updateLayout()

		case key.Matches(msg, keys.Refresh):
			m.fetching = true
			m.lastPoll = time.Now()
			cmds = append(cmds, fetchIssuesCmd(m.ghClient, m.config.Label))

		case key.Matches(msg, keys.Up):
			switch m.activePane {
			case 0:
				m.issueTable.MoveUp()
				m.syncDetailPanes()
			case 1:
				m.issueDetail.ScrollUp()
			case 2:
				m.taskDetail.ScrollUp()
			}

		case key.Matches(msg, keys.Down):
			switch m.activePane {
			case 0:
				m.issueTable.MoveDown()
				m.syncDetailPanes()
			case 1:
				m.issueDetail.ScrollDown()
			case 2:
				m.taskDetail.ScrollDown()
			}

		case key.Matches(msg, keys.PageUp):
			switch m.activePane {
			case 1:
				m.issueDetail.PageUp()
			case 2:
				m.taskDetail.PageUp()
			}

		case key.Matches(msg, keys.PageDown):
			switch m.activePane {
			case 1:
				m.issueDetail.PageDown()
			case 2:
				m.taskDetail.PageDown()
			}

		case key.Matches(msg, keys.Enter):
			if m.activePane == 0 {
				if t := m.issueTable.TaskAtCursor(); t != nil {
					m.submenuTargetTask = t
					m.submenu.Show([]components.MenuItem{
						{Label: "ブラウザで開く", Action: "open_browser"},
					})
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
		if !m.lastPoll.IsZero() && time.Since(m.lastPoll) < m.config.PollInterval-time.Second {
			remaining := m.config.PollInterval - time.Since(m.lastPoll)
			cmds = append(cmds, tea.Tick(remaining, func(time.Time) tea.Msg { return tickMsg{} }))
			break
		}
		m.fetching = true
		m.lastPoll = time.Now()
		cmds = append(cmds,
			tea.Tick(m.config.PollInterval, func(time.Time) tea.Msg { return tickMsg{} }),
			fetchIssuesCmd(m.ghClient, m.config.Label),
		)

	case issuesMsg:
		m.fetching = false
		m.fetchDoneAt = time.Now()
		cmds = append(cmds, tea.Tick(time.Second, func(time.Time) tea.Msg { return fetchDoneDisplayMsg{} }))
		if msg.err != nil {
			m.lastErr = msg.err
		} else {
			m.lastErr = nil
			if cmd := m.checkAndFilterIssues(msg.issues); cmd != nil {
				cmds = append(cmds, cmd)
			}
		}
		m.issueTable.SetTasks(m.tasks)

	case fetchDoneDisplayMsg:
		m.fetchDoneAt = time.Time{}

	case issuesCheckedMsg:
		if msg.err != nil {
			m.lastErr = msg.err
			for _, num := range msg.candidates {
				delete(m.processed, num)
			}
			break
		}
		for _, num := range msg.withPR {
			m.processed[num] = struct{}{}
		}
		for _, issue := range msg.withPRIssues {
			t := task.NewTask(issue)
			t.Status = task.Skipped
			m.tasks = append(m.tasks, t)
		}
		for _, issue := range msg.issues {
			cmds = append(cmds, m.enqueueTask(issue)...)
		}
		if len(msg.issues) > 0 || len(msg.withPRIssues) > 0 {
			m.issueTable.SetTasks(m.tasks)
			if m.issueTable.SelectedIndex() == -1 && len(m.tasks) > 0 {
				m.issueTable.Select()
				m.syncDetailPanes()
			}
		}

	case worktreeReadyMsg:
		t := m.findTask(msg.issueNumber)
		if t == nil {
			break
		}
		if msg.err != nil {
			t.Status = task.Failed
			t.Error = msg.err
			t.Log = append(t.Log, claude.LogLine{Text: fmt.Sprintf("Worktree setup failed: %s", msg.err), EventType: "system"})
			delete(m.processing, msg.issueNumber)
			m.processed[msg.issueNumber] = struct{}{}
			cmds = append(cmds, m.startNextPending()...)
		} else {
			t.WorkDir = msg.workDir
			t.Status = task.Running
			t.Log = append(t.Log, claude.LogLine{Text: "Starting Claude Code...", EventType: "system"})
			cmds = append(cmds, m.runClaude(t))
		}
		m.issueTable.SetTasks(m.tasks)

	case claudeOutputMsg:
		t := m.findTask(msg.issueNumber)
		if t == nil {
			break
		}
		lines := claude.ExtractDisplayLines(msg.event)
		if len(lines) > 0 {
			t.Log = append(t.Log, lines...)
			m.taskDetail.AppendLog(msg.issueNumber)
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
			t.Log = append(t.Log, claude.LogLine{Text: fmt.Sprintf("Claude failed: %s", msg.err), EventType: "system"})
			delete(m.processing, msg.issueNumber)
			m.processed[msg.issueNumber] = struct{}{}
			delete(m.cancelFuncs, msg.issueNumber)
			cmds = append(cmds, m.startNextPending()...)
		} else {
			t.Status = task.Committing
			t.Log = append(t.Log, claude.LogLine{Text: "Claude done. Checking for uncommitted changes...", EventType: "system"})
			cmds = append(cmds, m.commitAndPush(t))
		}
		m.issueTable.SetTasks(m.tasks)

	case pushCompleteMsg:
		t := m.findTask(msg.issueNumber)
		if t == nil {
			break
		}
		if msg.err != nil {
			t.Status = task.Failed
			t.Error = msg.err
			t.Log = append(t.Log, claude.LogLine{Text: fmt.Sprintf("Push failed: %s", msg.err), EventType: "system"})
			delete(m.processing, msg.issueNumber)
			m.processed[msg.issueNumber] = struct{}{}
			cmds = append(cmds, m.startNextPending()...)
		} else {
			t.Status = task.CreatingPR
			t.Log = append(t.Log, claude.LogLine{Text: "Creating pull request...", EventType: "system"})
			cmds = append(cmds, m.createPR(t))
		}
		m.issueTable.SetTasks(m.tasks)

	case prCreatedMsg:
		t := m.findTask(msg.issueNumber)
		if t == nil {
			break
		}
		if msg.err != nil {
			t.Status = task.Failed
			t.Error = msg.err
			t.Log = append(t.Log, claude.LogLine{Text: fmt.Sprintf("PR creation failed: %s", msg.err), EventType: "system"})
		} else {
			t.Status = task.Completed
			t.PRURL = msg.prURL
			t.CompletedAt = time.Now()
			t.Log = append(t.Log, claude.LogLine{Text: fmt.Sprintf("PR created: %s", msg.prURL), EventType: "result"})
		}
		delete(m.processing, msg.issueNumber)
		m.processed[msg.issueNumber] = struct{}{}
		delete(m.cancelFuncs, msg.issueNumber)
		m.issueTable.SetTasks(m.tasks)
		cmds = append(cmds, m.startNextPending()...)

	case openBrowserMsg:
		if msg.err != nil {
			m.lastErr = msg.err
		}

	case taskStatusMsg:
		t := m.findTask(msg.issueNumber)
		if t != nil {
			t.Status = msg.newStatus
			if msg.err != nil {
				t.Error = msg.err
			}
			if msg.info != "" {
				t.Log = append(t.Log, claude.LogLine{Text: msg.info, EventType: "system"})
			}
			m.issueTable.SetTasks(m.tasks)
		}
	}

	return m, tea.Batch(cmds...)
}

func (m *Model) execSubmenuAction(action string, t *task.Task) tea.Cmd {
	switch action {
	case "open_browser":
		repo := m.config.Repo
		number := t.Issue.Number
		return func() tea.Msg {
			err := exec.Command("gh", "issue", "view", fmt.Sprintf("%d", number), "--web", "-R", repo).Run()
			return openBrowserMsg{err: err}
		}
	}
	return nil
}

func (m *Model) syncDetailPanes() {
	if t := m.issueTable.TaskAtCursor(); t != nil {
		m.issueDetail.SetTask(t)
		m.taskDetail.SetTask(t)
	}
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

	// Calculate available height
	// header(1) + statusBar(1) + separator between table and bottom(1) = 3
	usableHeight := m.height - 2
	if m.showHelp {
		usableHeight--
	}

	// Table height: 35% of usable, clamped to [5, 15]
	tableHeight := usableHeight * 35 / 100
	if tableHeight < 5 {
		tableHeight = 5
	}
	if tableHeight > 15 {
		tableHeight = 15
	}

	// Bottom area: remaining height minus 1 for separator
	bottomHeight := usableHeight - tableHeight - 1
	if bottomHeight < 3 {
		bottomHeight = 3
	}

	// Left/right widths for bottom panes
	leftWidth := m.width * 40 / 100
	if leftWidth < 20 {
		leftWidth = 20
	}
	rightWidth := m.width - leftWidth

	// Set sizes for components (subtract border space)
	m.issueTable.SetSize(m.width-2, tableHeight-2)
	m.issueDetail.SetSize(leftWidth-2, bottomHeight-2)
	m.taskDetail.SetSize(rightWidth-2, bottomHeight-2)

	// Render table pane
	tableContent := m.issueTable.View()
	var tablePane string
	if m.activePane == 0 {
		tablePane = activePaneStyle.Width(m.width - 2).Height(tableHeight - 2).Render(tableContent)
	} else {
		tablePane = paneStyle.Width(m.width - 2).Height(tableHeight - 2).Render(tableContent)
	}

	// Overlay submenu on table pane
	if m.submenu.IsVisible() {
		submenuView := m.submenu.View()
		tablePane = lipgloss.Place(
			lipgloss.Width(tablePane), lipgloss.Height(tablePane),
			lipgloss.Center, lipgloss.Center,
			submenuView,
			lipgloss.WithWhitespaceChars(" "),
		)
	}

	// Render bottom left (issue detail)
	leftContent := m.issueDetail.View()
	var leftPane string
	if m.activePane == 1 {
		leftPane = activePaneStyle.Width(leftWidth - 2).Height(bottomHeight - 2).Render(leftContent)
	} else {
		leftPane = paneStyle.Width(leftWidth - 2).Height(bottomHeight - 2).Render(leftContent)
	}

	// Render bottom right (claude log)
	rightContent := m.taskDetail.View()
	var rightPane string
	if m.activePane == 2 {
		rightPane = activePaneStyle.Width(rightWidth - 2).Height(bottomHeight - 2).Render(rightContent)
	} else {
		rightPane = paneStyle.Width(rightWidth - 2).Height(bottomHeight - 2).Render(rightContent)
	}

	bottomArea := lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)

	parts := []string{header, tablePane, bottomArea, statusBar}
	if help != "" {
		parts = append(parts, help)
	}

	return lipgloss.JoinVertical(lipgloss.Left, parts...)
}

func (m *Model) updateLayout() {
	if m.width == 0 || m.height == 0 {
		return
	}

	usableHeight := m.height - 2
	if m.showHelp {
		usableHeight--
	}

	tableHeight := usableHeight * 35 / 100
	if tableHeight < 5 {
		tableHeight = 5
	}
	if tableHeight > 15 {
		tableHeight = 15
	}

	bottomHeight := usableHeight - tableHeight - 1
	if bottomHeight < 3 {
		bottomHeight = 3
	}

	leftWidth := m.width * 40 / 100
	if leftWidth < 20 {
		leftWidth = 20
	}
	rightWidth := m.width - leftWidth

	m.issueTable.SetSize(m.width-2, tableHeight-2)
	m.issueDetail.SetSize(leftWidth-2, bottomHeight-2)
	m.taskDetail.SetSize(rightWidth-2, bottomHeight-2)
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

	title := fmt.Sprintf("%sccpilot - %s (%s)", indicator, m.config.Repo, m.config.DefaultBranch)
	return headerStyle.Width(m.width).Render(title)
}

func (m Model) viewStatusBar() string {
	summary := m.issueTable.Summary()

	var pollInfo string
	if m.fetching {
		pollInfo = m.spinner.View() + " Fetching..."
	} else if !m.fetchDoneAt.IsZero() {
		pollInfo = "✓ Updated"
	} else if !m.lastPoll.IsZero() {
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
	help := "↑/↓: navigate | tab: switch pane | r: refresh | enter: actions | esc: close | pgup/pgdn: scroll | q: quit | ?: toggle help"
	return helpStyle.Render(help)
}

func (m *Model) checkAndFilterIssues(issues []github.Issue) tea.Cmd {
	var candidates []github.Issue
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
		candidates = append(candidates, issue)
	}
	if len(candidates) == 0 {
		return nil
	}

	candidateNums := make([]int, len(candidates))
	for i, issue := range candidates {
		candidateNums[i] = issue.Number
		m.processed[issue.Number] = struct{}{}
	}

	ghClient := m.ghClient
	return func() tea.Msg {
		var passed []github.Issue
		var withPR []int
		var withPRIssues []github.Issue
		for _, issue := range candidates {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			hasPR, err := ghClient.HasLinkedPullRequests(ctx, issue.Number)
			cancel()
			if err != nil {
				return issuesCheckedMsg{
					err:        fmt.Errorf("checking issue #%d: %w", issue.Number, err),
					candidates: candidateNums,
				}
			}
			if hasPR {
				withPR = append(withPR, issue.Number)
				withPRIssues = append(withPRIssues, issue)
			} else {
				passed = append(passed, issue)
			}
		}
		return issuesCheckedMsg{issues: passed, withPR: withPR, withPRIssues: withPRIssues, candidates: candidateNums}
	}
}

func (m *Model) enqueueTask(issue github.Issue) []tea.Cmd {
	var cmds []tea.Cmd

	t := task.NewTask(issue)
	m.tasks = append(m.tasks, t)

	if len(m.processing) < m.config.MaxConcurrent {
		m.processing[issue.Number] = struct{}{}
		t.Status = task.Preparing
		t.StartedAt = time.Now()
		t.Log = append(t.Log, claude.LogLine{Text: fmt.Sprintf("Starting task for issue #%d: %s", issue.Number, issue.Title), EventType: "system"})
		cmds = append(cmds, m.prepareWorktree(t))
	}

	if m.issueTable.SelectedIndex() == -1 {
		m.issueTable.Select()
		m.syncDetailPanes()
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
			t.Log = append(t.Log, claude.LogLine{Text: fmt.Sprintf("Starting task for issue #%d: %s", t.Issue.Number, t.Issue.Title), EventType: "system"})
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

		branch := generateBranchName(issueNumber, t.Issue.Title)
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
					select {
					case err := <-errCh:
						return claudeDoneMsg{issueNumber: issueNumber, err: err}
					default:
						return claudeDoneMsg{issueNumber: issueNumber}
					}
				}
				lines := claude.ExtractDisplayLines(event)
				if len(lines) > 0 {
					return claudeOutputMsg{issueNumber: issueNumber, event: event}
				}
			case err := <-errCh:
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
	defaultBranch := m.config.DefaultBranch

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

		hasCommits, err := git.HasCommitsAhead(ctx, workDir, defaultBranch)
		if err != nil {
			return pushCompleteMsg{issueNumber: issueNumber, err: err}
		}
		if !hasCommits {
			return pushCompleteMsg{issueNumber: issueNumber, err: fmt.Errorf("no commits to push: branch has no changes compared to %s", defaultBranch)}
		}

		if err := git.Push(ctx, workDir, branch); err != nil {
			return pushCompleteMsg{issueNumber: issueNumber, err: err}
		}

		return pushCompleteMsg{issueNumber: issueNumber}
	}
}

func (m *Model) createPR(t *task.Task) tea.Cmd {
	issueNumber := t.Issue.Number
	base := m.config.DefaultBranch
	branch := t.Branch
	title := fmt.Sprintf("feat: %s", t.Issue.Title)
	body := fmt.Sprintf("Resolves #%d\n\nAutonomously generated by ccpilot using Claude Code.", issueNumber)

	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
		defer cancel()
		prURL, err := m.ghClient.CreatePullRequest(ctx, base, branch, title, body)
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

var nonAlphaNum = regexp.MustCompile(`[^a-z0-9]+`)

func generateBranchName(issueNumber int, title string) string {
	slug := strings.ToLower(title)
	slug = nonAlphaNum.ReplaceAllString(slug, "-")
	slug = strings.Trim(slug, "-")
	if len(slug) > 50 {
		slug = slug[:50]
		slug = strings.TrimRight(slug, "-")
	}

	b := make([]byte, 3)
	_, _ = rand.Read(b)
	short := fmt.Sprintf("%x", b)

	return fmt.Sprintf("ccpilot/%d-%s-%s", issueNumber, slug, short)
}
