# Alpha Force v1 Design

## Summary

Alpha Force v1 is a Go + Bubble Tea terminal game: a top-down semi-real-time tactical shooter with Solo Mode and LAN Online Room Mode. The game starts from an interactive TUI menu and targets macOS/Linux first.

Solo Mode lets one local player fight Computer Opponents. Online Room Mode lets a Host Player create a LAN room, wait in a Lobby, and manually start a match after other Players join by IP. Online matches support up to 8 human Players. Each Player controls one Player Character.

The first-version acceptance target is one complete Solo Mode match and one complete two-player LAN Online Room Mode match.

## Core Rules

Matches advance on fixed simulation ticks and never pause. The game is Free-For-All PvPvE: every Player is hostile to every other Player, and Computer Opponents are hostile to all Players.

In Online Room Mode, the last surviving Player wins. If all Players are eliminated by Computer Opponents, the Computer Opponents win. In Solo Mode, the Player wins by eliminating all Computer Opponents and loses if eliminated.

Eliminated combatants cannot act again in the current match.

## Controls

Movement is keyboard-driven. Mouse input controls Aim Direction when the terminal supports it. `Q` and `E` provide keyboard aim adjustment. Fire Input is keyboard-first, with mouse left click as an optional enhancement.

The exact key bindings should be displayed in the TUI, but the first-version behavior is:

- Move with `WASD`.
- Aim with mouse direction when available.
- Fine-adjust Aim Direction with `Q` and `E`.
- Fire with `Space` or `F`, with optional left-click fire.
- Reload with `R`.

## Combat

Player Characters and Computer Opponents start with 100 health.

The first-version weapon is the Basic Rifle:

- 25 damage per shot
- 8-round magazine
- 0.4-second firing cooldown
- 1.5-second reload time

Shots use Hitscan Shot resolution. On Fire Input, the simulation traces along the current Aim Direction and hits the first combatant, Wall, or Half Cover. The UI may show a short-lived tracer for feedback.

## Map

The first version uses one predefined top-down map with fixed spawn points, Walls, and Half Cover.

Walls block movement, bullets, and line of sight. Half Cover blocks bullets but does not block line of sight, and combatants cannot move through it.

The full map is visible to all Players. Walls still block bullets and AI line of sight.

## Computer Opponents

A match creates Computer Opponents based on human Player count:

- At least 2
- Normally 2 per Player
- No more than 12

Computer Opponents use lightweight Cover AI. They seek nearby Half Cover, fire when they have a clear shot, reload while protected when possible, and reposition when they cannot shoot effectively. They do not need advanced flanking, coordinated tactics, or prediction in v1.

## UI

The Match HUD shows the map and a right-side status panel.

The map shows combatants, nicknames, Walls, Half Cover, and shot tracers. Player and Computer Opponent nicknames are shown above their map positions and are limited to 8 visible characters. Computer Opponents use a distinct UI style from Players.

The right-side status panel shows:

- Local Player health
- Ammunition and reload state
- Surviving Players
- Computer Opponent count
- Connection status
- The 5 most recent match events

The first version requires at least 100x32 terminal cells. Smaller terminals show a resize message instead of attempting to render the game.

## Menu And Settings

The game starts from an interactive TUI menu with three entries:

- Solo Mode
- Create Room
- Join Room

Local Settings store nickname, default port, and mouse input preference in the operating system user configuration directory. The default port is 7777.

## Networking

Online Room Mode targets LAN direct connection. Public matchmaking, relay servers, NAT traversal, and internet room discovery are out of scope for v1.

Networking is host-authoritative. Clients send input to the Host. The Host owns simulation ticks, movement validation, AI behavior, shot resolution, health changes, elimination, and Match Victory. The Host broadcasts world state snapshots to clients.

Clients do not perform position prediction in v1. They render Host snapshots and may immediately update local-only UI feedback such as aim direction. Game state, health, position, and hit results come from the Host.

If a non-Host Player disconnects during a match, their character remains in place for 5 seconds and is eliminated if they do not reconnect. If the Host disconnects, the room ends.

## Architecture

The implementation should keep core simulation independent from Bubble Tea rendering and networking. Recommended packages:

- `cmd/alpha-force`: executable entrypoint.
- `internal/app`: top-level mode orchestration.
- `internal/config`: Local Settings load/save.
- `internal/game`: deterministic match state, tick loop, map, combat, victory rules.
- `internal/ai`: Cover AI decisions.
- `internal/tui`: Bubble Tea models, views, input translation, HUD rendering.
- `internal/net`: LAN host/client protocol and connection lifecycle.

The simulation should accept explicit input commands and emit state snapshots/events. TUI and networking should translate user input or wire messages into those simulation inputs rather than embedding game rules.

## Data Flow

Solo Mode:

1. User selects Solo Mode from the menu.
2. The app creates a local match with one Player Character and Computer Opponents.
3. Bubble Tea input is translated into simulation commands.
4. The fixed tick loop advances movement, AI, combat, reloads, elimination, and victory.
5. The TUI renders snapshots and recent events.

Online Room Mode:

1. Host Player selects Create Room and enters the Lobby.
2. Joining Players select Join Room and enter the Host IP.
3. The Host accepts clients and broadcasts Lobby state.
4. The Host Player manually starts the match.
5. Clients send input commands to the Host.
6. The Host advances the fixed tick simulation and broadcasts snapshots.
7. Clients render snapshots and connection state.

## Error Handling

The TUI should show actionable messages for invalid IP input, failed connection, port bind failure, host disconnect, unsupported terminal size, and nickname truncation.

Unexpected network messages should be ignored or rejected without crashing the Host. A client that stops responding during a match follows the disconnect rule.

## Testing And Verification

Core simulation should have unit tests for movement blocking, Hitscan Shot resolution, reload timing, health changes, elimination, Match Victory, and Computer Opponent count.

AI tests should cover target selection, basic cover selection, reload behavior near cover, and fallback repositioning.

Networking tests should cover host/client message encoding, Lobby join flow, start flow, snapshot broadcast, and disconnect handling.

Manual acceptance requires:

- Completing a Solo Mode match.
- Completing a two-player LAN Online Room Mode match.
- Verifying movement, aiming, shooting, reloading, Computer Opponents, health changes, elimination, Match Victory, HUD state, and event log.

## Out Of Scope

The first version does not include public matchmaking, relay servers, NAT traversal, multiple maps, random maps, multiple weapon classes, advanced squad tactics, fog of war, respawning, revives, match history, leaderboard, complex reconnect recovery, or host migration.
