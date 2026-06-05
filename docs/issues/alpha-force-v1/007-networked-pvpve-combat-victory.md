# 问题 007：添加 Host-authoritative 在线 PvPvE 战斗和胜利

## 要构建什么

将 Online Room Mode 从同步移动扩展为完整的 host-authoritative Free-For-All PvPvE 对局。为联网对局添加 Basic Rifle 战斗、Computer Opponent、轻量 Cover AI、生命值、淘汰、事件日志和 Match Victory。

这个切片应完成核心双人 LAN 验收路径。

## 验收标准

- [ ] Online Room Mode 根据 Player 数量创建 Computer Opponent：至少 2 个，通常每名 Player 2 个，最多 12 个。
- [ ] Host 结算所有 Hitscan Shot、装弹、生命值变化、淘汰、AI 行为和 Match Victory。
- [ ] Player 与所有其他 Player 敌对。
- [ ] Computer Opponent 与所有 Player 敌对。
- [ ] 最后存活的 Player 获胜。
- [ ] 如果所有 Player 都被 Computer Opponent 淘汰，则 Computer Opponent 获胜。
- [ ] 所有客户端都从 Host 快照渲染一致的生命值、弹药、淘汰、射击轨迹和最近事件日志。

## 阻塞项

- 问题 004
- 问题 006
