package render

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/jonaxliang/alpha-force-cli/internal/game"
)

func TestCanvasPixelsDotsAndClip(t *testing.T) {
	c := NewCanvas(3, 1)
	c.pixel(0, 0, 0xff0000)
	c.pixel(0, 1, 0x0000ff)
	for i := 2; i < 4; i++ {
		for j := range 4 {
			c.dot(i, j, 0xffffff)
		}
	}
	c.pixel(-1, 0, 0)
	c.pixel(3, 0, 0)
	c.dot(1, -1, 0)
	line := c.Lines()[0]
	if ansi.Strip(line) != "▀⣿ " || !strings.Contains(line, "38;2;255;0;0") || !strings.Contains(line, "48;2;0;0;255") {
		t.Fatalf("unexpected canvas %q", line)
	}
	if got := ansi.Strip(c.Panel(1, 0, 1, []string{"X"})[0]); got != "▀X " {
		t.Fatalf("panel %q", got)
	}
}
func TestCameraRoundTrip(t *testing.T) {
	a := game.NewSoloMatch("Test").Map()
	for _, scale := range []int{2, 4, 6, 8, 10} {
		for _, p := range []game.Position{{X: 1, Y: 1}, {X: 20, Y: 8}, {X: 38, Y: 16}} {
			c := NewCamera(103, 27, scale, a, p)
			x, y := c.Project(p)
			tx, ty, ok := c.World(x, y, a)
			if !ok || tx != p.X || ty != p.Y {
				t.Fatalf("%+v %v at %d,%d returned %d,%d", c, p, x, y, tx, ty)
			}
			if _, _, ok = c.World(1, -1, a); ok {
				t.Fatal("click above viewport accepted")
			}
			if scale == 2 {
				if _, _, ok = c.World(0, 0, a); ok {
					t.Fatal("click on water accepted")
				}
			}
		}
	}
}
func TestSceneComposition(t *testing.T) {
	arena := game.NewSoloMatch("Test").Map()
	p := arena.LocalSpawn
	w := World{Arena: arena, Actors: []Actor{{Pos: p, Local: true, Alive: true, Marker: '◀', Aim: game.DirectionWest}}, Rain: true, Hurt: true, Blasts: []game.BlastEffect{{Center: p, Remaining: game.BlastLifetime}}}
	for _, scale := range []int{2, 4, 6, 8, 10} {
		cam := NewCamera(105, 27, scale, arena, p)
		frame := func() string { return strings.Join(Draw(cam, w).Lines(), "\n") }
		first := frame()
		if first != frame() || !strings.Contains(first, "◀") {
			t.Fatal("unstable scene or hidden local player")
		}
		w.Frame++
		if first == frame() {
			t.Fatal("no weather animation")
		}
	}
}
