package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	appConfigDirName = "AlphaForce"
	settingsFile     = "settings.json"
	DefaultPort      = 7777
)

type Settings struct {
	Nickname    string `json:"nickname"`
	DefaultPort int    `json:"default_port"`
	MouseInput  bool   `json:"mouse_input"`
}

func DefaultSettings() Settings {
	return Settings{
		Nickname:    "Player",
		DefaultPort: DefaultPort,
		MouseInput:  false,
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
			return DefaultSettings(), nil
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
	settings.Nickname = strings.TrimSpace(settings.Nickname)
	if settings.Nickname == "" {
		settings.Nickname = DefaultSettings().Nickname
	}
	if settings.DefaultPort <= 0 || settings.DefaultPort > 65535 {
		settings.DefaultPort = DefaultPort
	}
	return settings
}
