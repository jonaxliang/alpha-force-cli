# Alpha Force v1 设计

## 摘要

Alpha Force v1 是一款 Go + Bubble Tea 终端游戏：支持 Solo Mode 和 LAN Online Room Mode 的上帝视角半实时战术射击游戏。游戏从交互式 TUI 菜单启动，优先面向 macOS/Linux。

Solo Mode 让一名本地玩家对抗 Computer Opponent。Online Room Mode 允许 Host Player 创建 LAN 房间，在 Lobby 中等待，并在其他 Player 通过 IP 加入后手动开始对局。在线对局最多支持 8 名人类 Player。每名 Player 控制一个 Player Character。

第一版的验收目标是一局完整 Solo Mode 对局，以及一局完整双人 LAN Online Room Mode 对局。

## 核心规则

对局以固定模拟 tick 推进，且不会暂停。游戏采用 Free-For-All PvPvE：每名 Player 都与其他所有 Player 敌对，Computer Opponent 与所有 Player 敌对。

在 Online Room Mode 中，最后存活的 Player 获胜。如果所有 Player 都被 Computer Opponent 淘汰，则 Computer Opponent 获胜。在 Solo Mode 中，Player 淘汰所有 Computer Opponent 即获胜；如果自己被淘汰则失败。

被淘汰的战斗单位不能在当前对局中再次行动。

## 控制

移动由键盘驱动。当终端支持鼠标输入时，鼠标用于控制 Aim Direction。`Q` 和 `E` 提供键盘瞄准调整。Fire Input 优先使用键盘，鼠标左键作为可选增强。

具体按键绑定应显示在 TUI 中，第一版行为如下：

- 使用 `WASD` 移动。
- 可用时使用鼠标方向瞄准。
- 使用 `Q` 和 `E` 微调 Aim Direction。
- 使用 `Space` 或 `F` 开火，可选支持鼠标左键开火。
- 使用 `R` 装弹。

## 战斗

Player Character 和 Computer Opponent 初始生命值为 100。

第一版武器是 Basic Rifle：

- 每发造成 25 点伤害
- 8 发弹匣
- 0.4 秒开火冷却
- 1.5 秒装弹时间

射击使用 Hitscan Shot 结算。收到 Fire Input 时，模拟会沿当前 Aim Direction 追踪，并命中第一个战斗单位、Wall 或 Half Cover。UI 可以显示短时射击轨迹作为反馈。

## 地图

第一版使用一张预定义上帝视角地图，包含固定生成点、Wall 和 Half Cover。

Wall 会阻挡移动、子弹和视线。Half Cover 会阻挡子弹，但不阻挡视线；战斗单位也不能穿过 Half Cover。

所有 Player 都可见完整地图。Wall 仍然会阻挡子弹和 AI 视线。

## Computer Opponent

对局根据人类 Player 数量创建 Computer Opponent：

- 至少 2 个
- 通常每名 Player 2 个
- 不超过 12 个

Computer Opponent 使用轻量 Cover AI。它们会寻找附近的 Half Cover，在有清晰射线时开火，尽可能在受保护时装弹，并在无法有效射击时重新定位。v1 不要求高级绕侧、协同战术或预测。

## UI

Match HUD 显示地图和右侧状态面板。

地图显示战斗单位、昵称、Wall、Half Cover 和射击轨迹。Player 和 Computer Opponent 的昵称显示在地图位置上方，并限制为 8 个可见字符。Computer Opponent 使用与 Player 不同的 UI 样式。

右侧状态面板显示：

- 本地 Player 生命值
- 弹药和装弹状态
- 存活 Player
- Computer Opponent 数量
- 连接状态
- 最近 5 条对局事件

第一版要求终端至少为 100x32 字符格。更小的终端应显示调整尺寸提示，而不是尝试渲染游戏。

## 菜单和设置

游戏从交互式 TUI 菜单启动，包含三个入口：

- Solo Mode
- Create Room
- Join Room

Local Settings 将昵称、默认端口和鼠标输入偏好存储在操作系统用户配置目录中。默认端口为 7777。

## 网络

Online Room Mode 面向 LAN 直连。公开匹配、中继服务器、NAT 穿透和互联网房间发现不属于 v1 范围。

网络模型为 host-authoritative。客户端向 Host 发送输入。Host 负责模拟 tick、移动校验、AI 行为、射击结算、生命值变化、淘汰和 Match Victory。Host 向客户端广播世界状态快照。

客户端在 v1 中不执行位置预测。它们渲染 Host 快照，并可以立即更新仅本地可见的 UI 反馈，例如瞄准方向。游戏状态、生命值、位置和命中结果都来自 Host。

如果非 Host Player 在对局中断线，其角色会在原地保留 5 秒；如果没有重连，则被淘汰。如果 Host 断线，房间结束。

## 架构

实现应保持核心模拟独立于 Bubble Tea 渲染和网络层。推荐包划分：

- `cmd/alpha-force`：可执行入口。
- `internal/app`：顶层模式编排。
- `internal/config`：Local Settings 加载/保存。
- `internal/game`：确定性对局状态、tick 循环、地图、战斗、胜利规则。
- `internal/ai`：Cover AI 决策。
- `internal/tui`：Bubble Tea 模型、视图、输入翻译、HUD 渲染。
- `internal/lan`：LAN Host/客户端协议和连接生命周期。

模拟应接受显式输入命令，并输出状态快照/事件。TUI 和网络层应将用户输入或线路消息翻译为这些模拟输入，而不是内嵌游戏规则。

## 数据流

Solo Mode:

1. 用户从菜单选择 Solo Mode。
2. 应用创建一局本地对局，包含一个 Player Character 和若干 Computer Opponent。
3. Bubble Tea 输入被翻译为模拟命令。
4. 固定 tick 循环推进移动、AI、战斗、装弹、淘汰和胜利。
5. TUI 渲染快照和最近事件。

Online Room Mode:

1. Host Player 选择 Create Room 并进入 Lobby。
2. 加入的 Player 选择 Join Room 并输入 Host IP。
3. Host 接受客户端并广播 Lobby 状态。
4. Host Player 手动开始对局。
5. 客户端向 Host 发送输入命令。
6. Host 推进固定 tick 模拟并广播快照。
7. 客户端渲染快照和连接状态。

## 错误处理

TUI 应为无效 IP 输入、连接失败、端口绑定失败、Host 断线、不支持的终端尺寸和昵称截断显示可操作提示。

异常网络消息应被忽略或拒绝，且不能导致 Host 崩溃。对局中停止响应的客户端按断线规则处理。

## 测试和验证

核心模拟应包含移动阻挡、Hitscan Shot 结算、装弹时序、生命值变化、淘汰、Match Victory 和 Computer Opponent 数量的单元测试。

AI 测试应覆盖目标选择、基础掩体选择、靠近掩体时的装弹行为，以及兜底重新定位。

网络测试应覆盖 Host/客户端消息编码、Lobby 加入流程、开始流程、快照广播和断线处理。

手动验收要求：

- 完成一局 Solo Mode 对局。
- 完成一局双人 LAN Online Room Mode 对局。
- 验证移动、瞄准、射击、装弹、Computer Opponent、生命值变化、淘汰、Match Victory、HUD 状态和事件日志。

## 范围外

第一版不包含公开匹配、中继服务器、NAT 穿透、多地图、随机地图、多武器类型、高级小队战术、战争迷雾、重生、复活、对局历史、排行榜、复杂重连恢复或 Host 迁移。
