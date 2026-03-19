package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/kironono/ccpilot/internal/task"
	"github.com/mattn/go-runewidth"
)

type IssueDetail struct {
	task         *task.Task
	width        int
	height       int
	offset       int
	wrappedLines []string
}

func NewIssueDetail() IssueDetail {
	return IssueDetail{}
}

func (m *IssueDetail) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.rewrap()
}

func (m *IssueDetail) SetTask(t *task.Task) {
	if m.task != t {
		m.task = t
		m.offset = 0
		m.rewrap()
	}
}

func (m *IssueDetail) ScrollUp() {
	if m.offset > 0 {
		m.offset--
	}
}

func (m *IssueDetail) ScrollDown() {
	max := m.maxOffset()
	if m.offset < max {
		m.offset++
	}
}

func (m *IssueDetail) PageUp() {
	m.offset -= m.scrollableLines()
	if m.offset < 0 {
		m.offset = 0
	}
}

func (m *IssueDetail) PageDown() {
	m.offset += m.scrollableLines()
	max := m.maxOffset()
	if m.offset > max {
		m.offset = max
	}
}

func (m *IssueDetail) rewrap() {
	m.wrappedLines = nil
	if m.task == nil {
		return
	}
	contentWidth := m.width - 3 // 1 char for scrollbar
	if contentWidth < 10 {
		contentWidth = 10
	}
	body := m.task.Issue.Body
	if body == "" {
		return
	}
	for _, line := range strings.Split(body, "\n") {
		if runewidth.StringWidth(line) == 0 {
			m.wrappedLines = append(m.wrappedLines, "")
			continue
		}
		for runewidth.StringWidth(line) > contentWidth {
			runes := []rune(line)
			breakAt := 0
			w := 0
			lastSpace := -1
			for i, r := range runes {
				rw := runewidth.RuneWidth(r)
				if w+rw > contentWidth {
					break
				}
				w += rw
				if r == ' ' {
					lastSpace = i
				}
				breakAt = i + 1
			}
			if lastSpace > breakAt/2 {
				breakAt = lastSpace
			}
			m.wrappedLines = append(m.wrappedLines, string(runes[:breakAt]))
			line = string(runes[breakAt:])
			line = strings.TrimLeft(line, " ")
		}
		m.wrappedLines = append(m.wrappedLines, line)
	}
}

func (m IssueDetail) metaLines() int {
	if m.task == nil {
		return 2
	}
	n := 5 // header + headerSeparator + title + status + separator
	if m.task.Branch != "" {
		n++
	}
	if len(m.task.Issue.Labels) > 0 {
		n++
	}
	if m.task.Issue.URL != "" {
		n++
	}
	if m.task.PRURL != "" || m.task.Error != nil {
		n++
	}
	// "Description:" label
	n++
	return n
}

func (m IssueDetail) scrollableLines() int {
	v := m.height - m.metaLines()
	if v < 1 {
		return 1
	}
	return v
}

func (m IssueDetail) maxOffset() int {
	max := len(m.wrappedLines) - m.scrollableLines()
	if max < 0 {
		return 0
	}
	return max
}

func (m IssueDetail) View() string {
	if m.width < 4 || m.height < 3 {
		return ""
	}

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("170")).
		PaddingLeft(1)

	separatorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("236"))
	headerSeparator := separatorStyle.Render(strings.Repeat("─", m.width))

	if m.task == nil {
		title := titleStyle.Render("Issue Detail")
		empty := lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			PaddingLeft(1).
			Render("Select an issue to view details")
		return lipgloss.JoinVertical(lipgloss.Left, title, headerSeparator, empty)
	}

	t := m.task

	contentWidth := m.width - 2 // PaddingLeft(1) + right margin

	header := titleStyle.Render("Issue Detail")

	titleText := fmt.Sprintf("Issue #%d: %s", t.Issue.Number, t.Issue.Title)
	if runewidth.StringWidth(titleText) > contentWidth {
		titleText = runewidth.Truncate(titleText, contentWidth-3, "...")
	}
	title := titleStyle.Render(titleText)

	statusStyle := statusStyleForTask(t.Status)
	statusLine := lipgloss.NewStyle().PaddingLeft(1).
		Render(fmt.Sprintf("Status: %s", statusStyle.Render(t.Status.String())))

	parts := []string{header, headerSeparator, title, statusLine}

	if t.Branch != "" {
		branchText := fmt.Sprintf("Branch: %s", t.Branch)
		if runewidth.StringWidth(branchText) > contentWidth {
			branchText = runewidth.Truncate(branchText, contentWidth-3, "...")
		}
		branchLine := lipgloss.NewStyle().PaddingLeft(1).
			Foreground(lipgloss.Color("33")).
			Render(branchText)
		parts = append(parts, branchLine)
	}

	if len(t.Issue.Labels) > 0 {
		names := make([]string, len(t.Issue.Labels))
		for i, l := range t.Issue.Labels {
			names[i] = l.Name
		}
		labelsText := "Labels: " + strings.Join(names, ", ")
		if runewidth.StringWidth(labelsText) > contentWidth {
			labelsText = runewidth.Truncate(labelsText, contentWidth-3, "...")
		}
		labelsLine := lipgloss.NewStyle().PaddingLeft(1).
			Foreground(lipgloss.Color("214")).
			Render(labelsText)
		parts = append(parts, labelsLine)
	}

	if t.Issue.URL != "" {
		url := t.Issue.URL
		if runewidth.StringWidth(url) > contentWidth {
			url = runewidth.Truncate(url, contentWidth-3, "...")
		}
		urlLine := lipgloss.NewStyle().PaddingLeft(1).
			Foreground(lipgloss.Color("33")).
			Render(url)
		parts = append(parts, urlLine)
	}

	if t.PRURL != "" {
		prText := fmt.Sprintf("PR: %s", t.PRURL)
		if runewidth.StringWidth(prText) > contentWidth {
			prText = runewidth.Truncate(prText, contentWidth-3, "...")
		}
		prLine := lipgloss.NewStyle().PaddingLeft(1).
			Foreground(lipgloss.Color("42")).
			Render(prText)
		parts = append(parts, prLine)
	} else if t.Error != nil {
		errText := fmt.Sprintf("Error: %s", t.Error)
		if runewidth.StringWidth(errText) > contentWidth {
			errText = runewidth.Truncate(errText, contentWidth-3, "...")
		}
		errLine := lipgloss.NewStyle().PaddingLeft(1).
			Foreground(lipgloss.Color("196")).
			Render(errText)
		parts = append(parts, errLine)
	}

	separator := separatorStyle.Render(strings.Repeat("─", m.width))
	parts = append(parts, separator)

	descLabel := lipgloss.NewStyle().PaddingLeft(1).
		Bold(true).
		Foreground(lipgloss.Color("252")).
		Render("Description:")
	parts = append(parts, descLabel)

	visible := m.scrollableLines()
	var bodyLines []string
	if len(m.wrappedLines) > 0 {
		end := m.offset + visible
		if end > len(m.wrappedLines) {
			end = len(m.wrappedLines)
		}
		start := m.offset
		if start < 0 {
			start = 0
		}
		for i := start; i < end; i++ {
			bodyLines = append(bodyLines, " "+m.wrappedLines[i])
		}
	} else {
		bodyLines = append(bodyLines, lipgloss.NewStyle().
			PaddingLeft(1).
			Foreground(lipgloss.Color("241")).
			Render("(no description)"))
	}

	for len(bodyLines) < visible {
		bodyLines = append(bodyLines, "")
	}

	parts = append(parts, strings.Join(bodyLines, "\n"))

	return lipgloss.JoinVertical(lipgloss.Left, parts...)
}
