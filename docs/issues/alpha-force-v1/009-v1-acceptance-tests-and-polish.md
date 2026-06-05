# Issue 009: Verify v1 acceptance and polish TUI feedback

## What to build

Finish the v1 acceptance pass. Add focused automated tests for simulation, AI, and network protocol behavior where practical, then manually verify one complete Solo Mode match and one complete two-player LAN Online Room Mode match.

This slice should also polish missing TUI feedback for controls, connection state, terminal size, nicknames, robot styling, and recent events.

## Acceptance criteria

- [ ] Core simulation tests cover movement blocking, Hitscan Shot resolution, reload timing, health changes, elimination, and Match Victory.
- [ ] AI tests cover target selection, cover selection, reload behavior near cover, and reposition fallback.
- [ ] Networking tests cover message encoding, Lobby join flow, start flow, snapshot broadcast, and disconnect handling.
- [ ] Manual verification completes one Solo Mode match.
- [ ] Manual verification completes one two-player LAN Online Room Mode match.
- [ ] The verified flow includes movement, aiming, shooting, reloading, Computer Opponents, health changes, elimination, Match Victory, HUD state, and event log.
- [ ] Player and Computer Opponent UI styles are visually distinct in the terminal.

## Blocked by

- Issue 008
