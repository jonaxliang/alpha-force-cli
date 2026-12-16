package tui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/jonaxliang/alpha-force-cli/internal/config"
	"github.com/jonaxliang/alpha-force-cli/internal/game"
	"github.com/jonaxliang/alpha-force-cli/internal/render"
)

func (m Model) pixelMode() bool {
	return m.settings.Graphics == config.Pixel || (m.settings.Graphics == config.Auto && m.trueColor)
}
func (m Model) graphicsText() string {
	if m.settings.Graphics == config.Pixel {
		return "Pixel"
	}
	if m.settings.Graphics == config.Classic {
		return "Classic"
	}
	if m.pixelMode() {
		return m.tr("自动 (Pixel)", "Auto (Pixel)")
	}
	return m.tr("自动 (Classic)", "Auto (Classic)")
}
func (m Model) activeViewport() bool {
	switch m.screen {
	case screenSolo:
		return m.match != nil && m.match.Outcome() == game.OutcomeActive
	case screenOnline:
		return m.onlineSnapshot != nil && m.onlineSnapshot.Outcome == game.OutcomeActive && m.localOnlinePlayer() != nil
	}
	return false
}

const pixelHeader = 2
const pixelFooter = 3

func (m Model) pixelScale() int {
	if m.zoom != 0 {
		return m.zoom
	}
	if m.width >= 180 && m.height >= 48 {
		return 8
	}
	if m.width >= 128 && m.height >= 36 {
		return 6
	}
	return 4
}
func (m Model) camera(arena game.Map, pos game.Position) render.Camera {
	return render.NewCamera(max(100, m.width), max(32, m.height)-pixelHeader-pixelFooter, m.pixelScale(), arena, pos)
}

func (m Model) radarWidth(cam render.Camera, arena game.Map) int {
	if m.hideRadar || cam.Scale*arena.Width <= cam.Columns && cam.Scale*arena.Height <= cam.Rows*2 {
		return 0
	}
	return (arena.Width+1)/2 + 2
}

// Keep the radar away from the local player at the north-east corner.
func radarX(cam render.Camera, width int, pos game.Position) int {
	x, row := cam.Project(pos)
	if x >= cam.Columns-width-5 && row < 11 {
		return 1
	}
	return cam.Columns - width - 1
}
func (m Model) pixelMouse(x, y int, arena game.Map) (int, int, bool) {
	var pos game.Position
	if m.screen == screenOnline {
		pos = m.localOnlinePlayer().Position
	} else {
		pos = m.match.LocalPlayer().Position
	}
	cam := m.camera(arena, pos)
	row := y - pixelHeader
	w := m.radarWidth(cam, arena)
	left := radarX(cam, w, pos)
	if w > 0 && row >= 1 && row < 1+2+(arena.Height+3)/4 && x >= left && x < left+w {
		return 0, 0, false
	}
	return cam.World(x, row, arena)
}

var pickupColors = map[game.ItemKind]render.Color{
	game.ItemMedkit: 0xff6679, game.ItemArmorPlate: 0x62caff, game.ItemFragGrenade: 0xff8746,
	game.ItemSmokeGrenade: 0xd4e6ed, game.ItemGoldBar: 0xffd951, game.ItemIntel: 0xc99aff, game.ItemDogtag: 0xff9bad,
}

// Adapt the shared state once, without mutating slices owned by the Host.
func (s tacticalMapState) pixelWorld(rain bool) render.World {
	fx := s.FX
	w := render.World{Arena: s.Arena, Visible: s.Visibility, Smoke: s.Smokes, Ray: s.AimRay, Opening: s.OpeningCountdown, Extracting: s.Extracting, Rain: rain}
	if !fx.now.IsZero() {
		w.Frame = max(0, int(fx.now.Sub(fx.epoch).Milliseconds()/83))
		if elapsed := fx.now.Sub(fx.moved); !fx.moved.IsZero() && elapsed < moveInterval {
			w.Previous = fx.previous
			w.TrailStrength = int((moveInterval - elapsed) * 105 / moveInterval)
		}
		w.Hurt = !fx.hurt.IsZero() && fx.now.Sub(fx.hurt) < 200*time.Millisecond
	}
	for _, u := range s.Units {
		local := u.Kind == tacticalUnitLocal || u.Kind == tacticalUnitHost
		if u.Alive && !local && !u.ReconTagged && inSmoke(u.Position, s.Smokes) {
			continue
		}
		marker := '●'
		if local {
			marker = []rune(filledDirectionGlyph(u.Aim))[0]
		} else if u.Kind == tacticalUnitComputer {
			marker = '☠'
		}
		w.Actors = append(w.Actors, render.Actor{Pos: u.Position, Aim: u.Aim, Local: local, Marker: marker, Alive: u.Alive, Tagged: u.ReconTagged})
	}
	for _, i := range s.Items {
		label, _ := tacticalItemCell(i.Kind, 2)
		w.Items = append(w.Items, render.Pickup{Pos: i.Position, Label: label, Color: pickupColors[i.Kind]})
	}
	for _, t := range s.Tracers {
		t.Remaining = game.TracerLifetime - fx.age(shotKey(t))
		w.Shots = append(w.Shots, t)
	}
	for _, t := range s.DashTrails {
		if len(t.Cells) == 0 {
			continue
		}
		t.Remaining = game.DashTrailLifetime - fx.age(effectKey{'d', t.Cells[0], ""})
		w.Trails = append(w.Trails, t)
	}
	for _, p := range s.ReconPulses {
		p.Remaining = p.Duration - fx.age(effectKey{'r', p.Origin, ""})
		w.Pulses = append(w.Pulses, p)
	}
	for _, b := range s.Blasts {
		b.Remaining = game.BlastLifetime - fx.age(effectKey{'b', b.Center, ""})
		w.Blasts = append(w.Blasts, b)
	}
	return w
}
func inSmoke(p game.Position, clouds []game.SmokeCloud) bool {
	for _, c := range clouds {
		if absTactical(c.Position.X-p.X)+absTactical(c.Position.Y-p.Y) <= c.Radius {
			return true
		}
	}
	return false
}

var (
	railStyle = lipgloss.NewStyle().Background(lipgloss.Color("#10232F")).Foreground(lipgloss.Color("#A9CBDA"))
	cyanChip  = lipgloss.NewStyle().Background(lipgloss.Color("#52E2D4")).Foreground(lipgloss.Color("#051923")).Bold(true)
)

func rail(w int, left, right string) string {
	right = ansi.Truncate(right, w-3, "…")
	room := w - lipgloss.Width(right) - 3
	left = ansi.Truncate(left, room, "…")
	return railStyle.Render(" " + left + strings.Repeat(" ", max(1, room-lipgloss.Width(left)+1)) + right + " ")
}

func (m Model) pixelView(state tacticalMapState, p game.Combatant, remaining time.Duration, events []string) string {
	cam := m.camera(state.Arena, p.Position)
	w := cam.Columns
	world := state.pixelWorld(!m.settings.DisableRain)
	frame := render.Draw(cam, world)
	mode := "SOLO"
	if m.screen == screenOnline {
		mode = "LAN"
	}
	zone := m.tr("零号大坝", "ZERO DAM")
	weather := m.tr("雨夜", "RAIN")
	if !world.Rain {
		weather = m.tr("夜间", "NIGHT")
	}
	title := fmt.Sprintf("◈ ALPHA FORCE   /   %s   /   %s   ·   %s", zone, mode, weather)
	sound := "SFX"
	if m.settings.Muted {
		sound = m.tr("静音", "MUTED")
	}
	meta := fmt.Sprintf("X%02d Y%02d  │  %s %d  │  %s  │  M %s", p.Position.X+1, p.Position.Y+1, m.tr("淘汰", "KILLS"), p.Eliminations, formatLootValue(p.LootValue), sound)
	status := m.status
	if status == "" && len(events) > 0 && !countdownEvent(events[0]) {
		status = events[0]
	}
	if len(m.warnings) > 0 {
		status = m.warnings[0]
	}
	if state.Overlay != "" && (!state.OverlayTop || m.fx.now.Before(m.fx.until)) {
		status = state.Overlay
	}
	sub := rail(w, status, m.tr("绿色 EX  ·  停留 3 秒撤离", "GREEN EX  ·  HOLD 3s"))
	var lines []string
	if remaining > 0 {
		var guide []string
		sub, guide = m.openingHUD(w, p.Nickname, remaining, nil)
		const box = 50
		x := w - box - 1
		if px, _ := cam.Project(p.Position); px >= w/2 {
			x = 1
		}
		for i, line := range guide {
			guide[i] = railStyle.Width(box).Render(" " + ansi.Truncate(line, box-2, "…"))
		}
		guide = append([]string{cyanChip.Width(box).Render(m.tr(" ◈  部署准备    /    零号大坝", " ◈  DEPLOYMENT    /    ZERO DAM"))}, guide...)
		lines = frame.Panel(x, 1, box, guide)
	} else {
		if m.fx.now.Before(m.fx.startUntil) && m.status == "" && state.Overlay == "" {
			sub = launchStyle.Width(w).Align(lipgloss.Center).Render(m.tr("行动开始！  WASD 移动   方向键瞄准   空格开火", "GO!  WASD to move   Arrows to aim   Space to fire"))
		}
		if world.Hurt {
			sub = tacticalHitImpactStyle.Width(w).Align(lipgloss.Center).Render(m.tr("受到攻击！", "TAKING DAMAGE"))
		}
		if rw := m.radarWidth(cam, state.Arena); rw > 0 {
			radar := []string{cyanChip.Width(rw).Render(m.tr(" 雷达   /   G 隐藏", " RADAR   /   G HIDE"))}
			for _, line := range render.Radar(world) {
				radar = append(radar, railStyle.Render(" ")+line+railStyle.Render(" "))
			}
			radar = append(radar, railStyle.Width(rw).Render(m.tr(" ▲你  ●玩家  •敌人", " ▲ YOU  • CONTACTS")))
			lines = frame.Panel(radarX(cam, rw, p.Position), 1, rw, radar)
		} else {
			lines = frame.Lines()
		}
	}
	hud := m.pixelBars(w, p)
	return strings.Join([]string{rail(w, title, meta), sub, strings.Join(lines, "\n"), hud}, "\n")
}

func (m Model) pixelBars(w int, p game.Combatant) string {
	hp := renderMeterBar(p.Health, game.StartingHealth, 10, healthMeterStyle(p.Health, game.StartingHealth))
	ap := renderMeterBar(p.Armor, game.MaxArmor, 6, meterArmorStyle)
	st := renderMeterBar(p.Stamina, game.MaxStamina, 6, meterStamStyle)
	left := fmt.Sprintf(" %s  HP %s %3d   AP %s %2d   ST %s %3d", tacticalLocalStyle.Render(" "+filledDirectionGlyph(p.Aim)+" "), hp, p.Health, ap, p.Armor, st, p.Stamina)
	right := fmt.Sprintf("%s  %s  %d/%d ", weaponReloadLine(p.Reloading, p.ReloadRemaining, p.CooldownRemaining, m.english()), renderAmmoPips(p.AmmoCurrent, p.AmmoMax), p.AmmoCurrent, p.AmmoMax)
	if p.ExtractionProgress > 0 {
		right = extractionStatusLine(p.ExtractionProgress, p.Extracted, p.LootValue, p.LootCount, true, true, m.english())
	}
	left = ansi.Truncate(left, w-lipgloss.Width(right)-1, "")
	bars := left + strings.Repeat(" ", w-lipgloss.Width(left)-lipgloss.Width(right)) + right
	gear := m.tr("道具  ", "GEAR  ") + inventorySummaryForLanguage(p.Inventory, m.english())
	ability := reconStatusText(p.ReconCooldown, m.english()) + "   " + aimLockStatusText(m.aimLock, m.english())
	help := m.tr("WASD 移动  方向键瞄准  空格开火  R 装弹  Shift 冲刺", "WASD move  Arrows aim  Space fire  R reload  Shift dash")
	view := m.tr("± 缩放  G 雷达  P 雨  V 经典  Esc", "± zoom  G radar  P rain  V Classic  Esc")
	return strings.Join([]string{bars, rail(w, gear, ability), rail(w, help, view)}, "\n")
}
