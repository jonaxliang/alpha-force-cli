# Alpha Force v1 Verification

## Automated Acceptance

Run the practical automated acceptance coverage with:

```sh
go test ./internal/game ./internal/ai ./internal/net ./internal/tui
```

The automated checks include:

- Core simulation: movement blocking, Hitscan Shot resolution, reload timing, health changes, elimination, Match Victory, and a scripted Solo Mode completion flow.
- AI: target selection, useful cover selection, reload near cover, and reposition fallback.
- Networking: message encoding, Lobby join flow, start flow, snapshot broadcast, disconnect handling, and a scripted two-player localhost LAN completion flow.
- TUI: minimum terminal warning, HUD state, event log, online snapshots, controls, and distinct Player/Computer Opponent labels.

The scripted Solo acceptance test is `TestAcceptanceSoloFlowCoversMovementCombatReloadEliminationAndVictory`.

The scripted LAN acceptance test is `TestAcceptanceTwoPlayerLANFlowCompletesMatchWithCombatReloadAndVictory`.

## Manual Solo Mode Checklist

Manual status for this pass: not completed in an interactive terminal.

To verify manually:

1. Run `go run -buildvcs=false ./cmd/alpha-force`.
2. Use a terminal at least `100x32`.
3. Select `Solo Mode`.
4. Move with `WASD`.
5. Aim with `Q`/`E` or mouse aim if enabled.
6. Fire with `Space` or `F`.
7. Reload with `R`.
8. Confirm the HUD shows health, ammo/reload state, aim, Computer Opponent count, connection state, and recent events.
9. Eliminate all Computer Opponents and confirm Match Victory is shown.
10. Confirm the map/legend visually separates the Player (`@`) from Computer Opponents (`C`).

## Manual Two-Player LAN Checklist

Manual status for this pass: not completed in two interactive terminals.

To verify manually on one machine or LAN:

1. Terminal A: run `go run -buildvcs=false ./cmd/alpha-force`, choose `Create Room`, and note the port.
2. Terminal B: run `go run -buildvcs=false ./cmd/alpha-force`, choose `Join Room`, enter `127.0.0.1` for same-machine testing or the host LAN IP for two machines, then enter the room port.
3. Terminal A: start the room from the Lobby with `Enter` or `S`.
4. In both terminals, verify host snapshots render and connection state is shown.
5. Move, aim, shoot, and reload from at least one client.
6. Confirm Computer Opponents are present and distinct from Players.
7. Confirm health changes, elimination, Match Victory, HUD state, and the event log are visible.
8. Optional disconnect check: close Terminal B during the match and confirm the disconnected Player remains briefly, then is eliminated after the grace period.
