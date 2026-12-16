package tui

import (
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/jonaxliang/alpha-force-cli/internal/game"
)

// An effect keeps its original start time across successive Host snapshots.
// Only presentation changes between ticks, never the position of a unit.
type effectKey struct {
	kind  byte
	pos   game.Position
	owner string
}
type effectTime struct {
	start     time.Time
	remaining time.Duration
}
type animation struct {
	epoch, now, until, moved, hurt time.Time
	startUntil                     time.Time
	previous                       game.Position
	times                          map[effectKey]effectTime
}

func shotKey(t game.Tracer) effectKey { return effectKey{'s', t.ImpactPosition, t.ShooterID} }
func (a *animation) observe(f feedback, now time.Time) {
	var next map[effectKey]effectTime
	a.until = time.Time{}
	if !a.moved.IsZero() {
		a.until = a.moved.Add(moveInterval)
	}
	if end := a.hurt.Add(200 * time.Millisecond); !a.hurt.IsZero() && end.After(a.until) {
		a.until = end
	}
	add := func(k effectKey, left, total time.Duration) {
		if left <= 0 {
			return
		}
		e, ok := a.times[k]
		if !ok || left > e.remaining {
			e.start = now.Add(left - total)
		}
		e.remaining = left
		if next == nil {
			next = make(map[effectKey]effectTime)
		}
		next[k] = e
		if end := e.start.Add(total); end.After(a.until) {
			a.until = end
		}
	}
	for _, t := range f.tracers {
		add(shotKey(t), t.Remaining, game.TracerLifetime)
	}
	for _, b := range f.blasts {
		add(effectKey{'b', b.Center, ""}, b.Remaining, game.BlastLifetime)
	}
	for _, t := range f.trails {
		if len(t.Cells) > 0 {
			add(effectKey{'d', t.Cells[0], ""}, t.Remaining, game.DashTrailLifetime)
		}
	}
	for _, p := range f.pulses {
		add(effectKey{'r', p.Origin, ""}, p.Remaining, p.Duration)
	}
	a.times = next
}
func (a animation) age(key effectKey) time.Duration {
	if a.now.IsZero() && key.kind == 's' {
		return 100 * time.Millisecond
	}
	if e, ok := a.times[key]; ok {
		return a.now.Sub(e.start)
	}
	return 0
}

var emberStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF954D")).Background(lipgloss.Color("#301D24"))
var flashStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")).Background(lipgloss.Color("#FB713B")).Bold(true)

func drawTracer(cells [][]tacticalCell, t game.Tracer, width int, age time.Duration) {
	if age >= game.TracerLifetime {
		return
	}
	n := len(t.Cells)
	if n > 0 {
		glyph := "✦"
		if n > 1 {
			d := game.DirectionFromDelta(t.Cells[1].X-t.Cells[0].X, t.Cells[1].Y-t.Cells[0].Y)
			switch d {
			case game.DirectionEast, game.DirectionWest:
				glyph = strings.Repeat("━", width)
			case game.DirectionNorth, game.DirectionSouth:
				glyph = "┃"
			default:
				glyph = tacticalAimRayGlyph(d, width)
			}
		}
		head := min(n-1, int(age*time.Duration(n)/(75*time.Millisecond)))
		for i, pos := range t.Cells {
			if i > head {
				break
			}
			style, g := tacticalTracerStyle, glyph
			switch {
			case age >= 170*time.Millisecond:
				continue
			case age >= 110*time.Millisecond:
				g, style = "·", emberStyle
			case i == head:
				g, style = "✦", flashStyle
			}
			placeTacticalCell(cells, pos, g, style, width)
		}
		if age < 65*time.Millisecond {
			return
		}
	}
	if t.Impact == game.ShotImpactCombatant || t.Impact == game.ShotImpactWall || t.Impact == game.ShotImpactHalfCover {
		sparks(cells, t.ImpactPosition, width, age, t.Eliminated)
	}
}

func sparks(cells [][]tacticalCell, at game.Position, width int, age time.Duration, large bool) {
	offsets := []game.Position{{X: -1, Y: -1}, {X: 1, Y: 1}, {X: -1, Y: 1}, {X: 1, Y: -1}}
	for i, d := range offsets {
		if !large && i%2 == 1 {
			continue
		}
		g, style := "✧", tacticalTracerStyle
		if age > 125*time.Millisecond {
			g, style = "·", emberStyle
			if large {
				d.X *= 2
				d.Y *= 2
			}
		}
		if age > 190*time.Millisecond && i >= 2 {
			continue
		}
		placeTacticalCell(cells, at.Add(d), g, style, width)
	}
}
