# Issue 007: Add host-authoritative PvPvE combat and victory online

## What to build

Extend Online Room Mode from synchronized movement to a complete host-authoritative Free-For-All PvPvE match. Add Basic Rifle combat, Computer Opponents, lightweight Cover AI, health, elimination, event logs, and Match Victory to the networked match.

This slice should complete the core two-player LAN acceptance path.

## Acceptance criteria

- [ ] Online Room Mode creates Computer Opponents based on Player count: at least 2, normally 2 per Player, maximum 12.
- [ ] The Host resolves all Hitscan Shots, reloads, health changes, eliminations, AI behavior, and Match Victory.
- [ ] Players are hostile to every other Player.
- [ ] Computer Opponents are hostile to all Players.
- [ ] The last surviving Player wins.
- [ ] If all Players are eliminated by Computer Opponents, the Computer Opponents win.
- [ ] All clients render consistent health, ammo, eliminations, shot tracers, and recent event logs from Host snapshots.

## Blocked by

- Issue 004
- Issue 006
