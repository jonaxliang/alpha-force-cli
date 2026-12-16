package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jonaxliang/alpha-force-cli/internal/i18n"
)

func withUserConfigDir(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	return dir
}

func expectedSettingsPath(t *testing.T) string {
	t.Helper()

	configRoot, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("UserConfigDir returned error: %v", err)
	}
	return filepath.Join(configRoot, "AlphaForce", "settings.json")
}

func TestLoadUsesDefaultsWhenSettingsFileDoesNotExist(t *testing.T) {
	withUserConfigDir(t)

	settings, err := Load()
	if err != nil {
		t.Fatalf("Load returned error for missing config: %v", err)
	}

	if settings.Nickname == "" {
		t.Fatal("default nickname must not be empty")
	}
	if settings.DefaultPort != 7777 {
		t.Fatalf("default port = %d, want 7777", settings.DefaultPort)
	}
	if settings.MouseInput {
		t.Fatal("mouse input should default to false")
	}
	if settings.Language != i18n.LanguageChinese {
		t.Fatalf("default language = %q, want Chinese", settings.Language)
	}
	if settings.SetupComplete {
		t.Fatal("missing settings file should require first-run setup")
	}
}

func TestLoadAppConfigReadsEmbeddedDefaultsYAML(t *testing.T) {
	cfg, err := LoadAppConfig()
	if err != nil {
		t.Fatalf("LoadAppConfig returned error: %v", err)
	}

	if cfg.Defaults.Nickname != "Player" {
		t.Fatalf("default nickname = %q, want Player", cfg.Defaults.Nickname)
	}
	if cfg.Defaults.Port != 7777 {
		t.Fatalf("default port = %d, want 7777", cfg.Defaults.Port)
	}
	if cfg.Defaults.MouseInput {
		t.Fatal("default mouse input should be false")
	}
	if cfg.TUI.MinWidth != 100 || cfg.TUI.MinHeight != 32 {
		t.Fatalf("tui minimum size = %dx%d, want 100x32", cfg.TUI.MinWidth, cfg.TUI.MinHeight)
	}
	if got := cfg.Solo.TickInterval(); got != 100*time.Millisecond {
		t.Fatalf("solo tick interval = %s, want 100ms", got)
	}
}

func TestSaveAndLoadRoundTripSettings(t *testing.T) {
	withUserConfigDir(t)

	want := Settings{
		Nickname:      "Nova",
		DefaultPort:   8888,
		MouseInput:    true,
		Language:      i18n.LanguageEnglish,
		SetupComplete: true,
	}

	if err := Save(want); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	path := expectedSettingsPath(t)
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("settings file was not written at %s: %v", path, err)
	}

	got, err := Load()
	if err != nil {
		t.Fatalf("Load returned error after Save: %v", err)
	}

	if got != want {
		t.Fatalf("loaded settings = %+v, want %+v", got, want)
	}
}

func TestLoadFallsBackToDefaultsForCorruptSettingsFile(t *testing.T) {
	withUserConfigDir(t)

	path := expectedSettingsPath(t)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("creating config dir: %v", err)
	}
	if err := os.WriteFile(path, []byte("{not-json"), 0o644); err != nil {
		t.Fatalf("writing corrupt settings file: %v", err)
	}

	got, err := Load()
	if err == nil {
		t.Fatal("Load should report an error for corrupt settings")
	}
	if got.DefaultPort != 7777 {
		t.Fatalf("fallback default port = %d, want 7777", got.DefaultPort)
	}
	if got.Nickname == "" {
		t.Fatal("fallback nickname must not be empty")
	}
	if got.MouseInput {
		t.Fatal("fallback mouse input should default to false")
	}
	if got.Language != i18n.LanguageChinese {
		t.Fatalf("fallback language = %q, want Chinese", got.Language)
	}
}

func TestLoadTreatsExistingSettingsWithoutSetupFlagAsComplete(t *testing.T) {
	withUserConfigDir(t)

	path := expectedSettingsPath(t)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("creating config dir: %v", err)
	}
	data := []byte(`{"nickname":"Legacy","default_port":7778,"mouse_input":true}`)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("writing legacy settings file: %v", err)
	}

	got, err := Load()
	if err != nil {
		t.Fatalf("Load returned error for legacy settings: %v", err)
	}
	if !got.SetupComplete {
		t.Fatalf("legacy settings should be treated as setup complete: %+v", got)
	}
	if got.Language != i18n.LanguageChinese {
		t.Fatalf("legacy language = %q, want Chinese default", got.Language)
	}
}

func TestLoadNormalizesUnsupportedLanguageToChinese(t *testing.T) {
	withUserConfigDir(t)

	path := expectedSettingsPath(t)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("creating config dir: %v", err)
	}
	data := []byte(`{"nickname":"Nova","default_port":7778,"language":"pirate","setup_complete":true}`)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("writing settings file: %v", err)
	}

	got, err := Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if got.Language != i18n.LanguageChinese {
		t.Fatalf("unsupported language normalized to %q, want Chinese", got.Language)
	}
}

func TestMutePersists(t *testing.T) {
	withUserConfigDir(t)
	settings := DefaultSettings()
	settings.Muted = true
	if err := Save(settings); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load()
	if err != nil || !loaded.Muted {
		t.Fatalf("mute did not persist: %v", err)
	}
}
