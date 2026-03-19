package ui

import "github.com/charmbracelet/lipgloss"

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("170")).
			PaddingLeft(1)

	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Background(lipgloss.Color("62")).
			Foreground(lipgloss.Color("230")).
			PaddingLeft(1).
			PaddingRight(1)

	statusBarStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("236")).
			Foreground(lipgloss.Color("252")).
			PaddingLeft(1).
			PaddingRight(1)

	paneStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("62"))

	activePaneStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("170"))

	issueNumberStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("33")).
				Bold(true)

	statusPending = lipgloss.NewStyle().
			Foreground(lipgloss.Color("244"))

	statusRunning = lipgloss.NewStyle().
			Foreground(lipgloss.Color("214")).
			Bold(true)

	statusCompleted = lipgloss.NewStyle().
			Foreground(lipgloss.Color("42"))

	statusFailed = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true)

	logTextStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252"))

	logToolStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("33"))

	logSystemStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("244")).
			Italic(true)

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	tableHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("252")).
				Background(lipgloss.Color("237"))

	separatorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("236"))
)
