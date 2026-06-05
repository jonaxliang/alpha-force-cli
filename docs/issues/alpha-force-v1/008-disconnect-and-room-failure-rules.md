# Issue 008: Implement disconnect and room failure rules

## What to build

Handle Online Room Mode connection failures during Lobby and match play. Non-Host Player disconnects during a match should leave the character in place for 5 seconds, then eliminate that character if the player has not recovered. Host disconnects should end the room for clients.

## Acceptance criteria

- [ ] Lobby clients see a clear message if the Host disconnects before the match starts.
- [ ] Match clients see a clear message if the Host disconnects during the match.
- [ ] A non-Host Player disconnect during a match leaves their character in place for 5 seconds.
- [ ] If the non-Host Player does not recover within 5 seconds, the Host eliminates their character.
- [ ] Disconnect-driven elimination appears in the event log.
- [ ] Room shutdown does not crash the TUI.

## Blocked by

- Issue 007
