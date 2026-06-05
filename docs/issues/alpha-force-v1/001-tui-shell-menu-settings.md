# Issue 001: Build the TUI shell, menu, and local settings

## What to build

Create the first runnable Alpha Force application shell. The app should start in a Bubble Tea TUI menu with entries for Solo Mode, Create Room, and Join Room. It should load and save Local Settings for nickname, default port, and mouse input preference using the operating system user configuration directory.

This slice does not need a playable match yet. It should establish the user entry flow and configuration foundation that later slices reuse.

## Acceptance criteria

- [ ] Running the binary opens an interactive TUI menu.
- [ ] The menu includes Solo Mode, Create Room, and Join Room entries.
- [ ] The user can enter or edit a nickname.
- [ ] The app saves and reloads nickname, default port, and mouse input preference from the OS user config directory.
- [ ] The default port is 7777 when no config exists.
- [ ] The TUI shows a clear message when the terminal is smaller than 100x32.

## Blocked by

None - can start immediately.
