package app

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"alpha-force-cli/internal/config"
	"alpha-force-cli/internal/tui"
)

func Run() error {
	settings, err := config.Load()

	var warnings []string
	if err != nil {
		warnings = append(warnings, "Could not load local settings; using defaults: "+err.Error())
	}

	options := []tea.ProgramOption{tea.WithAltScreen()}
	if settings.MouseInput {
		options = append(options, tea.WithMouseCellMotion())
	}

	program := tea.NewProgram(tui.NewModel(settings, warnings), options...)
	if _, runErr := program.Run(); runErr != nil {
		return fmt.Errorf("run Alpha Force TUI: %w", runErr)
	}
	return nil
}
