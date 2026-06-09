# TUI Visual Refresh Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a vivid multi-panel tactical dashboard for Solo and Online match screens, including a terminal-native black cat logo.

**Architecture:** Keep game simulation, AI, and networking unchanged. Add TUI-only helpers in `internal/tui` that compose existing map/status data into labeled Lip Gloss panels with semantic colors. Tests assert rendered strings so the behavior remains stable without snapshot brittleness.

**Tech Stack:** Go, Bubble Tea, Lip Gloss, existing `internal/tui` render helpers, Go unit tests.

---

## File Structure

- Modify `internal/tui/model.go`: app header logo/style and shared visual styles.
- Modify `internal/tui/solo.go`: Solo view composition, panel labels, combat/events/control sections.
- Modify `internal/tui/online.go`: Online view composition, panel labels, combat/events/control sections.
- Modify `internal/tui/model_test.go`: TUI rendered string tests for black cat logo and panel sections.
- Keep `internal/tui/tactical_map.go` focused on cell/map rendering; do not move combat or network logic into it.

## Task 1: Tests For Logo And Dashboard Sections

**Files:**
- Modify: `internal/tui/model_test.go`

- [ ] **Step 1: Add failing test for app header black cat logo**

Add this test near the existing menu/title view tests:

```go
func TestAppHeaderIncludesBlackCatLogo(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	view := model.View()
	for _, want := range []string{"黒猫", "ALPHA FORCE"} {
		if !strings.Contains(view, want) {
			t.Fatalf("app header should include %q:\n%s", want, view)
		}
	}
}
```

- [ ] **Step 2: Add failing Solo dashboard section test**

Add this test near Solo view tests:

```go
func TestSoloModeViewUsesTacticalDashboardSections(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	model.screen = screenSolo
	model.match = game.NewSoloMatch("Ace")

	view := model.View()
	for _, want := range []string{
		"MAP / 地图",
		"PLAYER / 本地状态",
		"COMBAT / 战斗反馈",
		"EVENTS / 事件日志",
		"CONTROLS / 操作",
		"WASD 移动",
	} {
		if !strings.Contains(view, want) {
			t.Fatalf("solo dashboard should include section %q:\n%s", want, view)
		}
	}
}
```

- [ ] **Step 3: Add failing Online dashboard section test**

Add this test near Online view tests:

```go
func TestOnlineModeViewUsesTacticalDashboardSections(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	model.screen = screenOnline
	model.onlineLocalID = "host"
	model.onlineSnapshot = &game.OnlineSnapshot{
		Map: game.PresetMap(),
		Players: []game.OnlinePlayerSnapshot{
			{ID: "host", Nickname: "HostPlay", Alive: true, Health: game.StartingHealth, AmmoCurrent: game.BasicRifleMagazineSize, AmmoMax: game.BasicRifleMagazineSize, IsHost: true},
		},
		Outcome: game.OutcomeActive,
	}

	view := model.View()
	for _, want := range []string{
		"MAP / 地图",
		"PLAYER / 本地状态",
		"COMBAT / 战斗反馈",
		"EVENTS / 事件日志",
		"CONTROLS / 操作",
		"WASD 移动",
	} {
		if !strings.Contains(view, want) {
			t.Fatalf("online dashboard should include section %q:\n%s", want, view)
		}
	}
}
```

- [ ] **Step 4: Run tests and verify red**

Run:

```sh
go test ./internal/tui
```

Expected: FAIL because `黒猫`, `MAP / 地图`, `PLAYER / 本地状态`, `COMBAT / 战斗反馈`, `EVENTS / 事件日志`, and `CONTROLS / 操作` are not all rendered yet.

## Task 2: Shared Header And Panel Styling

**Files:**
- Modify: `internal/tui/model.go`

- [ ] **Step 1: Add black cat logo constants and semantic panel styles**

Add near existing constants/styles:

```go
const appLogo = "黒猫 ◈"
```

Add styles beside existing `hud*` styles:

```go
	appHeaderStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#F8FAFC")).
			Background(lipgloss.Color("#111827")).
			Bold(true).
			Padding(0, 1)
	appLogoStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#020617")).
			Background(lipgloss.Color("#FACC15")).
			Bold(true).
			Padding(0, 1)
	dashboardMapTitleStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#38BDF8")).
				Bold(true)
	dashboardPlayerTitleStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("#22D3EE")).
					Bold(true)
	dashboardCombatTitleStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("#FB923C")).
					Bold(true)
	dashboardEventsTitleStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("#C084FC")).
					Bold(true)
	dashboardControlsTitleStyle = lipgloss.NewStyle().
						Foreground(lipgloss.Color("#86EFAC")).
						Bold(true)
```

- [ ] **Step 2: Render the shared logo in the root app chrome**

Replace the `ALPHA FORCE` header write in `Model.View()` with:

```go
b.WriteString(appLogoStyle.Render(appLogo))
b.WriteByte(' ')
b.WriteString(appHeaderStyle.Render("ALPHA FORCE"))
b.WriteByte('\n')
```

Keep the existing subtitle below it.

- [ ] **Step 3: Run header test**

Run:

```sh
go test ./internal/tui -run TestAppHeaderIncludesBlackCatLogo
```

Expected: PASS.

## Task 3: Solo Tactical Dashboard

**Files:**
- Modify: `internal/tui/solo.go`
- Modify: `internal/tui/model_test.go`

- [ ] **Step 1: Add Solo section labels and footer controls**

In `soloView()`, change the title from plain `Solo Mode` to a compact dashboard title:

```go
b.WriteString(dashboardMapTitleStyle.Render("MAP / 地图"))
b.WriteString("  ")
b.WriteString(hudMutedStyle.Render("Solo Mode"))
b.WriteString("\n")
```

After the map/status side-by-side rows, append:

```go
b.WriteByte('\n')
b.WriteString(strings.Join(m.renderSoloCombatPanel(), "\n"))
b.WriteByte('\n')
b.WriteString(dashboardControlsTitleStyle.Render("CONTROLS / 操作"))
b.WriteString("  ")
b.WriteString(hudGoodStyle.Render("WASD 移动  Q/E 瞄准  Space/F 开火  R 装弹  Esc 返回主菜单  Ctrl+C 退出"))
```

- [ ] **Step 2: Rename Solo status section title**

Change the first line in `renderStatusPanel()` from `战况 HUD` to:

```go
lines := []string{dashboardPlayerTitleStyle.Render("PLAYER / 本地状态")}
```

Keep existing HP, ammo, hit, death, outcome, legend, and event data.

- [ ] **Step 3: Add Solo combat/events panel helper**

Add below `renderStatusPanel()`:

```go
func (m Model) renderSoloCombatPanel() []string {
	events := m.match.Events()
	lines := []string{
		dashboardCombatTitleStyle.Render("COMBAT / 战斗反馈") + "  " + combatSummaryFromEvents(events, m.match.LocalPlayer().Health, m.match.LocalPlayer().Alive),
		dashboardEventsTitleStyle.Render("EVENTS / 事件日志"),
	}
	for i := 0; i < 3; i++ {
		line := ""
		if i < len(events) {
			line = styleEvent(events[i])
		}
		lines = append(lines, line)
	}
	return lines
}
```

Add shared helper in `solo.go` or `model.go`:

```go
func combatSummaryFromEvents(events []string, health int, alive bool) string {
	if !alive {
		return hudBadStyle.Render("× 你已被淘汰")
	}
	if len(events) == 0 {
		return hudMutedStyle.Render("等待交火")
	}
	latest := events[0]
	switch {
	case strings.Contains(latest, "eliminated"):
		return hudBadStyle.Render("K! 淘汰事件")
	case strings.Contains(latest, "hit"):
		return hudWarnStyle.Render("!! 命中 / 受击")
	case strings.Contains(latest, "blocked"):
		return hudWarnStyle.Render("## 掩体阻挡")
	case health < game.StartingHealth:
		return hudWarnStyle.Render("!! 本地受伤")
	default:
		return hudMutedStyle.Render("战斗中")
	}
}
```

- [ ] **Step 4: Run Solo dashboard test**

Run:

```sh
go test ./internal/tui -run 'TestSoloModeViewUsesTacticalDashboardSections|TestSoloModeFailureViewFitsMinimumHeightAndExplainsTotalDamage'
```

Expected: PASS, including the existing `100x32` minimum-height failure test.

## Task 4: Online Tactical Dashboard

**Files:**
- Modify: `internal/tui/online.go`

- [ ] **Step 1: Add Online section labels and footer controls**

In `onlineView()`, change the title from plain `Online Room Mode` to:

```go
b.WriteString(dashboardMapTitleStyle.Render("MAP / 地图"))
b.WriteString("  ")
b.WriteString(hudMutedStyle.Render("Online Room Mode"))
b.WriteString("\n")
```

After the map/status side-by-side rows, append:

```go
b.WriteByte('\n')
b.WriteString(strings.Join(m.renderOnlineCombatPanel(), "\n"))
b.WriteByte('\n')
b.WriteString(dashboardControlsTitleStyle.Render("CONTROLS / 操作"))
b.WriteString("  ")
b.WriteString(hudGoodStyle.Render("WASD 移动  Q/E 瞄准  Space/F 开火  R 装弹  Esc 离开房间  Ctrl+C 退出"))
```

- [ ] **Step 2: Rename Online status section title**

Change the first line in `renderOnlineStatusPanel()` from `战况 HUD` to:

```go
lines := []string{dashboardPlayerTitleStyle.Render("PLAYER / 本地状态")}
```

- [ ] **Step 3: Add Online combat/events panel helper**

Add below `renderOnlineStatusPanel()`:

```go
func (m Model) renderOnlineCombatPanel() []string {
	if m.onlineSnapshot == nil {
		return []string{dashboardCombatTitleStyle.Render("COMBAT / 战斗反馈")}
	}
	events := m.onlineSnapshot.Events
	health := game.StartingHealth
	alive := true
	if local := m.localOnlinePlayer(); local != nil {
		health = local.Health
		alive = local.Alive
	}
	lines := []string{
		dashboardCombatTitleStyle.Render("COMBAT / 战斗反馈") + "  " + combatSummaryFromEvents(events, health, alive),
		dashboardEventsTitleStyle.Render("EVENTS / 事件日志"),
	}
	for i := 0; i < 3; i++ {
		line := ""
		if i < len(events) {
			line = styleEvent(events[i])
		}
		lines = append(lines, line)
	}
	return lines
}
```

- [ ] **Step 4: Run Online dashboard test**

Run:

```sh
go test ./internal/tui -run 'TestOnlineModeViewUsesTacticalDashboardSections|TestOnlineViewFitsMinimumHeightWithFullRoomSnapshot'
```

Expected: PASS, including the existing `100x32` Online height test.

## Task 5: Final Verification

**Files:**
- Modify only files required by prior tasks.

- [ ] **Step 1: Format Go code**

Run:

```sh
gofmt -w ./cmd ./internal
```

Expected: no output.

- [ ] **Step 2: Run TUI tests**

Run:

```sh
go test ./internal/tui
```

Expected: PASS.

- [ ] **Step 3: Run full test suite**

Run:

```sh
go test ./...
```

Expected: PASS.

- [ ] **Step 4: Run race tests for behavior-sensitive packages**

Run:

```sh
go test -race ./internal/game ./internal/ai ./internal/lan ./internal/tui
```

Expected: PASS.

- [ ] **Step 5: Run vet**

Run:

```sh
go vet ./...
```

Expected: PASS.
