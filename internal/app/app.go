package app

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jonaxliang/alpha-force-cli/internal/config"
	"github.com/jonaxliang/alpha-force-cli/internal/tui"
)

func Run() error {
	appConfig, err := config.LoadAppConfig()
	if err != nil {
		appConfig = config.DefaultAppConfig()
	}

	settings, err := config.Load()

	var warnings []string
	if err != nil {
		warnings = append(warnings, "本地设置加载失败，已使用默认值："+err.Error())
	}

	options := []tea.ProgramOption{tea.WithAltScreen()}
	if settings.MouseInput {
		options = append(options, tea.WithMouseCellMotion())
	}

	program := tea.NewProgram(tui.NewModelWithConfig(settings, warnings, appConfig), options...)
	if _, runErr := program.Run(); runErr != nil {
		return fmt.Errorf("run Alpha Force TUI: %w", runErr)
	}
	return nil
}
