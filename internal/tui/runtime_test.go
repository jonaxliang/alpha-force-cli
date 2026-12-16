package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/jonaxliang/alpha-force-cli/internal/config"
	"github.com/jonaxliang/alpha-force-cli/internal/game"
	"github.com/jonaxliang/alpha-force-cli/internal/i18n"
	"github.com/jonaxliang/alpha-force-cli/internal/sound"
)

func runningSolo() Model {
	m := NewModel(config.DefaultSettings(), nil)
	m.screen = screenSolo
	m.match = game.NewSoloMatch("Ace")
	m.match.Tick(game.OpeningCountdownDuration)
	m.width, m.height = 160, 40
	return m
}

func TestMovementClock(t *testing.T) {
	m := runningSolo()
	start := time.Unix(100, 0)
	send := func(ev tea.Msg, ms int) {
		next, _ := m.updateAt(ev, start.Add(time.Duration(ms)*time.Millisecond))
		m = next.(Model)
	}
	pos := m.match.LocalPlayer().Position
	check := func(dx, dy int) {
		t.Helper()
		if got := m.match.LocalPlayer().Position; got != pos.Add(game.Position{X: dx, Y: dy}) {
			t.Fatalf("position %v, wanted start %v + (%d,%d)", got, pos, dx, dy)
		}
	}
	send(tea.KeyboardEnhancementsMsg{Flags: ansi.KittyReportEventTypes}, 0)
	send(tea.KeyPressMsg{Code: 'd', Text: "d"}, 0)
	check(1, 0)
	send(tea.KeyPressMsg{Code: 'd', Text: "d", IsRepeat: true}, 20)
	send(frameMsg{m.frameID}, 65)
	check(1, 0)
	send(frameMsg{m.frameID}, 100)
	check(2, 0)
	send(tea.KeyPressMsg{Code: 'w', Text: "w"}, 110)
	check(2, -1)
	send(tea.KeyReleaseMsg{Code: 'w'}, 120)
	send(frameMsg{m.frameID}, 210)
	check(3, -1)
	send(tea.KeyReleaseMsg{Code: 'd'}, 211)
	send(frameMsg{m.frameID}, 350)
	check(3, -1)
	if m.pending {
		t.Fatal("idle movement should stop scheduling frames")
	}
	send(tea.KeyPressMsg{Code: 'a', Text: "a"}, 400)
	send(tea.BlurMsg{}, 410)
	send(frameMsg{m.frameID}, 550)
	check(2, -1)
	send(tea.KeyboardEnhancementsMsg{}, 600)
	send(tea.KeyPressMsg{Code: 'd', Text: "d"}, 640)
	send(tea.KeyPressMsg{Code: 'd', Text: "d"}, 655)
	check(3, -1)
	send(frameMsg{m.frameID}, 780)
	check(3, -1)
	if m.pending || m.held != "" {
		t.Fatal("legacy key events must not latch")
	}
}

func TestEffectsHaveIndependentFrames(t *testing.T) {
	m := runningSolo()
	m.match.SetLocalAim(game.DirectionEast)
	now := time.Unix(42, 0)
	next, _ := m.updateAt(tea.KeyPressMsg{Code: 'f', Text: "f"}, now)
	m = next.(Model)
	p := m.match.LocalPlayer()
	shot := m.match.Tracers()[0]
	if shot.ShooterID != p.ID || !m.pending {
		t.Fatal("missing shot attribution or animation clock")
	}
	first := strings.Join(m.renderMap(), "")
	next, _ = m.updateAt(frameMsg{m.frameID}, now.Add(90*time.Millisecond))
	m = next.(Model)
	if strings.Join(m.renderMap(), "") == first {
		t.Fatal("animation did not advance between simulation ticks")
	}
	if m.match.Tracers()[0].Remaining != shot.Remaining || m.match.LocalPlayer().CooldownRemaining != p.CooldownRemaining {
		t.Fatal("animation advanced simulation")
	}
	next, _ = m.updateAt(frameMsg{m.frameID}, now.Add(game.TracerLifetime))
	if next.(Model).pending {
		t.Fatal("animation continued after effect expired")
	}
}

func TestSnapshotFeedback(t *testing.T) {
	a := feedback{online: true, valid: true, id: "p1", ammo: 8, health: 100}
	b := a
	b.ammo--
	b.tracers = []game.Tracer{{ShooterID: "p2", Impact: game.ShotImpactCombatant, Remaining: game.TracerLifetime}}
	if cue, ok := feedbackCue(a, b); !ok || cue != sound.Shot {
		t.Fatal("remote hit counted as local")
	}
	b.tracers[0].ShooterID = "p1"
	if cue, ok := feedbackCue(a, b); !ok || cue != sound.Hit {
		t.Fatal("missing hit cue")
	}
	if _, ok := feedbackCue(b, b); ok {
		t.Fatal("duplicate snapshot replayed a sound")
	}
	now := time.Unix(30, 0)
	var fx animation
	fx.observe(b, now)
	fx.now = now.Add(60 * time.Millisecond)
	fx.observe(b, fx.now)
	if fx.age(shotKey(b.tracers[0])) != 60*time.Millisecond {
		t.Fatal("duplicate snapshot restarted particle effect")
	}
}

func TestMuteBeforeMatch(t *testing.T) {
	m := NewModel(config.DefaultSettings(), nil)
	m.screen = screenSettings
	m.settingsCursor = 5
	next, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil || !next.(Model).settings.Muted {
		t.Fatal("settings should allow muting before countdown")
	}
}

func TestMuteHotkeyAndStaleTick(t *testing.T) {
	m := runningSolo()
	next, cmd := m.Update(tea.KeyPressMsg{Code: 'm', Text: "m"})
	m = next.(Model)
	if cmd == nil || !m.settings.Muted || !strings.Contains(m.View().Content, "M 音效 关") {
		t.Fatal("mute must update HUD and request save")
	}
	m.match = game.NewSoloMatch("Next")
	before := m.match.OpeningCountdownRemaining()
	_, cmd = m.Update(soloTickMsg{game.NewSoloMatch("Old")})
	if cmd != nil || m.match.OpeningCountdownRemaining() != before {
		t.Fatal("old clock advanced new match")
	}
}

func TestDashboardFitsAndTracksMouse(t *testing.T) {
	for _, lang := range []i18n.Language{i18n.LanguageChinese, i18n.LanguageEnglish} {
		for _, w := range []int{100, 119, 139, 140, 160, 189, 190, 220} {
			m := runningSolo()
			m.settings.Language = lang
			m.width, m.height = w, 32
			for _, counting := range []bool{false, true} {
				if counting {
					m.match.StartOpeningCountdown(game.OpeningCountdownDuration)
				}
				view := ansi.Strip(m.View().Content)
				assertNoRenderedLineWiderThan(t, view, w)
				if strings.Count(view, "\n") >= 32 {
					t.Fatalf("height overflow at %d", w)
				}
				found := false
				for y, line := range strings.Split(view, "\n") {
					if idx := strings.Index(line, " 4▶"); idx >= 0 {
						x := ansi.StringWidth(line[:idx]) + 3 + 3*m.matchMapCellWidth()
						mx, my, ok := m.mouseToMapCell(tea.Mouse{X: x, Y: y}, m.match.Map())
						if !ok || mx != 3 || my != 3 {
							t.Fatalf("width %d mouse mapped to (%d,%d)", w, mx, my)
						}
						found = true
					}
				}
				if !found {
					t.Fatal("missing player row")
				}
			}
		}
	}
}

func BenchmarkSoloFrame(b *testing.B) {
	m := runningSolo()
	m.match.FireLocal()
	b.ReportAllocs()
	for b.Loop() {
		_ = m.View()
	}
}

func TestCountdownUnlockAndLaunchCue(t *testing.T) {
	for _, lang := range []i18n.Language{i18n.LanguageChinese, i18n.LanguageEnglish} {
		m := runningSolo()
		m.settings.Language = lang
		m.width, m.height = 100, 32
		m.match.StartOpeningCountdown(m.soloTickInterval())
		now := time.Unix(100, 0)
		before := m.feedback()
		start := m.match.LocalPlayer().Position
		key := tea.KeyPressMsg{Code: 'd', Text: "d"}
		next, _ := m.updateAt(key, now)
		m = next.(Model)
		view := ansi.Strip(m.View().Content)
		if !strings.Contains(view, m.tr("开场倒计时  1 秒", "Opening countdown  1s")) || m.match.LocalPlayer().Position != start {
			t.Fatalf("last tick should be observation only: %s", view)
		}
		next, _ = m.updateAt(soloTickMsg{m.match}, now.Add(100*time.Millisecond))
		m = next.(Model)
		goText := m.tr("行动开始！", "GO!")
		view = ansi.Strip(m.View().Content)
		if !strings.Contains(view, goText) || strings.Contains(view, m.tr("只能观察", "Look around")) {
			t.Fatalf("unexpected start status: %s", view)
		}
		if cue, ok := feedbackCue(before, m.feedback()); !ok || cue != sound.Start {
			t.Fatal("expected distinct start sound")
		}
		next, _ = m.updateAt(key, now.Add(101*time.Millisecond))
		m = next.(Model)
		if m.match.LocalPlayer().Position == start {
			t.Fatal("movement still locked after countdown")
		}
		m.status = ""
		next, _ = m.updateAt(soloTickMsg{m.match}, now.Add(2*time.Second))
		if strings.Contains(next.(Model).View().Content, goText) {
			t.Fatal("start banner did not expire")
		}
	}
}
