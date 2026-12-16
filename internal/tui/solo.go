package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/jonaxliang/alpha-force-cli/internal/game"
)

const (
	mapOriginX = 0
)

type soloTickMsg struct{ match *game.Match }

func (m Model) soloTickCmd() tea.Cmd {
	match, interval := m.match, m.soloTickInterval()
	return tea.Tick(interval, func(t time.Time) tea.Msg {
		return soloTickMsg{match}
	})
}

func (m Model) soloTickInterval() time.Duration {
	return m.appConfig.Solo.TickInterval()
}

func (m Model) updateSolo(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.match == nil {
		m.match = game.NewSoloMatchWithLanguage(m.settings.Nickname, m.language())
	}

	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.screen = screenMenu
		m.status = m.tr("已返回主菜单。", "Returned to main menu.")
		return m, nil
	}

	if m.match.Outcome() != game.OutcomeActive {
		switch msg.String() {
		case "enter", "r", "R":
			m.match = game.NewSoloMatchWithLanguage(m.settings.Nickname, m.language())
			m.hasLastMoveDir = false
			m.lastAimArrowAt = time.Time{}
			m.status = m.tr("已重新开始 Solo Mode。", "Solo Mode restarted.")
			return m, m.soloTickCmd()
		}
		m.status = soloOutcomeStatusDetailed(m.match.Outcome(), m.match.Extracted(), m.match.LocalPlayer().LootValue, m.english())
		return m, nil
	}
	if m.match.OpeningCountdownRemaining() > 0 {
		m.status = ""
		return m, nil
	}

	key := msg.String()
	if arrowDir, ok := cardinalArrowDirection(key); ok {
		dir := m.snapAimArrow(arrowDir)
		m.match.SetLocalAim(dir)
		m.status = fmt.Sprintf(m.tr("瞄准方向已切换为 %s。", "Aim snapped to %s."), dir.String())
		return m, nil
	}

	switch key {
	case "W":
		m.dashLocal(game.DirectionNorth)
	case "A":
		m.dashLocal(game.DirectionWest)
	case "S":
		m.dashLocal(game.DirectionSouth)
	case "D":
		m.dashLocal(game.DirectionEast)
	case "z", "Z":
		m.dashLocal(m.match.LocalPlayer().Aim)
	case "c", "C", "tab":
		m.toggleAimLock()
	case "x", "X":
		if m.match.TriggerLocalRecon() {
			m.status = m.tr("侦察脉冲已释放：周边敌方目标已高亮标记。", "Recon Pulse deployed: nearby hostiles tagged on radar.")
		} else if cd := m.match.LocalPlayer().ReconCooldown; cd > 0 {
			m.status = fmt.Sprintf(m.tr("侦察脉冲冷却中，还需 %.1f 秒。", "Recon Pulse cooling down (%.1fs remaining)."), cd.Seconds())
		} else {
			m.status = m.tr("当前无法释放侦察脉冲。", "Cannot deploy Recon Pulse right now.")
		}
	case "q", "Q":
		m.match.RotateLocalAim(-1)
		m.status = fmt.Sprintf(m.tr("瞄准方向已调整为 %s。", "Aim direction changed to %s."), m.match.LocalPlayer().Aim.String())
	case "e", "E":
		m.match.RotateLocalAim(1)
		m.status = fmt.Sprintf(m.tr("瞄准方向已调整为 %s。", "Aim direction changed to %s."), m.match.LocalPlayer().Aim.String())
	case " ", "space", "f", "F":
		m.status = m.fireStatus(m.match.FireLocal())
	case "r", "R":
		if m.match.ReloadLocal() {
			m.status = m.tr("正在装填 Basic Rifle。", "Reloading Basic Rifle.")
		} else {
			m.status = m.tr("当前无法装填：请确认弹匣未满且对局仍在进行。", "Cannot reload now: confirm the magazine is not full and the match is still active.")
		}
	case "1", "2", "3", "4", "5":
		slot := int(key[0] - '0')
		m.status = m.itemUseStatus(m.match.UseLocalInventorySlot(slot))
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
	if m.match.OpeningCountdownRemaining() > 0 {
		m.status = ""
		return m, nil
	}

	mouse := msg.Mouse()
	mapX, mapY, ok := m.mouseToMapCell(mouse, m.match.Map())
	if !ok {
		return m, nil
	}

	player := m.match.LocalPlayer()
	dx := mapX - player.Position.X
	dy := mapY - player.Position.Y
	if dx != 0 || dy != 0 {
		m.match.SetLocalAim(game.DirectionFromDelta(dx, dy))
	}

	if _, clicked := msg.(tea.MouseClickMsg); clicked {
		switch mouse.Button {
		case tea.MouseLeft:
			m.status = m.fireStatus(m.match.FireLocal())
			return m, nil
		case tea.MouseRight:
			m.dashLocal(m.match.LocalPlayer().Aim)
			return m, nil
		}
	}

	if dx == 0 && dy == 0 {
		return m, nil
	}
	m.status = fmt.Sprintf(m.tr("鼠标瞄准方向已调整为 %s。", "Mouse aim direction changed to %s."), m.match.LocalPlayer().Aim.String())
	return m, nil
}

func (m *Model) moveLocal(direction game.Direction) {
	m.lastMoveDir = direction
	m.hasLastMoveDir = true
	if m.match.MoveLocalWithAimLock(direction, m.aimLock) {
		if m.aimLock {
			m.status = fmt.Sprintf(m.tr("战术平移向 %s（锁定瞄准 %s）。", "Strafed %s (aim locked %s)."), direction.String(), m.match.LocalPlayer().Aim.String())
			return
		}
		m.status = fmt.Sprintf(m.tr("已向 %s 移动。", "Moved %s."), direction.String())
		return
	}
	m.status = m.tr("移动被墙体、掩体或其他单位阻挡。", "Movement blocked by a wall, cover, or another unit.")
}

func (m *Model) dashLocal(direction game.Direction) {
	m.lastMoveDir = direction
	m.hasLastMoveDir = true
	steps, dashed := m.match.DashLocal(direction, m.aimLock)
	if dashed {
		m.status = fmt.Sprintf(m.tr("战术冲刺向 %s（%d 格，剩余体力 %d%%）。", "Tactical dash %s (%d tiles, stamina %d%%)."), direction.String(), steps, m.match.LocalPlayer().Stamina)
		return
	}
	if steps > 0 {
		m.status = fmt.Sprintf(m.tr("体力不足，改为普通移动向 %s。", "Low stamina; stepped %s instead."), direction.String())
		return
	}
	m.status = m.tr("冲刺被墙体、掩体或其他单位阻挡。", "Dash blocked by a wall, cover, or another unit.")
}

func (m Model) soloView() string {
	if m.match == nil {
		return "Solo Mode\n\nStarting match..."
	}

	state := m.soloMapState()
	if m.pixelMode() && m.match.Outcome() == game.OutcomeActive {
		return m.pixelView(state, m.match.LocalPlayer(), m.match.OpeningCountdownRemaining(), m.match.Events())
	}
	return m.dashboard(renderTacticalMapState(state), m.renderStatusPanel(), m.match.Map().Width, "Solo Mode", m.match.LocalPlayer().Nickname, m.match.OpeningCountdownRemaining())
}

func (m Model) renderMap() []string { return renderTacticalMapState(m.soloMapState()) }

func (m Model) soloMapState() tacticalMapState {
	arena := m.match.Map()
	units := make([]tacticalUnit, 0, len(m.match.ComputerOpponents())+1)
	for _, opponent := range m.match.ComputerOpponents() {
		units = append(units, tacticalUnit{
			Position:    opponent.Position,
			Aim:         opponent.Aim,
			Kind:        tacticalUnitComputer,
			Behavior:    opponent.AIPersonality.String(),
			Alive:       opponent.Alive,
			ReconTagged: opponent.ReconTaggedRemaining > 0,
			Armor:       opponent.Armor,
		})
	}

	local := m.match.LocalPlayer()
	extracting := local.Alive && local.ExtractionProgress > 0
	units = append(units, tacticalUnit{
		Position:   local.Position,
		Aim:        local.Aim,
		Kind:       tacticalUnitLocal,
		Alive:      local.Alive,
		Extracting: extracting,
		Armor:      local.Armor,
	})

	state := tacticalMapState{
		FX:               m.fx,
		Arena:            arena,
		Tracers:          m.match.Tracers(),
		DashTrails:       m.match.DashTrails(),
		ReconPulses:      m.match.ReconPulses(),
		Blasts:           m.match.Blasts(),
		Units:            units,
		Items:            m.match.GroundItems(),
		Smokes:           m.match.SmokeClouds(),
		AimRay:           m.match.LocalAimRay(),
		Visibility:       m.match.LocalVisibility(game.DefaultVisionRadius),
		Extracting:       extracting,
		OpeningCountdown: m.match.OpeningCountdownRemaining() > 0,
		CellWidth:        m.matchMapCellWidth(),
		English:          m.english(),
	}

	if !local.Alive {
		state.Overlay = localEliminatedMapTextForLanguage(m.english())
		state.AlertStyle = true
		return state
	}
	if hasEliminationTracer(m.match.Tracers()) {
		if overlay := localKillMapText(m.match.Events(), local.Nickname, m.english()); overlay != "" {
			state.Overlay = overlay
			state.OverlayTop = true
			state.AlertStyle = true
			return state
		}
	}
	return state
}

func hasEliminationTracer(tracers []game.Tracer) bool {
	for _, tracer := range tracers {
		if tracer.Eliminated {
			return true
		}
	}
	return false
}

func (m Model) renderStatusPanel() []string {
	local := m.match.LocalPlayer()
	events := m.match.Events()
	totalOpponents := len(m.match.ComputerOpponents())

	active := m.match.Outcome() == game.OutcomeActive

	lines := []string{dashboardPlayerTitleStyle.Render(m.tr("PLAYER / 本地状态", "PLAYER"))}
	if banner := soloOutcomeBannerDetailed(m.match.Outcome(), m.match.Extracted(), m.english()); banner != "" {
		style := hudBadStyle
		if m.match.Outcome() == game.OutcomeVictory {
			style = meterExtStyle
		}
		lines = append(lines, style.Render(banner))
	}

	lines = append(lines, m.playerHUD(local, m.match.Map().HasExtractionZone())...)
	if !local.Alive {
		lines = append(lines, hudBadStyle.Render(m.tr("你已被淘汰，不能继续行动。按 Esc 返回主菜单，按 Ctrl+C 退出。", "You have been eliminated and cannot act. Press Esc for main menu, Ctrl+C to quit.")))
	}
	if alert := localDamageAlert(local.Nickname, local.Health, events); alert != "" {
		lines = append(lines, hudBadStyle.Render(alert))
	}

	lines = append(lines, fmt.Sprintf(m.tr("对局结果: %s  Computer Opponents: %d/%d", "Outcome: %s  Computer Opponents: %d/%d"), m.match.Outcome().String(), m.match.AliveOpponentCount(), totalOpponents))
	if active {
		lines = append(lines, m.legend()...)
	} else {
		lines = append(lines, settlementLinesForLanguage(m.match.Settlement(), m.match.LocalPlayer().ID, m.english())...)
		lines = append(lines, hudGoodStyle.Render(m.tr("重新开游戏：R 重开，Enter 重开，Esc 返回主界面。", "Restart match: R or Enter restarts, Esc returns to main menu.")))
	}
	return append(lines, m.eventHUD(events, combatSummaryFromEventsForLanguage(events, local.Health, local.Alive, m.english()))...)
}

func combatSummaryFromEvents(events []string, health int, alive bool) string {
	return combatSummaryFromEventsForLanguage(events, health, alive, false)
}

func combatSummaryFromEventsForLanguage(events []string, health int, alive bool, english bool) string {
	if !alive {
		if english {
			return hudBadStyle.Render("× eliminated")
		}
		return hudBadStyle.Render("× 你已被淘汰")
	}
	if len(events) == 0 {
		if english {
			return hudMutedStyle.Render("No combat yet")
		}
		return hudMutedStyle.Render("等待交火")
	}
	latest := events[0]
	switch {
	case strings.Contains(latest, "成功撤离") || strings.Contains(latest, "extracted safely"):
		if english {
			return meterExtStyle.Render("EX extracted safely")
		}
		return meterExtStyle.Render("EX 安全撤离")
	case strings.Contains(latest, "淘汰") || strings.Contains(latest, "eliminated"):
		if english {
			return hudBadStyle.Render("K! elimination")
		}
		return hudBadStyle.Render("K! 淘汰事件")
	case strings.Contains(latest, "命中") || strings.Contains(latest, "hit"):
		if english {
			return hudWarnStyle.Render("!! hit / damage")
		}
		return hudWarnStyle.Render("!! 命中 / 受击")
	case strings.Contains(latest, "阻挡") || strings.Contains(latest, "blocked"):
		if english {
			return hudWarnStyle.Render("## blocked by cover")
		}
		return hudWarnStyle.Render("## 掩体阻挡")
	case strings.Contains(latest, "侦察脉冲") || strings.Contains(latest, "Recon Pulse"):
		if english {
			return meterArmorStyle.Render("◎ recon scan")
		}
		return meterArmorStyle.Render("◎ 侦察扫描")
	case strings.Contains(latest, "搜刮") || strings.Contains(latest, "secured "):
		if english {
			return meterLootStyle.Render("$ loot secured")
		}
		return meterLootStyle.Render("$ 搜刮战利品")
	case strings.Contains(latest, "胜利") || strings.Contains(latest, "获胜"):
		if english {
			return hudGoodStyle.Render("K! victory confirmed")
		}
		return hudGoodStyle.Render("K! 胜利确认")
	case strings.Contains(latest, "失败") || strings.Contains(latest, "defeat"):
		if english {
			return hudBadStyle.Render("× defeat confirmed")
		}
		return hudBadStyle.Render("× 失败确认")
	case health < game.StartingHealth:
		if english {
			return hudWarnStyle.Render("!! local damaged")
		}
		return hudWarnStyle.Render("!! 本地受伤")
	default:
		if english {
			return hudMutedStyle.Render("In combat")
		}
		return hudMutedStyle.Render("战斗中")
	}
}

func localKillMapText(events []string, localNickname string, english bool) string {
	target, eventEnglish := latestLocalKillTarget(events, localNickname)
	if target == "" {
		return ""
	}
	if english || eventEnglish {
		return "ELIMINATED " + target
	}
	return "击杀 " + target
}

func latestLocalKillTarget(events []string, localNickname string) (string, bool) {
	chinesePrefix := localNickname + " 淘汰 "
	englishPrefix := localNickname + " eliminated "
	for _, event := range events {
		if target, ok := trimKillTarget(event, chinesePrefix, "。"); ok {
			return target, false
		}
		if target, ok := trimKillTarget(event, englishPrefix, "."); ok {
			return target, true
		}
	}
	return "", false
}

func trimKillTarget(event string, prefix string, suffix string) (string, bool) {
	if !strings.HasPrefix(event, prefix) {
		return "", false
	}
	target := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(event, prefix), suffix))
	if target == "" {
		return "", false
	}
	return target, true
}

func settlementLines(settlement game.MatchSettlement, localID string) []string {
	return settlementLinesForLanguage(settlement, localID, false)
}

func settlementLinesForLanguage(settlement game.MatchSettlement, localID string, english bool) []string {
	if settlement.Outcome == game.OutcomeActive {
		return nil
	}
	winner := settlement.WinnerName
	if winner == "" {
		winner = "未定"
		if english {
			winner = "TBD"
		}
	}
	modeTag := ""
	if settlement.Extracted {
		if english {
			modeTag = " [EXTRACTED]"
		} else {
			modeTag = " [安全撤离]"
		}
	}
	lines := []string{
		"",
		hudWarnStyle.Render(textForLanguage("战后结算", "Settlement", english)) + textForLanguage("  胜者: ", "  Winner: ", english) + winner + modeTag,
	}
	if settlement.Local.ID != "" {
		lines = append(lines, settlementStatLineForLanguage(settlement.Local, english))
	}
	displayed := 0
	for _, player := range settlement.Players {
		if displayed >= 3 && player.ID != localID {
			continue
		}
		if displayed >= 4 {
			lines = append(lines, hudMutedStyle.Render(fmt.Sprintf(textForLanguage("+%d Players 未显示", "+%d Players hidden", english), len(settlement.Players)-displayed)))
			break
		}
		lines = append(lines, settlementStatLineForLanguage(player, english))
		displayed++
	}
	if len(settlement.Computers) > 0 {
		lines = append(lines, settlementComputerLineForLanguage(settlement.Computers, english))
	}
	return lines
}

func settlementStatLine(stat game.CombatantSettlement) string {
	return settlementStatLineForLanguage(stat, false)
}

func settlementStatLineForLanguage(stat game.CombatantSettlement, english bool) string {
	lootSuffix := ""
	if stat.LootValue > 0 {
		lootSuffix = " " + formatLootValue(stat.LootValue)
	}
	if english {
		return fmt.Sprintf("%s  fired %d  hits %d  dealt %d  taken %d  elims %d%s",
			stat.Nickname, stat.ShotsFired, stat.Hits, stat.DamageDealt, stat.DamageTaken, stat.Eliminations, lootSuffix)
	}
	return fmt.Sprintf("%s  开火 %d  命中 %d  造成 %d  承受 %d  淘汰 %d%s",
		stat.Nickname, stat.ShotsFired, stat.Hits, stat.DamageDealt, stat.DamageTaken, stat.Eliminations, lootSuffix)
}

func settlementComputerLine(computers []game.CombatantSettlement) string {
	return settlementComputerLineForLanguage(computers, false)
}

func settlementComputerLineForLanguage(computers []game.CombatantSettlement, english bool) string {
	alive := 0
	sample := ""
	for _, computer := range computers {
		if computer.Alive {
			alive++
		}
		if sample == "" {
			sample = fmt.Sprintf("%s[%s]", computer.Nickname, computer.Behavior)
		}
	}
	if english {
		return fmt.Sprintf("AI settlement: %d/%d alive  %s", alive, len(computers), sample)
	}
	return fmt.Sprintf("AI 结算: %d/%d 存活  %s", alive, len(computers), sample)
}

func fireStatus(result game.ShotResult) string {
	return fireStatusForLanguage(result, false)
}

func (m Model) fireStatus(result game.ShotResult) string {
	return fireStatusForLanguage(result, m.english())
}

func fireStatusForLanguage(result game.ShotResult, english bool) string {
	if !result.Fired {
		switch result.Reason {
		case "cooldown":
			if english {
				return "Basic Rifle is cooling down. Fire again shortly."
			}
			return "Basic Rifle 冷却中，稍后再射击。"
		case "reloading":
			if english {
				return "Reloading. Cannot fire."
			}
			return "正在装弹，无法射击。"
		case "empty":
			if english {
				return "Basic Rifle magazine is empty. Press R to reload."
			}
			return "Basic Rifle 弹匣已空，按 R 装弹。"
		case "match ended":
			if english {
				return "Match has ended."
			}
			return "对局已结束。"
		default:
			if english {
				return "Cannot fire right now."
			}
			return "当前无法射击。"
		}
	}
	if result.Eliminated {
		if english {
			return "Target eliminated! +1"
		}
		return "目标击杀！+1"
	}
	switch result.Impact {
	case game.ShotImpactCombatant:
		if english {
			return fmt.Sprintf("Shot fired. Hit target for %d damage.", game.BasicRifleDamage)
		}
		return fmt.Sprintf("命中目标，造成 %d 伤害。", game.BasicRifleDamage)
	case game.ShotImpactWall, game.ShotImpactHalfCover:
		if english {
			return "Shot blocked by " + shotImpactEnglish(result.Impact) + "."
		}
		return "射击被" + shotImpactChinese(result.Impact) + "阻挡。"
	case game.ShotImpactSmoke:
		if english {
			return "Shot blocked by smoke."
		}
		return "射击被烟雾阻挡。"
	default:
		if english {
			return "Shot fired and missed."
		}
		return "已开火，未命中目标。"
	}
}

func shotImpactChinese(impact game.ShotImpact) string {
	switch impact {
	case game.ShotImpactWall:
		return "墙体"
	case game.ShotImpactHalfCover:
		return "半掩体"
	case game.ShotImpactSmoke:
		return "烟雾"
	default:
		return "目标"
	}
}

func shotImpactEnglish(impact game.ShotImpact) string {
	switch impact {
	case game.ShotImpactWall:
		return "wall"
	case game.ShotImpactHalfCover:
		return "half cover"
	case game.ShotImpactSmoke:
		return "smoke"
	default:
		return "target"
	}
}

func inventorySummary(inventory []game.InventoryItem) string {
	return inventorySummaryForLanguage(inventory, false)
}

func inventorySummaryForLanguage(inventory []game.InventoryItem, english bool) string {
	if len(inventory) == 0 {
		if english {
			return "empty"
		}
		return "空"
	}
	parts := make([]string, 0, game.MaxInventorySlots)
	for i := 0; i < game.MaxInventorySlots; i++ {
		if i >= len(inventory) {
			if english {
				parts = append(parts, fmt.Sprintf("%d:-", i+1))
				continue
			}
			parts = append(parts, fmt.Sprintf("%d:空", i+1))
			continue
		}
		parts = append(parts, fmt.Sprintf("%d:%s", i+1, localizedItemName(inventory[i].Kind, english)))
	}
	return strings.Join(parts, " ")
}

func compactItemLegendSuffixForLanguage(english bool, cellWidth int) string {
	if cellWidth == compactTacticalCellWidth {
		if english {
			return " | +med ~smk Aarm *frg $gld"
		}
		return " | +医 ~烟 A甲 *雷 $金"
	}
	if english {
		return " | +M ~S [A *F $G"
	}
	return " | +M医 ~S烟 [A甲 *F雷 $G金"
}

func textForLanguage(chinese string, englishText string, english bool) string {
	if english {
		return englishText
	}
	return chinese
}

func (m Model) itemUseStatus(result game.ItemUseResult) string {
	if result.Used {
		return fmt.Sprintf(m.tr("已使用栏位 %d：%s。", "Used slot %d: %s."), result.Slot, localizedItemName(result.Kind, m.english()))
	}
	switch result.Reason {
	case "empty slot":
		return fmt.Sprintf(m.tr("栏位 %d 为空。请先拾取道具，最多可携带 5 个。", "Slot %d is empty. Pick up an item first; you can carry up to 5."), result.Slot)
	case "health full":
		return m.tr("生命值已满，急救包暂未使用。", "Health is full. Medkit was not used.")
	case "armor full":
		return m.tr("护甲值已满，防弹插板暂未使用。", "Armor is full. Armor Plate was not used.")
	case "match unavailable":
		return m.tr("当前无法使用道具：请确认对局已经开始且你仍然存活。", "Cannot use item now: confirm the match has started and you are alive.")
	default:
		return m.tr("当前无法使用该道具。", "Cannot use that item now.")
	}
}

func soloOutcomeStatus(outcome game.Outcome) string {
	return soloOutcomeStatusDetailed(outcome, false, 0, false)
}

func soloOutcomeStatusDetailed(outcome game.Outcome, extracted bool, lootValue int, english bool) string {
	switch outcome {
	case game.OutcomeVictory:
		if extracted {
			if english {
				return fmt.Sprintf("Extracted safely with %s loot!", formatLootValue(lootValue))
			}
			return fmt.Sprintf("安全撤离！带出 %s 战利品。", formatLootValue(lootValue))
		}
		if english {
			return "Victory. All Computer Opponents were eliminated."
		}
		return "胜利。所有 Computer Opponents 已被淘汰。"
	case game.OutcomeFailure:
		if english {
			return "Defeat. Local Player was eliminated."
		}
		return "失败。本地 Player 已被淘汰。"
	default:
		if english {
			return "Solo match in progress."
		}
		return "Solo match 进行中。"
	}
}
