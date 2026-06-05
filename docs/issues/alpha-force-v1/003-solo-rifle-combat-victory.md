# Issue 003: Add Basic Rifle combat and Solo Mode victory

## What to build

Turn Solo Mode into a complete combat loop using the Basic Rifle. Add Hitscan Shot resolution, ammunition, reload timing, firing cooldown, health changes, elimination, short-lived shot tracers, basic Computer Opponents, and Solo Mode Match Victory.

This slice should produce the first complete Solo Mode match, even if Computer Opponents still use simple movement before Cover AI is implemented.

## Acceptance criteria

- [ ] Player Characters and Computer Opponents start with 100 health.
- [ ] The Basic Rifle deals 25 damage, has 8 rounds, a 0.4-second firing cooldown, and a 1.5-second reload time.
- [ ] Fire Input resolves a Hitscan Shot against the first combatant, Wall, or Half Cover.
- [ ] Shot tracers are visible briefly in the TUI.
- [ ] Health, ammunition, reload state, eliminations, and recent events update in the HUD.
- [ ] Solo Mode ends in victory when all Computer Opponents are eliminated.
- [ ] Solo Mode ends in failure when the local Player Character is eliminated.

## Blocked by

- Issue 002
