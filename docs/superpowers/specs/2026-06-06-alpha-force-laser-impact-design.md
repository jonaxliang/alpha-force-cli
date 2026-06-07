# Alpha Force Laser Impact Design

## Goal

增强 Basic Rifle 发射激光的打击感，同时保持现有 hitscan 规则、伤害、冷却、装弹时间和 Host-authoritative 网络模型不变。

## Design

- `game.Tracer` 从单纯路径扩展为路径加冲击信息：`Impact` 表示命中类型，`ImpactPosition` 表示末端冲击格。
- Solo 和 Online 的开火流程在 trace 计算后记录同一份冲击信息，Online snapshot 继续由 Host 广播，客户端只渲染 Host snapshot。
- TUI 共用 `renderTacticalMap`：先画激光路径，再按冲击类型覆盖末端符号。
- 命中 combatant 使用 `!!`，击中 wall/half cover 使用 `##`，未命中保留 `××`，已淘汰单位继续用 `×`。
- HUD 图例和本地开火状态使用中文文案，说明命中/阻挡/轨迹含义。

## Tests

- `internal/game` 测试 Solo 和 Online tracer 都包含冲击类型与冲击点。
- `internal/tui` 测试地图能同时渲染命中爆点与阻挡火花。
- 跑 `gofmt -w ./cmd ./internal` 和 `go test ./...`。
