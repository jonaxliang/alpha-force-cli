# Issue 005: Build LAN host, join, and Lobby flow

## What to build

Implement Online Room Mode up to the Lobby. A Host Player should be able to create a room, listen on the configured port, and see a Lobby. A joining Player should enter the Host IP and port, connect over LAN, and appear in the Lobby with their nickname. The Host Player manually starts the match.

This slice proves LAN discovery-by-IP and room readiness before networked combat exists.

## Acceptance criteria

- [ ] Create Room binds to the configured port and shows the Lobby.
- [ ] Join Room accepts Host IP and port input in the TUI.
- [ ] A joining Player can connect to a Host on the LAN.
- [ ] The Lobby shows connected Player nicknames, including the Host Player.
- [ ] Only the Host Player can start the match.
- [ ] Port bind failure and failed connection are shown as actionable TUI messages.

## Blocked by

- Issue 001
