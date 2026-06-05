# 问题 006：使用 Host 权威同步联网对局移动

## 要构建什么

Host 从 Lobby 开始对局后，创建一个 host-authoritative 的 Online Room Mode 对局，每个已连接 Player 控制一个 Player Character。客户端发送输入命令，Host 负责固定 tick 模拟，客户端渲染 Host 快照。这个切片聚焦生成、移动、Aim Direction、昵称和 HUD 状态，不包含完整网络战斗。

## 验收标准

- [ ] 从 Lobby 开始对局时，为每个已连接 Player 创建一个 Player Character。
- [ ] Online Room Mode 最多支持 8 名人类 Player。
- [ ] 每个客户端都会向 Host 发送移动和 Aim Direction 输入。
- [ ] Host 会根据 Wall 和 Half Cover 校验移动。
- [ ] Host 向客户端广播状态快照。
- [ ] 客户端在地图位置上方渲染所有 Player 昵称，限制为 8 个可见字符。
- [ ] 客户端不执行位置预测。

## 阻塞项

- 问题 005
- 问题 002
