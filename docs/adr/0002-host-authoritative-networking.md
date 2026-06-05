# ADR 0002：使用 Host-authoritative 网络模型

## 状态

已采纳

## 背景

Online Room Mode 允许 Host Player 创建 LAN 房间，同时参与对局。最多 8 名 Player 可以通过输入 Host 服务器 IP 加入。对局使用固定模拟 tick、Hitscan Shot、Computer Opponent，以及 Free-For-All PvPvE 规则。

## 决策

使用 host-authoritative 模型。客户端将玩家输入发送给 Host。Host 负责模拟 tick、移动校验、AI 行为、射击结算、生命值变化、淘汰和 Match Victory。Host 向客户端广播世界状态快照。

## 影响

这可以让各个客户端上的游戏规则保持一致，也让 AI 和战斗结算更容易推理。相比 client-authoritative 命中检测，它也能降低作弊空间。

客户端可能会感受到少量输入延迟，但 LAN 直连能让它在第一版中保持可接受。
