package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jonaxliang/alpha-force-cli/internal/game"
)

func (m Model) updateOnline(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		m.closeOnline()
		return m, tea.Quit
	case "esc":
		m.closeOnline()
		m.screen = screenMenu
		m.status = m.tr("已关闭在线房间并返回主菜单。", "Closed online room and returned to main menu.")
		return m, nil
	}
	if m.onlineSnapshot != nil && m.onlineSnapshot.Outcome != game.OutcomeActive {
		switch msg.String() {
		case "enter", "r", "R":
			return m.restartOnlineMatch()
		default:
			return m, nil
		}
	}
	if m.onlineSnapshot != nil && m.onlineSnapshot.OpeningCountdownRemaining > 0 {
		m.status = m.tr("开场倒计时中：先确认你的 ▲ 标识和敌方 ☠ 位置。", "Opening countdown: confirm your ▲ marker and enemy ☠ positions.")
		return m, nil
	}

	key := msg.String()
	if arrowDir, ok := cardinalArrowDirection(key); ok {
		dir, stamp := resolveArrowAimDirection(arrowDir, m.lastAimArrow, m.lastAimArrowAt, time.Now())
		m.lastAimArrow = arrowDir
		m.lastAimArrowAt = stamp
		m.sendOnlineInput(inputWithAim(dir))
		return m, nil
	}

	switch key {
	case "w":
		m.sendOnlineMove(game.DirectionNorth, false)
	case "a":
		m.sendOnlineMove(game.DirectionWest, false)
	case "s":
		m.sendOnlineMove(game.DirectionSouth, false)
	case "d":
		m.sendOnlineMove(game.DirectionEast, false)
	case "W":
		m.sendOnlineMove(game.DirectionNorth, true)
	case "A":
		m.sendOnlineMove(game.DirectionWest, true)
	case "S":
		m.sendOnlineMove(game.DirectionSouth, true)
	case "D":
		m.sendOnlineMove(game.DirectionEast, true)
	case "z", "Z":
		m.sendOnlineMove(m.localOnlineAim(), true)
	case "c", "C", "tab":
		m.aimLock = !m.aimLock
		if m.aimLock {
			m.status = m.tr("瞄准锁定已开启：移动时保持当前瞄准方向（战术平移）。", "Aim lock ON: strafing preserves your current aim direction.")
		} else {
			m.status = m.tr("瞄准锁定已关闭：移动时自动面向前进方向。", "Aim lock OFF: movement turns your aim toward travel direction.")
		}
	case "x", "X":
		m.sendOnlineInput(game.OnlineInput{Recon: true})
	case "q", "Q":
		m.sendOnlineInput(inputWithAim(m.localOnlineAim().Rotate(-1)))
	case "e", "E":
		m.sendOnlineInput(inputWithAim(m.localOnlineAim().Rotate(1)))
	case " ", "space", "f", "F":
		m.sendOnlineInput(game.OnlineInput{Fire: true})
	case "r", "R":
		m.sendOnlineInput(game.OnlineInput{Reload: true})
	case "1", "2", "3", "4", "5":
		m.sendOnlineInput(game.OnlineInput{UseSlot: int(key[0] - '0')})
	}
	return m, nil
}

func (m Model) updateOnlineMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if m.onlineSnapshot == nil || m.onlineSnapshot.Outcome != game.OutcomeActive {
		return m, nil
	}
	if m.onlineSnapshot.OpeningCountdownRemaining > 0 {
		return m, nil
	}
	local := m.localOnlinePlayer()
	if local == nil || !local.Alive {
		return m, nil
	}

	mouse := tea.MouseEvent(msg)
	arena := m.onlineSnapshot.Map
	originX := mapOriginX + m.matchViewLeftPadding()
	mapY := mouse.Y - m.soloMapOriginY() - tacticalMapGridOffsetY
	mapX := (mouse.X - originX - tacticalMapGridOffsetX) / m.matchMapCellWidth()
	if mapX < 0 || mapY < 0 || mapX >= arena.Width || mapY >= arena.Height {
		return m, nil
	}

	dx := mapX - local.Position.X
	dy := mapY - local.Position.Y
	var aimPtr *game.Direction
	if dx != 0 || dy != 0 {
		dir := game.DirectionFromDelta(dx, dy)
		aimPtr = &dir
	}

	if mouse.Action == tea.MouseActionPress {
		switch mouse.Button {
		case tea.MouseButtonLeft:
			m.sendOnlineInput(game.OnlineInput{Aim: aimPtr, Fire: true})
			return m, nil
		case tea.MouseButtonRight:
			dir := local.Aim
			if aimPtr != nil {
				dir = *aimPtr
			}
			m.sendOnlineMove(dir, true)
			return m, nil
		}
	}

	if aimPtr != nil {
		m.sendOnlineInput(inputWithAim(*aimPtr))
	}
	return m, nil
}

func (m *Model) sendOnlineMove(direction game.Direction, dash bool) {
	m.lastMoveDir = direction
	m.hasLastMoveDir = true
	input := game.OnlineInput{
		Move:    &direction,
		KeepAim: m.aimLock,
		Dash:    dash,
	}
	if !m.aimLock {
		aim := direction
		input.Aim = &aim
	}
	m.sendOnlineInput(input)
}

func (m Model) restartOnlineMatch() (tea.Model, tea.Cmd) {
	if m.lobbyRole != lobbyRoleHost {
		m.status = m.tr("只有 Host Player 可以重新开游戏；可按 Esc 返回主界面。", "Only the Host Player can restart the match; press Esc to return to the main menu.")
		return m, nil
	}
	if hasDisconnectedOnlinePlayer(m.onlineSnapshot) {
		m.status = m.tr("无法重新开游戏：房间内有玩家已断线。请按 Esc 返回主界面后重新创建房间。", "Cannot restart: a player in the room has disconnected. Press Esc and create a new room.")
		return m, nil
	}
	if m.host == nil {
		m.status = m.tr("无法重新开游戏：Host 服务尚未就绪。请按 Esc 返回主界面后重新创建房间。", "Cannot restart: Host service is not ready. Press Esc and create a new room.")
		return m, nil
	}
	if err := m.host.Restart(); err != nil {
		m.status = m.tr("无法重新开游戏："+err.Error()+"。请按 Esc 返回主界面后重新创建房间。", "Cannot restart: "+err.Error()+". Press Esc and create a new room.")
		return m, nil
	}
	m.onlineLocalID = "host"
	m.hasLastMoveDir = false
	m.lastAimArrowAt = time.Time{}
	m.status = m.tr("已重新开始 Online 对局，正在等待 Host snapshot。", "Online match restarted. Waiting for Host snapshot.")
	return m, m.pollActiveLobby()
}

func hasDisconnectedOnlinePlayer(snapshot *game.OnlineSnapshot) bool {
	if snapshot == nil {
		return false
	}
	for _, player := range snapshot.Players {
		if player.Disconnected {
			return true
		}
	}
	return false
}

func onlineLocalKillMapText(snapshot game.OnlineSnapshot, localID string) string {
	for _, player := range snapshot.Players {
		if player.ID == localID {
			return localKillMapText(snapshot.Events, player.Nickname, false)
		}
	}
	return ""
}

func (m *Model) sendOnlineInput(input game.OnlineInput) {
	input.PlayerID = m.onlineLocalID
	if m.lobbyRole == lobbyRoleHost && m.host != nil {
		m.host.SubmitInput(input)
		m.status = m.tr("输入已提交到 Host 模拟。", "Input submitted to Host simulation.")
		return
	}
	if m.lobbyRole == lobbyRoleClient && m.client != nil {
		if err := m.client.SendInput(input); err != nil {
			m.status = m.tr("输入发送失败："+err.Error()+"。请检查连接状态。", "Failed to send input: "+err.Error()+". Check connection status.")
			return
		}
		m.status = m.tr("输入已发送给 Host。", "Input sent to Host.")
		return
	}
	m.status = m.tr("Online 连接尚未就绪。", "Online connection is not ready.")
}

func (m Model) onlineView() string {
	if m.onlineSnapshot == nil {
		return m.tr("Online Room Mode\n\n正在等待 Host snapshot...", "Online Room Mode\n\nWaiting for Host snapshot...")
	}

	mapLines := renderOnlineMapForCellWidthLanguage(*m.onlineSnapshot, m.onlineLocalID, m.matchMapCellWidth(), m.english())
	panelLines := m.renderOnlineStatusPanel()

	var b strings.Builder
	if local := m.localOnlinePlayer(); local != nil {
		if banner := openingCountdownBannerForLanguage("Online", localIdentityTextForLanguage(local.Nickname, m.english()), m.onlineSnapshot.OpeningCountdownRemaining, m.english()); banner != "" {
			b.WriteString(banner)
			b.WriteByte('\n')
		}
	}
	b.WriteString(dashboardMapTitleStyle.Render(m.tr("MAP / 地图", "MAP")))
	b.WriteString("  ")
	b.WriteString(hudMutedStyle.Render(m.tr("Online Room Mode · 烽火地带", "Online Room Mode · Hazard Ops")))
	b.WriteByte('\n')
	lineCount := len(mapLines)
	if len(panelLines) > lineCount {
		lineCount = len(panelLines)
	}
	for i := 0; i < lineCount; i++ {
		if i < len(mapLines) {
			b.WriteString(mapLines[i])
		} else {
			b.WriteString(tacticalMapBlankForCellWidth(m.onlineSnapshot.Map.Width, m.matchMapCellWidth()))
		}
		b.WriteString(hudMutedStyle.Render("  │  "))
		if i < len(panelLines) {
			b.WriteString(panelLines[i])
		}
		b.WriteByte('\n')
	}
	return strings.TrimRight(b.String(), "\n")
}

func renderOnlineMap(snapshot game.OnlineSnapshot, localID string) []string {
	return renderOnlineMapForWidth(snapshot, localID, false)
}

func renderOnlineMapForWidth(snapshot game.OnlineSnapshot, localID string, compact bool) []string {
	cellWidth := tacticalCellWidth
	if compact {
		cellWidth = compactTacticalCellWidth
	}
	return renderOnlineMapForCellWidth(snapshot, localID, cellWidth)
}

func renderOnlineMapForCellWidth(snapshot game.OnlineSnapshot, localID string, cellWidth int) []string {
	return renderOnlineMapForCellWidthLanguage(snapshot, localID, cellWidth, false)
}

func renderOnlineMapForCellWidthLanguage(snapshot game.OnlineSnapshot, localID string, cellWidth int, english bool) []string {
	arena := snapshot.Map
	units := make([]tacticalUnit, 0, len(snapshot.Players)+len(snapshot.Computers))
	localEliminated := false
	localExtracting := false
	for _, computer := range snapshot.Computers {
		units = append(units, tacticalUnit{
			Position:    computer.Position,
			Aim:         computer.Aim,
			Kind:        tacticalUnitComputer,
			Behavior:    computer.Behavior,
			Alive:       computer.Alive,
			ReconTagged: computer.ReconTaggedRemaining > 0,
			Armor:       computer.Armor,
		})
	}
	for _, player := range snapshot.Players {
		kind := tacticalUnitPlayer
		extracting := player.Alive && player.ExtractionProgress > 0
		if player.ID == localID {
			kind = tacticalUnitLocal
			localEliminated = !player.Alive
			localExtracting = extracting
		} else if localID == "" && (player.IsHost || player.ID == "host") {
			kind = tacticalUnitHost
			localExtracting = extracting
		}
		units = append(units, tacticalUnit{
			Position:    player.Position,
			Aim:         player.Aim,
			Kind:        kind,
			Alive:       player.Alive,
			ReconTagged: player.ReconTaggedRemaining > 0,
			Extracting:  extracting,
			Armor:       player.Armor,
		})
	}

	viewPlayerID := localID
	if viewPlayerID == "" {
		viewPlayerID = "host"
	}

	state := tacticalMapState{
		Arena:            arena,
		Tracers:          snapshot.Tracers,
		DashTrails:       snapshot.DashTrails,
		ReconPulses:      snapshot.ReconPulses,
		Blasts:           snapshot.Blasts,
		Units:            units,
		Items:            snapshot.GroundItems,
		Smokes:           snapshot.SmokeClouds,
		AimRay:           snapshot.AimRayForPlayer(viewPlayerID),
		Visibility:       snapshot.VisibilityForPlayer(viewPlayerID, game.DefaultVisionRadius),
		Extracting:       localExtracting,
		OpeningCountdown: snapshot.OpeningCountdownRemaining > 0,
		CellWidth:        cellWidth,
		English:          english,
	}

	if localEliminated {
		state.Overlay = localEliminatedMapTextForLanguage(english)
		state.AlertStyle = true
		return renderTacticalMapState(state)
	}
	if hasEliminationTracer(snapshot.Tracers) {
		if overlay := onlineLocalKillMapText(snapshot, localID); overlay != "" {
			state.Overlay = overlay
			state.OverlayTop = true
			state.AlertStyle = true
			return renderTacticalMapState(state)
		}
	}
	state.Overlay = openingCountdownMapTextForLanguage(snapshot.OpeningCountdownRemaining, english)
	return renderTacticalMapState(state)
}

func (m Model) renderOnlineStatusPanel() []string {
	snapshot := m.onlineSnapshot
	local := m.localOnlinePlayer()
	compact := m.useCompactMatchMap()
	connection := snapshot.Connection
	if connection == "" {
		connection = "Connected"
	}
	connection = connectionTextForLanguage(connection, m.english())

	lines := []string{dashboardPlayerTitleStyle.Render(m.tr("PLAYER / 本地状态", "PLAYER"))}
	if banner := onlineOutcomeBanner(*snapshot, m.onlineLocalID); banner != "" {
		style := hudBadStyle
		if snapshot.Outcome == game.OutcomeVictory && (snapshot.WinnerID == "" || snapshot.WinnerID == m.onlineLocalID) {
			style = meterExtStyle
		}
		lines = append(lines, style.Render(banner))
	}
	lines = append(lines,
		m.tr("连接状态: ", "Connection: ")+connection,
		fmt.Sprintf("Tick: %d  Players: %d/%d  AI: %d/%d", snapshot.Tick, len(snapshot.Players), game.MaxOnlinePlayers, onlineAliveComputers(snapshot.Computers), len(snapshot.Computers)),
		fmt.Sprintf(m.tr("Surviving Players: %d  对局结果: %s", "Surviving Players: %d  Outcome: %s"), onlineAlivePlayers(snapshot.Players), snapshot.Outcome.String()),
	)
	if snapshot.WinnerName != "" {
		lines = append(lines, hudWarnStyle.Render(m.tr("获胜者: ", "Winner: ")+snapshot.WinnerName))
	}
	if local != nil {
		hpBar := renderMeterBar(local.Health, game.StartingHealth, 6, healthMeterStyle(local.Health, game.StartingHealth))
		armorBar := renderMeterBar(local.Armor, game.MaxArmor, 4, meterArmorStyle)
		localBadge := tacticalLocalStyle.Render(" " + filledDirectionGlyph(local.Aim) + " ")
		localCoord := hudWarnStyle.Render(fmt.Sprintf("(%d,%d)", local.Position.X+1, local.Position.Y+1))
		if compact {
			lines = append(lines,
				fmt.Sprintf("%s%s %s %s%d/%d %s%d%%", hudLabelStyle.Render("Local: "), local.Nickname, localCoord, m.tr("护甲:", "AP:"), local.Armor, game.MaxArmor, m.tr("体力:", "ST:"), local.Stamina),
				fmt.Sprintf(m.tr("生命值: %d/%d %s  弹药: %d/%d", "Health: %d/%d %s  Ammo: %d/%d"), local.Health, game.StartingHealth, hpBar, local.AmmoCurrent, local.AmmoMax),
			)
		} else {
			ammoPips := renderAmmoPips(local.AmmoCurrent, local.AmmoMax)
			staminaBar := renderMeterBar(local.Stamina, game.MaxStamina, 5, meterStamStyle)
			lines = append(lines,
				"",
				fmt.Sprintf("%s%s %s %s  %s %d/%d %s", hudLabelStyle.Render("Local: "), localBadge, local.Nickname, localCoord, m.tr("护甲:", "Armor:"), local.Armor, game.MaxArmor, armorBar),
				fmt.Sprintf(m.tr("生命值: %d/%d %s  弹药: %d/%d %s", "Health: %d/%d %s  Ammo: %d/%d %s"), local.Health, game.StartingHealth, hpBar, local.AmmoCurrent, local.AmmoMax, ammoPips),
				renderWeaponRig(local.Reloading, local.ReloadRemaining, local.CooldownRemaining, local.AmmoCurrent, local.AmmoMax, local.Aim, m.english()),
				fmt.Sprintf("%s %s %d%%  %s  %s", m.tr("体力:", "Stam:"), staminaBar, local.Stamina, reconStatusText(local.ReconCooldown, m.english()), aimLockStatusText(m.aimLock, m.english())),
				extractionStatusLine(local.ExtractionProgress, local.Extracted, local.LootValue, local.LootCount, snapshot.Map.HasExtractionZone(), false, m.english()),
			)
			lines = append(lines, "", dashboardAlertsTitleStyle.Render(m.tr("提醒 / 态势", "ALERTS")), m.tr("当前提示: ", "Status: ")+m.status)
		}
		if snapshot.OpeningCountdownRemaining > 0 {
			lines = append(lines, hudWarnStyle.Render(openingCountdownPanelTextForLanguage(local.Nickname, snapshot.OpeningCountdownRemaining, m.english())))
		}
		if !local.Alive {
			lines = append(lines, hudBadStyle.Render(m.tr("你已被淘汰，等待本局结束。按 Esc 离开房间，按 Ctrl+C 退出。", "You have been eliminated. Wait for the match to end. Press Esc to leave, Ctrl+C to quit.")))
		}
		if alert := localDamageAlert(local.Nickname, local.Health, snapshot.Events); alert != "" {
			lines = append(lines, hudBadStyle.Render(alert))
		}
		if compact {
			lines = append(lines,
				fmt.Sprintf(m.tr("%s  Aim: %s  淘汰数: %d", "%s  Aim: %s  Eliminations: %d"), onlineReloadLineForLanguage(*local, m.english()), local.Aim.String(), local.Eliminations),
				extractionStatusLine(local.ExtractionProgress, local.Extracted, local.LootValue, local.LootCount, snapshot.Map.HasExtractionZone(), true, m.english())+"  "+aimLockStatusText(m.aimLock, m.english()),
				m.tr("道具栏: ", "Inventory: ")+inventorySummaryForLanguage(local.Inventory, m.english()),
			)
		} else {
			lines = append(lines,
				fmt.Sprintf(m.tr("%s  Aim: %s  淘汰数: %d", "%s  Aim: %s  Eliminations: %d"), onlineReloadLineForLanguage(*local, m.english()), local.Aim.String(), local.Eliminations),
				m.tr("道具栏: ", "Inventory: ")+inventorySummaryForLanguage(local.Inventory, m.english()),
			)
		}
	}
	unitLegend := styledOnlineUnitLegend(m.english(), m.matchMapCellWidth())
	tileLegend := m.tr("█ Wall | ▰ Half Cover | × 轨迹 | !! 命中 | K! 击杀 | ## 阻挡 | × 已淘汰", "█ Wall | ▰ Half Cover | × trail | !! hit | K! kill | ## blocked | × down")
	itemLegend := styledItemLegend(m.english(), m.matchMapCellWidth())
	if m.matchMapCellWidth() != tacticalCellWidth {
		tileLegend = m.tr("█墙 ▰掩体 ×轨迹 !!命中 K!击杀 ##阻挡 ×淘汰", "█wall ▰cover ×trail !!hit K!kill ##block ×down")
	}
	if !compact {
		lines = append(lines, "")
	}
	lines = append(lines,
		hudLabelStyle.Render("Players: ")+onlinePlayerSummary(snapshot.Players, m.onlineLocalID),
		fmt.Sprintf("AI: %d/%d  %s", onlineAliveComputers(snapshot.Computers), len(snapshot.Computers), onlineComputerSummary(snapshot.Computers)),
		unitLegend,
		hudMutedStyle.Render(tileLegend),
	)
	if itemLegend != "" {
		lines = append(lines, itemLegend)
	}
	if snapshot.Settlement != nil {
		lines = append(lines, settlementLinesForLanguage(*snapshot.Settlement, m.onlineLocalID, m.english())...)
	}
	if snapshot.Outcome != game.OutcomeActive {
		lines = append(lines, "", m.onlineRestartActionLine())
	}
	if !compact {
		lines = append(lines, "")
	}
	lines = append(lines,
		dashboardCombatTitleStyle.Render(m.tr("COMBAT / 战斗反馈", "COMBAT"))+"  "+onlineCombatSummaryForLanguage(snapshot.Events, local, m.english()),
		dashboardEventsTitleStyle.Render(m.tr("EVENTS / 事件日志", "EVENTS")),
	)

	for i := 0; i < 4; i++ {
		line := ""
		if i < len(snapshot.Events) {
			line += styleEvent(snapshot.Events[i])
		}
		lines = append(lines, line)
	}
	return lines
}

func (m Model) onlineRestartActionLine() string {
	if m.lobbyRole == lobbyRoleHost {
		return hudGoodStyle.Render(m.tr("重新开游戏：R 重开，Enter 重开，Esc 返回主界面。", "Restart match: R or Enter restarts, Esc returns to main menu."))
	}
	return hudWarnStyle.Render(m.tr("等待 Host 重开；Esc 返回主界面。", "Waiting for Host restart; Esc returns to main menu."))
}

func onlineCombatSummary(events []string, local *game.OnlinePlayerSnapshot) string {
	return onlineCombatSummaryForLanguage(events, local, false)
}

func onlineCombatSummaryForLanguage(events []string, local *game.OnlinePlayerSnapshot, english bool) string {
	health := game.StartingHealth
	alive := true
	if local != nil {
		health = local.Health
		alive = local.Alive
	}
	return combatSummaryFromEventsForLanguage(events, health, alive, english)
}

func (m Model) localOnlinePlayer() *game.OnlinePlayerSnapshot {
	if m.onlineSnapshot == nil {
		return nil
	}
	for i := range m.onlineSnapshot.Players {
		if m.onlineSnapshot.Players[i].ID == m.onlineLocalID {
			return &m.onlineSnapshot.Players[i]
		}
	}
	return nil
}

func (m Model) localOnlineAim() game.Direction {
	if local := m.localOnlinePlayer(); local != nil {
		return local.Aim
	}
	return game.DirectionNorth
}

func inputWithMove(direction game.Direction) game.OnlineInput {
	return game.OnlineInput{Move: &direction, Aim: &direction}
}

func inputWithAim(direction game.Direction) game.OnlineInput {
	return game.OnlineInput{Aim: &direction}
}

func onlineReloadLine(local game.OnlinePlayerSnapshot) string {
	return onlineReloadLineForLanguage(local, false)
}

func onlineReloadLineForLanguage(local game.OnlinePlayerSnapshot, english bool) string {
	if local.Reloading {
		if english {
			return fmt.Sprintf("Reloading: %.1fs", local.ReloadRemaining.Seconds())
		}
		return fmt.Sprintf("装弹中: %.1fs", local.ReloadRemaining.Seconds())
	}
	if local.CooldownRemaining > 0 {
		if english {
			return fmt.Sprintf("Reload: ready, cooldown %.1fs", local.CooldownRemaining.Seconds())
		}
		return fmt.Sprintf("装弹: 就绪，冷却 %.1fs", local.CooldownRemaining.Seconds())
	}
	if english {
		return "Reload: ready"
	}
	return "装弹: 就绪"
}

func connectionText(connection string) string {
	return connectionTextForLanguage(connection, false)
}

func connectionTextForLanguage(connection string, english bool) string {
	if strings.EqualFold(connection, "connected") {
		if english {
			return "Connected"
		}
		return "已连接"
	}
	return connection
}

func onlineAlivePlayers(players []game.OnlinePlayerSnapshot) int {
	count := 0
	for _, player := range players {
		if player.Alive {
			count++
		}
	}
	return count
}

func onlineAliveComputers(computers []game.OnlineComputerSnapshot) int {
	count := 0
	for _, computer := range computers {
		if computer.Alive {
			count++
		}
	}
	return count
}

func onlinePlayerSummary(players []game.OnlinePlayerSnapshot, localID string) string {
	if len(players) == 0 {
		return "none"
	}
	parts := make([]string, 0, 2)
	displayed := 0
	if localID != "" {
		for _, player := range players {
			if player.ID == localID {
				parts = append(parts, onlinePlayerSummaryPart(player, localID))
				displayed++
				break
			}
		}
	}
	if displayed == 0 {
		parts = append(parts, onlinePlayerSummaryPart(players[0], localID))
		displayed = 1
	}
	if remaining := len(players) - displayed; remaining > 0 {
		parts = append(parts, fmt.Sprintf("+%d more", remaining))
	}
	return strings.Join(parts, " | ")
}

func onlinePlayerSummaryPart(player game.OnlinePlayerSnapshot, localID string) string {
	marker := " "
	if player.ID == localID {
		marker = "*"
	}
	state := "up"
	if player.Disconnected {
		state = "disc"
	}
	if !player.Alive {
		state = "down"
	}
	role := "P"
	if player.IsHost {
		role = "HOST"
	}
	return fmt.Sprintf("%s %s[%s] %dHP %s", marker, player.Nickname, role, player.Health, state)
}

func onlineComputerSummary(computers []game.OnlineComputerSnapshot) string {
	for _, computer := range computers {
		if computer.Alive {
			behavior := computer.Behavior
			if behavior == "" {
				behavior = "均衡"
			}
			return fmt.Sprintf("%s[%s] %dHP", computer.Nickname, behavior, computer.Health)
		}
	}
	if len(computers) > 0 {
		return "all down"
	}
	return "none"
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
