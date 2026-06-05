# Issue 002: Make Solo Mode enter the preset map with movement and HUD

## What to build

Implement the first playable Solo Mode loop without full combat. Selecting Solo Mode should create a match on the predefined top-down map, spawn the local Player Character, accept movement and Aim Direction input, and render the Match HUD with the map and right-side status panel.

This slice proves the core TUI game surface before combat, AI, and networking are added.

## Acceptance criteria

- [ ] Solo Mode creates a match using one predefined map.
- [ ] The map renders Walls, Half Cover, the local Player Character, and the local nickname.
- [ ] The local Player Character cannot move through Walls or Half Cover.
- [ ] Aim Direction can be adjusted with supported keyboard controls.
- [ ] Mouse aim can be enabled when Bubble Tea reports mouse input.
- [ ] The right-side status panel shows local health, an ammo field, a Computer Opponent count field, and event log space.

## Blocked by

- Issue 001
