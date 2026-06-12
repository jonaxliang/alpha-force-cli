# Alpha Force CLI Agent Guide

## Project Overview

Alpha Force CLI is a Go and Bubble Tea terminal game. It includes offline `Solo Mode` and LAN `Online Room Mode`, with a semi-real-time fixed-tick top-down tactical shooter simulation.

The core simulation must stay independent from terminal rendering and networking. Bubble Tea should translate user input into game commands, and the LAN layer should transport inputs and authoritative snapshots.

## Repository Structure

- `cmd/alpha-force`: executable entry point.
- `internal/app`: application startup and top-level mode orchestration.
- `internal/config`: local settings and embedded default configuration.
- `internal/game`: maps, movement, combat, items, settlement, snapshots, and match rules.
- `internal/ai`: lightweight Computer Opponent behavior.
- `internal/lan`: LAN host/client protocol, lobby state, snapshot broadcast, and disconnect handling.
- `internal/tui`: Bubble Tea model, input handling, menu screens, HUD, and tactical map rendering.
- `docs/adr`: architecture decision records.
- `docs/assets/readme`: generated README screenshots.
- `docs/verification`: automated and manual verification checklists.
- `scripts`: packaging and README screenshot generation helpers.

## Common Commands

Run the game from source:

```sh
go run -buildvcs=false ./cmd/alpha-force
```

Build a local binary:

```sh
go build -buildvcs=false -o bin/alpha-force ./cmd/alpha-force
./bin/alpha-force
```

Refresh README screenshots:

```sh
go run -buildvcs=false ./scripts/render_readme_screenshots.go
```

Package release archives:

```sh
./scripts/package.sh all 0.1.0
```

When working from a normal Git checkout, `-buildvcs=false` is optional. Keep it in examples that may run from exported source trees or workspaces without Git metadata.

## Verification

After changing Go code, run at least:

```sh
gofmt -w ./cmd ./internal ./scripts
go test ./...
```

For changes touching simulation, AI, networking, or TUI behavior, also run:

```sh
go test -race ./internal/game ./internal/ai ./internal/lan ./internal/tui
go vet ./...
```

For documentation-only changes, tests are usually not required unless examples, commands, or generated assets were changed.

## Architecture Rules

- Keep `internal/game` free of Bubble Tea, terminal styling, and LAN transport dependencies.
- Preserve the host-authoritative model in `Online Room Mode`.
- Clients may send inputs only. The Host owns movement validation, combat resolution, AI, settlement, and snapshot broadcast.
- Clients must not predict authoritative positions; render the latest Host snapshot instead.
- Do not move game rules into `internal/tui` or `internal/lan`.
- Use explicit input commands and snapshots/events as the boundary between simulation, UI, and networking.
- Keep public package surface minimal; this is an application, not a library.

## Gameplay Constraints

- `Online Room Mode` supports at most 8 human Players.
- Computer Opponent count is at least 2, normally 2 per Player, and no more than 12.
- Basic Rifle parameters are fixed unless a gameplay change intentionally updates all related tests and docs:
  - 25 damage
  - 8 rounds
  - 0.4 second fire cooldown
  - 1.5 second reload time
- Minimum terminal size is `100x32`.
- Player and Computer Opponent markers must remain visually distinct.

## TUI and Copy Guidelines

- The app is bilingual. Add user-facing text through the existing i18n patterns instead of hard-coding one language in only one view.
- Preserve established mode terms such as `Solo Mode`, `Online Room Mode`, `Host`, `Lobby`, `Player`, and `Computer Opponent`.
- Error messages should be actionable. Mention the likely fix when relevant, such as checking the Host IP, port, LAN connectivity, terminal size, or connection state.
- Keep terminal UI dense and readable. Avoid decorative text that reduces map or HUD clarity.

## Networking Guidelines

- Treat the Host as authoritative even in local tests.
- Reject or ignore malformed network messages without crashing the Host.
- Keep reconnect and disconnect behavior consistent with the documented room rules.
- Avoid adding internet matchmaking, relay servers, NAT traversal, or public room discovery unless the project scope explicitly changes.

## Documentation Guidelines

- Keep README user-focused: features, screenshots, setup, controls, LAN flow, configuration, development, release packaging, and license.
- Use ADRs for architectural decisions that affect long-term maintenance.
- Keep verification docs focused on repeatable checks.
- Do not commit local planning notes, generated release archives, local binaries, or private workflow files.

## Git Hygiene

- Keep commits focused and use clear messages such as `feat: ...`, `fix: ...`, `docs: ...`, `test: ...`, or `chore: ...`.
- Do not rewrite public history unless removing sensitive information or correcting repository ownership metadata before wider use.
- Do not commit files under `bin/`, `release/`, `issues/`, or other ignored local-only directories.
