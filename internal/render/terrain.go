package render

import "github.com/jonaxliang/alpha-force-cli/internal/game"

// Tiles share a palette but use world coordinates for seams, grain and markings.
// Scrolling the viewport must never re-roll the terrain.
func hash(x, y int) int {
	v := uint32(x)*0x9e3779b1 + uint32(y)*0x85ebca77
	v = (v ^ (v >> 16)) * 0x7feb352d
	return int((v ^ (v >> 15)) & 0x7fffffff)
}

type scene struct {
	*Canvas
	cam   Camera
	arena game.Map
	frame int
}

func (s scene) terrain(visibility game.VisibilityGrid, extracting bool) {
	a, z := s.arena, s.cam.Scale
	// Water beyond the dam when a zoomed-out map is smaller than the screen.
	if s.cam.left < 0 || s.cam.top < 0 {
		for i := range s.cells {
			s.cells[i] = cell{upper: 0x081822, lower: 0x081822}
		}
		for y := 0; y < s.rows*2; y += 2 {
			for x := hash(0, y) % 9; x < s.width; x += 11 {
				h := hash(x, y)
				if h%3 == 0 {
					s.rect(x+(s.frame/5+h)%5, y, h%5+1, 1, 0x103448)
				}
			}
		}
	}
	for ty := max(0, s.cam.top/z); ty < min(a.Height, (s.cam.top+s.rows*2+z-1)/z); ty++ {
		for tx := max(0, s.cam.left/z); tx < min(a.Width, (s.cam.left+s.width+z-1)/z); tx++ {
			p := game.Position{X: tx, Y: ty}
			x, y := s.cam.origin(p)
			tile := a.TileAt(p)
			lit := visibility.IsVisible(p)
			if tile == game.TileWall {
				s.wall(p, x, y, z)
				continue
			}
			seed := hash(tx, ty)
			base := Color(0x142733)
			if a.IsZeroDam() {
				switch {
				case ty <= 4 && tx <= 10:
					base = 0x223044
				case ty <= 4 && tx <= 25:
					base = 0x10303b
				case ty <= 4:
					base = 0x1b332f
				case ty >= 13 && ty <= 16 && tx >= 17 && tx <= 19:
					base = 0x432e1f
				}
			}
			if !lit {
				base = mix(base, 0x030914, 116)
			}
			base = mix(base, 0x7292ac, (seed%5)*4)
			s.rect(x, y, z, z, base)
			if z >= 4 {
				// Poured slab joints and irregular pools of reflected light.
				seam := mix(base, 0x020b16, 58)
				if tx%2 == 0 {
					s.rect(x, y, 1, z, seam)
				}
				if ty%2 == 0 {
					s.rect(x, y, z, 1, seam)
				}
				if seed%3 != 0 {
					s.rect(x+1+seed%(z-2), y+1+seed/13%(z-2), min(2, z-2), 1, mix(base, 0x6399bc, 37))
				}
				if a.IsZeroDam() && (ty == 8 || ty == 11) && tx%2 == 0 {
					s.rect(x+1, y+z/2, z-2, 1, mix(base, 0xdda448, 92))
				}
				if a.IsZeroDam() && ty == 10 && tx%4 == 0 {
					s.rect(x, y, z-1, 1, mix(base, 0x99c7cf, 72))
				}
				if above := a.TileAt(game.Position{X: tx, Y: ty - 1}); above == game.TileWall || above == game.TileHalfCover {
					s.rect(x, y, z, max(1, z/3), mix(base, 0x020612, 139))
				}
				if a.TileAt(game.Position{X: tx - 1, Y: ty}) == game.TileWall {
					s.rect(x, y, 1, z, mix(base, 0x070e18, 100))
				}
			}
			switch tile {
			case game.TileHalfCover:
				s.rect(x, y, z, z, 0x1c1c22)
				s.rect(x, y, z, z-1, 0x886745)
				s.rect(x, y, z, 1, 0xe2bd76)
				if z >= 4 {
					s.rect(x+1, y+1, z-2, z-3, 0x574330)
					for i := 1; i < z-1; i++ {
						s.pixel(x+i, y+min(z-3, i), 0xaf8753)
						if z >= 6 {
							s.pixel(x+z-1-i, y+min(z-3, i), 0xd4a865)
						}
					}
					s.rect(x+z-2, y, 1, z-1, 0xc6aa76)
				}
			case game.TileExtraction:
				edge := Color(0x46e7ad)
				if extracting || s.frame%30 < 7 {
					edge = 0xc1ffda
				}
				s.rect(x, y, z, z, 0x104c44)
				if !a.IsExtraction(game.Position{X: tx - 1, Y: ty}) {
					s.rect(x, y, 1, z, edge)
				}
				if !a.IsExtraction(game.Position{X: tx + 1, Y: ty}) {
					s.rect(x+z-1, y, 1, z, edge)
				}
				if !a.IsExtraction(game.Position{X: tx, Y: ty - 1}) {
					s.rect(x, y, z, 1, edge)
				}
				if !a.IsExtraction(game.Position{X: tx, Y: ty + 1}) {
					s.rect(x, y+z-1, z, 1, edge)
				}
				if a.IsExtraction(game.Position{X: tx - 1, Y: ty}) && a.IsExtraction(game.Position{X: tx + 1, Y: ty}) {
					s.label(x+z/2-1, (y+z/2)/2, "EX", 0xbaffdc, 0x104c44)
				}
			}
		}
	}
}

func (s scene) wall(p game.Position, x, y, z int) {
	h := hash(p.X, p.Y)
	top := Color(0x445970)
	if h%2 == 0 {
		top = 0x394e64
	}
	if p.X == 0 || p.Y == 0 || p.X == s.arena.Width-1 || p.Y == s.arena.Height-1 {
		top = 0x273949
	}
	s.rect(x, y, z, z, top)
	s.rect(x, y, 1, z, 0x263546)
	s.rect(x, y, z, 1, 0x71879b)
	s.rect(x, y+z-1, z, 1, 0x0b1725)
	if z < 4 {
		return
	}
	front := s.arena.IsPassable(game.Position{X: p.X, Y: p.Y + 1})
	if front {
		s.rect(x, y+z-3, z, 1, 0x889baf)
		s.rect(x, y+z-2, z, 1, 0x243547)
		if p.X%3 == 1 {
			col := Color(0x55dbff)
			if p.Y > 10 {
				col = 0xffb450
			}
			s.rect(x+1, y+z-2, z-2, 1, col)
		}
	}
	if z >= 6 {
		if h%3 == 0 {
			for i := 1; i < z-1; i += 2 {
				s.rect(x+i, y+1, 1, z-4, 0x192c3b)
			}
		} else {
			s.pixel(x+1, y+1, 0x8ba1ac)
			s.rect(x+2, y+1, z-3, 1, 0x344658)
		}
	}
	if p.Y == 0 && p.X%5 == 0 {
		for i := 0; i < z; i++ {
			col := Color(0x1c2632)
			if i%4 < 2 {
				col = 0xffb943
			}
			s.pixel(x+i, y+z-1, col)
		}
	}
}

// Light falls off quadratically and is quantized to limit terminal color changes.
func (s scene) light(x, y, r int, col Color, power int) {
	if r <= 0 {
		return
	}
	for j := max(0, y-r); j <= min(s.rows*2-1, y+r); j++ {
		for i := max(0, x-r); i <= min(s.width-1, x+r); i++ {
			d := (i-x)*(i-x) + (j-y)*(j-y)
			if d >= r*r {
				continue
			}
			k := power * (r*r - d) / (r * r)
			k = k * k / power / 8 * 8
			if k == 0 {
				continue
			}
			p := &s.cells[(j/2)*s.width+i]
			if p.ch != 0 {
				continue
			}
			if j%2 == 0 {
				p.upper = mix(p.upper, col, k)
			} else {
				p.lower = mix(p.lower, col, k)
			}
		}
	}
}

func (s scene) lamps() {
	z := s.cam.Scale
	for ty := max(0, s.cam.top/z-2); ty < min(s.arena.Height, (s.cam.top+s.rows*2)/z+2); ty++ {
		for tx := 1; tx < s.arena.Width; tx += 3 {
			p := game.Position{X: tx, Y: ty}
			if s.arena.TileAt(p) != game.TileWall || !s.arena.IsPassable(game.Position{X: tx, Y: ty + 1}) {
				continue
			}
			x, y := s.cam.origin(p)
			col := Color(0x51cfff)
			if ty > 10 {
				col = 0xffac4a
			}
			s.light(x+z/2, y+z-1, z*2, col, 72)
		}
	}
}

// Stencilled district identifiers stay attached to the Zero Dam architecture.
func (s scene) signage() {
	if s.cam.Scale < 4 || !s.arena.IsZeroDam() {
		return
	}
	for _, sign := range []struct {
		x, y  int
		label string
		ink   Color
	}{
		{3, 0, " A1 / ADMIN ", 0x9adaff}, {15, 0, " B2 / POWER ", 0x72f5eb}, {29, 0, " C3 / BARRACKS ", 0x81eebb},
		{17, 12, " VAULT ", 0xffc56a}, {27, 17, " EX  >> ", 0x67ffc6},
	} {
		x, y := s.cam.origin(game.Position{X: sign.x, Y: sign.y})
		s.label(x, y/2, sign.label, sign.ink, 0x0b1c2a)
	}
}
