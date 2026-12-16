package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/jonaxliang/alpha-force-cli/internal/game"
)

func (m Model) updateOnline(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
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
		m.status = ""
		return m, nil
	}

	key := msg.String()
	if arrowDir, ok := cardinalArrowDirection(key); ok {
		dir := m.snapAimArrow(arrowDir)
		m.sendOnlineInput(inputWithAim(dir))
		return m, nil
	}

	switch key {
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
		m.toggleAimLock()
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

	mouse := msg.Mouse()
	mapX, mapY, ok := m.mouseToMapCell(mouse, m.onlineSnapshot.Map)
	if !ok {
		return m, nil
	}

	dx := mapX - local.Position.X
	dy := mapY - local.Position.Y
	var aimPtr *game.Direction
	if dx != 0 || dy != 0 {
		dir := game.DirectionFromDelta(dx, dy)
		aimPtr = &dir
	}

	if _, clicked := msg.(tea.MouseClickMsg); clicked {
		switch mouse.Button {
		case tea.MouseLeft:
			m.sendOnlineInput(game.OnlineInput{Aim: aimPtr, Fire: true})
			return m, nil
		case tea.MouseRight:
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
		m.status = ""
		return
	}
	if m.lobbyRole == lobbyRoleClient && m.client != nil {
		if err := m.client.SendInput(input); err != nil {
			m.status = m.tr("输入发送失败："+err.Error()+"。请检查连接状态。", "Failed to send input: "+err.Error()+". Check connection status.")
			return
		}
		m.status = ""
		return
	}
	m.status = m.tr("Online 连接尚未就绪。", "Online connection is not ready.")
}

func (m Model) onlineView() string {
	if m.onlineSnapshot == nil {
		return m.tr("Online Room Mode\n\n正在等待 Host snapshot...", "Online Room Mode\n\nWaiting for Host snapshot...")
	}

	state := onlineMapState(*m.onlineSnapshot, m.onlineLocalID, m.matchMapCellWidth(), m.english(), m.fx)
	nickname := m.settings.Nickname
	if local := m.localOnlinePlayer(); local != nil {
		if m.pixelMode() && m.onlineSnapshot.Outcome == game.OutcomeActive {
			return m.pixelView(state, onlineHUDPlayer(local), m.onlineSnapshot.OpeningCountdownRemaining, m.onlineSnapshot.Events)
		}
		nickname = local.Nickname
	}
	return m.dashboard(renderTacticalMapState(state), m.renderOnlineStatusPanel(), m.onlineSnapshot.Map.Width, "Online Room Mode", nickname, m.onlineSnapshot.OpeningCountdownRemaining)
}

func renderOnlineMap(snapshot game.OnlineSnapshot, localID string) []string {
	return renderTacticalMapState(onlineMapState(snapshot, localID, tacticalCellWidth, false, animation{}))
}

func onlineMapState(snapshot game.OnlineSnapshot, localID string, cellWidth int, english bool, fx animation) tacticalMapState {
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
		FX:               fx,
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
		return state
	}
	if hasEliminationTracer(snapshot.Tracers) {
		if overlay := onlineLocalKillMapText(snapshot, localID); overlay != "" {
			state.Overlay = overlay
			state.OverlayTop = true
			state.AlertStyle = true
			return state
		}
	}
	return state
}

func (m Model) renderOnlineStatusPanel() []string {
	snapshot := m.onlineSnapshot
	local := m.localOnlinePlayer()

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
		fmt.Sprintf("Players: %d/%d  AI: %d/%d  %s %d", len(snapshot.Players), game.MaxOnlinePlayers, onlineAliveComputers(snapshot.Computers), len(snapshot.Computers), m.tr("存活:", "Alive:"), onlineAlivePlayers(snapshot.Players)),
	)
	if snapshot.WinnerName != "" {
		lines = append(lines, hudWarnStyle.Render(m.tr("获胜者: ", "Winner: ")+snapshot.WinnerName))
	}
	if local != nil {
		p := onlineHUDPlayer(local)
		lines = append(lines, m.playerHUD(p, snapshot.Map.HasExtractionZone())...)
		if !local.Alive {
			lines = append(lines, hudBadStyle.Render(m.tr("你已被淘汰，等待本局结束。按 Esc 离开房间，按 Ctrl+C 退出。", "You have been eliminated. Wait for the match to end. Press Esc to leave, Ctrl+C to quit.")))
		}
		if alert := localDamageAlert(local.Nickname, local.Health, snapshot.Events); alert != "" {
			lines = append(lines, hudBadStyle.Render(alert))
		}
	}
	lines = append(lines, onlinePlayerSummary(snapshot.Players, m.onlineLocalID), onlineComputerSummary(snapshot.Computers))
	if snapshot.Outcome == game.OutcomeActive {
		lines = append(lines, m.legend()...)
	}
	if snapshot.Settlement != nil {
		lines = append(lines, settlementLinesForLanguage(*snapshot.Settlement, m.onlineLocalID, m.english())...)
	}
	if snapshot.Outcome != game.OutcomeActive {
		lines = append(lines, "", m.onlineRestartActionLine())
	}
	return append(lines, m.eventHUD(snapshot.Events, onlineCombatSummaryForLanguage(snapshot.Events, local, m.english()))...)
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
func onlineHUDPlayer(local *game.OnlinePlayerSnapshot) game.Combatant {
	return game.Combatant{
		Nickname:           local.Nickname,
		Position:           local.Position,
		Aim:                local.Aim,
		Health:             local.Health,
		Armor:              local.Armor,
		Stamina:            local.Stamina,
		AmmoCurrent:        local.AmmoCurrent,
		AmmoMax:            local.AmmoMax,
		Reloading:          local.Reloading,
		ReloadRemaining:    local.ReloadRemaining,
		CooldownRemaining:  local.CooldownRemaining,
		ReconCooldown:      local.ReconCooldown,
		ExtractionProgress: local.ExtractionProgress,
		Extracted:          local.Extracted,
		LootCount:          local.LootCount,
		LootValue:          local.LootValue,
		Inventory:          local.Inventory,
		Eliminations:       local.Eliminations,
	}
}
