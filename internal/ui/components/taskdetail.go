package components

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/kironono/ccpilot/internal/claude"
	"github.com/kironono/ccpilot/internal/task"
	"github.com/mattn/go-runewidth"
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

func (m TaskDetail) visibleLines() int {
	// header: "Claude Log" title(1) + separator(1) = 2
	v := m.height - 2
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

	title := titleStyle.Render("Claude Log")

	separatorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("236"))
	separator := separatorStyle.Render(strings.Repeat("─", m.width-2))

	if m.task == nil {
		empty := lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			PaddingLeft(1).
			Render("Select an issue to view log")
		return lipgloss.JoinVertical(lipgloss.Left, title, separator, empty)
	}

	contentWidth := m.width - 5 // 1 char for scrollbar
	if contentWidth < 10 {
		contentWidth = 10
	}

	visible := m.visibleLines()
	var logLines []string
	if len(m.task.Log) > 0 {
		end := m.offset + visible
		if end > len(m.task.Log) {
			end = len(m.task.Log)
		}
		start := m.offset
		if start < 0 {
			start = 0
		}
		for i := start; i < end; i++ {
			logLines = append(logLines, renderLogLine(m.task.Log[i], contentWidth))
		}
	}

	for len(logLines) < visible {
		logLines = append(logLines, "")
	}

	logContent := strings.Join(logLines, "\n")

	return lipgloss.JoinVertical(lipgloss.Left, title, separator, logContent)
}

func renderLogLine(ll claude.LogLine, maxWidth int) string {
	text := ll.Text
	if runewidth.StringWidth(text) > maxWidth {
		text = runewidth.Truncate(text, maxWidth-3, "...")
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
