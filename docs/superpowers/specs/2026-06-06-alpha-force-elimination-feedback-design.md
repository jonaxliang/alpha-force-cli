# Alpha Force Elimination Feedback Design

## Goal

Enhance the moment when a target is eliminated so it feels distinct from a normal hit, without changing combat math, weapon timing, AI behavior, victory rules, or the host-authoritative network model.

## Scope

- Add explicit elimination feedback to shot results and short-lived shot tracers.
- Show stronger Chinese kill text in the local fire status line.
- Render the elimination impact cell with a distinct short-lived map marker, separate from normal hit feedback and the existing defeated-unit marker.
- Keep Basic Rifle unchanged: 25 damage, 8 rounds, 0.4 second cooldown, 1.5 second reload.

## Design

The simulation should mark a shot as eliminating only when that shot reduces a live target to zero health. Existing hit, miss, wall, and half-cover behavior stays unchanged. This signal should be included in the authoritative snapshot tracer data so Solo Mode and Online Room Mode can render the same kill impact.

The TUI tactical map should render elimination impact as `K!` at the shot impact position while the tracer is visible. Normal combatant hits continue to use `!!`, blocked shots continue to use `##`, and already eliminated units continue to use `×`. This makes the kill moment louder without confusing it with persistent corpse state.

The Solo local fire status should use stronger Chinese copy for an eliminating shot, for example `目标击杀！+1` or equivalent concise wording. Non-lethal hits keep the existing damage message.

## Testing

- Add a game test proving a lethal shot sets the elimination flag on `ShotResult` and tracer data.
- Add an online game test proving snapshot tracers carry the elimination flag.
- Add a TUI render test proving an elimination tracer renders `K!`.
- Run `gofmt -w ./cmd ./internal` and `go test ./...`.
