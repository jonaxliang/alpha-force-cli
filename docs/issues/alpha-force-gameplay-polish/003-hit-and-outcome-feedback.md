# 问题 003：强化受击体感和对局结束提醒

## 要构建什么

当本地 Player 被击中或对局结束时，当前 HUD 反馈不够醒目。需要在 Solo 和 Online 视图中加入明确中文提示，让玩家能立刻意识到“我被打了”或“对局已经结束”。

## 验收标准

- [ ] Solo Mode 本地 Player 受到伤害后，视图显示明显的中文受击提醒。
- [ ] Online Room Mode 本地 Player 在 Host snapshot 中血量下降或事件显示被击中后，视图显示明显的中文受击提醒。
- [ ] Solo Mode 胜利/失败时显示醒目的中文结束提示。
- [ ] Online Room Mode 结束时显示醒目的中文结束提示，并保留 Winner 信息。
- [ ] 不修改核心模拟、AI 决策、网络协议或 Basic Rifle 参数。

## 阻塞项

- 无。
