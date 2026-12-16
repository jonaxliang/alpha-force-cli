package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jonaxliang/alpha-force-cli/internal/i18n"
)

const (
	appConfigDirName = "AlphaForce"
	settingsFile     = "settings.json"
	DefaultPort      = 7777
)

type Graphics string

const (
	Auto    Graphics = ""
	Pixel   Graphics = "pixel"
	Classic Graphics = "classic"
)

type Settings struct {
	Graphics    Graphics `json:"graphics,omitempty"`
	DisableRain bool     `json:"disable_rain,omitempty"`

	Muted         bool          `json:"muted,omitempty"`
	Nickname      string        `json:"nickname"`
	DefaultPort   int           `json:"default_port"`
	MouseInput    bool          `json:"mouse_input"`
	Language      i18n.Language `json:"language"`
	SetupComplete bool          `json:"setup_complete"`
}

func DefaultSettings() Settings {
	defaults := DefaultAppConfig().Defaults
	return Settings{
		Nickname:      defaults.Nickname,
		DefaultPort:   defaults.Port,
		MouseInput:    defaults.MouseInput,
		Language:      i18n.NormalizeLanguage(i18n.Language(defaults.Language)),
		SetupComplete: true,
	}
}

func Load() (Settings, error) {
	path, err := settingsPath()
	if err != nil {
		return DefaultSettings(), err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			settings := DefaultSettings()
			settings.SetupComplete = false
			return settings, nil
		}
		return DefaultSettings(), err
	}

	settings := DefaultSettings()
	if err := json.Unmarshal(data, &settings); err != nil {
		return DefaultSettings(), fmt.Errorf("load settings: %w", err)
	}
	return normalize(settings), nil
}

func Save(settings Settings) error {
	path, err := settingsPath()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(normalize(settings), "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	return os.WriteFile(path, data, 0o600)
}

func settingsPath() (string, error) {
	configRoot, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configRoot, appConfigDirName, settingsFile), nil
}

func normalize(settings Settings) Settings {
	if settings.Graphics != Pixel && settings.Graphics != Classic {
		settings.Graphics = Auto
	}
	settings.Nickname = strings.TrimSpace(settings.Nickname)
	if settings.Nickname == "" {
		settings.Nickname = DefaultSettings().Nickname
	}
	if settings.DefaultPort <= 0 || settings.DefaultPort > 65535 {
		settings.DefaultPort = DefaultSettings().DefaultPort
	}
	settings.Language = i18n.NormalizeLanguage(settings.Language)
	return settings
}
