package render

import "github.com/jonaxliang/alpha-force-cli/internal/game"

// Camera uses square world tiles in half-block pixels. Its vertical offset
// stays cell-aligned so text labels and mouse hit testing agree.
type Camera struct {
	Columns, Rows, Scale int
	left, top            int
}

func NewCamera(columns, rows, scale int, arena game.Map, focus game.Position) Camera {
	scale = max(2, scale/2*2)
	offset := func(view, world, center int) int {
		if view >= world {
			return (world - view) / 2
		}
		return min(world-view, max(0, center-view/2))
	}
	return Camera{columns, rows, scale, offset(columns, arena.Width*scale, focus.X*scale+scale/2), offset(rows, arena.Height*scale/2, focus.Y*scale/2+scale/4) * 2}
}

func (c Camera) origin(p game.Position) (int, int) { return p.X*c.Scale - c.left, p.Y*c.Scale - c.top }
func (c Camera) center(p game.Position) (int, int) {
	x, y := c.origin(p)
	return x + c.Scale/2, y + c.Scale/2
}
func (c Camera) World(x, row int, arena game.Map) (int, int, bool) {
	px, py := x+c.left, row*2+c.top
	if x < 0 || row < 0 || x >= c.Columns || row >= c.Rows || px < 0 || py < 0 || px >= arena.Width*c.Scale || py >= arena.Height*c.Scale {
		return 0, 0, false
	}
	return px / c.Scale, py / c.Scale, true
}

// Project returns the terminal column and row at the center of a tile.
func (c Camera) Project(pos game.Position) (int, int) { x, y := c.center(pos); return x, y / 2 }
