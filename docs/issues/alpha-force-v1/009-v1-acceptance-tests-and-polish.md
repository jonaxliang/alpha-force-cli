# 问题 009：验证 v1 验收并打磨 TUI 反馈

## 要构建什么

完成 v1 验收。尽可能为模拟、AI 和网络协议行为添加聚焦的自动化测试，然后手动验证一局完整 Solo Mode 对局和一局完整双人 LAN Online Room Mode 对局。

这个切片还应补齐和打磨控制方式、连接状态、终端尺寸、昵称、机器人样式和最近事件相关的 TUI 反馈。

## 验收标准

- [ ] 核心模拟测试覆盖移动阻挡、Hitscan Shot 结算、装弹时序、生命值变化、淘汰和 Match Victory。
- [ ] AI 测试覆盖目标选择、掩体选择、靠近掩体时的装弹行为，以及重新定位兜底。
- [ ] 网络测试覆盖消息编码、Lobby 加入流程、开始流程、快照广播和断线处理。
- [ ] 手动验证完成一局 Solo Mode 对局。
- [ ] 手动验证完成一局双人 LAN Online Room Mode 对局。
- [ ] 已验证流程包含移动、瞄准、射击、装弹、Computer Opponent、生命值变化、淘汰、Match Victory、HUD 状态和事件日志。
- [ ] Player 和 Computer Opponent 的 UI 样式在终端中有清晰视觉区分。

## 阻塞项

- 问题 008
