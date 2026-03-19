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
	maxOffset := m.totalRenderedLines() - m.visibleLines()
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
	maxOffset := m.totalRenderedLines() - m.visibleLines()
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
	maxOffset := m.totalRenderedLines() - m.visibleLines()
	if maxOffset < 0 {
		maxOffset = 0
	}
	m.offset = maxOffset
}

func (m TaskDetail) contentWidth() int {
	w := m.width - 5
	if w < 10 {
		w = 10
	}
	return w
}

func (m TaskDetail) totalRenderedLines() int {
	if m.task == nil {
		return 0
	}
	cw := m.contentWidth()
	total := 0
	for _, ll := range m.task.Log {
		lines := renderLogLines(ll, cw)
		total += len(lines)
	}
	return total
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

	cw := m.contentWidth()

	// Build all rendered lines
	var allLines []string
	for _, ll := range m.task.Log {
		allLines = append(allLines, renderLogLines(ll, cw)...)
	}

	visible := m.visibleLines()
	start := m.offset
	if start < 0 {
		start = 0
	}
	if start > len(allLines) {
		start = len(allLines)
	}
	end := start + visible
	if end > len(allLines) {
		end = len(allLines)
	}

	logLines := allLines[start:end]

	for len(logLines) < visible {
		logLines = append(logLines, "")
	}

	logContent := strings.Join(logLines, "\n")

	result := lipgloss.JoinVertical(lipgloss.Left, title, separator, logContent)

	// Enforce strict height limit to prevent overflow
	resultLines := strings.Split(result, "\n")
	if len(resultLines) > m.height {
		resultLines = resultLines[:m.height]
		result = strings.Join(resultLines, "\n")
	}

	return result
}

func renderLogLines(ll claude.LogLine, maxWidth int) []string {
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

	wrapped := wrapText(ll.Text, maxWidth)
	result := make([]string, len(wrapped))
	for i, line := range wrapped {
		if i == 0 {
			result[i] = " " + style.Render(line)
		} else {
			result[i] = "   " + style.Render(line)
		}
	}
	return result
}

// wrapText wraps text at maxWidth based on display width (runewidth).
// Embedded newlines are handled by splitting first.
func wrapText(text string, maxWidth int) []string {
	if maxWidth <= 0 {
		return []string{text}
	}

	// Split by embedded newlines first
	paragraphs := strings.Split(text, "\n")
	var lines []string
	for _, para := range paragraphs {
		if runewidth.StringWidth(para) <= maxWidth {
			lines = append(lines, para)
			continue
		}
		for len(para) > 0 {
			w := 0
			cut := 0
			for i, r := range para {
				rw := runewidth.RuneWidth(r)
				if w+rw > maxWidth {
					cut = i
					break
				}
				w += rw
				cut = i + len(string(r))
			}
			if cut == 0 {
				cut = len(string([]rune(para)[0]))
			}
			lines = append(lines, para[:cut])
			para = para[cut:]
		}
	}
	if len(lines) == 0 {
		lines = []string{""}
	}
	return lines
}
