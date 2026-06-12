package config

import (
	_ "embed"
	"fmt"
	"time"

	"github.com/jonaxliang/alpha-force-cli/internal/i18n"

	"gopkg.in/yaml.v3"
)

//go:embed defaults.yaml
var defaultConfigYAML []byte

type AppConfig struct {
	Defaults DefaultsConfig `yaml:"defaults"`
	TUI      TUIConfig      `yaml:"tui"`
	Solo     SoloConfig     `yaml:"solo"`
}

type DefaultsConfig struct {
	Nickname   string `yaml:"nickname"`
	Port       int    `yaml:"port"`
	MouseInput bool   `yaml:"mouse_input"`
	Language   string `yaml:"language"`
}

type TUIConfig struct {
	MinWidth  int `yaml:"min_width"`
	MinHeight int `yaml:"min_height"`
}

type SoloConfig struct {
	TickIntervalMS int `yaml:"tick_interval_ms"`
}

func (c SoloConfig) TickInterval() time.Duration {
	return time.Duration(c.TickIntervalMS) * time.Millisecond
}

func LoadAppConfig() (AppConfig, error) {
	cfg, err := parseAppConfig(defaultConfigYAML)
	if err != nil {
		return hardcodedAppConfig(), err
	}
	return cfg, nil
}

func DefaultAppConfig() AppConfig {
	cfg, err := LoadAppConfig()
	if err != nil {
		return hardcodedAppConfig()
	}
	return cfg
}

func NormalizeAppConfig(cfg AppConfig) AppConfig {
	hardcoded := hardcodedAppConfig()
	if cfg.Defaults.Nickname == "" {
		cfg.Defaults.Nickname = hardcoded.Defaults.Nickname
	}
	if cfg.Defaults.Port <= 0 || cfg.Defaults.Port > 65535 {
		cfg.Defaults.Port = hardcoded.Defaults.Port
	}
	cfg.Defaults.Language = string(i18n.NormalizeLanguage(i18n.Language(cfg.Defaults.Language)))
	if cfg.TUI.MinWidth <= 0 {
		cfg.TUI.MinWidth = hardcoded.TUI.MinWidth
	}
	if cfg.TUI.MinHeight <= 0 {
		cfg.TUI.MinHeight = hardcoded.TUI.MinHeight
	}
	if cfg.Solo.TickIntervalMS <= 0 {
		cfg.Solo.TickIntervalMS = hardcoded.Solo.TickIntervalMS
	}
	return cfg
}

func parseAppConfig(data []byte) (AppConfig, error) {
	var cfg AppConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return AppConfig{}, fmt.Errorf("load embedded config defaults: %w", err)
	}
	return NormalizeAppConfig(cfg), nil
}

func hardcodedAppConfig() AppConfig {
	return AppConfig{
		Defaults: DefaultsConfig{
			Nickname:   "Player",
			Port:       DefaultPort,
			MouseInput: false,
			Language:   string(i18n.LanguageChinese),
		},
		TUI: TUIConfig{
			MinWidth:  100,
			MinHeight: 32,
		},
		Solo: SoloConfig{
			TickIntervalMS: 100,
		},
	}
}
