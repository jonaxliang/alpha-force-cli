package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"alpha-force-cli/internal/game"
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

	switch msg.String() {
	case "w":
		m.sendOnlineInput(inputWithMove(game.DirectionNorth))
	case "a":
		m.sendOnlineInput(inputWithMove(game.DirectionWest))
	case "s":
		m.sendOnlineInput(inputWithMove(game.DirectionSouth))
	case "d":
		m.sendOnlineInput(inputWithMove(game.DirectionEast))
	case "q", "Q":
		m.sendOnlineInput(inputWithAim(m.localOnlineAim().Rotate(-1)))
	case "e", "E":
		m.sendOnlineInput(inputWithAim(m.localOnlineAim().Rotate(1)))
	case " ", "space", "f", "F":
		m.sendOnlineInput(game.OnlineInput{Fire: true})
	case "r", "R":
		m.sendOnlineInput(game.OnlineInput{Reload: true})
	}
	return m, nil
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

	mapLines := renderOnlineMapForCellWidth(*m.onlineSnapshot, m.onlineLocalID, m.matchMapCellWidth())
	panelLines := m.renderOnlineStatusPanel()

	var b strings.Builder
	if local := m.localOnlinePlayer(); local != nil {
		if banner := openingCountdownBanner("Online", localIdentityText(local.Nickname), m.onlineSnapshot.OpeningCountdownRemaining); banner != "" {
			b.WriteString(banner)
			b.WriteByte('\n')
		}
	}
	b.WriteString(dashboardMapTitleStyle.Render("MAP / 地图"))
	b.WriteString("  ")
	b.WriteString(hudMutedStyle.Render("Online Room Mode"))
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
	arena := snapshot.Map
	units := make([]tacticalUnit, 0, len(snapshot.Players)+len(snapshot.Computers))
	localEliminated := false
	for _, computer := range snapshot.Computers {
		units = append(units, tacticalUnit{
			Position: computer.Position,
			Aim:      computer.Aim,
			Kind:     tacticalUnitComputer,
			Alive:    computer.Alive,
		})
	}
	for _, player := range snapshot.Players {
		kind := tacticalUnitPlayer
		if player.ID == localID {
			kind = tacticalUnitLocal
			localEliminated = !player.Alive
		} else if localID == "" && (player.IsHost || player.ID == "host") {
			kind = tacticalUnitHost
		}
		units = append(units, tacticalUnit{
			Position: player.Position,
			Aim:      player.Aim,
			Kind:     kind,
			Alive:    player.Alive,
		})
	}
	if localEliminated {
		if cellWidth == compactTacticalCellWidth {
			return renderCompactTacticalMapWithAlertOverlay(arena, snapshot.Tracers, units, localEliminatedMapText())
		}
		if cellWidth == expandedTacticalCellWidth {
			return renderExpandedTacticalMapWithAlertOverlay(arena, snapshot.Tracers, units, localEliminatedMapText())
		}
		return renderTacticalMapWithAlertOverlay(arena, snapshot.Tracers, units, localEliminatedMapText())
	}
	if cellWidth == compactTacticalCellWidth {
		return renderCompactTacticalMapWithOverlay(arena, snapshot.Tracers, units, openingCountdownMapText(snapshot.OpeningCountdownRemaining))
	}
	if cellWidth == expandedTacticalCellWidth {
		return renderExpandedTacticalMapWithOverlay(arena, snapshot.Tracers, units, openingCountdownMapText(snapshot.OpeningCountdownRemaining))
	}
	return renderTacticalMapWithOverlay(arena, snapshot.Tracers, units, openingCountdownMapText(snapshot.OpeningCountdownRemaining))
}

func (m Model) renderOnlineStatusPanel() []string {
	snapshot := m.onlineSnapshot
	local := m.localOnlinePlayer()
	connection := snapshot.Connection
	if connection == "" {
		connection = "Connected"
	}
	connection = connectionText(connection)

	lines := []string{dashboardPlayerTitleStyle.Render("PLAYER / 本地状态")}
	if banner := onlineOutcomeBanner(*snapshot, m.onlineLocalID); banner != "" {
		lines = append(lines, hudBadStyle.Render(banner))
	}
	lines = append(lines,
		"连接状态: "+connection,
		fmt.Sprintf("Tick: %d  Players: %d/%d  AI: %d/%d", snapshot.Tick, len(snapshot.Players), game.MaxOnlinePlayers, onlineAliveComputers(snapshot.Computers), len(snapshot.Computers)),
		fmt.Sprintf("Surviving Players: %d  对局结果: %s", onlineAlivePlayers(snapshot.Players), snapshot.Outcome.String()),
	)
	if snapshot.WinnerName != "" {
		lines = append(lines, hudWarnStyle.Render("获胜者: "+snapshot.WinnerName))
	}
	if local != nil {
		lines = append(lines,
			"",
			hudLabelStyle.Render("Local: ")+local.Nickname,
			fmt.Sprintf("生命值: %d/%d  弹药: %d/%d", local.Health, game.StartingHealth, local.AmmoCurrent, local.AmmoMax),
		)
		if !m.useCompactMatchMap() {
			lines = append(lines, "", dashboardAlertsTitleStyle.Render("提醒 / 态势"), "当前提示: "+m.status)
		}
		if snapshot.OpeningCountdownRemaining > 0 {
			lines = append(lines, hudWarnStyle.Render(openingCountdownPanelText(local.Nickname, snapshot.OpeningCountdownRemaining)))
		}
		if !local.Alive {
			lines = append(lines, hudBadStyle.Render("你已被淘汰，等待本局结束。按 Esc 离开房间，按 Ctrl+C 退出。"))
		}
		if alert := localDamageAlert(local.Nickname, local.Health, snapshot.Events); alert != "" {
			lines = append(lines, hudBadStyle.Render(alert))
		}
		lines = append(lines,
			fmt.Sprintf("%s  Aim: %s  淘汰数: %d", onlineReloadLine(*local), local.Aim.String(), local.Eliminations),
		)
	}
	unitLegend := "图例: ▲ 你 | ● 其他 Player/Host | ☠ Computer Opponent"
	tileLegend := "█ Wall | ▰ Half Cover | × 轨迹 | !! 命中 | K! 击杀 | ## 阻挡 | × 已淘汰"
	if m.matchMapCellWidth() != tacticalCellWidth {
		unitLegend = "图例: ▲你 ●Player ☠AI"
		tileLegend = "█墙 ▰掩体 ×轨迹 !!命中 K!击杀 ##阻挡 ×淘汰"
	}
	lines = append(lines,
		"",
		hudLabelStyle.Render("Players: ")+onlinePlayerSummary(snapshot.Players, m.onlineLocalID),
		fmt.Sprintf("AI: %d/%d  %s", onlineAliveComputers(snapshot.Computers), len(snapshot.Computers), onlineComputerSummary(snapshot.Computers)),
		hudMutedStyle.Render(unitLegend),
		hudMutedStyle.Render(tileLegend),
	)
	if snapshot.Settlement != nil {
		lines = append(lines, settlementLines(*snapshot.Settlement, m.onlineLocalID)...)
	}
	if snapshot.Outcome != game.OutcomeActive {
		lines = append(lines, "", m.onlineRestartActionLine())
	}
	lines = append(lines,
		"",
		dashboardCombatTitleStyle.Render("COMBAT / 战斗反馈")+"  "+onlineCombatSummary(snapshot.Events, local),
		dashboardEventsTitleStyle.Render("EVENTS / 事件日志"),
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
		return hudGoodStyle.Render("重新开游戏：R 重开，Enter 重开，Esc 返回主界面。")
	}
	return hudWarnStyle.Render("等待 Host 重开；Esc 返回主界面。")
}

func onlineCombatSummary(events []string, local *game.OnlinePlayerSnapshot) string {
	health := game.StartingHealth
	alive := true
	if local != nil {
		health = local.Health
		alive = local.Alive
	}
	return combatSummaryFromEvents(events, health, alive)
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
	if local.Reloading {
		return fmt.Sprintf("装弹中: %.1fs", local.ReloadRemaining.Seconds())
	}
	if local.CooldownRemaining > 0 {
		return fmt.Sprintf("装弹: 就绪，冷却 %.1fs", local.CooldownRemaining.Seconds())
	}
	return "装弹: 就绪"
}

func connectionText(connection string) string {
	if strings.EqualFold(connection, "connected") {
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
