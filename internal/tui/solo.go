package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"alpha-force-cli/internal/game"
)

const (
	mapOriginX       = 0
	soloTickInterval = 100 * time.Millisecond
)

type soloTickMsg time.Time

func soloTickCmd() tea.Cmd {
	return tea.Tick(soloTickInterval, func(t time.Time) tea.Msg {
		return soloTickMsg(t)
	})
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
	mapY := mouse.Y - m.soloMapOriginY()
	mapX := mouse.X - mapOriginX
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
	b.WriteString("Solo Mode\n\n")
	lineCount := len(mapLines)
	if len(panelLines) > lineCount {
		lineCount = len(panelLines)
	}
	for i := 0; i < lineCount; i++ {
		if i < len(mapLines) {
			b.WriteString(mapLines[i])
		} else {
			b.WriteString(strings.Repeat(" ", m.match.Map().Width))
		}
		b.WriteString("  |  ")
		if i < len(panelLines) {
			b.WriteString(panelLines[i])
		}
		b.WriteByte('\n')
	}
	return strings.TrimRight(b.String(), "\n")
}

func (m Model) renderMap() []string {
	arena := m.match.Map()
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

	for _, tracer := range m.match.Tracers() {
		for _, cell := range tracer.Cells {
			placeRune(rows, cell, '*')
		}
	}

	for _, opponent := range m.match.ComputerOpponents() {
		if !opponent.Alive {
			continue
		}
		placeName(rows, opponent.Position, opponent.Nickname)
		placeRune(rows, opponent.Position, 'C')
	}

	local := m.match.LocalPlayer()
	if local.Alive {
		placeName(rows, local.Position, local.Nickname)
		placeRune(rows, local.Position, '@')
	} else {
		placeName(rows, local.Position, local.Nickname)
		placeRune(rows, local.Position, 'x')
	}

	lines := make([]string, 0, len(rows))
	for _, row := range rows {
		lines = append(lines, string(row))
	}
	return lines
}

func (m Model) renderStatusPanel() []string {
	local := m.match.LocalPlayer()
	events := m.match.Events()
	totalOpponents := len(m.match.ComputerOpponents())

	lines := []string{
		"Status",
		"------",
		"Local: " + local.Nickname,
		fmt.Sprintf("Health: %d/%d", local.Health, game.StartingHealth),
		fmt.Sprintf("Ammo: %d/%d", local.AmmoCurrent, local.AmmoMax),
		reloadLine(local),
		"Aim: " + local.Aim.String(),
		fmt.Sprintf("Eliminations: %d", local.Eliminations),
		"Outcome: " + m.match.Outcome().String(),
		fmt.Sprintf("Computer Opponents: %d/%d", m.match.AliveOpponentCount(), totalOpponents),
		"Connection: Solo",
		"",
		"Legend",
		"------",
		"@ Player",
		"C Computer Opponent",
		"x eliminated, * shot",
		"",
		"Event Log",
		"---------",
	}

	for i := 0; i < 5; i++ {
		line := "  "
		if i < len(events) {
			line += events[i]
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
		"Mouse aim: "+onOff(m.settings.MouseInput),
		"Esc menu, ctrl+c quit",
	)
	return lines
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
			return "Basic Rifle cooling down."
		case "reloading":
			return "Cannot fire while reloading."
		case "empty":
			return "Basic Rifle empty. Press R to reload."
		case "match ended":
			return "Match ended."
		default:
			return "Cannot fire."
		}
	}
	if result.Eliminated {
		return "Target eliminated."
	}
	switch result.Impact {
	case game.ShotImpactCombatant:
		return "Target hit."
	case game.ShotImpactWall, game.ShotImpactHalfCover:
		return "Shot blocked by " + result.Impact.String() + "."
	default:
		return "Shot fired."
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
