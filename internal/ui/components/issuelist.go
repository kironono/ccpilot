package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/kironono/ccpilot/internal/task"
)

type IssueList struct {
	tasks    []*task.Task
	cursor   int
	width    int
	height   int
	offset   int
	selected int
}

func NewIssueList() IssueList {
	return IssueList{
		selected: -1,
	}
}

func (m *IssueList) SetSize(width, height int) {
	m.width = width
	m.height = height
}

func (m *IssueList) SetTasks(tasks []*task.Task) {
	m.tasks = tasks
	if m.cursor >= len(tasks) && len(tasks) > 0 {
		m.cursor = len(tasks) - 1
	}
}

func (m *IssueList) MoveUp() {
	if m.cursor > 0 {
		m.cursor--
		if m.cursor < m.offset {
			m.offset = m.cursor
		}
	}
}

func (m *IssueList) MoveDown() {
	if m.cursor < len(m.tasks)-1 {
		m.cursor++
		visibleRows := m.height - 2
		if visibleRows < 1 {
			visibleRows = 1
		}
		if m.cursor >= m.offset+visibleRows {
			m.offset = m.cursor - visibleRows + 1
		}
	}
}

func (m *IssueList) Select() int {
	if len(m.tasks) == 0 {
		return -1
	}
	m.selected = m.cursor
	return m.cursor
}

func (m *IssueList) SelectedIndex() int {
	return m.selected
}

func (m *IssueList) Cursor() int {
	return m.cursor
}

func (m IssueList) View() string {
	if m.width < 4 || m.height < 3 {
		return ""
	}

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("170")).
		PaddingLeft(1)

	title := titleStyle.Render("Issues")

	contentWidth := m.width - 4
	if contentWidth < 10 {
		contentWidth = 10
	}

	var lines []string
	visibleRows := m.height - 3
	if visibleRows < 1 {
		visibleRows = 1
	}

	if len(m.tasks) == 0 {
		empty := lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			PaddingLeft(1).
			Render("No issues found")
		lines = append(lines, empty)
	} else {
		end := m.offset + visibleRows
		if end > len(m.tasks) {
			end = len(m.tasks)
		}
		for i := m.offset; i < end; i++ {
			t := m.tasks[i]
			line := renderTaskLine(t, i == m.cursor, i == m.selected, contentWidth)
			lines = append(lines, line)
		}
	}

	for len(lines) < visibleRows {
		lines = append(lines, "")
	}

	content := lipgloss.JoinVertical(lipgloss.Left, lines...)
	body := lipgloss.JoinVertical(lipgloss.Left, title, content)

	return body
}

func renderTaskLine(t *task.Task, isCursor, isSelected bool, width int) string {
	statusStyle := statusStyleForTask(t.Status)
	badge := statusStyle.Render(fmt.Sprintf("[%s]", t.Status.Short()))

	number := lipgloss.NewStyle().
		Foreground(lipgloss.Color("33")).
		Bold(true).
		Render(fmt.Sprintf("#%d", t.Issue.Number))

	titleMaxLen := width - len(fmt.Sprintf("#%d", t.Issue.Number)) - len(fmt.Sprintf("[%s]", t.Status.Short())) - 6
	if titleMaxLen < 5 {
		titleMaxLen = 5
	}
	title := t.Issue.Title
	if len(title) > titleMaxLen {
		title = title[:titleMaxLen-3] + "..."
	}

	line := fmt.Sprintf(" %s %s %s", number, title, badge)

	if isCursor {
		line = lipgloss.NewStyle().
			Background(lipgloss.Color("237")).
			Width(width).
			Render(line)
	} else if isSelected {
		line = lipgloss.NewStyle().
			Background(lipgloss.Color("235")).
			Width(width).
			Render(line)
	} else {
		line = lipgloss.NewStyle().
			Width(width).
			Render(line)
	}

	return line
}

func statusStyleForTask(s task.Status) lipgloss.Style {
	switch s {
	case task.Running, task.Preparing, task.Committing, task.CreatingPR:
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("214")).
			Bold(true)
	case task.Completed:
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("42"))
	case task.Failed:
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true)
	case task.Skipped:
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			Italic(true)
	default:
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("244"))
	}
}

func (m IssueList) TaskAtCursor() *task.Task {
	if m.cursor < 0 || m.cursor >= len(m.tasks) {
		return nil
	}
	return m.tasks[m.cursor]
}

func (m IssueList) Summary() string {
	if len(m.tasks) == 0 {
		return "No tasks"
	}
	counts := make(map[task.Status]int)
	for _, t := range m.tasks {
		counts[t.Status]++
	}
	var parts []string
	if n := counts[task.Pending]; n > 0 {
		parts = append(parts, fmt.Sprintf("%d pending", n))
	}
	running := counts[task.Running] + counts[task.Preparing] + counts[task.Committing] + counts[task.CreatingPR]
	if running > 0 {
		parts = append(parts, fmt.Sprintf("%d running", running))
	}
	if n := counts[task.Completed]; n > 0 {
		parts = append(parts, fmt.Sprintf("%d completed", n))
	}
	if n := counts[task.Failed]; n > 0 {
		parts = append(parts, fmt.Sprintf("%d failed", n))
	}
	if n := counts[task.Skipped]; n > 0 {
		parts = append(parts, fmt.Sprintf("%d skipped", n))
	}
	return strings.Join(parts, " | ")
}
