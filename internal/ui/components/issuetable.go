package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/kironono/ccpilot/internal/task"
	"github.com/mattn/go-runewidth"
)

type IssueTable struct {
	tasks    []*task.Task
	cursor   int
	width    int
	height   int
	offset   int
	selected int
}

func NewIssueTable() IssueTable {
	return IssueTable{
		selected: -1,
	}
}

func (m *IssueTable) SetSize(width, height int) {
	m.width = width
	m.height = height
}

func (m *IssueTable) SetTasks(tasks []*task.Task) {
	m.tasks = tasks
	if m.cursor >= len(tasks) && len(tasks) > 0 {
		m.cursor = len(tasks) - 1
	}
}

func (m *IssueTable) MoveUp() {
	if m.cursor > 0 {
		m.cursor--
		if m.cursor < m.offset {
			m.offset = m.cursor
		}
	}
}

func (m *IssueTable) MoveDown() {
	if m.cursor < len(m.tasks)-1 {
		m.cursor++
		visibleRows := m.dataRows()
		if visibleRows < 1 {
			visibleRows = 1
		}
		if m.cursor >= m.offset+visibleRows {
			m.offset = m.cursor - visibleRows + 1
		}
	}
}

func (m *IssueTable) Select() int {
	if len(m.tasks) == 0 {
		return -1
	}
	m.selected = m.cursor
	return m.cursor
}

func (m *IssueTable) SelectedIndex() int {
	return m.selected
}

func (m *IssueTable) Cursor() int {
	return m.cursor
}

func (m IssueTable) TaskAtCursor() *task.Task {
	if m.cursor < 0 || m.cursor >= len(m.tasks) {
		return nil
	}
	return m.tasks[m.cursor]
}

func (m IssueTable) Summary() string {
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

// dataRows returns how many data rows can be displayed (excluding header + separator).
func (m IssueTable) dataRows() int {
	// header(1) + separator(1) = 2 lines reserved
	v := m.height - 2
	if v < 1 {
		return 1
	}
	return v
}

func (m IssueTable) View() string {
	if m.width < 10 || m.height < 3 {
		return ""
	}

	idWidth := 8
	statusWidth := 12
	// 3 = spaces between columns
	titleWidth := m.width - idWidth - statusWidth - 3
	if titleWidth < 10 {
		titleWidth = 10
	}

	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("252")).
		Background(lipgloss.Color("237"))

	header := headerStyle.Render(
		fmt.Sprintf(" %-*s %-*s %*s",
			idWidth-1, "ID",
			titleWidth, "Title",
			statusWidth, "Status"))
	// Ensure header fills full width
	header = headerStyle.Width(m.width).Render(
		fmt.Sprintf(" %-*s %-*s %*s",
			idWidth-1, "ID",
			titleWidth, "Title",
			statusWidth, "Status"))

	separatorStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("236"))
	separator := separatorStyle.Render(strings.Repeat("─", m.width))

	visibleRows := m.dataRows()
	var rows []string

	if len(m.tasks) == 0 {
		empty := lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			PaddingLeft(1).
			Render("No issues found")
		rows = append(rows, empty)
	} else {
		end := m.offset + visibleRows
		if end > len(m.tasks) {
			end = len(m.tasks)
		}
		for i := m.offset; i < end; i++ {
			t := m.tasks[i]
			rows = append(rows, m.renderRow(t, i, idWidth, titleWidth, statusWidth))
		}
	}

	for len(rows) < visibleRows {
		rows = append(rows, "")
	}

	parts := []string{header, separator}
	parts = append(parts, rows...)
	return lipgloss.JoinVertical(lipgloss.Left, parts...)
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

func (m IssueTable) renderRow(t *task.Task, idx, idWidth, titleWidth, statusWidth int) string {
	id := fmt.Sprintf("#%d", t.Issue.Number)
	title := t.Issue.Title
	if runewidth.StringWidth(title) > titleWidth {
		title = runewidth.Truncate(title, titleWidth-3, "...")
	}

	statusStyle := statusStyleForTask(t.Status)
	status := statusStyle.Render(fmt.Sprintf("%s", t.Status.String()))

	idStyled := lipgloss.NewStyle().
		Foreground(lipgloss.Color("33")).
		Bold(true).
		Render(fmt.Sprintf("%-*s", idWidth, id))

	titlePadded := runewidth.FillRight(title, titleWidth)

	line := fmt.Sprintf(" %s %s %*s",
		idStyled,
		titlePadded,
		statusWidth, status)

	rowStyle := lipgloss.NewStyle().Width(m.width)
	if idx == m.cursor {
		rowStyle = rowStyle.Background(lipgloss.Color("237"))
	} else if idx == m.selected {
		rowStyle = rowStyle.Background(lipgloss.Color("235"))
	}

	return rowStyle.Render(line)
}
