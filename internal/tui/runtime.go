package tui

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/jonaxliang/alpha-force-cli/internal/config"
	"github.com/jonaxliang/alpha-force-cli/internal/game"
	"github.com/jonaxliang/alpha-force-cli/internal/sound"
)

const (
	frameInterval = time.Second / 30
	moveInterval  = 100 * time.Millisecond
)

type frameMsg struct{ id uint64 }
type runtimeState struct {
	trueColor, hideRadar bool
	zoom                 int

	releases bool
	held     string // Most recently pressed direction wins; resume the previous one on release.
	nextMove time.Time
	frameID  uint64
	pending  bool
	deadline time.Time
	fx       animation
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m.updateAt(msg, time.Now())
}

func (m Model) updateAt(msg tea.Msg, now time.Time) (tea.Model, tea.Cmd) {
	before := m.feedback()
	var cmd tea.Cmd
	switch ev := msg.(type) {
	case tea.ColorProfileMsg:
		m.trueColor = ev.Profile == colorprofile.TrueColor
	case tea.KeyboardEnhancementsMsg:
		m.releases = ev.SupportsEventTypes()
		m.held = ""
	case tea.BlurMsg:
		m.held = ""
	case tea.KeyReleaseMsg:
		m.held = strings.ReplaceAll(m.held, strings.ToLower(string(ev.Code)), "")
	case frameMsg:
		if !m.pending || ev.id != m.frameID {
			return m, nil
		}
		m.pending = false
		if m.held != "" && before.active && !now.Before(m.nextMove) {
			m.step(m.held[len(m.held)-1:], now)
		}
	default:
		key, pressed := msg.(tea.KeyPressMsg)
		inMatch := m.screen == screenSolo || m.screen == screenOnline
		switch {
		case pressed && inMatch && !m.isTooSmall() && !key.IsRepeat && (key.Code == tea.KeyF11 || strings.EqualFold(key.String(), "v")):
			if m.pixelMode() {
				m.settings.Graphics = config.Classic
			} else {
				m.settings.Graphics = config.Pixel
			}
			cmd = saveSettings(m.settings)
		case pressed && inMatch && m.pixelMode() && !m.isTooSmall() && !key.IsRepeat && len(key.String()) == 1 && strings.Contains("+=-0gp", key.String()):
			switch key.String() {
			case "+", "=":
				m.zoom = min(10, m.pixelScale()+2)
			case "-":
				m.zoom = max(2, m.pixelScale()-2)
			case "0":
				m.zoom = 0
			case "g":
				m.hideRadar = !m.hideRadar
			case "p":
				m.settings.DisableRain = !m.settings.DisableRain
				cmd = saveSettings(m.settings)
			}
		case pressed && inMatch && !m.isTooSmall() && strings.EqualFold(key.String(), "m"):
			if !key.IsRepeat {
				cmd = m.toggleSound()
			}
		case pressed && before.active && !m.isTooSmall() && len(key.String()) == 1 && strings.Contains("wasd", key.String()):
			k := key.String()
			if m.releases {
				if !key.IsRepeat && !strings.Contains(m.held, k) {
					m.held += k
					m.step(k, now)
				}
			} else if !now.Before(m.nextMove) || !m.hasLastMoveDir || movement[k] != m.lastMoveDir {
				m.step(k, now)
			}
		default:
			updated, c := m.update(msg)
			m, cmd = updated.(Model), c
		}
	}
	after := m.feedback()
	if !after.active || m.isTooSmall() {
		m.held = ""
		m.nextMove = time.Time{}
	}
	if before.match != after.match || before.online != after.online || after.count > before.count {
		m.fx = animation{epoch: now}
		before = feedback{}
	}
	m.fx.now = now
	if before.count > 0 && after.active {
		m.fx.startUntil = now.Add(1600 * time.Millisecond)
		m.status = ""
	} else if !after.active {
		m.fx.startUntil = time.Time{}
	}
	moved := before.valid && after.valid && before.position != after.position
	if moved {
		m.fx.moved, m.fx.previous = now, before.position
	}
	if before.valid && after.valid && before.health > after.health {
		m.fx.hurt = now
	}
	if _, frame := msg.(frameMsg); !frame || moved {
		m.fx.observe(after, now)
	}
	if cue, ok := feedbackCue(before, after); ok && !m.settings.Muted {
		cmd = tea.Batch(cmd, playCue(cue))
	}
	ambient := m.pixelMode() && m.activeViewport() && !m.settings.DisableRain && (m.screen == screenSolo || m.client != nil || m.host != nil)
	if !m.isTooSmall() && (ambient || m.held != "" || now.Before(m.fx.until)) {
		delay := frameInterval
		if m.pixelMode() && now.Before(m.fx.until) {
			delay = time.Second / 60
		} else if ambient && m.held == "" {
			delay = time.Second / 12
		}
		if m.held != "" && m.nextMove.After(now) {
			delay = min(delay, m.nextMove.Sub(now))
		}
		// A new combat effect can preempt an outstanding slow weather frame.
		if m.pending && !now.Add(delay).Before(m.deadline) {
			return m, cmd
		}
		m.pending = true
		m.deadline = now.Add(delay)
		m.frameID++
		id := m.frameID
		cmd = tea.Batch(cmd, tea.Tick(delay, func(time.Time) tea.Msg { return frameMsg{id} }))
	}
	return m, cmd
}

var movement = map[string]game.Direction{"w": game.DirectionNorth, "a": game.DirectionWest, "s": game.DirectionSouth, "d": game.DirectionEast}

func (m *Model) step(k string, now time.Time) {
	if m.screen == screenSolo {
		m.moveLocal(movement[k])
	} else {
		m.sendOnlineMove(movement[k], false)
	}
	m.nextMove = now.Add(moveInterval)
}

type feedback struct {
	id                                        string
	position                                  game.Position
	match                                     *game.Match
	online, valid, active                     bool
	count, health, ammo, stamina, kills, loot int
	recon                                     time.Duration
	tracers                                   []game.Tracer
	blasts                                    []game.BlastEffect
	trails                                    []game.DashTrail
	pulses                                    []game.ReconPulse
}

func (m Model) feedback() feedback {
	var f feedback
	switch {
	case m.screen == screenSolo && m.match != nil:
		p := m.match.LocalPlayer()
		f.match = m.match
		f.count = openingCountdownSeconds(m.match.OpeningCountdownRemaining())
		f.active = p.Alive && m.match.Outcome() == game.OutcomeActive && f.count == 0
		f.id, f.position = p.ID, p.Position
		f.health, f.ammo, f.stamina, f.kills, f.loot, f.recon = p.Health+p.Armor, p.AmmoCurrent, p.Stamina, p.Eliminations, p.LootValue, p.ReconCooldown
		f.tracers, f.blasts, f.trails, f.pulses = m.match.Tracers(), m.match.Blasts(), m.match.DashTrails(), m.match.ReconPulses()
	case m.screen == screenOnline && m.onlineSnapshot != nil:
		s, p := m.onlineSnapshot, m.localOnlinePlayer()
		if p == nil {
			return f
		}
		f.online = true
		f.count = openingCountdownSeconds(s.OpeningCountdownRemaining)
		f.active = p.Alive && !p.Disconnected && s.Outcome == game.OutcomeActive && f.count == 0 && (m.host != nil || m.client != nil)
		f.id, f.position = p.ID, p.Position
		f.health, f.ammo, f.stamina, f.kills, f.loot, f.recon = p.Health+p.Armor, p.AmmoCurrent, p.Stamina, p.Eliminations, p.LootValue, p.ReconCooldown
		f.tracers, f.blasts, f.trails, f.pulses = s.Tracers, s.Blasts, s.DashTrails, s.ReconPulses
	default:
		return f
	}
	f.valid = true
	return f
}

func (m *Model) toggleSound() tea.Cmd {
	m.settings.Muted = !m.settings.Muted
	save := saveSettings(m.settings)
	if m.settings.Muted {
		return save
	}
	return tea.Batch(save, playCue(sound.Countdown))
}

func playCue(c sound.Cue) tea.Cmd { return func() tea.Msg { sound.Play(c); return nil } }
func feedbackCue(a, b feedback) (sound.Cue, bool) {
	switch {
	case !b.valid:
		return 0, false
	case b.count > 0 && a.count != b.count:
		return sound.Countdown, true
	case a.count > 0 && b.active:
		return sound.Start, true
	case !a.valid || b.count > 0:
		return 0, false
	case b.kills > a.kills:
		return sound.Kill, true
	case b.health < a.health:
		return sound.Hurt, true
	case len(b.blasts) > len(a.blasts):
		return sound.Blast, true
	case b.ammo < a.ammo:
		for _, t := range b.tracers {
			if t.Impact == game.ShotImpactCombatant && t.ShooterID == b.id {
				return sound.Hit, true
			}
		}
		return sound.Shot, true
	case b.ammo > a.ammo:
		return sound.Reload, true
	case b.recon > a.recon:
		return sound.Recon, true
	case b.stamina < a.stamina:
		return sound.Dash, true
	case b.loot > a.loot:
		return sound.Loot, true
	}
	return 0, false
}
