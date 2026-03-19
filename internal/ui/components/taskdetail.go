package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/kironono/ccpilot/internal/task"
)

type TaskDetail struct {
	task   *task.Task
	width  int
	height int
	offset int
}

func NewTaskDetail() TaskDetail {
	return TaskDetail{}
}

func (m *TaskDetail) SetSize(width, height int) {
	m.width = width
	m.height = height
}

func (m *TaskDetail) SetTask(t *task.Task) {
	if m.task != t {
		m.task = t
		m.scrollToBottom()
	}
}

func (m *TaskDetail) AppendLog(issueNumber int, line string) {
	if m.task != nil && m.task.Issue.Number == issueNumber {
		m.scrollToBottom()
	}
}

func (m *TaskDetail) ScrollUp() {
	if m.offset > 0 {
		m.offset--
	}
}

func (m *TaskDetail) ScrollDown() {
	if m.task == nil {
		return
	}
	maxOffset := len(m.task.Log) - m.visibleLines()
	if maxOffset < 0 {
		maxOffset = 0
	}
	if m.offset < maxOffset {
		m.offset++
	}
}

func (m *TaskDetail) PageUp() {
	m.offset -= m.visibleLines()
	if m.offset < 0 {
		m.offset = 0
	}
}

func (m *TaskDetail) PageDown() {
	if m.task == nil {
		return
	}
	maxOffset := len(m.task.Log) - m.visibleLines()
	if maxOffset < 0 {
		maxOffset = 0
	}
	m.offset += m.visibleLines()
	if m.offset > maxOffset {
		m.offset = maxOffset
	}
}

func (m *TaskDetail) scrollToBottom() {
	if m.task == nil {
		return
	}
	maxOffset := len(m.task.Log) - m.visibleLines()
	if maxOffset < 0 {
		maxOffset = 0
	}
	m.offset = maxOffset
}

func (m TaskDetail) visibleLines() int {
	v := m.height - 5
	if v < 1 {
		return 1
	}
	return v
}

func (m TaskDetail) View() string {
	if m.width < 4 || m.height < 3 {
		return ""
	}

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("170")).
		PaddingLeft(1)

	if m.task == nil {
		title := titleStyle.Render("Task Detail")
		empty := lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			PaddingLeft(1).
			Render("Select an issue to view details")
		return lipgloss.JoinVertical(lipgloss.Left, title, empty)
	}

	t := m.task
	title := titleStyle.Render(fmt.Sprintf("#%d: %s", t.Issue.Number, t.Issue.Title))

	statusLine := lipgloss.NewStyle().
		PaddingLeft(1).
		Render(fmt.Sprintf("Status: %s  Branch: %s", t.Status.String(), t.Branch))

	var infoLine string
	if t.PRURL != "" {
		infoLine = lipgloss.NewStyle().
			PaddingLeft(1).
			Foreground(lipgloss.Color("42")).
			Render(fmt.Sprintf("PR: %s", t.PRURL))
	} else if t.Error != nil {
		infoLine = lipgloss.NewStyle().
			PaddingLeft(1).
			Foreground(lipgloss.Color("196")).
			Render(fmt.Sprintf("Error: %s", t.Error))
	}

	separator := lipgloss.NewStyle().
		Foreground(lipgloss.Color("236")).
		Render(strings.Repeat("─", m.width-4))

	contentWidth := m.width - 4
	if contentWidth < 10 {
		contentWidth = 10
	}

	visible := m.visibleLines()
	var logLines []string
	if len(t.Log) > 0 {
		end := m.offset + visible
		if end > len(t.Log) {
			end = len(t.Log)
		}
		start := m.offset
		if start < 0 {
			start = 0
		}
		for i := start; i < end; i++ {
			line := t.Log[i]
			if len(line) > contentWidth {
				line = line[:contentWidth-3] + "..."
			}
			logLines = append(logLines, " "+line)
		}
	}

	for len(logLines) < visible {
		logLines = append(logLines, "")
	}

	logContent := strings.Join(logLines, "\n")

	parts := []string{title, statusLine}
	if infoLine != "" {
		parts = append(parts, infoLine)
	}
	parts = append(parts, separator, logContent)

	return lipgloss.JoinVertical(lipgloss.Left, parts...)
}
