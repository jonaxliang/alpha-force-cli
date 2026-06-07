# Alpha Force Laser Impact Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add visible impact feedback to Basic Rifle tracers in Solo and Online modes.

**Architecture:** Keep simulation authoritative and unchanged in combat math. Extend `game.Tracer` with impact metadata, populate it from existing shot traces, and let the shared TUI tactical map renderer choose the final cell symbol from that metadata.

**Tech Stack:** Go, Bubble Tea, Lip Gloss, standard `go test`.

---

### Task 1: Tracer Impact Metadata

**Files:**
- Modify: `internal/game/combat.go`
- Modify: `internal/game/online.go`
- Test: `internal/game/match_test.go`

- [ ] Write failing tests for Solo and Online tracer impact fields.
- [ ] Run `go test ./internal/game -run 'TestShotTracer|TestOnlineShotTracer'`.
- [ ] Add `Impact game.ShotImpact` and `ImpactPosition game.Position` to `game.Tracer`.
- [ ] Populate both fields from `shotTrace` in Solo and Online fire paths.
- [ ] Preserve clone behavior for tracer cells and remaining lifetime.

### Task 2: Tactical Map Impact Rendering

**Files:**
- Modify: `internal/tui/tactical_map.go`
- Modify: `internal/tui/solo.go`
- Modify: `internal/tui/online.go`
- Test: `internal/tui/model_test.go`

- [ ] Write a failing TUI test that expects `!!` for combatant impact and `##` for wall/cover impact.
- [ ] Run `go test ./internal/tui -run TestTacticalMapRendersTracerImpactFeedback`.
- [ ] Add dedicated impact styles and render the tracer end cell after the path.
- [ ] Update Solo and Online legends to mention `!! 命中` and `## 阻挡`.
- [ ] Convert local fire result status strings to actionable Chinese feedback.

### Task 3: Verification

**Files:**
- Format: `cmd`, `internal`
- Test: all packages

- [ ] Run `gofmt -w ./cmd ./internal`.
- [ ] Run `go test ./...`.
- [ ] If simulation, TUI, or networking tests fail, fix the regression without changing Basic Rifle constants.
