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
	Position    game.Position
	Aim         game.Direction
	Kind        tacticalUnitKind
	Behavior    string
	Alive       bool
	ReconTagged bool
	Extracting  bool
	Armor       int
}

type tacticalUnitKind int

const (
	tacticalUnitLocal tacticalUnitKind = iota
	tacticalUnitHost
	tacticalUnitPlayer
	tacticalUnitComputer
)

type tacticalMapState struct {
	Arena            game.Map
	Tracers          []game.Tracer
	DashTrails       []game.DashTrail
	ReconPulses      []game.ReconPulse
	Blasts           []game.BlastEffect
	Units            []tacticalUnit
	Items            []game.GroundItem
	Smokes           []game.SmokeCloud
	AimRay           game.AimRay
	Visibility       map[game.Position]bool
	Extracting       bool
	OpeningCountdown bool
	Overlay          string
	OverlayTop       bool
	AlertStyle       bool
	CellWidth        int
	English          bool
}

type tacticalCell struct {
	text  string
	style lipgloss.Style
}

var (
	tacticalMapTitleStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#E0F2FE")).
				Background(lipgloss.Color("#0B1120")).
				Bold(true)
	tacticalHeaderStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#7DD3FC")).
				Background(lipgloss.Color("#0F172A")).
				Bold(true)
	// Shadowed / out-of-LOS tactical floor.
	tacticalFloorAStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#1E293B")).
				Background(lipgloss.Color("#0A101D"))
	tacticalFloorBStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#1E293B")).
				Background(lipgloss.Color("#0D1526"))
	// Wall ambient-occlusion drop shadow on floor directly south of walls/cover.
	tacticalShadowFloorStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("#141E30")).
					Background(lipgloss.Color("#060B14"))
	tacticalLitShadowFloorStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("#253650")).
					Background(lipgloss.Color("#0D1829"))
	// Illuminated / in-LOS tactical floor (courtyard asphalt).
	tacticalLitFloorAStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#334B6B")).
				Background(lipgloss.Color("#132036"))
	tacticalLitFloorBStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#334B6B")).
				Background(lipgloss.Color("#172742"))
	// Zero Dam architectural district interiors (Admin, Substation, Barracks, Vault).
	tacticalAdminFloorStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#3B5278")).
				Background(lipgloss.Color("#16233B"))
	tacticalAdminDimFloorStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("#22304A")).
					Background(lipgloss.Color("#0D1527"))
	tacticalSubstationFloorStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("#38617A")).
					Background(lipgloss.Color("#112536"))
	tacticalSubstationDimFloorStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("#1D394A")).
					Background(lipgloss.Color("#0A1723"))
	tacticalBarracksFloorStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("#486464")).
					Background(lipgloss.Color("#162629"))
	tacticalBarracksDimFloorStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("#263A3D")).
					Background(lipgloss.Color("#0C1618"))
	tacticalVaultFloorStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#8A6E36")).
				Background(lipgloss.Color("#261E14"))
	tacticalVaultDimFloorStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("#4D3E20")).
					Background(lipgloss.Color("#16110B"))
	// Architectural 2.5D steel/concrete walls: perimeter, roof top, and south-facing lit facade.
	tacticalOuterWallStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#475569")).
				Background(lipgloss.Color("#0F172A")).
				Bold(true)
	tacticalWallStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#566A82")).
				Background(lipgloss.Color("#172233")).
				Bold(true)
	tacticalWallFacadeStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#7C93B0")).
				Background(lipgloss.Color("#1E293B")).
				Bold(true)
	// Tactical sandbag / low cover barrier (stone-khaki so it never competes with the gold player beacon).
	tacticalCoverStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#D6D3D1")).
				Background(lipgloss.Color("#44403C")).
				Bold(true)
	// Active player locator ruler highlight & surrounding tactical halo.
	tacticalPlayerRulerStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("#020617")).
					Background(lipgloss.Color("#FACC15")).
					Bold(true)
	tacticalPlayerHaloStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#CA8A04")).
				Background(lipgloss.Color("#2A2410"))
	tacticalSpawnBeaconStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("#FACC15")).
					Background(lipgloss.Color("#3B2F08")).
					Bold(true)
	// Extraction helipad zone.
	tacticalExtractionStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#34D399")).
				Background(lipgloss.Color("#064E3B")).
				Bold(true)
	tacticalExtractionActiveStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("#022C22")).
					Background(lipgloss.Color("#34D399")).
					Bold(true)
	// Live tactical laser sightline.
	tacticalAimRayStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#38BDF8")).
				Background(lipgloss.Color("#10253A"))
	tacticalAimLockRayStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FB7185")).
				Background(lipgloss.Color("#2D111C")).
				Bold(true)
	// Dash motion trail & recon radar pulse.
	tacticalDashTrailStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#22D3EE")).
				Background(lipgloss.Color("#083344")).
				Bold(true)
	tacticalReconPulseStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#38BDF8")).
				Background(lipgloss.Color("#0C4A6E")).
				Bold(true)
	// Layered smoke clouds.
	tacticalSmokeCoreStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#F1F5F9")).
				Background(lipgloss.Color("#475569")).
				Bold(true)
	tacticalSmokeStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#CBD5E1")).
				Background(lipgloss.Color("#334155"))
	// Delta Force gear & loot rarity tiers.
	tacticalMedkitStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FFFFFF")).
				Background(lipgloss.Color("#DC2626")).
				Bold(true)
	tacticalSmokeItemStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#0F172A")).
				Background(lipgloss.Color("#CBD5E1")).
				Bold(true)
	tacticalArmorItemStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#E0F2FE")).
				Background(lipgloss.Color("#0369A1")).
				Bold(true)
	tacticalFragItemStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FFEDD5")).
				Background(lipgloss.Color("#C2410C")).
				Bold(true)
	tacticalGoldItemStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FEF08A")).
				Background(lipgloss.Color("#854D0E")).
				Bold(true)
	tacticalIntelItemStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#F3E8FF")).
				Background(lipgloss.Color("#6B21A8")).
				Bold(true)
	tacticalDogtagItemStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FEF3C7")).
				Background(lipgloss.Color("#92400E")).
				Bold(true)
	// Combat tracers, impacts & grenade blasts.
	tacticalTracerStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FDBA74")).
				Background(lipgloss.Color("#7C2D12")).
				Bold(true)
	tacticalHitImpactStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FEF3C7")).
				Background(lipgloss.Color("#DC2626")).
				Bold(true)
	tacticalBlockImpactStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("#FDE68A")).
					Background(lipgloss.Color("#92400E")).
					Bold(true)
	tacticalBlastCoreStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FEF08A")).
				Background(lipgloss.Color("#DC2626")).
				Bold(true)
	tacticalBlastOuterStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FED7AA")).
				Background(lipgloss.Color("#9A3412")).
				Bold(true)
	// Unit styles: local player uses an unmistakable high-contrast inverted gold beacon.
	tacticalLocalStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#020617")).
				Background(lipgloss.Color("#FACC15")).
				Bold(true)
	tacticalLocalExtractStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("#022C22")).
					Background(lipgloss.Color("#4ADE80")).
					Bold(true)
	tacticalPlayerStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#7DD3FC")).
				Background(lipgloss.Color("#083344")).
				Bold(true)
	tacticalComputerStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FDA4AF")).
				Background(lipgloss.Color("#5C0A1E")).
				Bold(true)
	tacticalFlankerStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#F5D0FE")).
				Background(lipgloss.Color("#581C4F")).
				Bold(true)
	tacticalDefenderStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FED7AA")).
				Background(lipgloss.Color("#6C1D0E")).
				Bold(true)
	tacticalCautiousStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#DDD6FE")).
				Background(lipgloss.Color("#3B175E")).
				Bold(true)
	tacticalReconTaggedStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("#FEF08A")).
					Background(lipgloss.Color("#BE123C")).
					Bold(true)
	tacticalTargetLockedStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("#FFFFFF")).
					Background(lipgloss.Color("#E11D48")).
					Bold(true)
	tacticalSectorBarStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#94A3B8")).
				Background(lipgloss.Color("#0B1120"))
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
	return renderTacticalMapState(tacticalMapState{
		Arena:      arena,
		Tracers:    tracers,
		Units:      units,
		Overlay:    overlay,
		OverlayTop: true,
		AlertStyle: true,
		CellWidth:  cellWidth,
	})
}

func renderTacticalMapStateWithOverlay(arena game.Map, tracers []game.Tracer, units []tacticalUnit, items []game.GroundItem, smokes []game.SmokeCloud, overlay string, cellWidth int) []string {
	return renderTacticalMapState(tacticalMapState{
		Arena:     arena,
		Tracers:   tracers,
		Units:     units,
		Items:     items,
		Smokes:    smokes,
		Overlay:   overlay,
		CellWidth: cellWidth,
	})
}

func renderTacticalMapStateWithAlertOverlay(arena game.Map, tracers []game.Tracer, units []tacticalUnit, items []game.GroundItem, smokes []game.SmokeCloud, overlay string, cellWidth int) []string {
	return renderTacticalMapState(tacticalMapState{
		Arena:      arena,
		Tracers:    tracers,
		Units:      units,
		Items:      items,
		Smokes:     smokes,
		Overlay:    overlay,
		AlertStyle: true,
		CellWidth:  cellWidth,
	})
}

func renderTacticalMapStateWithTopAlert(arena game.Map, tracers []game.Tracer, units []tacticalUnit, items []game.GroundItem, smokes []game.SmokeCloud, overlay string, cellWidth int) []string {
	return renderTacticalMapState(tacticalMapState{
		Arena:      arena,
		Tracers:    tracers,
		Units:      units,
		Items:      items,
		Smokes:     smokes,
		Overlay:    overlay,
		OverlayTop: true,
		AlertStyle: true,
		CellWidth:  cellWidth,
	})
}

func renderTacticalMapWithOverlayStyle(arena game.Map, tracers []game.Tracer, units []tacticalUnit, overlay string, overlayStyle lipgloss.Style, cellWidth int, compact bool, items []game.GroundItem, smokes []game.SmokeCloud) []string {
	_ = compact
	return renderTacticalMapState(tacticalMapState{
		Arena:      arena,
		Tracers:    tracers,
		Units:      units,
		Items:      items,
		Smokes:     smokes,
		Overlay:    overlay,
		AlertStyle: overlayStyle.GetBackground() == tacticalAlertOverlayStyle.GetBackground(),
		CellWidth:  cellWidth,
	})
}

func renderTacticalMapState(state tacticalMapState) []string {
	arena := state.Arena
	cellWidth := state.CellWidth
	if cellWidth <= 0 {
		cellWidth = tacticalCellWidth
	}
	compact := cellWidth == compactTacticalCellWidth
	overlayStyle := tacticalOverlayStyle
	if state.AlertStyle {
		overlayStyle = tacticalAlertOverlayStyle
	}

	// Layer 1: Terrain with tactical vision illumination.
	cells := make([][]tacticalCell, arena.Height)
	for y := 0; y < arena.Height; y++ {
		cells[y] = make([]tacticalCell, arena.Width)
		for x := 0; x < arena.Width; x++ {
			position := game.Position{X: x, Y: y}
			tile := arena.TileAt(position)
			lit := state.Visibility == nil || state.Visibility[position]
			cells[y][x] = tacticalCell{
				text:  tacticalTileTextAt(arena, tile, position, cellWidth),
				style: tacticalTileStyle(arena, tile, position, lit, state.Extracting),
			}
		}
	}

	// Locate the active local unit for beacon halo and ruler triangulation.
	var localPos game.Position
	hasLocal := false
	for _, unit := range state.Units {
		if (unit.Kind == tacticalUnitLocal || unit.Kind == tacticalUnitHost) && unit.Alive {
			localPos = unit.Position
			hasLocal = true
			break
		}
	}

	// Layer 1b: Subtle tactical locator halo around local player during active combat.
	haloOffsets := []struct {
		dx, dy int
		beacon string
	}{
		{0, -1, "↓"},
		{0, 1, "↑"},
		{-1, 0, "→"},
		{1, 0, "←"},
	}
	if hasLocal && !state.OpeningCountdown {
		for _, off := range haloOffsets {
			pos := game.Position{X: localPos.X + off.dx, Y: localPos.Y + off.dy}
			if arena.TileAt(pos) == game.TileFloor {
				placeTacticalCell(cells, pos, strings.Repeat("·", cellWidth), tacticalPlayerHaloStyle, cellWidth)
			}
		}
	}

	// Layer 2: Live laser sightline along local aim ray.
	if len(state.AimRay.Cells) > 0 {
		rayGlyph := tacticalAimRayGlyph(state.AimRay.Direction, cellWidth)
		rayStyle := tacticalAimRayStyle
		if state.AimRay.TargetLocked {
			rayStyle = tacticalAimLockRayStyle
		}
		for _, pos := range state.AimRay.Cells {
			if arena.TileAt(pos) == game.TileFloor {
				placeTacticalCell(cells, pos, rayGlyph, rayStyle, cellWidth)
			}
		}
	}

	// Layer 2b: Prominent converging 4-way spawn beacon crosshair during opening countdown.
	if hasLocal && state.OpeningCountdown {
		for _, off := range haloOffsets {
			pos := game.Position{X: localPos.X + off.dx, Y: localPos.Y + off.dy}
			if arena.TileAt(pos) == game.TileFloor {
				placeTacticalCell(cells, pos, off.beacon, tacticalSpawnBeaconStyle, cellWidth)
			}
		}
	}

	// Layer 3: Tactical dash afterimages.
	for _, trail := range state.DashTrails {
		glyph := tacticalDashTrailGlyph(trail.Direction, cellWidth)
		for _, pos := range trail.Cells {
			if arena.IsPassable(pos) {
				placeTacticalCell(cells, pos, glyph, tacticalDashTrailStyle, cellWidth)
			}
		}
	}

	// Layer 4: Recon radar pulse ring.
	for _, pulse := range state.ReconPulses {
		if pulse.Radius <= 0 {
			continue
		}
		glyph := "◎"
		if compact {
			glyph = "◌"
		}
		for y := pulse.Origin.Y - pulse.Radius; y <= pulse.Origin.Y+pulse.Radius; y++ {
			for x := pulse.Origin.X - pulse.Radius; x <= pulse.Origin.X+pulse.Radius; x++ {
				pos := game.Position{X: x, Y: y}
				if maxAbsDelta(pulse.Origin, pos) == pulse.Radius && arena.IsPassable(pos) {
					placeTacticalCell(cells, pos, glyph, tacticalReconPulseStyle, cellWidth)
				}
			}
		}
	}

	// Layer 5: Ground items & high-value Delta Force loot.
	for _, item := range state.Items {
		text, style := tacticalItemCell(item.Kind, cellWidth)
		placeTacticalCell(cells, item.Position, text, style, cellWidth)
	}

	// Layer 6: Smoke clouds (layered density).
	smokeCells := make(map[game.Position]bool)
	for _, smoke := range state.Smokes {
		for y := smoke.Position.Y - smoke.Radius; y <= smoke.Position.Y+smoke.Radius; y++ {
			for x := smoke.Position.X - smoke.Radius; x <= smoke.Position.X+smoke.Radius; x++ {
				position := game.Position{X: x, Y: y}
				if absTactical(smoke.Position.X-position.X)+absTactical(smoke.Position.Y-position.Y) <= smoke.Radius {
					smokeCells[position] = true
					style := tacticalSmokeStyle
					glyph := strings.Repeat("▒", cellWidth)
					if position == smoke.Position {
						style = tacticalSmokeCoreStyle
					}
					placeTacticalCell(cells, position, glyph, style, cellWidth)
				}
			}
		}
	}

	// Layer 7: Combatant units (smoke conceals untagged hostiles; recon pulse pierces smoke).
	for _, unit := range state.Units {
		isLocal := unit.Kind == tacticalUnitLocal || unit.Kind == tacticalUnitHost
		if unit.Alive && !isLocal && !unit.ReconTagged && smokeCells[unit.Position] {
			continue
		}
		style := tacticalUnitStyle(unit)
		if unit.Alive && !isLocal && state.AimRay.TargetLocked && state.AimRay.LockedPosition == unit.Position {
			style = tacticalTargetLockedStyle
		}
		if unit.Alive {
			placeTacticalCell(cells, unit.Position, tacticalUnitText(unit, cellWidth), style, cellWidth)
		} else {
			placeTacticalCell(cells, unit.Position, "×", tacticalDownStyle, cellWidth)
		}
	}

	// Layer 8: Gunfire tracers and impact bursts.
	for _, tracer := range state.Tracers {
		for _, cell := range tracer.Cells {
			if compact {
				placeTacticalCell(cells, cell, "×", tacticalTracerStyle, cellWidth)
			} else {
				placeTacticalCell(cells, cell, "××", tacticalTracerStyle, cellWidth)
			}
		}
		placeTacticalImpact(cells, tracer, cellWidth, compact)
	}

	// Layer 9: Frag grenade blast shockwaves.
	for _, blast := range state.Blasts {
		for y := blast.Center.Y - blast.Radius; y <= blast.Center.Y+blast.Radius; y++ {
			for x := blast.Center.X - blast.Radius; x <= blast.Center.X+blast.Radius; x++ {
				pos := game.Position{X: x, Y: y}
				if arena.TileAt(pos) == game.TileWall {
					continue
				}
				if pos == blast.Center {
					placeTacticalCell(cells, pos, "✹", tacticalBlastCoreStyle, cellWidth)
				} else {
					placeTacticalCell(cells, pos, "✴", tacticalBlastOuterStyle, cellWidth)
				}
			}
		}
	}

	lines := make([]string, 0, arena.Height+tacticalMapGridOffsetY+1)
	lines = append(lines, tacticalMapTitleForLanguage(arena.Width, arena.Height, state.English))
	lines = append(lines, tacticalColumnHeaderForPlayer(arena.Width, cellWidth, compact, localPos.X, hasLocal))
	if state.Overlay != "" && state.OverlayTop {
		banner := tacticalHeaderStyle.Render("   ") + overlayStyle.Render(centerTacticalOverlay(state.Overlay, arena.Width*cellWidth))
		lines = append(lines, banner)
	}
	for y, row := range cells {
		var b strings.Builder
		if hasLocal && y == localPos.Y {
			b.WriteString(tacticalPlayerRulerStyle.Render(fmt.Sprintf("%2d▶", y+1)))
		} else {
			b.WriteString(tacticalHeaderStyle.Render(fmt.Sprintf("%2d ", y+1)))
		}
		if state.Overlay != "" && !state.OverlayTop && y == arena.Height/2 {
			b.WriteString(overlayStyle.Render(centerTacticalOverlay(state.Overlay, arena.Width*cellWidth)))
			lines = append(lines, b.String())
			continue
		}
		for _, cell := range row {
			b.WriteString(cell.style.Render(cell.text))
		}
		lines = append(lines, b.String())
	}
	if arena.Width >= 30 && arena.HasExtractionZone() {
		lines = append(lines, tacticalSectorFooter(arena.Width, cellWidth, state.English))
	}
	return lines
}

func tacticalSectorFooter(width, cellWidth int, english bool) string {
	totalWidth := tacticalMapGridOffsetX + width*cellWidth
	var label string
	if cellWidth == compactTacticalCellWidth {
		if english {
			label = " ADM | SUB | VAULT | BRK | EX-SE"
		} else {
			label = " 行政楼 | 变电站 | 金库 | 兵营 | 撤离EX"
		}
	} else {
		if english {
			label = " SECTORS: [W] Admin  [N] Substation  [C] Sandbags  [S] Vault  [E] Barracks  [SE] EX Helipad"
		} else {
			label = " 零号大坝战区: [西]行政楼  [北]变电站  [中]沙袋广场  [南]金库  [东]兵营  [东南]EX撤离停机坪"
		}
	}
	if lipgloss.Width(label) > totalWidth {
		label = truncateToWidth(label, totalWidth)
	}
	return tacticalSectorBarStyle.Render(padTacticalText(label, totalWidth))
}

func truncateToWidth(text string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	var b strings.Builder
	width := 0
	for _, r := range text {
		rw := lipgloss.Width(string(r))
		if width+rw > maxWidth {
			break
		}
		b.WriteRune(r)
		width += rw
	}
	return b.String()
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
		return tacticalMapTitleStyle.Render(fmt.Sprintf("▣ Zero Dam Tactical Map  rows=left numbers  columns=every 5 cells  %dx%d", width, height))
	}
	return tacticalMapTitleStyle.Render(fmt.Sprintf("▣ 零号大坝 战术地图  行=左侧数字  列=每5格数字  %dx%d", width, height))
}

func tacticalColumnHeader(width int, cellWidth int, compact bool) string {
	return tacticalColumnHeaderForPlayer(width, cellWidth, compact, -1, false)
}

func tacticalColumnHeaderForPlayer(width int, cellWidth int, compact bool, playerX int, hasPlayer bool) string {
	var b strings.Builder
	b.WriteString(tacticalHeaderStyle.Render("   "))
	for x := 0; x < width; x++ {
		label := tacticalColumnLabel(x, width)
		if compact && label != "" {
			label = "|"
		}
		if hasPlayer && x == playerX {
			if label == "" {
				label = "▼"
			}
			b.WriteString(tacticalPlayerRulerStyle.Render(centerTacticalCellText(label, cellWidth)))
			continue
		}
		b.WriteString(tacticalHeaderStyle.Render(padTacticalText(label, cellWidth)))
	}
	return b.String()
}

func centerTacticalCellText(text string, cellWidth int) string {
	width := lipgloss.Width(text)
	if width >= cellWidth {
		return text
	}
	left := (cellWidth - width) / 2
	right := cellWidth - width - left
	return strings.Repeat(" ", left) + text + strings.Repeat(" ", right)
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
	case game.TileExtraction:
		if cellWidth == compactTacticalCellWidth {
			return "E"
		}
		return padTacticalText("EX", cellWidth)
	default:
		return strings.Repeat("·", cellWidth)
	}
}

func tacticalTileTextAt(arena game.Map, tile game.Tile, position game.Position, cellWidth int) string {
	if tile == game.TileExtraction && cellWidth >= tacticalCellWidth {
		return helipadTileText(arena, position, cellWidth)
	}
	return tacticalTileText(tile, cellWidth)
}

func helipadTileText(arena game.Map, pos game.Position, cellWidth int) string {
	left := arena.IsExtraction(game.Position{X: pos.X - 1, Y: pos.Y})
	right := arena.IsExtraction(game.Position{X: pos.X + 1, Y: pos.Y})
	up := arena.IsExtraction(game.Position{X: pos.X, Y: pos.Y - 1})
	down := arena.IsExtraction(game.Position{X: pos.X, Y: pos.Y + 1})

	// Model a structured 3x2 helipad with crisp corner markings framing the center EX beacon.
	if left && right {
		return centerTacticalCellText("EX", cellWidth)
	}
	if !left && right && !up && down {
		if cellWidth >= expandedTacticalCellWidth {
			return "╔══"
		}
		return "╔═"
	}
	if left && !right && !up && down {
		if cellWidth >= expandedTacticalCellWidth {
			return "══╗"
		}
		return "═╗"
	}
	if !left && right && up && !down {
		if cellWidth >= expandedTacticalCellWidth {
			return "╚══"
		}
		return "╚═"
	}
	if left && !right && up && !down {
		if cellWidth >= expandedTacticalCellWidth {
			return "══╝"
		}
		return "═╝"
	}
	return padTacticalText("EX", cellWidth)
}

func tacticalTileStyle(arena game.Map, tile game.Tile, position game.Position, lit bool, extracting bool) lipgloss.Style {
	switch tile {
	case game.TileWall:
		if position.X == 0 || position.Y == 0 || position.X == arena.Width-1 || position.Y == arena.Height-1 {
			return tacticalOuterWallStyle
		}
		// 2.5D architectural extrusion: walls with open floor directly south show a lit south facade.
		if arena.IsPassable(game.Position{X: position.X, Y: position.Y + 1}) {
			return tacticalWallFacadeStyle
		}
		return tacticalWallStyle
	case game.TileHalfCover:
		return tacticalCoverStyle
	case game.TileExtraction:
		if extracting {
			return tacticalExtractionActiveStyle
		}
		return tacticalExtractionStyle
	default:
		// 2.5D ambient-occlusion shadow directly beneath walls & half cover.
		above := arena.TileAt(game.Position{X: position.X, Y: position.Y - 1})
		if above == game.TileWall || above == game.TileHalfCover {
			if lit {
				return tacticalLitShadowFloorStyle
			}
			return tacticalShadowFloorStyle
		}
		if districtStyle, ok := zeroDamDistrictFloorStyle(arena, position, lit); ok {
			return districtStyle
		}
		if lit {
			if (position.X+position.Y)%2 == 0 {
				return tacticalLitFloorAStyle
			}
			return tacticalLitFloorBStyle
		}
		if (position.X+position.Y)%2 == 0 {
			return tacticalFloorAStyle
		}
		return tacticalFloorBStyle
	}
}

func zeroDamDistrictFloorStyle(arena game.Map, pos game.Position, lit bool) (lipgloss.Style, bool) {
	if arena.Width < 30 || !arena.HasExtractionZone() {
		return lipgloss.Style{}, false
	}
	switch {
	case pos.X >= 1 && pos.X <= 10 && pos.Y >= 1 && pos.Y <= 4:
		// West Admin Compound interior
		if lit {
			return tacticalAdminFloorStyle, true
		}
		return tacticalAdminDimFloorStyle, true
	case pos.X >= 12 && pos.X <= 25 && pos.Y >= 1 && pos.Y <= 4:
		// North Substation interior
		if lit {
			return tacticalSubstationFloorStyle, true
		}
		return tacticalSubstationDimFloorStyle, true
	case pos.X >= 27 && pos.X <= 38 && pos.Y >= 1 && pos.Y <= 4:
		// East Barracks interior
		if lit {
			return tacticalBarracksFloorStyle, true
		}
		return tacticalBarracksDimFloorStyle, true
	case pos.X >= 17 && pos.X <= 19 && pos.Y >= 13 && pos.Y <= 16:
		// South High-Value Vault Alcove
		if lit {
			return tacticalVaultFloorStyle, true
		}
		return tacticalVaultDimFloorStyle, true
	default:
		return lipgloss.Style{}, false
	}
}

func tacticalAimRayGlyph(direction game.Direction, cellWidth int) string {
	var symbol string
	switch direction {
	case game.DirectionNorth, game.DirectionSouth:
		symbol = "┆"
	case game.DirectionEast, game.DirectionWest:
		if cellWidth >= tacticalCellWidth {
			symbol = "┄┄"
		} else {
			symbol = "┄"
		}
	case game.DirectionNorthEast, game.DirectionSouthWest:
		symbol = "╱"
	case game.DirectionNorthWest, game.DirectionSouthEast:
		symbol = "╲"
	default:
		symbol = "·"
	}
	return padTacticalText(symbol, cellWidth)
}

func tacticalDashTrailGlyph(direction game.Direction, cellWidth int) string {
	var symbol string
	switch direction {
	case game.DirectionEast:
		symbol = "»"
	case game.DirectionWest:
		symbol = "«"
	case game.DirectionNorth:
		symbol = "ˆ"
	case game.DirectionSouth:
		symbol = "ˇ"
	case game.DirectionNorthEast:
		symbol = "↗"
	case game.DirectionSouthEast:
		symbol = "↘"
	case game.DirectionSouthWest:
		symbol = "↙"
	case game.DirectionNorthWest:
		symbol = "↖"
	default:
		symbol = "≈"
	}
	return padTacticalText(symbol, cellWidth)
}

func tacticalItemCell(kind game.ItemKind, cellWidth int) (string, lipgloss.Style) {
	compact := cellWidth == compactTacticalCellWidth
	switch kind {
	case game.ItemMedkit:
		if compact {
			return padTacticalText("+", cellWidth), tacticalMedkitStyle
		}
		return padTacticalText("+M", cellWidth), tacticalMedkitStyle
	case game.ItemSmokeGrenade:
		if compact {
			return padTacticalText("~", cellWidth), tacticalSmokeItemStyle
		}
		return padTacticalText("~S", cellWidth), tacticalSmokeItemStyle
	case game.ItemArmorPlate:
		if compact {
			return padTacticalText("A", cellWidth), tacticalArmorItemStyle
		}
		return padTacticalText("[A", cellWidth), tacticalArmorItemStyle
	case game.ItemFragGrenade:
		if compact {
			return padTacticalText("*", cellWidth), tacticalFragItemStyle
		}
		return padTacticalText("*F", cellWidth), tacticalFragItemStyle
	case game.ItemGoldBar:
		if compact {
			return padTacticalText("$", cellWidth), tacticalGoldItemStyle
		}
		return padTacticalText("$G", cellWidth), tacticalGoldItemStyle
	case game.ItemIntel:
		if compact {
			return padTacticalText("◈", cellWidth), tacticalIntelItemStyle
		}
		return padTacticalText("◈I", cellWidth), tacticalIntelItemStyle
	case game.ItemDogtag:
		if compact {
			return padTacticalText("◆", cellWidth), tacticalDogtagItemStyle
		}
		return padTacticalText("◆D", cellWidth), tacticalDogtagItemStyle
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

func maxAbsDelta(a, b game.Position) int {
	dx := absTactical(a.X - b.X)
	dy := absTactical(a.Y - b.Y)
	if dx > dy {
		return dx
	}
	return dy
}

func tacticalUnitStyle(unit tacticalUnit) lipgloss.Style {
	if !unit.Alive {
		return tacticalDownStyle
	}
	if unit.ReconTagged && unit.Kind != tacticalUnitLocal && unit.Kind != tacticalUnitHost {
		return tacticalReconTaggedStyle
	}
	switch unit.Kind {
	case tacticalUnitLocal, tacticalUnitHost:
		if unit.Extracting {
			return tacticalLocalExtractStyle
		}
		return tacticalLocalStyle
	case tacticalUnitComputer:
		switch unit.Behavior {
		case "绕侧":
			return tacticalFlankerStyle
		case "守点":
			return tacticalDefenderStyle
		case "谨慎":
			return tacticalCautiousStyle
		default:
			return tacticalComputerStyle
		}
	default:
		return tacticalPlayerStyle
	}
}

func tacticalUnitText(unit tacticalUnit, cellWidth int) string {
	switch unit.Kind {
	case tacticalUnitLocal, tacticalUnitHost:
		glyph := filledDirectionGlyph(unit.Aim)
		if cellWidth >= expandedTacticalCellWidth {
			return "‹" + glyph + "›"
		}
		return glyph
	case tacticalUnitComputer:
		if unit.ReconTagged && cellWidth >= tacticalCellWidth {
			return "☠!"
		}
		if cellWidth >= tacticalCellWidth {
			return "☠" + compactAimArrow(unit.Aim)
		}
		return "☠"
	default:
		if unit.ReconTagged && cellWidth >= tacticalCellWidth {
			return "●!"
		}
		if cellWidth >= tacticalCellWidth {
			return "●" + compactAimArrow(unit.Aim)
		}
		return "●"
	}
}

func compactAimArrow(aim game.Direction) string {
	switch aim {
	case game.DirectionNorth:
		return "↑"
	case game.DirectionNorthEast:
		return "↗"
	case game.DirectionEast:
		return "→"
	case game.DirectionSouthEast:
		return "↘"
	case game.DirectionSouth:
		return "↓"
	case game.DirectionSouthWest:
		return "↙"
	case game.DirectionWest:
		return "←"
	case game.DirectionNorthWest:
		return "↖"
	default:
		return " "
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
