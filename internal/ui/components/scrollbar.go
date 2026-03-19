package components

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	scrollThumbStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	scrollTrackStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("238"))
)

// RenderScrollbar returns a column of scrollbar characters (height lines).
// totalLines: total content lines, visibleLines: viewport height, offset: current scroll offset.
func RenderScrollbar(totalLines, visibleLines, offset, height int) []string {
	result := make([]string, height)

	if totalLines <= visibleLines {
		for i := range result {
			result[i] = " "
		}
		return result
	}

	thumbHeight := height * visibleLines / totalLines
	if thumbHeight < 1 {
		thumbHeight = 1
	}

	maxOffset := totalLines - visibleLines
	if maxOffset < 1 {
		maxOffset = 1
	}

	thumbPos := offset * (height - thumbHeight) / maxOffset

	for i := 0; i < height; i++ {
		if i >= thumbPos && i < thumbPos+thumbHeight {
			result[i] = scrollThumbStyle.Render("█")
		} else {
			result[i] = scrollTrackStyle.Render("░")
		}
	}

	return result
}

// ApplyScrollbar pads each line to contentWidth and appends scrollbar characters.
func ApplyScrollbar(lines []string, contentWidth int, scrollbar []string) []string {
	for i := range lines {
		w := lipgloss.Width(lines[i])
		pad := contentWidth - w
		if pad > 0 {
			lines[i] = lines[i] + strings.Repeat(" ", pad) + scrollbar[i]
		} else {
			lines[i] = lines[i] + scrollbar[i]
		}
	}
	return lines
}
