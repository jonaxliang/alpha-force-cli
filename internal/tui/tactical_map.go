package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"alpha-force-cli/internal/game"
)

const (
	tacticalMapGridOffsetX = 3
	tacticalMapGridOffsetY = 2
	tacticalCellWidth      = 2
)

type tacticalUnit struct {
	Position game.Position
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
	tacticalMapTitleStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#E0F2FE")).
				Background(lipgloss.Color("#0F172A")).
				Bold(true)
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
	tacticalHitImpactStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FEF3C7")).
				Background(lipgloss.Color("#B91C1C")).
				Bold(true)
	tacticalBlockImpactStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("#FDE68A")).
					Background(lipgloss.Color("#92400E")).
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

	for _, unit := range units {
		style := tacticalUnitStyle(unit)
		if unit.Alive {
			placeTacticalCell(cells, unit.Position, tacticalUnitText(unit), style)
		} else {
			placeTacticalCell(cells, unit.Position, "×", tacticalDownStyle)
		}
	}

	for _, tracer := range tracers {
		for _, cell := range tracer.Cells {
			placeTacticalCell(cells, cell, "××", tacticalTracerStyle)
		}
		placeTacticalImpact(cells, tracer)
	}

	lines := make([]string, 0, arena.Height+tacticalMapGridOffsetY)
	lines = append(lines, tacticalMapTitle(arena.Width, arena.Height))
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

func tacticalMapTitle(width, height int) string {
	return tacticalMapTitleStyle.Render(fmt.Sprintf("▣ 战术地图  行=左侧数字  列=每5格数字  %dx%d", width, height))
}

func tacticalColumnHeader(width int) string {
	var b strings.Builder
	b.WriteString(tacticalHeaderStyle.Render("   "))
	for x := 0; x < width; x++ {
		b.WriteString(tacticalHeaderStyle.Render(padTacticalText(tacticalColumnLabel(x, width))))
	}
	return b.String()
}

func tacticalColumnLabel(index, width int) string {
	column := index + 1
	if column == 1 || column%5 == 0 || column == width {
		return fmt.Sprintf("%02d", column)
	}
	return ""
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
	switch unit.Kind {
	case tacticalUnitLocal, tacticalUnitHost:
		return filledDirectionGlyph(unit.Aim)
	case tacticalUnitComputer:
		return outlineDirectionGlyph(unit.Aim)
	default:
		return "●"
	}
}

func filledDirectionGlyph(aim game.Direction) string {
	switch aim {
	case game.DirectionNorth:
		return "▲"
	case game.DirectionNorthEast:
		return "◥"
	case game.DirectionEast:
		return "▶"
	case game.DirectionSouthEast:
		return "◢"
	case game.DirectionSouth:
		return "▼"
	case game.DirectionSouthWest:
		return "◣"
	case game.DirectionWest:
		return "◀"
	case game.DirectionNorthWest:
		return "◤"
	default:
		return "●"
	}
}

func outlineDirectionGlyph(aim game.Direction) string {
	switch aim {
	case game.DirectionNorth:
		return "▵"
	case game.DirectionNorthEast:
		return "◹"
	case game.DirectionEast:
		return "▹"
	case game.DirectionSouthEast:
		return "◿"
	case game.DirectionSouth:
		return "▿"
	case game.DirectionSouthWest:
		return "◺"
	case game.DirectionWest:
		return "◃"
	case game.DirectionNorthWest:
		return "◸"
	default:
		return "◇"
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

func placeTacticalImpact(cells [][]tacticalCell, tracer game.Tracer) {
	switch tracer.Impact {
	case game.ShotImpactCombatant:
		if tracer.Eliminated {
			placeTacticalCell(cells, tracer.ImpactPosition, "K!", tacticalHitImpactStyle)
			return
		}
		placeTacticalCell(cells, tracer.ImpactPosition, "!!", tacticalHitImpactStyle)
	case game.ShotImpactWall, game.ShotImpactHalfCover:
		placeTacticalCell(cells, tracer.ImpactPosition, "##", tacticalBlockImpactStyle)
	}
}

func padTacticalText(text string) string {
	width := lipgloss.Width(text)
	if width >= tacticalCellWidth {
		return text
	}
	return text + strings.Repeat(" ", tacticalCellWidth-width)
}

func tacticalMapBlank(width int) string {
	return strings.Repeat(" ", tacticalMapGridOffsetX+width*tacticalCellWidth)
}
