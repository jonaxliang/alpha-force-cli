# 问题 004：为 Computer Opponent 实现轻量 Cover AI

## 要构建什么

将 Computer Opponent 从简单行为升级为轻量 Cover AI。Computer Opponent 应寻找附近有用的 Half Cover，在拥有清晰射线时开火，在可能受保护时装弹，并在无法有效射击时重新定位。

这个切片应保留问题 003 中完整的 Solo Mode 对局，同时让 Computer Opponent 在战术上更可信。

## 验收标准

- [ ] Computer Opponent 会选择敌对 Player Character 作为目标。
- [ ] Computer Opponent 优先选择能阻挡当前目标射击的附近 Half Cover。
- [ ] 当当前位置拥有清晰 Hitscan Shot 时，Computer Opponent 会开火。
- [ ] 弹药耗尽时 Computer Opponent 会装弹，并优先在 Half Cover 保护下装弹。
- [ ] 当无法有效射击时，Computer Opponent 会重新定位。
- [ ] AI 行为保持有界，不要求高级绕侧、协同战术或预测。

## 阻塞项

- 问题 003
