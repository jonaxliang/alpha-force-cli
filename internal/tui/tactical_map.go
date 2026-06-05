package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"alpha-force-cli/internal/game"
)

const (
	tacticalMapGridOffsetX = 3
	tacticalMapGridOffsetY = 1
	tacticalCellWidth      = 2
)

type tacticalUnit struct {
	Position game.Position
	Name     string
	Symbol   rune
	Aim      game.Direction
	Kind     tacticalUnitKind
	Alive    bool
}

type tacticalUnitKind int

const (
	tacticalUnitLocal tacticalUnitKind = iota
	tacticalUnitHost
	tacticalUnitPlayer
	tacticalUnitComputer
)

type tacticalCell struct {
	text  string
	style lipgloss.Style
}

var (
	tacticalHeaderStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#DBEAFE")).
				Background(lipgloss.Color("#075985")).
				Bold(true)
	tacticalFloorAStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#CBD5E1")).
				Background(lipgloss.Color("#1F2937"))
	tacticalFloorBStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#CBD5E1")).
				Background(lipgloss.Color("#2D2D2D"))
	tacticalWallStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#BBF7D0")).
				Background(lipgloss.Color("#14532D")).
				Bold(true)
	tacticalCoverStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#052E16")).
				Background(lipgloss.Color("#22C55E")).
				Bold(true)
	tacticalTracerStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FDBA74")).
				Background(lipgloss.Color("#7C2D12")).
				Bold(true)
	tacticalLocalStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FACC15")).
				Background(lipgloss.Color("#3B2F08")).
				Bold(true)
	tacticalPlayerStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#7DD3FC")).
				Background(lipgloss.Color("#083344")).
				Bold(true)
	tacticalComputerStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FDA4AF")).
				Background(lipgloss.Color("#4C0519")).
				Bold(true)
	tacticalDownStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FCA5A5")).
				Background(lipgloss.Color("#7F1D1D")).
				Bold(true)
)

func renderTacticalMap(arena game.Map, tracers []game.Tracer, units []tacticalUnit) []string {
	cells := make([][]tacticalCell, arena.Height)
	for y := 0; y < arena.Height; y++ {
		cells[y] = make([]tacticalCell, arena.Width)
		for x := 0; x < arena.Width; x++ {
			position := game.Position{X: x, Y: y}
			tile := arena.TileAt(position)
			cells[y][x] = tacticalCell{
				text:  tacticalTileText(tile),
				style: tacticalTileStyle(tile, position),
			}
		}
	}

	for _, tracer := range tracers {
		for _, cell := range tracer.Cells {
			placeTacticalCell(cells, cell, "××", tacticalTracerStyle)
		}
	}

	for _, unit := range units {
		style := tacticalUnitStyle(unit)
		placeTacticalName(cells, unit.Position, unit.Name, style)
		if unit.Alive {
			placeTacticalCell(cells, unit.Position, tacticalUnitText(unit), style)
		} else {
			placeTacticalCell(cells, unit.Position, "x ", tacticalDownStyle)
		}
	}

	lines := make([]string, 0, arena.Height+1)
	lines = append(lines, tacticalColumnHeader(arena.Width))
	for y, row := range cells {
		var b strings.Builder
		b.WriteString(tacticalHeaderStyle.Render(fmt.Sprintf("%2d ", y+1)))
		for _, cell := range row {
			b.WriteString(cell.style.Render(cell.text))
		}
		lines = append(lines, b.String())
	}
	return lines
}

func tacticalColumnHeader(width int) string {
	var b strings.Builder
	b.WriteString(tacticalHeaderStyle.Render("   "))
	for x := 0; x < width; x++ {
		b.WriteString(tacticalHeaderStyle.Render(padTacticalText(tacticalColumnLabel(x))))
	}
	return b.String()
}

func tacticalColumnLabel(index int) string {
	return string(rune('A' + index%26))
}

func tacticalTileText(tile game.Tile) string {
	switch tile {
	case game.TileWall:
		return "██"
	case game.TileHalfCover:
		return "▰▰"
	default:
		return "··"
	}
}

func tacticalTileStyle(tile game.Tile, position game.Position) lipgloss.Style {
	switch tile {
	case game.TileWall:
		return tacticalWallStyle
	case game.TileHalfCover:
		return tacticalCoverStyle
	default:
		if (position.X+position.Y)%2 == 0 {
			return tacticalFloorAStyle
		}
		return tacticalFloorBStyle
	}
}

func tacticalUnitStyle(unit tacticalUnit) lipgloss.Style {
	if !unit.Alive {
		return tacticalDownStyle
	}
	switch unit.Kind {
	case tacticalUnitLocal, tacticalUnitHost:
		return tacticalLocalStyle
	case tacticalUnitComputer:
		return tacticalComputerStyle
	default:
		return tacticalPlayerStyle
	}
}

func tacticalUnitText(unit tacticalUnit) string {
	body := string(unit.Symbol)
	switch unit.Aim {
	case game.DirectionNorth:
		return body + "^"
	case game.DirectionNorthEast:
		return body + "/"
	case game.DirectionEast:
		return body + ">"
	case game.DirectionSouthEast:
		return body + "\\"
	case game.DirectionSouth:
		return body + "v"
	case game.DirectionSouthWest:
		return "/" + body
	case game.DirectionWest:
		return "<" + body
	case game.DirectionNorthWest:
		return "\\" + body
	default:
		return body + " "
	}
}

func placeTacticalName(cells [][]tacticalCell, position game.Position, name string, style lipgloss.Style) {
	nameY := position.Y - 1
	if nameY < 0 || nameY >= len(cells) {
		return
	}
	nameRunes := []rune(name)
	nameCells := (len(nameRunes) + tacticalCellWidth - 1) / tacticalCellWidth
	startX := position.X
	if startX+nameCells > len(cells[nameY]) {
		startX = len(cells[nameY]) - nameCells
	}
	if startX < 0 {
		startX = 0
	}
	for i := 0; i < len(nameRunes); i += tacticalCellWidth {
		x := startX + i/tacticalCellWidth
		if x >= len(cells[nameY]) {
			return
		}
		end := i + tacticalCellWidth
		if end > len(nameRunes) {
			end = len(nameRunes)
		}
		cells[nameY][x] = tacticalCell{text: padTacticalText(string(nameRunes[i:end])), style: style}
	}
}

func placeTacticalCell(cells [][]tacticalCell, position game.Position, text string, style lipgloss.Style) {
	if position.Y < 0 || position.Y >= len(cells) {
		return
	}
	if position.X < 0 || position.X >= len(cells[position.Y]) {
		return
	}
	cells[position.Y][position.X] = tacticalCell{text: padTacticalText(text), style: style}
}

func padTacticalText(text string) string {
	runes := []rune(text)
	if len(runes) >= tacticalCellWidth {
		return string(runes[:tacticalCellWidth])
	}
	return string(runes) + strings.Repeat(" ", tacticalCellWidth-len(runes))
}

func tacticalMapBlank(width int) string {
	return strings.Repeat(" ", tacticalMapGridOffsetX+width*tacticalCellWidth)
}
