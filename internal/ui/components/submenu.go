package components

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
)

type MenuItem struct {
	Label  string
	Action string
}

type Submenu struct {
	visible bool
	cursor  int
	items   []MenuItem
	width   int
}

func NewSubmenu() Submenu {
	return Submenu{}
}

func (m *Submenu) Show(items []MenuItem) {
	m.visible = true
	m.cursor = 0
	m.items = items

	maxWidth := 0
	for _, item := range items {
		w := runewidth.StringWidth(item.Label)
		if w > maxWidth {
			maxWidth = w
		}
	}
	// padding(2) + cursor prefix(2) + content
	m.width = maxWidth + 4
}

func (m *Submenu) Hide() {
	m.visible = false
	m.cursor = 0
	m.items = nil
}

func (m *Submenu) IsVisible() bool {
	return m.visible
}

func (m *Submenu) MoveUp() {
	if m.cursor > 0 {
		m.cursor--
	}
}

func (m *Submenu) MoveDown() {
	if m.cursor < len(m.items)-1 {
		m.cursor++
	}
}

func (m *Submenu) Selected() MenuItem {
	if m.cursor >= 0 && m.cursor < len(m.items) {
		return m.items[m.cursor]
	}
	return MenuItem{}
}

var (
	submenuStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("170")).
			Background(lipgloss.Color("235")).
			Padding(0, 1)

	submenuItemStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("252")).
				Background(lipgloss.Color("235"))

	submenuCursorStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("230")).
				Background(lipgloss.Color("62")).
				Bold(true)
)

func (m *Submenu) View() string {
	if !m.visible || len(m.items) == 0 {
		return ""
	}

	var lines []string
	for i, item := range m.items {
		label := item.Label
		padded := label + strings.Repeat(" ", m.width-4-runewidth.StringWidth(label))
		if i == m.cursor {
			lines = append(lines, submenuCursorStyle.Render("> "+padded))
		} else {
			lines = append(lines, submenuItemStyle.Render("  "+padded))
		}
	}

	content := strings.Join(lines, "\n")
	return submenuStyle.Render(content)
}
