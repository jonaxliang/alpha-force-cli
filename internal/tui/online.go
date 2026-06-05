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
	b.WriteString("Online Room Mode\n\n")
	lineCount := len(mapLines)
	if len(panelLines) > lineCount {
		lineCount = len(panelLines)
	}
	for i := 0; i < lineCount; i++ {
		if i < len(mapLines) {
			b.WriteString(mapLines[i])
		} else {
			b.WriteString(strings.Repeat(" ", m.onlineSnapshot.Map.Width))
		}
		b.WriteString("  |  ")
		if i < len(panelLines) {
			b.WriteString(panelLines[i])
		}
		b.WriteByte('\n')
	}
	return strings.TrimRight(b.String(), "\n")
}

func renderOnlineMap(snapshot game.OnlineSnapshot) []string {
	arena := snapshot.Map
	rows := make([][]rune, arena.Height)
	for y := 0; y < arena.Height; y++ {
		rows[y] = make([]rune, arena.Width)
		for x := 0; x < arena.Width; x++ {
			switch arena.TileAt(game.Position{X: x, Y: y}) {
			case game.TileWall:
				rows[y][x] = '#'
			case game.TileHalfCover:
				rows[y][x] = '+'
			default:
				rows[y][x] = '.'
			}
		}
	}

	for _, tracer := range snapshot.Tracers {
		for _, cell := range tracer.Cells {
			placeRune(rows, cell, '*')
		}
	}
	for _, computer := range snapshot.Computers {
		placeName(rows, computer.Position, computer.Nickname)
		if computer.Alive {
			placeRune(rows, computer.Position, 'C')
		} else {
			placeRune(rows, computer.Position, 'x')
		}
	}
	for _, player := range snapshot.Players {
		if !player.Alive {
			placeName(rows, player.Position, player.Nickname)
			placeRune(rows, player.Position, 'x')
			continue
		}
		placeName(rows, player.Position, player.Nickname)
		if player.IsHost {
			placeRune(rows, player.Position, '@')
		} else {
			placeRune(rows, player.Position, 'P')
		}
	}

	lines := make([]string, 0, len(rows))
	for _, row := range rows {
		lines = append(lines, string(row))
	}
	return lines
}

func (m Model) renderOnlineStatusPanel() []string {
	snapshot := m.onlineSnapshot
	local := m.localOnlinePlayer()
	connection := snapshot.Connection
	if connection == "" {
		connection = "Connected"
	}

	lines := []string{
		"Status",
		"------",
		fmt.Sprintf("Tick: %d", snapshot.Tick),
		"Connection: " + connection,
		fmt.Sprintf("Players: %d/%d", len(snapshot.Players), game.MaxOnlinePlayers),
		fmt.Sprintf("Surviving Players: %d", onlineAlivePlayers(snapshot.Players)),
		fmt.Sprintf("Computer Opponents: %d/%d", onlineAliveComputers(snapshot.Computers), len(snapshot.Computers)),
		"Outcome: " + snapshot.Outcome.String(),
	}
	if snapshot.WinnerName != "" {
		lines = append(lines, "Winner: "+snapshot.WinnerName)
	}
	lines = append(lines,
		"",
		"Legend",
		"------",
		"@ Host Player",
		"P Player",
		"C Computer Opponent",
		"x eliminated, * shot",
	)
	if local != nil {
		lines = append(lines,
			"",
			"Local: "+local.Nickname,
			fmt.Sprintf("Health: %d/%d", local.Health, game.StartingHealth),
			fmt.Sprintf("Ammo: %d/%d", local.AmmoCurrent, local.AmmoMax),
			onlineReloadLine(*local),
			"Aim: "+local.Aim.String(),
			fmt.Sprintf("Eliminations: %d", local.Eliminations),
		)
	}
	lines = append(lines,
		"",
		"Players",
		"-------",
	)
	for _, player := range snapshot.Players {
		marker := " "
		if player.ID == m.onlineLocalID {
			marker = "*"
		}
		state := "connected"
		if player.Disconnected {
			state = "disconnected"
		}
		if !player.Alive {
			state = "down"
		}
		role := "PLAYER"
		if player.IsHost {
			role = "HOST"
		}
		lines = append(lines, fmt.Sprintf("%s %s [%s] %s (%d,%d)", marker, player.Nickname, role, state, player.Position.X, player.Position.Y))
	}
	lines = append(lines,
		"",
		"Computers",
		"---------",
	)
	for _, computer := range snapshot.Computers {
		state := "alive"
		if !computer.Alive {
			state = "down"
		}
		lines = append(lines, fmt.Sprintf("  CPU %s %s %d HP", computer.Nickname, state, computer.Health))
	}
	lines = append(lines,
		"",
		"Event Log",
		"---------",
	)
	for i := 0; i < 5; i++ {
		line := "  "
		if i < len(snapshot.Events) {
			line += snapshot.Events[i]
		}
		lines = append(lines, line)
	}
	lines = append(lines,
		"",
		"Controls",
		"--------",
		"WASD move",
		"Q/E adjust aim",
		"Space/F fire",
		"R reload",
		"Esc menu, ctrl+c quit",
	)
	return lines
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
