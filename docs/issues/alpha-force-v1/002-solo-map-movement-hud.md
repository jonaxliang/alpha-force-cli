# 问题 002：让 Solo Mode 进入预设地图并支持移动和 HUD

## 要构建什么

实现第一个可玩的 Solo Mode 循环，但暂不包含完整战斗。选择 Solo Mode 后，应在预定义上帝视角地图上创建对局，生成本地 Player Character，接受移动和 Aim Direction 输入，并渲染包含地图和右侧状态面板的 Match HUD。

这个切片用于在加入战斗、AI 和网络之前验证核心 TUI 游戏界面。

## 验收标准

- [ ] Solo Mode 使用一张预定义地图创建对局。
- [ ] 地图渲染 Wall、Half Cover、本地 Player Character 和本地昵称。
- [ ] 本地 Player Character 不能穿过 Wall 或 Half Cover。
- [ ] Aim Direction 可以通过支持的键盘控制调整。
- [ ] 当 Bubble Tea 报告支持鼠标输入时，可以启用鼠标瞄准。
- [ ] 右侧状态面板显示本地生命值、弹药字段、Computer Opponent 数量字段和事件日志区域。

## 阻塞项

- 问题 001
