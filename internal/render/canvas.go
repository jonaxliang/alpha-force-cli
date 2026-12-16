// Package render draws terminal frames without owning input, simulation or time.
package render

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

type Color uint32

func mix(a, b Color, k int) Color {
	k = min(256, max(0, k))
	x, y := uint32(256-k), uint32(k)
	return Color((((uint32(a)&0xff00ff)*x+(uint32(b)&0xff00ff)*y)>>8)&0xff00ff | (((uint32(a)&0xff00)*x+(uint32(b)&0xff00)*y)>>8)&0xff00)
}

// A cell holds two vertical pixels or a single foreground glyph on a background.
type cell struct {
	upper, lower Color
	ch           rune
}
type Canvas struct {
	width, rows int
	cells       []cell
}

func NewCanvas(columns, rows int) *Canvas {
	return &Canvas{columns, rows, make([]cell, columns*rows)}
}
func (c *Canvas) at(x, row int) *cell {
	if x < 0 || row < 0 || x >= c.width || row >= c.rows {
		return nil
	}
	return &c.cells[row*c.width+x]
}
func (c *Canvas) pixel(x, y int, col Color) {
	if y < 0 {
		return
	}
	if p := c.at(x, y/2); p != nil {
		p.ch = 0
		if y%2 == 0 {
			p.upper = col
		} else {
			p.lower = col
		}
	}
}
func (c *Canvas) rect(x, y, w, h int, col Color) {
	for j := max(0, y); j < min(c.rows*2, y+h); j++ {
		for i := max(0, x); i < min(c.width, x+w); i++ {
			c.pixel(i, j, col)
		}
	}
}

// label accepts only fixed, single-column glyphs from the sprite atlas.
func (c *Canvas) label(x, row int, text string, fg, bg Color) {
	for _, r := range text {
		if p := c.at(x, row); p != nil {
			*p = cell{fg, bg, r}
		}
		x++
	}
}

var dots = [4][2]rune{{1, 8}, {2, 16}, {4, 32}, {64, 128}}

// dot addresses a 2x4 grid inside each terminal cell.
func (c *Canvas) dot(x, y int, col Color) {
	if x < 0 || y < 0 {
		return
	}
	p := c.at(x/2, y/4)
	if p == nil {
		return
	}
	if p.ch < 0x2800 || p.ch > 0x28ff {
		p.lower = mix(p.upper, p.lower, 128)
		p.ch = 0x2800
	}
	p.upper = col
	p.ch |= dots[y%4][x%2]
}

func sgr(out []byte, code string, color Color) []byte {
	out = append(out, code...)
	out = strconv.AppendUint(out, uint64(color>>16), 10)
	out = append(out, ';')
	out = strconv.AppendUint(out, uint64(color>>8&255), 10)
	out = append(out, ';')
	out = strconv.AppendUint(out, uint64(color&255), 10)
	return append(out, 'm')
}

// Lines emits runs of equal color. Bubble Tea owns the final terminal diff.
func (c *Canvas) Lines() []string {
	rows := make([]string, c.rows)
	buf := make([]byte, 0, c.width*20)
	for y := range rows {
		buf = buf[:0]
		fg, bg := Color(0xffffffff), Color(0xffffffff)
		for _, p := range c.cells[y*c.width : (y+1)*c.width] {
			if p.ch == 0 {
				p.ch = '▀'
				if p.upper == p.lower {
					p.ch = ' '
				}
			}
			if p.lower != bg {
				bg = p.lower
				buf = sgr(buf, "\x1b[48;2;", bg)
			}
			if p.ch != ' ' && p.upper != fg {
				fg = p.upper
				buf = sgr(buf, "\x1b[38;2;", fg)
			}
			buf = utf8.AppendRune(buf, p.ch)
		}
		rows[y] = string(append(buf, "\x1b[0m"...))
	}
	return rows
}

// Panel overlays pre-styled text at cell boundaries without slicing ANSI runs.
func (c *Canvas) Panel(x, row, w int, lines []string) []string {
	frame := c.Lines()
	if x < 0 || x+w > c.width {
		return frame
	}
	for i, line := range lines {
		if y := row + i; y >= 0 && y < c.rows {
			start := y * c.width
			left := Canvas{x, 1, c.cells[start : start+x]}
			right := Canvas{c.width - x - w, 1, c.cells[start+x+w : start+c.width]}
			frame[y] = strings.Join([]string{left.Lines()[0], line, right.Lines()[0]}, "")
		}
	}
	return frame
}
