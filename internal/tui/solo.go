package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"alpha-force-cli/internal/game"
)

const (
	mapOriginX = 0
)

type soloTickMsg time.Time

func soloTickCmd(interval time.Duration) tea.Cmd {
	return tea.Tick(interval, func(t time.Time) tea.Msg {
		return soloTickMsg(t)
	})
}

func (m Model) soloTickInterval() time.Duration {
	return m.appConfig.Solo.TickInterval()
}

func (m Model) updateSolo(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.match == nil {
		m.match = game.NewSoloMatch(m.settings.Nickname)
	}

	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.screen = screenMenu
		m.status = "Back at main menu."
		return m, nil
	}

	if m.match.Outcome() != game.OutcomeActive {
		m.status = soloOutcomeStatus(m.match.Outcome())
		return m, nil
	}

	switch msg.String() {
	case "w":
		m.moveLocal(game.DirectionNorth)
	case "a":
		m.moveLocal(game.DirectionWest)
	case "s":
		m.moveLocal(game.DirectionSouth)
	case "d":
		m.moveLocal(game.DirectionEast)
	case "q", "Q":
		m.match.RotateLocalAim(-1)
		m.status = "Aim adjusted to " + m.match.LocalPlayer().Aim.String() + "."
	case "e", "E":
		m.match.RotateLocalAim(1)
		m.status = "Aim adjusted to " + m.match.LocalPlayer().Aim.String() + "."
	case " ", "space", "f", "F":
		m.status = fireStatus(m.match.FireLocal())
	case "r", "R":
		if m.match.ReloadLocal() {
			m.status = "Reloading Basic Rifle."
		} else {
			m.status = "Reload not available."
		}
	}
	return m, nil
}

func (m Model) updateSoloMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if m.match == nil {
		return m, nil
	}
	if m.match.Outcome() != game.OutcomeActive {
		return m, nil
	}

	mouse := tea.MouseEvent(msg)
	arena := m.match.Map()
	mapY := mouse.Y - m.soloMapOriginY() - tacticalMapGridOffsetY
	mapX := (mouse.X - mapOriginX - tacticalMapGridOffsetX) / tacticalCellWidth
	if mapX < 0 || mapY < 0 || mapX >= arena.Width || mapY >= arena.Height {
		return m, nil
	}

	player := m.match.LocalPlayer()
	dx := mapX - player.Position.X
	dy := mapY - player.Position.Y
	if dx == 0 && dy == 0 {
		return m, nil
	}
	m.match.SetLocalAim(game.DirectionFromDelta(dx, dy))
	m.status = "Mouse aim adjusted to " + m.match.LocalPlayer().Aim.String() + "."
	return m, nil
}

func (m *Model) moveLocal(direction game.Direction) {
	if m.match.MoveLocal(direction) {
		m.status = "Moved " + direction.String() + "."
		return
	}
	m.status = "Movement blocked by cover or wall."
}

func (m Model) soloView() string {
	if m.match == nil {
		return "Solo Mode\n\nStarting match..."
	}

	mapLines := m.renderMap()
	panelLines := m.renderStatusPanel()

	var b strings.Builder
	b.WriteString(dashboardMapTitleStyle.Render("MAP / 地图"))
	b.WriteString("  ")
	b.WriteString(hudMutedStyle.Render("Solo Mode"))
	b.WriteByte('\n')
	lineCount := len(mapLines)
	if len(panelLines) > lineCount {
		lineCount = len(panelLines)
	}
	for i := 0; i < lineCount; i++ {
		if i < len(mapLines) {
			b.WriteString(mapLines[i])
		} else {
			b.WriteString(tacticalMapBlank(m.match.Map().Width))
		}
		b.WriteString(hudMutedStyle.Render("  │  "))
		if i < len(panelLines) {
			b.WriteString(panelLines[i])
		}
		b.WriteByte('\n')
	}
	return strings.TrimRight(b.String(), "\n")
}

func (m Model) renderMap() []string {
	arena := m.match.Map()
	units := make([]tacticalUnit, 0, len(m.match.ComputerOpponents())+1)
	for _, opponent := range m.match.ComputerOpponents() {
		units = append(units, tacticalUnit{
			Position: opponent.Position,
			Aim:      opponent.Aim,
			Kind:     tacticalUnitComputer,
			Alive:    opponent.Alive,
		})
	}

	local := m.match.LocalPlayer()
	units = append(units, tacticalUnit{
		Position: local.Position,
		Aim:      local.Aim,
		Kind:     tacticalUnitLocal,
		Alive:    local.Alive,
	})
	return renderTacticalMap(arena, m.match.Tracers(), units)
}

func (m Model) renderStatusPanel() []string {
	local := m.match.LocalPlayer()
	events := m.match.Events()
	totalOpponents := len(m.match.ComputerOpponents())

	lines := []string{dashboardPlayerTitleStyle.Render("PLAYER / 本地状态")}
	if banner := soloOutcomeBanner(m.match.Outcome()); banner != "" {
		lines = append(lines, hudBadStyle.Render(banner))
	}
	lines = append(lines,
		hudLabelStyle.Render("本地 Player: ")+local.Nickname,
		fmt.Sprintf("生命值: %d/%d  弹药: %d/%d", local.Health, game.StartingHealth, local.AmmoCurrent, local.AmmoMax),
	)
	if !local.Alive {
		lines = append(lines, hudBadStyle.Render("你已被淘汰，不能继续行动。按 Esc 返回主菜单，按 Ctrl+C 退出。"))
	}
	if alert := localDamageAlert(local.Nickname, local.Health, events); alert != "" {
		lines = append(lines, hudBadStyle.Render(alert))
	}
	lines = append(lines,
		fmt.Sprintf("%s  瞄准: %s  淘汰数: %d", reloadLine(local), local.Aim.String(), local.Eliminations),
		fmt.Sprintf("对局结果: %s  Computer Opponents: %d/%d", m.match.Outcome().String(), m.match.AliveOpponentCount(), totalOpponents),
		hudMutedStyle.Render("图例: ▲ 本地 Player | ▵ Computer Opponent"),
		hudMutedStyle.Render("█ Wall | ▰ Half Cover | × 轨迹 | !! 命中 | K! 击杀 | ## 阻挡 | × 已淘汰"),
		"",
		dashboardCombatTitleStyle.Render("COMBAT / 战斗反馈")+"  "+combatSummaryFromEvents(events, local.Health, local.Alive),
		dashboardEventsTitleStyle.Render("EVENTS / 事件日志"),
	)

	for i := 0; i < 8; i++ {
		line := ""
		if i < len(events) {
			line += styleEvent(events[i])
		}
		lines = append(lines, line)
	}

	return lines
}

func combatSummaryFromEvents(events []string, health int, alive bool) string {
	if !alive {
		return hudBadStyle.Render("× 你已被淘汰")
	}
	if len(events) == 0 {
		return hudMutedStyle.Render("等待交火")
	}
	latest := events[0]
	switch {
	case strings.Contains(latest, "eliminated"):
		return hudBadStyle.Render("K! 淘汰事件")
	case strings.Contains(latest, "hit"):
		return hudWarnStyle.Render("!! 命中 / 受击")
	case strings.Contains(latest, "blocked"):
		return hudWarnStyle.Render("## 掩体阻挡")
	case health < game.StartingHealth:
		return hudWarnStyle.Render("!! 本地受伤")
	default:
		return hudMutedStyle.Render("战斗中")
	}
}

func reloadLine(local game.Combatant) string {
	if local.Reloading {
		return fmt.Sprintf("Reloading: %.1fs", local.ReloadRemaining.Seconds())
	}
	if local.CooldownRemaining > 0 {
		return fmt.Sprintf("Reloading: Ready, cooldown %.1fs", local.CooldownRemaining.Seconds())
	}
	return "Reloading: Ready"
}

func fireStatus(result game.ShotResult) string {
	if !result.Fired {
		switch result.Reason {
		case "cooldown":
			return "Basic Rifle 冷却中，稍后再射击。"
		case "reloading":
			return "正在装弹，无法射击。"
		case "empty":
			return "Basic Rifle 弹匣已空，按 R 装弹。"
		case "match ended":
			return "对局已结束。"
		default:
			return "当前无法射击。"
		}
	}
	if result.Eliminated {
		return "目标击杀！+1"
	}
	switch result.Impact {
	case game.ShotImpactCombatant:
		return fmt.Sprintf("命中目标，造成 %d 伤害。", game.BasicRifleDamage)
	case game.ShotImpactWall, game.ShotImpactHalfCover:
		return "射击被" + shotImpactChinese(result.Impact) + "阻挡。"
	default:
		return "已开火，未命中目标。"
	}
}

func shotImpactChinese(impact game.ShotImpact) string {
	switch impact {
	case game.ShotImpactWall:
		return "墙体"
	case game.ShotImpactHalfCover:
		return "半掩体"
	default:
		return "目标"
	}
}

func soloOutcomeStatus(outcome game.Outcome) string {
	switch outcome {
	case game.OutcomeVictory:
		return "Victory. All Computer Opponents eliminated."
	case game.OutcomeFailure:
		return "Failure. Local Player eliminated."
	default:
		return "Solo match in progress."
	}
}

func (m Model) soloMapOriginY() int {
	y := 4
	if len(m.warnings) > 0 {
		y += len(m.warnings) + 1
	}
	return y
}

func placeName(rows [][]rune, position game.Position, name string) {
	nameY := position.Y - 1
	if nameY < 0 || nameY >= len(rows) {
		return
	}
	startX := position.X
	if startX+len([]rune(name)) > len(rows[nameY]) {
		startX = len(rows[nameY]) - len([]rune(name))
	}
	if startX < 0 {
		startX = 0
	}
	for i, char := range name {
		x := startX + i
		if x >= len(rows[nameY]) {
			return
		}
		rows[nameY][x] = char
	}
}

func placeRune(rows [][]rune, position game.Position, value rune) {
	if position.Y < 0 || position.Y >= len(rows) {
		return
	}
	if position.X < 0 || position.X >= len(rows[position.Y]) {
		return
	}
	rows[position.Y][position.X] = value
}
