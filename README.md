# Alpha Force CLI

Alpha Force is a Go + Bubble Tea terminal game: a top-down semi-real-time tactical shooter with Solo Mode and LAN Online Room Mode.

## Run

This workspace is not currently a Git checkout, so use `-buildvcs=false` with
`go run` and `go build`.

Run directly:

```sh
go run -buildvcs=false ./cmd/alpha-force
```

Build a binary:

```sh
go build -buildvcs=false -o bin/alpha-force ./cmd/alpha-force
./bin/alpha-force
```

## Package

Create release archives under `release/`:

```sh
./scripts/package.sh mac 0.1.0
./scripts/package.sh win 0.1.0
./scripts/package.sh all 0.1.0
```

macOS packages are `.tar.gz` files for `darwin/arm64` and `darwin/amd64` by
default. Windows packages are `.zip` files for `windows/amd64` by default. Use
`RELEASE_ARCHES=amd64` to limit architectures for a single run.

Use a terminal at least `100x32`; smaller terminals show a resize message.

### Solo Mode

1. Start the app with `go run -buildvcs=false ./cmd/alpha-force`.
2. Select `Solo Mode`.
3. Use `WASD` to move, `Q`/`E` to aim, `Space` or `F` to fire, and `R` to reload.
4. Eliminate all Computer Opponents to win.

### Two-Player LAN On One Machine

Open two terminals.

Terminal A:

```sh
go run -buildvcs=false ./cmd/alpha-force
```

Choose `Create Room` and note the port. The default port is `7777`.

Terminal B:

```sh
go run -buildvcs=false ./cmd/alpha-force
```

Choose `Join Room`, enter `127.0.0.1`, then enter the host port.

Back in Terminal A, press `Enter` or `S` in the Lobby to start the match.

### Two-Player LAN On Different Machines

Use the same flow as above, but in `Join Room` enter the Host machine's LAN IP
instead of `127.0.0.1`. Make sure the configured port is reachable on the LAN.

## Current TUI

- Main menu entries: Solo Mode, Create Room, Join Room, Local Settings, Quit.
- Solo Mode starts an offline match against Computer Opponents.
- Create Room and Join Room support host-authoritative localhost/LAN rooms.
- Local Settings can edit nickname, default port, and mouse input preference.
- Settings are saved to the OS user config directory under `AlphaForce/settings.json`.
- Project defaults are defined in `internal/config/defaults.yaml` and embedded into the binary at build time.
- The default port is `7777` when no settings file exists.
- Terminals smaller than `100x32` show a resize message.
- Players and Computer Opponents use distinct terminal symbols and HUD labels.

## Verify

```sh
gofmt -w ./cmd ./internal
go test ./...
```

See `docs/verification/alpha-force-v1.md` for the v1 automated acceptance checks and manual Solo/LAN verification checklist.
