# 问题 002：降低 Computer Opponent 移动压迫感

## 要构建什么

Computer Opponent 现在每个模拟 tick 都可能移动，而玩家只能按键输入，体感上敌人推进过快。为 Computer Opponent 移动增加节奏限制，让它们仍能开火、装弹和寻找掩体，但不会每 100ms 连续贴脸。

## 验收标准

- [ ] Solo Mode 中 Computer Opponent 不会在连续 100ms tick 内每 tick 移动。
- [ ] Online Room Mode 中 Computer Opponent 使用同样的移动节奏。
- [ ] Computer Opponent 达到移动间隔后仍能正常向掩体或新位置移动。
- [ ] Basic Rifle 的伤害、弹匣、冷却和装弹时间保持不变。
- [ ] Host-authoritative 规则保持不变，客户端仍只发送输入并渲染 Host snapshot。

## 阻塞项

- 无。
