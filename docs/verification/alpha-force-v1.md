# Alpha Force v1 验证

## 自动化验收

使用以下命令运行可落地的自动化验收覆盖：

```sh
go test ./internal/game ./internal/ai ./internal/net ./internal/tui
```

自动化检查包括：

- 核心模拟：移动阻挡、Hitscan Shot 结算、装弹时序、生命值变化、淘汰、Match Victory，以及脚本化 Solo Mode 完成流程。
- AI：目标选择、有效掩体选择、靠近掩体时装弹，以及重新定位兜底。
- 网络：消息编码、Lobby 加入流程、开始流程、快照广播、断线处理，以及脚本化双人 localhost LAN 完成流程。
- TUI：最小终端尺寸提示、HUD 状态、事件日志、在线快照、控制方式，以及清晰区分的 Player/Computer Opponent 标识。

脚本化 Solo 验收测试是 `TestAcceptanceSoloFlowCoversMovementCombatReloadEliminationAndVictory`。

脚本化 LAN 验收测试是 `TestAcceptanceTwoPlayerLANFlowCompletesMatchWithCombatReloadAndVictory`。

## 手动 Solo Mode 检查清单

本轮手动状态：尚未在交互式终端中完成。

手动验证步骤：

1. 运行 `go run -buildvcs=false ./cmd/alpha-force`。
2. 使用至少 `100x32` 的终端。
3. 选择 `Solo Mode`。
4. 使用 `WASD` 移动。
5. 使用 `Q`/`E` 瞄准；如果已启用鼠标瞄准，也可以使用鼠标。
6. 使用 `Space` 或 `F` 开火。
7. 使用 `R` 装弹。
8. 确认 HUD 显示生命值、弹药/装弹状态、瞄准方向、Computer Opponent 数量、连接状态和最近事件。
9. 淘汰所有 Computer Opponent，并确认显示 Match Victory。
10. 确认地图/图例在视觉上区分 Player（`@`）和 Computer Opponent（`C`）。

## 手动双人 LAN 检查清单

本轮手动状态：尚未在两个交互式终端中完成。

在单机或 LAN 上手动验证：

1. 终端 A：运行 `go run -buildvcs=false ./cmd/alpha-force`，选择 `Create Room`，并记下端口。
2. 终端 B：运行 `go run -buildvcs=false ./cmd/alpha-force`，选择 `Join Room`；同机测试输入 `127.0.0.1`，双机测试输入 Host 的 LAN IP，然后输入房间端口。
3. 终端 A：在 Lobby 中使用 `Enter` 或 `S` 开始房间。
4. 在两个终端中确认 Host 快照可以渲染，并且连接状态可见。
5. 至少从一个客户端执行移动、瞄准、射击和装弹。
6. 确认存在 Computer Opponent，并且它们与 Player 有清晰区分。
7. 确认生命值变化、淘汰、Match Victory、HUD 状态和事件日志可见。
8. 可选断线检查：在对局中关闭终端 B，确认断线 Player 会短暂停留，然后在宽限期后被淘汰。
