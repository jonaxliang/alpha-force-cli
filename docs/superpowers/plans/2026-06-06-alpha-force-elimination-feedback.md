# Alpha Force Elimination Feedback Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make target elimination feel stronger through explicit kill text and a short-lived `K!` map impact marker.

**Architecture:** Keep combat rules inside `internal/game` unchanged. Extend authoritative shot tracer metadata with an elimination flag and render that flag in the shared TUI tactical map.

**Tech Stack:** Go, Bubble Tea, lipgloss, existing `internal/game` and `internal/tui` packages.

---

### Task 1: Carry Elimination Into Tracers

**Files:**
- Modify: `internal/game/combat.go`
- Modify: `internal/game/online.go`
- Test: `internal/game/match_test.go`

- [ ] Add expectations to `TestShotTracerIncludesImpactFeedback` and `TestOnlineShotTracerIncludesImpactFeedback` that lethal shots produce `Tracer.Eliminated == true`.
- [ ] Run `go test ./internal/game -run 'TestShotTracerIncludesImpactFeedback|TestOnlineShotTracerIncludesImpactFeedback'` and confirm it fails because `Tracer.Eliminated` is missing.
- [ ] Add `Eliminated bool` to `game.Tracer` and internal `shotTrace`.
- [ ] Move Solo and Online tracer append until after damage is applied, set `trace.Eliminated = result.Eliminated`, then add the tracer.
- [ ] Preserve existing non-hit tracer behavior for wall, half cover, and miss shots.
- [ ] Run the focused game tests again and confirm they pass.

### Task 2: Render Kill Impact

**Files:**
- Modify: `internal/tui/tactical_map.go`
- Modify: `internal/tui/solo.go`
- Test: `internal/tui/model_test.go`

- [ ] Extend `TestTacticalMapRendersTracerImpactFeedback` with an elimination tracer and assert the rendered map contains `K!`.
- [ ] Run `go test ./internal/tui -run TestTacticalMapRendersTracerImpactFeedback` and confirm it fails.
- [ ] Update `placeTacticalImpact` to render `K!` for combatant tracers with `Eliminated == true`; keep `!!` for non-lethal hits and `##` for blocked shots.
- [ ] Update `fireStatus` lethal copy to a stronger Chinese kill message.
- [ ] Run the focused TUI test and confirm it passes.

### Task 3: Verify

**Files:**
- Format: `cmd`, `internal`
- Test: all packages

- [ ] Run `gofmt -w ./cmd ./internal`.
- [ ] Run `go test ./...`.
- [ ] If the full test suite fails, inspect the failing package and fix only regressions caused by this change.
