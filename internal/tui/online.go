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
		m.status = "Closed online room and returned to main menu."
		return m, nil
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

func (m *Model) sendOnlineInput(input game.OnlineInput) {
	input.PlayerID = m.onlineLocalID
	if m.lobbyRole == lobbyRoleHost && m.host != nil {
		m.host.SubmitInput(input)
		m.status = "Input sent to Host simulation."
		return
	}
	if m.lobbyRole == lobbyRoleClient && m.client != nil {
		if err := m.client.SendInput(input); err != nil {
			m.status = "Could not send input: " + err.Error()
			return
		}
		m.status = "Input sent to Host."
		return
	}
	m.status = "Online connection is not ready."
}

func (m Model) onlineView() string {
	if m.onlineSnapshot == nil {
		return "Online Room Mode\n\nWaiting for Host snapshot..."
	}

	mapLines := renderOnlineMap(*m.onlineSnapshot)
	panelLines := m.renderOnlineStatusPanel()

	var b strings.Builder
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
			b.WriteString(tacticalMapBlank(m.onlineSnapshot.Map.Width))
		}
		b.WriteString(hudMutedStyle.Render("  │  "))
		if i < len(panelLines) {
			b.WriteString(panelLines[i])
		}
		b.WriteByte('\n')
	}
	return strings.TrimRight(b.String(), "\n")
}

func renderOnlineMap(snapshot game.OnlineSnapshot) []string {
	arena := snapshot.Map
	units := make([]tacticalUnit, 0, len(snapshot.Players)+len(snapshot.Computers))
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
		if player.IsHost || player.ID == "host" {
			kind = tacticalUnitHost
		}
		units = append(units, tacticalUnit{
			Position: player.Position,
			Aim:      player.Aim,
			Kind:     kind,
			Alive:    player.Alive,
		})
	}
	return renderTacticalMap(arena, snapshot.Tracers, units)
}

func (m Model) renderOnlineStatusPanel() []string {
	snapshot := m.onlineSnapshot
	local := m.localOnlinePlayer()
	connection := snapshot.Connection
	if connection == "" {
		connection = "Connected"
	}

	lines := []string{dashboardPlayerTitleStyle.Render("PLAYER / 本地状态")}
	if banner := onlineOutcomeBanner(*snapshot, m.onlineLocalID); banner != "" {
		lines = append(lines, hudBadStyle.Render(banner))
	}
	lines = append(lines,
		"Connection: "+connection,
		fmt.Sprintf("Tick: %d  Players: %d/%d  AI: %d/%d", snapshot.Tick, len(snapshot.Players), game.MaxOnlinePlayers, onlineAliveComputers(snapshot.Computers), len(snapshot.Computers)),
		fmt.Sprintf("Surviving Players: %d  对局结果: %s", onlineAlivePlayers(snapshot.Players), snapshot.Outcome.String()),
	)
	if snapshot.WinnerName != "" {
		lines = append(lines, hudWarnStyle.Render("Winner: "+snapshot.WinnerName))
	}
	if local != nil {
		lines = append(lines,
			"",
			hudLabelStyle.Render("Local: ")+local.Nickname,
			fmt.Sprintf("生命值: %d/%d  弹药: %d/%d", local.Health, game.StartingHealth, local.AmmoCurrent, local.AmmoMax),
		)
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
	lines = append(lines,
		"",
		hudLabelStyle.Render("Players: ")+onlinePlayerSummary(snapshot.Players, m.onlineLocalID),
		fmt.Sprintf("AI: %d/%d  %s", onlineAliveComputers(snapshot.Computers), len(snapshot.Computers), onlineComputerSummary(snapshot.Computers)),
		hudMutedStyle.Render("图例: ▲ Host Player | ● 其他 Player | ▵ Computer Opponent"),
		hudMutedStyle.Render("█ Wall | ▰ Half Cover | × 轨迹 | !! 命中 | K! 击杀 | ## 阻挡 | × 已淘汰"),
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
		return fmt.Sprintf("Reloading: %.1fs", local.ReloadRemaining.Seconds())
	}
	if local.CooldownRemaining > 0 {
		return fmt.Sprintf("Reloading: Ready, cooldown %.1fs", local.CooldownRemaining.Seconds())
	}
	return "Reloading: Ready"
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
	parts := make([]string, 0, minInt(len(players), 4))
	for i, player := range players {
		if i >= 4 {
			parts = append(parts, fmt.Sprintf("+%d more", len(players)-i))
			break
		}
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
		parts = append(parts, fmt.Sprintf("%s %s[%s] %dHP %s", marker, player.Nickname, role, player.Health, state))
	}
	return strings.Join(parts, " | ")
}

func onlineComputerSummary(computers []game.OnlineComputerSnapshot) string {
	for _, computer := range computers {
		if computer.Alive {
			return fmt.Sprintf("%s %dHP", computer.Nickname, computer.Health)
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
