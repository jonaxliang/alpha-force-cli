# Alpha Force Match Visual Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Upgrade Solo Mode and Online Room Mode match maps to a colorful tactical-board view with coordinates and clearer human/computer modeling.

**Architecture:** Keep simulation unchanged in `internal/game`. Add a focused reusable TUI renderer in `internal/tui/tactical_map.go`, then route Solo and Online map rendering through it. Tests assert visible behavior by checking rendered strings for coordinates, upgraded symbols, Chinese legend text, and preserved HUD data.

**Tech Stack:** Go, Bubble Tea, lipgloss, standard `go test`.

---

### Task 1: Add Failing View Expectations

**Files:**
- Modify: `internal/tui/model_test.go`

- [ ] **Step 1: Write failing tests**

Update existing Solo and Online view assertions so they require tactical-board details:

```go
for _, want := range []string{
	"Solo Mode", "A", "1", "█", "▰", "@", "Ace",
	"生命值", "弹药", "淘汰数", "对局结果", "Computer Opponents",
	"事件日志", "图例", "@ 本地 Player", "C Computer Opponent",
	"█ Wall", "▰ Half Cover", "× 射击轨迹",
} {
	if !strings.Contains(view, want) {
		t.Fatalf("solo mode view missing %q:\n%s", want, view)
	}
}
```

Update Online assertions with:

```go
for _, want := range []string{
	"Online Room Mode", "A", "1", "█", "▰", "@", "P", "C", "×",
	"HostPlay", "LongNick", "CPU-1", "Connection: Connected",
	"生命值: 75/100", "弹药: 6/8", "Reloading", "淘汰数",
	"事件日志", "HostPlay hit CPU-1 for 25.",
	"图例", "@ Host Player", "P 其他 Player", "C Computer Opponent",
	"█ Wall", "▰ Half Cover", "× 射击轨迹", "* LongNick", "CPU CPU-1",
} {
	if !strings.Contains(view, want) {
		t.Fatalf("online view missing %q:\n%s", want, view)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```sh
go test ./internal/tui
```

Expected: `TestSoloModeViewIncludesMapHUDAndNickname` and `TestOnlineMatchViewRendersSnapshotNicknamesAndDoesNotPredictMovement` fail because the current renderer lacks `█`, `▰`, `×`, coordinate headers, and Chinese HUD labels.

### Task 2: Implement Shared Tactical Map Renderer

**Files:**
- Create: `internal/tui/tactical_map.go`
- Modify: `internal/tui/solo.go`
- Modify: `internal/tui/online.go`

- [ ] **Step 1: Create renderer types and styles**

Create `internal/tui/tactical_map.go` with:

```go
package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"alpha-force-cli/internal/game"
)

type tacticalUnit struct {
	Position game.Position
	Name     string
	Symbol   rune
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
```

- [ ] **Step 2: Implement rendering helpers**

Add helpers that build a checkerboard with coordinates and styled cells:

```go
func renderTacticalMap(arena game.Map, tracers []game.Tracer, units []tacticalUnit) []string
func tacticalCellStyle(position game.Position) lipgloss.Style
func tacticalTileSymbol(tile game.Tile) rune
func tacticalColumnLabel(index int) string
func placeTacticalRune(cells [][]tacticalCell, position game.Position, symbol rune, style lipgloss.Style)
func placeTacticalName(cells [][]tacticalCell, position game.Position, name string, style lipgloss.Style)
```

The symbols are `█` for wall, `▰` for half cover, `×` for tracer, `@`/`P`/`C` for units, and `x` for eliminated units.

- [ ] **Step 3: Route Solo and Online maps through it**

Replace `renderMap` internals with a unit list containing local player and computer opponents, then call `renderTacticalMap`.

Replace `renderOnlineMap` internals with a unit list containing all snapshot players and computers, preserving Host as `@`, other players as `P`, and computers as `C`.

- [ ] **Step 4: Run focused test**

Run:

```sh
go test ./internal/tui
```

Expected: TUI tests pass or reveal only wording adjustments needed in Task 3.

### Task 3: Polish HUD Legend and Verify

**Files:**
- Modify: `internal/tui/solo.go`
- Modify: `internal/tui/online.go`
- Modify: `.gitignore`

- [ ] **Step 1: Update user-facing HUD labels**

Change Solo status lines to Chinese labels for health, ammo, eliminations, outcome, legend, event log, and controls while preserving English mode names and terms such as `Computer Opponents`.

Change Online local status labels to `生命值`, `弹药`, and `淘汰数`, and update legend to `@ Host Player`, `P 其他 Player`, `C Computer Opponent`, `█ Wall`, `▰ Half Cover`, `× 射击轨迹`, `x 已淘汰`.

- [ ] **Step 2: Ignore visual companion artifacts**

Append this line to `.gitignore`:

```gitignore
.superpowers/
```

- [ ] **Step 3: Format and verify**

Run:

```sh
gofmt -w ./cmd ./internal
go test ./...
```

Expected: all packages pass.
