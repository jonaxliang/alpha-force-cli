# Alpha Force 对局视觉建模优化设计

## 背景

当前对局视图使用单字符 ASCII 网格：墙体 `#`、半掩体 `+`、本地 Player `@`、其他 Player `P`、Computer Opponent `C`、射击轨迹 `*`。这些符号满足基本验收，但视觉层次较弱，玩家很难快速确认“哪里有人、哪里是敌人、哪里是掩体”。

用户确认采用“彩色战术棋盘”方向：接近参考图的俯视棋盘，对局中应有更丰富色彩，并能明确分辨人类 Player 与 Computer Opponent。

## 目标

- 对 Solo Mode 和 Online Room Mode 的对局地图做统一视觉升级。
- 保留核心模拟、Host-authoritative 网络规则和快照渲染规则不变。
- 在终端中清晰区分：
  - 本地/Host Player
  - 其他 human Player
  - Computer Opponent
  - 已淘汰单位
  - Wall、Half Cover、Floor、Shot tracer
- 增加行列坐标，让玩家更容易定位地图格。
- 保持最小终端尺寸 `100x32` 可用。
- 新增面向用户的文案优先使用中文；已有模式名可保留英文术语。

## 非目标

- 不修改地图尺寸、出生点、移动、射击、AI、胜负或 Basic Rifle 参数。
- 不做客户端位置预测；Online Room Mode 仍只渲染 Host snapshot。
- 不引入图片、外部字体或非终端渲染后端。
- 不强依赖 emoji 宽度作为唯一识别方式；符号和颜色都要提供区分。

## 设计

### 地图表现

新增一个专门的 TUI 战术地图渲染层，供 Solo 和 Online 复用。渲染输出仍是字符串行，但每个格子经过 lipgloss 上色。

地图包含：

- 顶部列坐标：`A B C ...`
- 左侧行坐标：`1 2 3 ...`
- 深浅交替地板，形成棋盘感。
- Wall 使用深绿色或蓝绿色背景，并用实心块符号表现。
- Half Cover 使用亮绿色背景或块状符号表现。
- Shot tracer 使用橙色/红色高亮 `×` 或 `*`。
- Human Player 使用高亮蓝/黄色符号。
- Computer Opponent 使用玫红/红色符号。
- Eliminated 单位使用红色 `x`。

为兼容终端宽度，单格保持紧凑宽度，不使用多字符宽格。行列坐标会增加少量宽度，但预设地图仍能与右侧 HUD 同屏显示。

### 单位标识

推荐符号：

- 本地 Solo Player / Online Host Player：`@`
- Online 其他 Player：`P`
- Computer Opponent：`C`
- 已淘汰：`x`
- Shot tracer：`×`，如兼容性有问题可退回 `*`
- Wall：`█`
- Half Cover：`▰`

颜色与图例共同保证识别，不依赖单一符号。

### HUD 和图例

右侧状态面板保持现有信息结构，但将图例文案调整为中文，并体现彩色棋盘含义：

- `@ 本地/Host Player`
- `P 其他 Player`
- `C Computer Opponent`
- `█ Wall`
- `▰ Half Cover`
- `× 射击轨迹`
- `x 已淘汰`

Online 的 Players/Computers 列表继续展示昵称、状态、坐标和生命值，确保快照内容可审计。

### 代码边界

- 核心模拟仍在 `internal/game`，不引入 TUI 依赖。
- 新的视觉渲染 helper 放在 `internal/tui`。
- `renderMap` 和 `renderOnlineMap` 共享同一套网格构建/着色逻辑，但分别提供 Solo 与 Online 的单位数据。
- 现有测试继续以字符串包含方式验证符号、HUD 和图例，新增覆盖坐标和新图例关键字。

## 测试

- 更新 `internal/tui/model_test.go`，验证 Solo 和 Online 视图包含行列坐标、Wall/Half Cover/Player/Computer/Tracer 图例和关键 HUD 内容。
- 运行：

```sh
gofmt -w ./cmd ./internal
go test ./...
```

如果实现只涉及 TUI 渲染，race/vet 可作为补充检查；如同时碰到网络或模拟逻辑，则追加：

```sh
go test -race ./internal/game ./internal/ai ./internal/lan ./internal/tui
go vet ./...
```
