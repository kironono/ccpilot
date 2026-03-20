package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/kironono/ccpilot/internal/config"
	"github.com/kironono/ccpilot/internal/ui"
	"github.com/spf13/cobra"
)

var (
	Version = "dev"
	Commit  = ""
	Date    = ""
)

var rootCmd = &cobra.Command{
	Use:   "ccpilot",
	Short: "Automatically process GitHub Issues using Claude Code",
	Long: `CCPilot monitors GitHub Issues with a specified label and uses
Claude Code to automatically implement solutions and create pull requests.

Prerequisites:
  - gh CLI must be installed and authenticated
  - claude CLI (Claude Code) must be installed
  - Must be run inside a git repository`,
	Version: Version,
	RunE:    run,
}

func init() {
	rootCmd.Flags().DurationP("interval", "i", 60*time.Second, "Polling interval for checking new issues")
	rootCmd.Flags().StringP("label", "l", "ai-ready", "GitHub issue label to monitor")
	rootCmd.Flags().IntP("concurrency", "c", 1, "Maximum number of concurrent tasks")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func run(cmd *cobra.Command, args []string) error {
	if err := checkPrerequisites(); err != nil {
		return err
	}

	interval, _ := cmd.Flags().GetDuration("interval")
	label, _ := cmd.Flags().GetString("label")
	concurrency, _ := cmd.Flags().GetInt("concurrency")

	cfg, err := config.Load(interval, label, concurrency)
	if err != nil {
		return err
	}

	model := ui.NewModel(*cfg)
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		return err
	}

	return nil
}

func checkPrerequisites() error {
	if _, err := exec.LookPath("gh"); err != nil {
		return fmt.Errorf("gh CLI not found. Please install it: https://cli.github.com/")
	}

	cmd := exec.Command("gh", "auth", "status")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("gh is not authenticated. Please run: gh auth login")
	}

	if _, err := exec.LookPath("claude"); err != nil {
		return fmt.Errorf("claude CLI not found. Please install Claude Code: https://docs.anthropic.com/en/docs/claude-code")
	}

	return nil
}
