# Issue 006: Synchronize networked match movement with host authority

## What to build

After the Host starts the Lobby match, create a host-authoritative Online Room Mode match where each connected Player controls one Player Character. Clients send input commands, the Host owns the fixed tick simulation, and clients render Host snapshots. This slice focuses on spawning, movement, Aim Direction, nicknames, and HUD state, not full networked combat.

## Acceptance criteria

- [ ] Starting the Lobby creates one Player Character per connected Player.
- [ ] Online Room Mode supports up to 8 human Players.
- [ ] Each client sends movement and Aim Direction input to the Host.
- [ ] The Host validates movement against Walls and Half Cover.
- [ ] The Host broadcasts state snapshots to clients.
- [ ] Clients render all Player nicknames above map positions, limited to 8 visible characters.
- [ ] Clients do not perform position prediction.

## Blocked by

- Issue 005
- Issue 002
