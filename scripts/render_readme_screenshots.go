//go:build ignore

package main

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"

	"github.com/jonaxliang/alpha-force-cli/internal/config"
	"github.com/jonaxliang/alpha-force-cli/internal/i18n"
	"github.com/jonaxliang/alpha-force-cli/internal/tui"
)

const (
	cellWidth  = 9
	lineHeight = 18
	fontSize   = 14
	paddingX   = 18
	paddingY   = 18
	bgColor    = "#020617"
	defaultFG  = "#E5E7EB"
)

type cell struct {
	text string
	fg   string
	bg   string
	bold bool
}

type styleState struct {
	fg   string
	bg   string
	bold bool
}

func main() {

	outDir := filepath.Join("docs", "assets", "readme")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fatal(err)
	}

	renderScreenshots(outDir, i18n.LanguageEnglish, "main-menu.svg", "solo-mode.svg")
	renderScreenshots(outDir, i18n.LanguageChinese, "main-menu-zh.svg", "solo-mode-zh.svg")
}

func renderScreenshots(outDir string, language i18n.Language, mainMenuFile string, soloModeFile string) {
	settings := config.DefaultSettings()
	settings.Nickname = "Ace"
	settings.SetupComplete = true
	settings.Language = language
	model := tui.NewModel(settings, nil)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 160, Height: 40})
	model = updated.(tui.Model)

	writeSVG(filepath.Join(outDir, mainMenuFile), model.View().Content)

	updated, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model = updated.(tui.Model)
	writeSVG(filepath.Join(outDir, soloModeFile), model.View().Content)
	settings.Graphics = config.Pixel
	pixel := tui.NewModel(settings, nil)
	sized, _ := pixel.Update(tea.WindowSizeMsg{Width: 160, Height: 40})
	started, _ := sized.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	writeSVG(filepath.Join(outDir, strings.Replace(soloModeFile, "solo-mode", "pixel", 1)), started.View().Content)
}

func writeSVG(path string, terminalOutput string) {
	lines := parseANSI(terminalOutput)
	heightRows := len(lines)
	if heightRows == 0 {
		heightRows = 1
	}
	widthCols := maxLineWidth(lines)
	width := paddingX*2 + widthCols*cellWidth
	height := paddingY*2 + heightRows*lineHeight

	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="Alpha Force CLI screenshot">`, width, height, width, height))
	b.WriteByte('\n')
	b.WriteString(fmt.Sprintf(`<rect width="100%%" height="100%%" fill="%s"/>`, bgColor))
	b.WriteByte('\n')
	b.WriteString(fmt.Sprintf(`<style>text{font-family:"SFMono-Regular","Cascadia Mono","Menlo","Consolas",monospace;font-size:%dpx;dominant-baseline:text-before-edge;white-space:pre}</style>`, fontSize))
	b.WriteByte('\n')

	for y, line := range lines {
		x := 0
		for _, c := range line {
			if c.bg != "" {
				b.WriteString(fmt.Sprintf(`<rect x="%d" y="%d" width="%d" height="%d" fill="%s"/>`,
					paddingX+x*cellWidth, paddingY+y*lineHeight, runewidth.StringWidth(c.text)*cellWidth, lineHeight, c.bg))
				b.WriteByte('\n')
			}
			weight := "400"
			if c.bold {
				weight = "700"
			}
			fg := c.fg
			if fg == "" {
				fg = defaultFG
			}
			if c.text == "▀" {
				b.WriteString(fmt.Sprintf(`<rect x="%d" y="%d" width="%d" height="%d" fill="%s"/>`, paddingX+x*cellWidth, paddingY+y*lineHeight, cellWidth, lineHeight/2, fg))
				b.WriteByte('\n')
			} else if c.text != " " {
				b.WriteString(fmt.Sprintf(`<text x="%d" y="%d" fill="%s" font-weight="%s">%s</text>`,
					paddingX+x*cellWidth, paddingY+y*lineHeight+2, fg, weight, html.EscapeString(c.text)))
				b.WriteByte('\n')
			}
			x += runewidth.StringWidth(c.text)
		}
	}
	b.WriteString("</svg>\n")

	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		fatal(err)
	}
}

func maxLineWidth(lines [][]cell) int {
	maxWidth := 1
	for _, line := range lines {
		width := 0
		for _, c := range line {
			width += runewidth.StringWidth(c.text)
		}
		if width > maxWidth {
			maxWidth = width
		}
	}
	return maxWidth
}

func parseANSI(input string) [][]cell {
	input = strings.ReplaceAll(input, "\r\n", "\n")
	input = strings.ReplaceAll(input, "\r", "\n")
	var lines [][]cell
	currentLine := make([]cell, 0)
	style := styleState{fg: defaultFG}

	for i := 0; i < len(input); {
		if input[i] == '\x1b' && i+1 < len(input) && input[i+1] == '[' {
			end := i + 2
			for end < len(input) && input[end] != 'm' {
				end++
			}
			if end < len(input) {
				style = applySGR(style, input[i+2:end])
				i = end + 1
				continue
			}
		}

		r, size := rune(input[i]), 1
		if r >= 0x80 {
			r, size = firstRune(input[i:])
		}
		i += size
		if r == '\n' {
			lines = append(lines, trimRightCells(currentLine))
			currentLine = make([]cell, 0)
			continue
		}
		currentLine = append(currentLine, cell{text: string(r), fg: style.fg, bg: style.bg, bold: style.bold})
	}
	if len(currentLine) > 0 {
		lines = append(lines, trimRightCells(currentLine))
	}
	return lines
}

func firstRune(s string) (rune, int) {
	for _, r := range s {
		return r, len(string(r))
	}
	return rune(s[0]), 1
}

func applySGR(style styleState, seq string) styleState {
	if seq == "" {
		return styleState{fg: defaultFG}
	}
	parts := strings.Split(seq, ";")
	for i := 0; i < len(parts); i++ {
		n := atoiDefault(parts[i], 0)
		switch n {
		case 0:
			style = styleState{fg: defaultFG}
		case 1:
			style.bold = true
		case 22:
			style.bold = false
		case 39:
			style.fg = defaultFG
		case 49:
			style.bg = ""
		case 30, 31, 32, 33, 34, 35, 36, 37:
			style.fg = ansi16Color(n)
		case 40, 41, 42, 43, 44, 45, 46, 47:
			style.bg = ansi16Color(n - 10)
		case 90, 91, 92, 93, 94, 95, 96, 97:
			style.fg = brightANSIColor(n)
		case 100, 101, 102, 103, 104, 105, 106, 107:
			style.bg = brightANSIColor(n - 10)
		case 38, 48:
			if i+4 < len(parts) && parts[i+1] == "2" {
				color := rgb(parts[i+2], parts[i+3], parts[i+4])
				if n == 38 {
					style.fg = color
				} else {
					style.bg = color
				}
				i += 4
			}
		}
	}
	return style
}

func trimRightCells(cells []cell) []cell {
	end := len(cells)
	for end > 0 && ansi.Strip(cells[end-1].text) == " " && cells[end-1].bg == "" {
		end--
	}
	return cells[:end]
}

func rgb(r, g, b string) string {
	return fmt.Sprintf("#%02X%02X%02X", clamp(atoiDefault(r, 0)), clamp(atoiDefault(g, 0)), clamp(atoiDefault(b, 0)))
}

func clamp(n int) int {
	if n < 0 {
		return 0
	}
	if n > 255 {
		return 255
	}
	return n
}

func atoiDefault(s string, fallback int) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return fallback
	}
	return n
}

func ansi16Color(code int) string {
	switch code {
	case 30:
		return "#111827"
	case 31:
		return "#DC2626"
	case 32:
		return "#16A34A"
	case 33:
		return "#D97706"
	case 34:
		return "#2563EB"
	case 35:
		return "#9333EA"
	case 36:
		return "#0891B2"
	case 37:
		return "#E5E7EB"
	default:
		return defaultFG
	}
}

func brightANSIColor(code int) string {
	switch code {
	case 90:
		return "#6B7280"
	case 91:
		return "#F87171"
	case 92:
		return "#4ADE80"
	case 93:
		return "#FACC15"
	case 94:
		return "#60A5FA"
	case 95:
		return "#C084FC"
	case 96:
		return "#22D3EE"
	case 97:
		return "#F8FAFC"
	default:
		return defaultFG
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
