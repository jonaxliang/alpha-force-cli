# 问题 001：用图案化单位符号强化敌我识别

## 要构建什么

将地图上的单位标识从文字字母升级为更像棋子/图标的终端图案符号，让本地 Player、其他 Player 和 Computer Opponent 在远距离扫视时更容易区分。

## 验收标准

- [ ] Solo Mode 地图使用实心方向棋子（如 `▲`/`▶`/`▼`/`◀`）表示本地 Player，使用空心方向棋子（如 `▵`/`▹`/`▿`/`◃`）表示 Computer Opponent。
- [ ] Online Room Mode 地图使用实心方向棋子表示 Host Player，使用 `●` 表示其他 Player，使用空心方向棋子表示 Computer Opponent。
- [ ] 单位不在地图网格内渲染昵称；昵称只保留在 HUD、Players 和 Computers 列表中。
- [ ] 图例同步展示新符号，Players/Computers 列表仍保留昵称、生命值和状态。
- [ ] 不修改核心模拟、地图尺寸、网络协议或 Basic Rifle 参数。

## 阻塞项

- 无。
