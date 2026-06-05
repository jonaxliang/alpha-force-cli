# 问题 003：添加 Basic Rifle 战斗和 Solo Mode 胜利

## 要构建什么

使用 Basic Rifle 将 Solo Mode 变成完整战斗循环。添加 Hitscan Shot 结算、弹药、装弹时序、开火冷却、生命值变化、淘汰、短时显示的射击轨迹、基础 Computer Opponent，以及 Solo Mode Match Victory。

这个切片应产出第一个完整 Solo Mode 对局，即使在实现 Cover AI 前 Computer Opponent 仍然只使用简单移动。

## 验收标准

- [ ] Player Character 和 Computer Opponent 初始生命值为 100。
- [ ] Basic Rifle 造成 25 点伤害，弹匣 8 发，开火冷却 0.4 秒，装弹时间 1.5 秒。
- [ ] Fire Input 会沿第一个命中的战斗单位、Wall 或 Half Cover 结算 Hitscan Shot。
- [ ] 射击轨迹会在 TUI 中短暂可见。
- [ ] HUD 会更新生命值、弹药、装弹状态、淘汰和最近事件。
- [ ] 当所有 Computer Opponent 被淘汰时，Solo Mode 以胜利结束。
- [ ] 当本地 Player Character 被淘汰时，Solo Mode 以失败结束。

## 阻塞项

- 问题 002
