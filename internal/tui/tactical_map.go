package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/jonaxliang/alpha-force-cli/internal/game"
)

const (
	tacticalMapGridOffsetX    = 3
	tacticalMapGridOffsetY    = 2
	tacticalCellWidth         = 2
	compactTacticalCellWidth  = 1
	expandedTacticalCellWidth = 3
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
	tacticalSmokeStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#E5E7EB")).
				Background(lipgloss.Color("#64748B")).
				Bold(true)
	tacticalMedkitStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FFFFFF")).
				Background(lipgloss.Color("#DC2626")).
				Bold(true)
	tacticalSmokeItemStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#0F172A")).
				Background(lipgloss.Color("#CBD5E1")).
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
	tacticalOverlayStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#020617")).
				Background(lipgloss.Color("#FACC15")).
				Bold(true)
	tacticalAlertOverlayStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("#FEE2E2")).
					Background(lipgloss.Color("#991B1B")).
					Bold(true)
)

func renderTacticalMap(arena game.Map, tracers []game.Tracer, units []tacticalUnit) []string {
	return renderTacticalMapWithOverlay(arena, tracers, units, "")
}

func renderTacticalMapWithOverlay(arena game.Map, tracers []game.Tracer, units []tacticalUnit, overlay string) []string {
	return renderTacticalMapWithOverlayStyle(arena, tracers, units, overlay, tacticalOverlayStyle, tacticalCellWidth, false, nil, nil)
}

func renderTacticalMapWithAlertOverlay(arena game.Map, tracers []game.Tracer, units []tacticalUnit, overlay string) []string {
	return renderTacticalMapWithOverlayStyle(arena, tracers, units, overlay, tacticalAlertOverlayStyle, tacticalCellWidth, false, nil, nil)
}

func renderCompactTacticalMapWithOverlay(arena game.Map, tracers []game.Tracer, units []tacticalUnit, overlay string) []string {
	return renderTacticalMapWithOverlayStyle(arena, tracers, units, overlay, tacticalOverlayStyle, compactTacticalCellWidth, true, nil, nil)
}

func renderCompactTacticalMapWithAlertOverlay(arena game.Map, tracers []game.Tracer, units []tacticalUnit, overlay string) []string {
	return renderTacticalMapWithOverlayStyle(arena, tracers, units, overlay, tacticalAlertOverlayStyle, compactTacticalCellWidth, true, nil, nil)
}

func renderExpandedTacticalMapWithOverlay(arena game.Map, tracers []game.Tracer, units []tacticalUnit, overlay string) []string {
	return renderTacticalMapWithOverlayStyle(arena, tracers, units, overlay, tacticalOverlayStyle, expandedTacticalCellWidth, false, nil, nil)
}

func renderExpandedTacticalMapWithAlertOverlay(arena game.Map, tracers []game.Tracer, units []tacticalUnit, overlay string) []string {
	return renderTacticalMapWithOverlayStyle(arena, tracers, units, overlay, tacticalAlertOverlayStyle, expandedTacticalCellWidth, false, nil, nil)
}

func renderTacticalMapWithTopAlert(arena game.Map, tracers []game.Tracer, units []tacticalUnit, overlay string, cellWidth int) []string {
	compact := cellWidth == compactTacticalCellWidth
	lines := renderTacticalMapWithOverlayStyle(arena, tracers, units, "", tacticalAlertOverlayStyle, cellWidth, compact, nil, nil)
	if overlay == "" {
		return lines
	}
	banner := tacticalHeaderStyle.Render("   ") + tacticalAlertOverlayStyle.Render(centerTacticalOverlay(overlay, arena.Width*cellWidth))
	return append(lines[:2], append([]string{banner}, lines[2:]...)...)
}

func renderTacticalMapStateWithOverlay(arena game.Map, tracers []game.Tracer, units []tacticalUnit, items []game.GroundItem, smokes []game.SmokeCloud, overlay string, cellWidth int) []string {
	return renderTacticalMapWithOverlayStyle(arena, tracers, units, overlay, tacticalOverlayStyle, cellWidth, cellWidth == compactTacticalCellWidth, items, smokes)
}

func renderTacticalMapStateWithAlertOverlay(arena game.Map, tracers []game.Tracer, units []tacticalUnit, items []game.GroundItem, smokes []game.SmokeCloud, overlay string, cellWidth int) []string {
	return renderTacticalMapWithOverlayStyle(arena, tracers, units, overlay, tacticalAlertOverlayStyle, cellWidth, cellWidth == compactTacticalCellWidth, items, smokes)
}

func renderTacticalMapStateWithTopAlert(arena game.Map, tracers []game.Tracer, units []tacticalUnit, items []game.GroundItem, smokes []game.SmokeCloud, overlay string, cellWidth int) []string {
	compact := cellWidth == compactTacticalCellWidth
	lines := renderTacticalMapWithOverlayStyle(arena, tracers, units, "", tacticalAlertOverlayStyle, cellWidth, compact, items, smokes)
	if overlay == "" {
		return lines
	}
	banner := tacticalHeaderStyle.Render("   ") + tacticalAlertOverlayStyle.Render(centerTacticalOverlay(overlay, arena.Width*cellWidth))
	return append(lines[:2], append([]string{banner}, lines[2:]...)...)
}

func renderTacticalMapWithOverlayStyle(arena game.Map, tracers []game.Tracer, units []tacticalUnit, overlay string, overlayStyle lipgloss.Style, cellWidth int, compact bool, items []game.GroundItem, smokes []game.SmokeCloud) []string {
	cells := make([][]tacticalCell, arena.Height)
	for y := 0; y < arena.Height; y++ {
		cells[y] = make([]tacticalCell, arena.Width)
		for x := 0; x < arena.Width; x++ {
			position := game.Position{X: x, Y: y}
			tile := arena.TileAt(position)
			cells[y][x] = tacticalCell{
				text:  tacticalTileText(tile, cellWidth),
				style: tacticalTileStyle(tile, position),
			}
		}
	}

	for _, smoke := range smokes {
		for y := smoke.Position.Y - smoke.Radius; y <= smoke.Position.Y+smoke.Radius; y++ {
			for x := smoke.Position.X - smoke.Radius; x <= smoke.Position.X+smoke.Radius; x++ {
				position := game.Position{X: x, Y: y}
				if absTactical(smoke.Position.X-position.X)+absTactical(smoke.Position.Y-position.Y) <= smoke.Radius {
					placeTacticalCell(cells, position, strings.Repeat("▒", cellWidth), tacticalSmokeStyle, cellWidth)
				}
			}
		}
	}

	for _, item := range items {
		text, style := tacticalItemCell(item.Kind, cellWidth)
		placeTacticalCell(cells, item.Position, text, style, cellWidth)
	}

	for _, unit := range units {
		style := tacticalUnitStyle(unit)
		if unit.Alive {
			placeTacticalCell(cells, unit.Position, tacticalUnitText(unit), style, cellWidth)
		} else {
			placeTacticalCell(cells, unit.Position, "×", tacticalDownStyle, cellWidth)
		}
	}

	for _, tracer := range tracers {
		for _, cell := range tracer.Cells {
			if compact {
				placeTacticalCell(cells, cell, "×", tacticalTracerStyle, cellWidth)
			} else {
				placeTacticalCell(cells, cell, "××", tacticalTracerStyle, cellWidth)
			}
		}
		placeTacticalImpact(cells, tracer, cellWidth, compact)
	}

	lines := make([]string, 0, arena.Height+tacticalMapGridOffsetY)
	lines = append(lines, tacticalMapTitle(arena.Width, arena.Height))
	lines = append(lines, tacticalColumnHeader(arena.Width, cellWidth, compact))
	for y, row := range cells {
		var b strings.Builder
		b.WriteString(tacticalHeaderStyle.Render(fmt.Sprintf("%2d ", y+1)))
		if overlay != "" && y == arena.Height/2 {
			b.WriteString(overlayStyle.Render(centerTacticalOverlay(overlay, arena.Width*cellWidth)))
			lines = append(lines, b.String())
			continue
		}
		for _, cell := range row {
			b.WriteString(cell.style.Render(cell.text))
		}
		lines = append(lines, b.String())
	}
	return lines
}

func centerTacticalOverlay(text string, width int) string {
	if width <= 0 {
		return text
	}
	textWidth := lipgloss.Width(text)
	if textWidth >= width {
		return text
	}
	left := (width - textWidth) / 2
	right := width - textWidth - left
	return strings.Repeat(" ", left) + text + strings.Repeat(" ", right)
}

func tacticalMapTitle(width, height int) string {
	return tacticalMapTitleForLanguage(width, height, false)
}

func tacticalMapTitleForLanguage(width, height int, english bool) string {
	if english {
		return tacticalMapTitleStyle.Render(fmt.Sprintf("▣ Tactical Map  rows=left numbers  columns=every 5 cells  %dx%d", width, height))
	}
	return tacticalMapTitleStyle.Render(fmt.Sprintf("▣ 战术地图  行=左侧数字  列=每5格数字  %dx%d", width, height))
}

func tacticalColumnHeader(width int, cellWidth int, compact bool) string {
	var b strings.Builder
	b.WriteString(tacticalHeaderStyle.Render("   "))
	for x := 0; x < width; x++ {
		label := tacticalColumnLabel(x, width)
		if compact && label != "" {
			label = "|"
		}
		b.WriteString(tacticalHeaderStyle.Render(padTacticalText(label, cellWidth)))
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

func tacticalTileText(tile game.Tile, cellWidth int) string {
	switch tile {
	case game.TileWall:
		return strings.Repeat("█", cellWidth)
	case game.TileHalfCover:
		return strings.Repeat("▰", cellWidth)
	default:
		return strings.Repeat("·", cellWidth)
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

func tacticalItemCell(kind game.ItemKind, cellWidth int) (string, lipgloss.Style) {
	switch kind {
	case game.ItemMedkit:
		if cellWidth == compactTacticalCellWidth {
			return padTacticalText("+", cellWidth), tacticalMedkitStyle
		}
		return padTacticalText("+M", cellWidth), tacticalMedkitStyle
	case game.ItemSmokeGrenade:
		if cellWidth == compactTacticalCellWidth {
			return padTacticalText("~", cellWidth), tacticalSmokeItemStyle
		}
		return padTacticalText("~S", cellWidth), tacticalSmokeItemStyle
	default:
		return padTacticalText("?", cellWidth), tacticalSmokeItemStyle
	}
}

func absTactical(value int) int {
	if value < 0 {
		return -value
	}
	return value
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
		return "☠"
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

func placeTacticalCell(cells [][]tacticalCell, position game.Position, text string, style lipgloss.Style, cellWidth int) {
	if position.Y < 0 || position.Y >= len(cells) {
		return
	}
	if position.X < 0 || position.X >= len(cells[position.Y]) {
		return
	}
	cells[position.Y][position.X] = tacticalCell{text: padTacticalText(text, cellWidth), style: style}
}

func placeTacticalImpact(cells [][]tacticalCell, tracer game.Tracer, cellWidth int, compact bool) {
	switch tracer.Impact {
	case game.ShotImpactCombatant:
		if tracer.Eliminated {
			placeTacticalExplosion(cells, tracer.ImpactPosition, cellWidth)
			if compact {
				placeTacticalCell(cells, tracer.ImpactPosition, "K", tacticalHitImpactStyle, cellWidth)
			} else {
				placeTacticalCell(cells, tracer.ImpactPosition, "K!", tacticalHitImpactStyle, cellWidth)
			}
			return
		}
		if compact {
			placeTacticalCell(cells, tracer.ImpactPosition, "!", tacticalHitImpactStyle, cellWidth)
		} else {
			placeTacticalCell(cells, tracer.ImpactPosition, "!!", tacticalHitImpactStyle, cellWidth)
		}
	case game.ShotImpactWall, game.ShotImpactHalfCover, game.ShotImpactSmoke:
		if compact {
			placeTacticalCell(cells, tracer.ImpactPosition, "#", tacticalBlockImpactStyle, cellWidth)
		} else {
			placeTacticalCell(cells, tracer.ImpactPosition, "##", tacticalBlockImpactStyle, cellWidth)
		}
	}
}

func placeTacticalExplosion(cells [][]tacticalCell, center game.Position, cellWidth int) {
	for _, position := range []game.Position{
		{X: center.X, Y: center.Y - 1},
		{X: center.X - 1, Y: center.Y},
		{X: center.X + 1, Y: center.Y},
		{X: center.X, Y: center.Y + 1},
	} {
		placeTacticalCell(cells, position, "✹", tacticalHitImpactStyle, cellWidth)
	}
}

func padTacticalText(text string, cellWidth int) string {
	width := lipgloss.Width(text)
	if width >= cellWidth {
		return text
	}
	return text + strings.Repeat(" ", cellWidth-width)
}

func tacticalMapBlankForCellWidth(width int, cellWidth int) string {
	return strings.Repeat(" ", tacticalMapGridOffsetX+width*cellWidth)
}
