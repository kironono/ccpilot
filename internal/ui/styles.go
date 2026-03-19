package ui

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/kironono/ccpilot/internal/ui/components"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(components.ColorTitle).
			PaddingLeft(1)

	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Background(components.ColorAccent).
			Foreground(components.ColorHeaderFg).
			PaddingLeft(1).
			PaddingRight(1)

	statusBarStyle = lipgloss.NewStyle().
			Background(components.ColorSeparator).
			Foreground(components.ColorText).
			PaddingLeft(1).
			PaddingRight(1)

	paneStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(components.ColorAccent)

	activePaneStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(components.ColorTitle)

	issueNumberStyle = lipgloss.NewStyle().
				Foreground(components.ColorLink).
				Bold(true)

	statusPending = lipgloss.NewStyle().
			Foreground(components.ColorMuted)

	statusRunning = lipgloss.NewStyle().
			Foreground(components.ColorWarning).
			Bold(true)

	statusCompleted = lipgloss.NewStyle().
			Foreground(components.ColorSuccess)

	statusFailed = lipgloss.NewStyle().
			Foreground(components.ColorError).
			Bold(true)

	logTextStyle = lipgloss.NewStyle().
			Foreground(components.ColorText)

	logToolStyle = lipgloss.NewStyle().
			Foreground(components.ColorLink)

	logSystemStyle = lipgloss.NewStyle().
			Foreground(components.ColorMuted).
			Italic(true)

	helpStyle = lipgloss.NewStyle().
			Foreground(components.ColorDimmed)

	tableHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(components.ColorText).
				Background(components.ColorTableHeader)
)
