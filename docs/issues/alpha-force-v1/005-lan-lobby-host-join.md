# 问题 005：构建 LAN Host、加入和 Lobby 流程

## 要构建什么

实现 Online Room Mode 到 Lobby 阶段。Host Player 应能够创建房间、监听配置端口，并看到 Lobby。加入的 Player 应输入 Host IP 和端口，通过 LAN 连接，并以自己的昵称出现在 Lobby 中。Host Player 手动开始对局。

这个切片用于在网络战斗存在之前验证基于 IP 的 LAN 发现和房间就绪流程。

## 验收标准

- [ ] Create Room 绑定到配置端口并显示 Lobby。
- [ ] Join Room 在 TUI 中接受 Host IP 和端口输入。
- [ ] 加入的 Player 可以连接到 LAN 上的 Host。
- [ ] Lobby 显示已连接的 Player 昵称，包括 Host Player。
- [ ] 只有 Host Player 可以开始对局。
- [ ] 端口绑定失败和连接失败会显示为可操作的 TUI 消息。

## 阻塞项

- 问题 001
