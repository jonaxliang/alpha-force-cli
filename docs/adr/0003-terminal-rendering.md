# 0003. Separate the Pixel renderer from match orchestration

## Decision

Bubble Tea owns terminal lifecycle, input, scheduling and the final screen diff. Solo and Online both build a tactical map state in the TUI. Classic draws this state as a map and dashboard. Pixel converts it to a read-only world, filters actors hidden by smoke before composing either the scene or radar, and draws into a terminal cell buffer in `internal/render`.

One terminal cell can display two vertical colors with a half block, one text glyph, or a shared-color 2×4 Braille mask. Drawing order resolves conflicts. The camera projects confirmed tile positions into half-block coordinates. Its inverse maps clicks back to tiles. The TUI rejects clicks on the HUD and radar.

## Consequences

The renderer has no network access, timer or simulation loop. The TUI supplies elapsed effect ages and a weather frame index. LAN movement stays on the last Host snapshot. The renderer can be tested with fixed frames and no terminal. A narrow view crops distant tiles, so Pixel supplies a radar, zoom controls and a switch to Classic. Automatic selection uses the terminal color profile because font coverage cannot be reliably detected.
