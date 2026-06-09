# Alpha Force CLI TUI Visual Refresh Design

## Goal

Upgrade the Alpha Force CLI TUI from a simple map-plus-text panel into a vivid multi-panel tactical dashboard. The view should feel closer to polished terminal tools such as Bubble Tea/Lip Gloss apps and multi-panel TUIs, while staying readable at the existing `100x32` minimum terminal size.

## Direction

Use the approved B1 direction: a multi-panel dashboard with strong module separation and semantic colors, not a single neon color theme.

- `Map / 地图`: blue/cyan frame and dark checkerboard map, optimized for stable spatial reading.
- `Player / 本地状态`: cyan/teal status module with compact HP, ammo, aim, eliminations, and AI count.
- `Combat / 战斗反馈`: orange for hits, red for eliminations/death, yellow for blocked shots.
- `Events / 事件日志`: purple/magenta title and recent event feed, visually distinct from immediate combat feedback.
- `Controls / 操作`: green bottom strip for keybindings and next actions.

## Logo

Add a small terminal-native black cat mark to the app header. It should be plain text / rune based, such as `黒猫` plus a compact cat face token. It must not depend on bitmap images, custom fonts, or external assets. The logo should appear in the top app chrome and menu/title contexts without consuming enough space to reduce match readability.

## Layout

Solo and Online match screens should share the same visual shell:

1. Header: logo, app name, mode, outcome/connection summary.
2. Main row: tactical map panel on the left and player/status panel on the right.
3. Secondary row: combat feedback and recent events.
4. Footer: concise controls strip.

The layout should use Lip Gloss styles and string composition already used in `internal/tui`. It should avoid large new dependencies. The existing map renderer remains authoritative for cell content; the visual shell wraps and labels it.

## Effects

Use low-cost terminal effects only:

- Static semantic colors.
- Strong `K!`, `!!`, `##`, and eliminated `×` markers.
- Short-lived tracer rendering already provided by the simulation.
- High-priority alert copy for local hit, elimination, and match end.

Do not add high-frequency blinking, screen shake, random animation, or anything that makes map cells harder to read.

## Constraints

- Do not modify core simulation, AI, network protocol, Basic Rifle constants, or host-authoritative behavior.
- Preserve minimum terminal size `100x32`.
- Continue to distinguish Player and Computer Opponent tokens clearly.
- New user-facing labels should be Chinese first, with existing terms such as `Solo Mode`, `Online Room Mode`, `Host`, and `Lobby` preserved where useful.
- Avoid introducing image or font dependencies.

## Testing

TUI tests should assert visible behavior through rendered strings:

- Header includes the black cat logo and app name.
- Solo and Online match views include panel labels for map, player/status, combat, events, and controls.
- Existing hit, kill, blocked-shot, death, outcome, and minimum-height tests continue passing.
- Full verification remains `gofmt -w ./cmd ./internal`, `go test ./...`, `go test -race ./internal/game ./internal/ai ./internal/lan ./internal/tui`, and `go vet ./...`.
