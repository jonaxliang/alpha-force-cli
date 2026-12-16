package render

import (
	"time"

	"github.com/jonaxliang/alpha-force-cli/internal/game"
)

type Actor struct {
	Pos                  game.Position
	Aim                  game.Direction
	Marker               rune
	Local, Alive, Tagged bool
}
type Pickup struct {
	Pos   game.Position
	Label string
	Color Color
}

// World is a read-only presentation snapshot. Effect ages are supplied by the
// UI clock. Drawing a frame never advances the match or predicts a position.
type World struct {
	Previous                        game.Position
	TrailStrength                   int
	Arena                           game.Map
	Visible                         game.VisibilityGrid
	Actors                          []Actor
	Items                           []Pickup
	Smoke                           []game.SmokeCloud
	Ray                             game.AimRay
	Shots                           []game.Tracer
	Trails                          []game.DashTrail
	Pulses                          []game.ReconPulse
	Blasts                          []game.BlastEffect
	Rain, Opening, Extracting, Hurt bool
	Frame                           int
}

func Draw(cam Camera, w World) *Canvas {
	s := scene{NewCanvas(cam.Columns, cam.Rows), cam, w.Arena, w.Frame}
	s.terrain(w.Visible, w.Extracting)
	s.lamps()
	s.signage()
	z := cam.Scale
	for _, a := range w.Actors {
		if a.Local && a.Alive {
			x, y := cam.center(a.Pos)
			s.light(x, y, 2*z, 0xffca59, 62)
		}
	}
	for _, t := range w.Shots {
		if t.Remaining > 0 && len(t.Cells) > 0 {
			x, y := cam.center(t.Cells[0])
			s.light(x, y, 2*z, 0xff8838, 1+int(t.Remaining*160/game.TracerLifetime))
		}
	}
	for _, b := range w.Blasts {
		if b.Remaining > 0 {
			x, y := cam.center(b.Center)
			s.light(x, y, z*3, 0xff6c24, 1+int(b.Remaining*228/game.BlastLifetime))
		}
	}
	if w.Rain {
		s.rain()
	}
	// Fade the last confirmed position without extrapolating the next one.
	if w.TrailStrength > 0 {
		x, y := cam.center(w.Previous)
		s.light(x, y, z, 0xffb943, w.TrailStrength)
		s.label(x-1, y/2, "⠒⠂", mix(0x253447, 0xffce53, w.TrailStrength*2), 0x172634)
	}
	for _, p := range w.Ray.Cells {
		if w.Arena.TileAt(p) != game.TileFloor {
			continue
		}
		x, y := cam.center(p)
		col := Color(0x77d5d5)
		if w.Ray.TargetLocked {
			col = 0xff5766
		}
		d := w.Ray.Direction.Delta()
		for i := -z / 2; i < z/2; i += 2 {
			s.dot(x*2+i*d.X, y*2+i*d.Y, col)
		}
	}
	for _, t := range w.Trails {
		if t.Remaining <= 0 {
			continue
		}
		for _, p := range t.Cells {
			x, y := cam.center(p)
			s.label(x-1, y/2, "»»", mix(0x1d3744, 0x6eefff, int(t.Remaining*256/game.DashTrailLifetime)), 0x17364b)
		}
	}
	for _, p := range w.Pulses {
		if p.Duration <= 0 || p.Remaining <= 0 {
			continue
		}
		x, y := cam.center(p.Origin)
		radius := int((p.Duration - p.Remaining) * time.Duration(p.MaxRadius*z) / p.Duration)
		s.ring(x, y, radius, 0x46ebfc)
	}
	for _, item := range w.Items {
		x, y := cam.center(item.Pos)
		if z >= 6 {
			s.light(x, y, z, item.Color, 45)
			s.rect(x-2, y/2*2-1, 4, 1, mix(0x0d1622, item.Color, 155))
			s.rect(x-2, y/2*2+2, 4, 1, mix(0x0d1622, item.Color, 95))
		}
		s.label(x-1, y/2, item.Label, item.Color, mix(0x08101b, item.Color, 46))
	}
	for _, cloud := range w.Smoke {
		x, y := cam.center(cloud.Position)
		r := cloud.Radius*z + z/2
		for j := -r; j <= r; j += 2 {
			for i := -r; i <= r; i++ {
				if abs(i)+abs(j) > r {
					continue
				}
				n := hash(i+s.frame/5, j) % 4
				s.label(x+i, (y+j)/2, string([]rune{'░', '▒', '▓', '▒'}[n]), 0x8095a3, 0x344554)
			}
		}
	}
	s.effects(w)
	for _, a := range w.Actors {
		if !a.Alive {
			s.actor(a, w)
		}
	}
	for _, a := range w.Actors {
		if a.Alive && !a.Local {
			s.actor(a, w)
		}
	}
	for _, a := range w.Actors {
		if a.Alive && a.Local {
			s.actor(a, w)
		}
	}
	return s.Canvas
}
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func (s scene) actor(a Actor, w World) {
	x, y := s.cam.center(a.Pos)
	if !a.Alive {
		s.label(x, y/2, "×", 0x778299, 0x192435)
		return
	}
	col := Color(0xff5266)
	if a.Local {
		col = 0xffda46
	} else if a.Marker == '●' {
		col = 0x5cdeff
	}
	if a.Tagged {
		col = 0xff99f5
	}
	for _, t := range w.Shots {
		if t.Impact == game.ShotImpactCombatant && t.ImpactPosition == a.Pos && t.Remaining > 80*time.Millisecond && t.Remaining < 190*time.Millisecond {
			col = 0xffffff
		}
	}
	z := s.cam.Scale
	// A helmet, visor and shoulder pads around an unambiguous direction/role marker.
	if z >= 4 {
		s.rect(x-1, y-2, 2, 1, mix(col, 0xffffff, 90))
		s.rect(x-2, y-1, 4, 2, mix(col, 0x081421, 90))
		s.rect(x-1, y-1, 2, 1, 0x07111d)
		s.rect(x-2, y+1, 4, 1, 0x08101c)
		if z >= 6 {
			s.rect(x-2, y-2, 4, 1, col)
			s.rect(x-1, y-3, 2, 1, mix(col, 0xffffff, 115))
			s.pixel(x-2, y+2, col)
			s.pixel(x+1, y+2, col)
			s.pixel(x-3, y, col)
			s.pixel(x+2, y, col)
		}
	}

	if !a.Local && w.Ray.TargetLocked && w.Ray.LockedPosition == a.Pos && z >= 4 {
		s.label(x-z/2, y/2, "[", 0xffb5a6, 0x421926)
		s.label(x+z/2-1, y/2, "]", 0xffb5a6, 0x421926)
	}
	if a.Local {
		d := a.Aim.Delta()
		s.pixel(x+d.X*(z/2-1), y+d.Y*(z/2-1), 0xffed89)
		if w.Opening {
			r := max(2, z/2+1)
			s.label(x-r-1, y/2, "→", col, 0x312816)
			s.label(x+r-1, y/2, "←", col, 0x312816)
			s.label(x-1, y/2-r/2, "↓", col, 0x312816)
			s.label(x-1, y/2+r/2, "↑", col, 0x312816)
		}
	} else {
		s.label(x, y/2, string([]rune{'↑', '↗', '→', '↘', '↓', '↙', '←', '↖'}[uint(a.Aim)%8]), col, 0x141524)
	}
	s.label(x-1, y/2, string(a.Marker), 0x07101d, col)
}

func (s scene) rain() {
	for i := 0; i < s.width*s.rows/54; i++ {
		n := hash(i, 19)
		x := (n + s.frame/2) % (s.width * 2)
		y := (n/31 + s.frame*(2+n%3)) % (s.rows * 4)
		p := s.at(x/2, y/4)
		if p == nil || p.ch != 0 || p.lower != p.upper {
			continue
		}
		col := mix(p.lower, 0x85ccdf, 90+n%64)
		if y%4 == 3 && i%5 == 0 {
			s.dot(x, y, col)
			s.dot(x^1, y, col)
		} else {
			s.dot(x, y, col)
			if y%4 != 3 {
				s.dot(x, y+1, col)
			}
		}
	}
}
func (s scene) ring(cx, cy, r int, col Color) {
	if r < 1 {
		return
	}
	for x, y, d := r*2, 0, 1-r*2; x >= y; y++ {
		for _, sign := range []int{-1, 1} {
			for _, side := range []int{-1, 1} {
				s.dot(2*cx+sign*x, 2*cy+side*y, col)
				s.dot(2*cx+sign*y, 2*cy+side*x, col)
			}
		}
		if d < 0 {
			d += 2*y + 3
		} else {
			d += 2*(y-x) + 5
			x--
		}
	}
}

func (s scene) effects(w World) {
	for _, t := range w.Shots {
		if t.Remaining <= 0 || len(t.Cells) == 0 {
			continue
		}
		age := game.TracerLifetime - t.Remaining
		n := len(t.Cells)
		head := min(n-1, int(age*time.Duration(n)/(75*time.Millisecond)))
		d := game.Position{}
		if n > 1 {
			d.X = t.Cells[1].X - t.Cells[0].X
			d.Y = t.Cells[1].Y - t.Cells[0].Y
		}
		if age < 165*time.Millisecond {
			for i, p := range t.Cells {
				if i > head {
					break
				}
				x, y := s.cam.center(p)
				for j := -s.cam.Scale / 2; j < s.cam.Scale/2; j++ {
					s.pixel(x+j*d.X, y+j*d.Y, mix(0x5e4233, 0xffed9a, int(t.Remaining*256/game.TracerLifetime)))
				}
				if i == head {
					s.label(x, y/2, "✦", 0xffffff, 0xff802d)
				}
			}
		}
		if age >= 65*time.Millisecond {
			x, y := s.cam.center(t.ImpactPosition)
			s.burst(x, y, int(age/time.Millisecond)-65, 5)
			if t.Eliminated {
				s.label(x-1, y/2, "K!", 0xffffff, 0xc41e43)
			}
		}
	}
	for _, b := range w.Blasts {
		if b.Remaining <= 0 {
			continue
		}
		x, y := s.cam.center(b.Center)
		ms := int((game.BlastLifetime - b.Remaining) / time.Millisecond)
		s.ring(x, y, min(s.cam.Scale*2, ms*s.cam.Scale/140), mix(0xffcd72, 0x49202e, ms/2))
		s.burst(x, y, ms, s.cam.Scale*2)
	}
	if w.Hurt {
		for y := range s.rows {
			s.label(0, y, "▌", 0xff3b52, 0x661621)
			s.label(s.width-1, y, "▐", 0xff3b52, 0x661621)
		}
	}
}
func (s scene) burst(x, y, age, r int) {
	for i := 0; i < 18; i++ {
		n := hash(i, 3)
		dx, dy := n%21-10, n/31%21-10
		k := min(220, age+32) * r
		s.dot(2*x+dx*k/1100, 2*y+dy*k/1100, mix(0xffed96, 0xd95235, age))
	}
}

// Radar packs a 2x4 block of map tiles into each character. Only actors
// already admitted by the view's smoke and detection rules appear here.
func Radar(w World) []string {
	c := NewCanvas((w.Arena.Width+1)/2, (w.Arena.Height+3)/4)
	for i := range c.cells {
		c.cells[i] = cell{upper: 0x08151e, lower: 0x08151e}
	}
	for y := 0; y < w.Arena.Height; y++ {
		for x := 0; x < w.Arena.Width; x++ {
			switch w.Arena.TileAt(game.Position{X: x, Y: y}) {
			case game.TileWall:
				c.dot(x, y, 0x49778b)
			case game.TileExtraction:
				c.dot(x, y, 0x54ffc1)
			}
		}
	}
	for _, a := range w.Actors {
		if !a.Alive || a.Local {
			continue
		}
		col := Color(0xff5466)
		if a.Marker == '●' {
			col = 0x6cddff
		}
		marker := "•"
		if a.Marker == '●' {
			marker = "●"
		}
		c.label(a.Pos.X/2, a.Pos.Y/4, marker, col, 0x08151e)
	}
	for _, a := range w.Actors {
		if a.Local && a.Alive {
			c.label(a.Pos.X/2, a.Pos.Y/4, "▲", 0xffd647, 0x08151e)
		}
	}
	return c.Lines()
}
