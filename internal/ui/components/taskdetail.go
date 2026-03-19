package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/kironono/ccpilot/internal/claude"
	"github.com/kironono/ccpilot/internal/task"
)

var (
	logStyleText = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252"))

	logStyleToolUse = lipgloss.NewStyle().
			Foreground(lipgloss.Color("33"))

	logStyleSystem = lipgloss.NewStyle().
			Foreground(lipgloss.Color("244")).
			Italic(true)

	logStyleResult = lipgloss.NewStyle().
			Foreground(lipgloss.Color("42"))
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

func (m *TaskDetail) AppendLog(issueNumber int) {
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

func (m TaskDetail) headerLines() int {
	if m.task == nil {
		return 2
	}
	n := 3 // title + statusLine + separator
	if len(m.task.Issue.Labels) > 0 {
		n++
	}
	if m.task.Issue.URL != "" {
		n++
	}
	if m.task.PRURL != "" || m.task.Error != nil {
		n++
	}
	return n
}

func (m TaskDetail) visibleLines() int {
	v := m.height - m.headerLines()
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

	contentWidth := m.width - 4
	if contentWidth < 10 {
		contentWidth = 10
	}

	var labelsLine string
	if len(t.Issue.Labels) > 0 {
		names := make([]string, len(t.Issue.Labels))
		for i, l := range t.Issue.Labels {
			names[i] = l.Name
		}
		labelsLine = lipgloss.NewStyle().
			PaddingLeft(1).
			Foreground(lipgloss.Color("214")).
			Render("Labels: " + strings.Join(names, ", "))
	}

	var urlLine string
	if t.Issue.URL != "" {
		url := t.Issue.URL
		if len(url) > contentWidth {
			url = url[:contentWidth-3] + "..."
		}
		urlLine = lipgloss.NewStyle().
			PaddingLeft(1).
			Foreground(lipgloss.Color("33")).
			Render(url)
	}

	separator := lipgloss.NewStyle().
		Foreground(lipgloss.Color("236")).
		Render(strings.Repeat("─", m.width-4))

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
			logLines = append(logLines, renderLogLine(t.Log[i], contentWidth))
		}
	}

	for len(logLines) < visible {
		logLines = append(logLines, "")
	}

	logContent := strings.Join(logLines, "\n")

	parts := []string{title, statusLine}
	if labelsLine != "" {
		parts = append(parts, labelsLine)
	}
	if urlLine != "" {
		parts = append(parts, urlLine)
	}
	if infoLine != "" {
		parts = append(parts, infoLine)
	}
	parts = append(parts, separator, logContent)

	return lipgloss.JoinVertical(lipgloss.Left, parts...)
}

func renderLogLine(ll claude.LogLine, maxWidth int) string {
	text := ll.Text
	if len(text) > maxWidth {
		text = text[:maxWidth-3] + "..."
	}

	var style lipgloss.Style
	switch ll.EventType {
	case "tool_use":
		style = logStyleToolUse
	case "system":
		style = logStyleSystem
	case "result":
		style = logStyleResult
	default:
		style = logStyleText
	}

	return " " + style.Render(text)
}
