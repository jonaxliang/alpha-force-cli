package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"github.com/jonaxliang/alpha-force-cli/internal/config"
	"github.com/jonaxliang/alpha-force-cli/internal/game"
	"github.com/jonaxliang/alpha-force-cli/internal/i18n"
)

func assertPixelSize(t *testing.T, m Model) {
	t.Helper()
	frame := m.View().Content
	lines := strings.Split(frame, "\n")
	if len(lines) != m.height {
		t.Fatalf("height %d, want %d", len(lines), m.height)
	}
	for i, line := range lines {
		if w := ansi.StringWidth(line); w != m.width {
			t.Fatalf("row %d width %d, want %d: %s", i, w, m.width, ansi.Strip(line))
		}
	}
}
func TestPixelLayoutAndMouse(t *testing.T) {
	for _, lang := range []i18n.Language{i18n.LanguageEnglish, i18n.LanguageChinese} {
		for _, dims := range [][2]int{{100, 32}, {139, 35}, {160, 40}, {193, 53}} {
			m := runningSolo()
			m.settings.Graphics = config.Pixel
			m.settings.Language = lang
			m.width, m.height = dims[0], dims[1]
			arena, p := m.match.Map(), m.match.LocalPlayer()
			for _, z := range []int{0, 2, 4, 6, 8, 10} {
				m.zoom = z
				assertPixelSize(t, m)
				cam := m.camera(arena, p.Position)
				x, y := cam.Project(p.Position)
				tx, ty, ok := m.pixelMouse(x, y+pixelHeader, arena)
				if !ok || tx != p.Position.X || ty != p.Position.Y {
					t.Fatal("missed player")
				}
				if _, _, ok = m.pixelMouse(x, m.height-1, arena); ok {
					t.Fatal("HUD intercept failed")
				}
			}
			m.match.StartOpeningCountdown(game.OpeningCountdownDuration)
			assertPixelSize(t, m)
		}
	}
}
func TestPixelControlsAndProfile(t *testing.T) {
	m := runningSolo()
	now := time.Unix(42, 0)
	send := func(msg tea.Msg) {
		now = now.Add(time.Millisecond)
		updated, _ := m.updateAt(msg, now)
		m = updated.(Model)
	}
	send(tea.ColorProfileMsg{Profile: colorprofile.ANSI})
	if m.pixelMode() {
		t.Fatal("legacy terminal should use Classic")
	}
	send(tea.ColorProfileMsg{Profile: colorprofile.TrueColor})
	if !m.pixelMode() || !m.pending {
		t.Fatal("truecolor should enable weather clock")
	}
	id := m.frameID
	send(tea.KeyPressMsg{Text: "f", Code: 'f'})
	if m.frameID == id || m.deadline.Sub(now) > time.Second/60 {
		t.Fatal("effect did not preempt weather frame")
	}
	send(tea.KeyPressMsg{Text: "+"})
	if m.pixelScale() != 8 {
		t.Fatal("zoom")
	}
	send(tea.KeyPressMsg{Text: "0"})
	send(tea.KeyPressMsg{Text: "p"})
	send(tea.KeyPressMsg{Text: "g"})
	if m.pixelScale() != 6 || !m.settings.DisableRain || !m.hideRadar {
		t.Fatal("view controls")
	}
	send(tea.KeyPressMsg{Code: tea.KeyF11})
	if m.pixelMode() {
		t.Fatal("F11")
	}
	send(tea.KeyPressMsg{Text: "v"})
	if !m.pixelMode() {
		t.Fatal("V")
	}
	send(tea.KeyPressMsg{Code: tea.KeyEscape})
	send(frameMsg{m.frameID})
	if m.pending {
		t.Fatal("menu should stop frame scheduling")
	}
}
func TestPixelOnlineSnapshotAndSmoke(t *testing.T) {
	m := runningSolo()
	m.screen = screenOnline
	m.settings.Graphics = config.Pixel
	m.onlineLocalID = "p"
	enemy := game.Position{X: 36, Y: 3}
	m.onlineSnapshot = &game.OnlineSnapshot{Map: m.match.Map(), Outcome: game.OutcomeActive,
		Players:     []game.OnlinePlayerSnapshot{{ID: "p", Alive: true, Nickname: "Ace", Position: game.Position{X: 38, Y: 1}}},
		Computers:   []game.OnlineComputerSnapshot{{Alive: true, Position: enemy}},
		SmokeClouds: []game.SmokeCloud{{Position: enemy, Radius: 1}}}
	assertPixelSize(t, m)
	if strings.Contains(m.View().Content, "☠") {
		t.Fatal("enemy visible in smoke")
	}
	m.onlineSnapshot.Computers[0].ReconTaggedRemaining = time.Second
	if !strings.Contains(m.View().Content, "☠") {
		t.Fatal("tagged enemy missing")
	}
	if _, _, ok := m.pixelMouse(3, pixelHeader+3, m.match.Map()); ok {
		t.Fatal("radar intercepted as map")
	}
	p := m.onlineSnapshot.Players[0].Position
	updated, _ := m.Update(tea.KeyPressMsg{Code: 'a', Text: "a"})
	if updated.(Model).onlineSnapshot.Players[0].Position != p {
		t.Fatal("predicted movement")
	}
}
func BenchmarkPixelFrame(b *testing.B) {
	m := runningSolo()
	m.settings.Graphics = config.Pixel
	m.match.FireLocal()
	b.ReportAllocs()
	for b.Loop() {
		_ = m.View()
	}
}
