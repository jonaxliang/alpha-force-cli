# Alpha Force CLI

<p align="center">
  <a href="https://github.com/jonaxliang/alpha-force-cli/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/jonaxliang/alpha-force-cli?style=flat-square"></a>
  <a href="https://github.com/jonaxliang/alpha-force-cli/actions/workflows/release.yml"><img alt="Release workflow" src="https://img.shields.io/github/actions/workflow/status/jonaxliang/alpha-force-cli/release.yml?label=release&style=flat-square"></a>
  <a href="go.mod"><img alt="Go version" src="https://img.shields.io/badge/go-1.24.2+-00ADD8?style=flat-square&logo=go"></a>
</p>

<p align="center">
  <a href="#english">English</a> ·
  <a href="#中文">中文</a> ·
  <a href="https://github.com/jonaxliang/alpha-force-cli/releases/latest">Download</a> ·
  <a href="#screenshots">Screenshots</a>
</p>

## English

Alpha Force CLI is a terminal tactical shooter built with Go and Bubble Tea. It supports offline `Solo Mode` and LAN `Online Room Mode`, using a semi-real-time fixed-tick top-down PvPvE ruleset: movement, shooting, reloading, AI, and win/loss resolution are all advanced by the core simulation.

> The project is currently a playable prototype with a complete Solo Mode match flow and a two-player LAN room flow.

### At a Glance

| Item | Description |
| --- | --- |
| Genre | Terminal top-down tactical shooter |
| Main modes | `Solo Mode`, LAN `Online Room Mode` |
| Multiplayer model | Host-authoritative; clients only send input |
| Recommended download | [GitHub Releases](https://github.com/jonaxliang/alpha-force-cli/releases/latest) |

### Screenshots

Main menu:

![Alpha Force CLI main menu](docs/assets/readme/main-menu.svg)

Pixel mode with a follow camera and night lighting

![Pixel mode on Zero Dam](docs/assets/readme/pixel.svg)

Classic mode with a full map and event log

![Alpha Force CLI Solo Mode tactical map](docs/assets/readme/solo-mode.svg)

Screenshots are generated from real TUI render output. To refresh them, run:

```sh
go run -buildvcs=false ./scripts/render_readme_screenshots.go
```

### Features

- `Solo Mode` & `Online Room Mode`: play offline or in a Host-authoritative LAN room on the 40x18 Zero Dam tactical extraction map (Admin, Substation, Sandbag Plaza, Vault, Barracks, and SE Extraction Helipad `EX`).
- Tactical extraction & loot loop: loot Mandel Gold Bars (`$G`, ¥50k), Classified Intel (`◈I`, ¥25k), and enemy Dogtag Crates (`◆D`, ¥15k), then hold the `EX` Extraction Zone for 3 seconds to extract safely — or eliminate all Computer Opponents for a full-clear bonus.
- Fluid tactical movement & operator abilities: `WASD` movement with diagonal wall-slide assist, `C`/`Tab` Aim Lock (tactical strafe without losing aim), `Shift+WASD` / `Z` 2-tile Tactical Dash (stamina-powered with motion trails), instant 8-way Arrow-key aiming, and `X` Recon Pulse radar sweep (reveals tagged enemies even through smoke).
- Basic Rifle: 25 damage, 8 rounds, 0.4 second cooldown, 1.5 second reload.
- Tactical gear (slots `1`-`5`): Medkits (`+M`), Smoke Grenades (`~S`, conceal untagged enemies and block shots), Armor Plates (`[A`, +50 armor), and Frag Grenades (`*F`, 3x3 blast damage).
- Multiple Computer Opponent types: aggressive, flanking, defensive, and cautious AI types with Cover AI and doorway pathfinding.
- Upgraded C4ISR tactical map & HUD: line-of-sight illumination shading, live laser sightline with target-lock crimson highlight, color-coded loot/gear tiers, HP/Armor/Stamina/Extraction bars, magazine pips, event logs, and settlement summary.
- Local settings: saves nickname, default port, mouse input preference (hover aim, left-click fire, right-click dash), and interface language.

### Requirements

- Go `1.24.2` or newer.
- A terminal with ANSI color support.
- Terminal size at least `100x32`; the app prompts you to resize if the window is too small.
- For LAN play, the Host port must be reachable on the local network. The default port is `7777`.

### Download

If you do not want to build locally, download a packaged build from [GitHub Releases](https://github.com/jonaxliang/alpha-force-cli/releases/latest). Open the latest Release and choose the file for your system:

- macOS: download the `.tar.gz` archive, extract it, and run `alpha-force`.
- Windows: download the `.zip` archive, extract it, and run `alpha-force.exe`.

If the Releases page does not have downloadable files yet, use the Quick Start commands below to run from source.

### Quick Start

Run directly:

```sh
go run -buildvcs=false ./cmd/alpha-force
```

Build a local binary:

```sh
go build -buildvcs=false -o bin/alpha-force ./cmd/alpha-force
./bin/alpha-force
```

If your repository is a normal Git checkout, you can omit `-buildvcs=false`.

### Display modes

Auto selects **Pixel** when the terminal reports true color. Otherwise it uses **Classic**. Choose a mode in Settings → Graphics or press `V` during a match. Pixel fills the available terminal area. Use the terminal’s own fullscreen control to hide the window frame. No image protocol or extra font is required, but your monospace font should include block and Braille glyphs.

The camera follows your confirmed position. The radar moves away from your character near the top right, and disappears when the entire map fits. For a full event log or on a slow remote terminal, switch to Classic. Both modes use the same settlement screen.

### Controls

| Action | Key |
| --- | --- |
| Switch Pixel / Classic (saved) | `V` or `F11` |
| Pixel zoom in / out / automatic | `+` or `=` / `-` / `0` |
| Pixel radar / rain (rain setting saved) | `G` / `P` |
| Toggle 8-bit sound effects (saved locally) | `M` during a match |
| Move / Strafe | `W` `A` `S` `D` |
| Tactical Dash (2 tiles) | `Shift+W/A/S/D` or `Z` (along aim) |
| Toggle Aim Lock (Strafe mode) | `C` or `Tab` |
| Instant 8-way aim | `↑` `↓` `←` `→` (rapid chord for diagonals) |
| Rotate aim direction (45°) | `Q` / `E` |
| Recon Pulse (Radar scan) | `X` |
| Fire | `Space` or `F` (or Left Click when Mouse Input is on) |
| Reload | `R` |
| Use tactical item | `1`-`5` |
| Return to main menu / leave room | `Esc` |
| Quit | `Ctrl+C` |

Hold WASD in terminals that report key releases (such as Kitty). Other terminals use system key repeat, so the initial delay can vary. Combat effects target 60 FPS in Pixel and 30 FPS in Classic, independently of the simulation. Actual frame rates depend on the terminal. Online movement still follows Host snapshots.

Sound is on by default. Disable it before a match in Settings → 8-bit Sound. macOS and Windows use native audio. Linux needs `aplay` from `alsa-utils` on the machine running the game. Missing audio output does not block play.

### Solo Mode

1. Start the app.
2. Select `Solo Mode`.
3. During the five-second countdown, look for the yellow `▲` between the arrows. You can move and fire when the banner turns green and says `GO!`.
4. Use movement, aiming, firing, and reloading to eliminate all Computer Opponents.

Win condition: the local Player eliminates all Computer Opponents. Loss condition: the local Player is eliminated.

### LAN Online Room Mode

#### Two Local Terminals

Open two terminals.

Terminal A:

```sh
go run -buildvcs=false ./cmd/alpha-force
```

Select `Create Room`. The default listening port is `7777`.

Terminal B:

```sh
go run -buildvcs=false ./cmd/alpha-force
```

Select `Join Room`, enter `127.0.0.1` as the Host IP, and enter the port shown by the Host. Return to Terminal A and press `Enter` or `S` in the `Lobby` to start the match.

#### Multiple Machines on LAN

After the Host selects `Create Room`, share the displayed LAN IPv4 address and port with the other players. Joining players select `Join Room` and enter the Host LAN IP and port.

If joining the room fails, check:

- Whether the Host and clients are on the same LAN.
- Whether the Host port is blocked by a firewall or security software.
- Whether the entered Host IP and port match the Lobby display.
- Whether the match has already started; the current version does not support joining an in-progress match.

### Configuration

Local settings are saved under the operating system user config directory at `AlphaForce/settings.json`. Configurable items include:

- Nickname
- Default Port
- Mouse Input
- Language
- Sound (`muted`)

Default project values are defined in `internal/config/defaults.yaml` and embedded into the binary at build time.

### Development

Common commands:

```sh
gofmt -w ./cmd ./internal
go test ./...
```

For changes involving core simulation, AI, LAN, or TUI behavior, also consider running:

```sh
go test -race ./internal/game ./internal/ai ./internal/lan ./internal/tui ./internal/render ./internal/sound
go vet ./...
```

Project structure:

| Path | Purpose |
| --- | --- |
| `cmd/alpha-force` | Executable entry point |
| `internal/app` | App startup and top-level orchestration |
| `internal/config` | Local settings and default config |
| `internal/game` | Map, movement, combat, win/loss resolution, and snapshots |
| `internal/ai` | Computer Opponent Cover AI |
| `internal/lan` | LAN host/client protocol, Lobby, and snapshot broadcast |
| `internal/sound` | 8-bit PCM synthesis and playback |
| `internal/render` | Pixel canvas, camera, environment, effects and radar |
| `internal/tui` | Bubble Tea model, input, menus, HUD, and map rendering |
| `docs/verification` | Automated acceptance and manual verification checklists |

### Release Packaging

Generate release archives under `release/`:

```sh
./scripts/package.sh mac 0.1.0
./scripts/package.sh win 0.1.0
./scripts/package.sh all 0.1.0
```

By default, macOS builds produce `.tar.gz` archives for `darwin/arm64` and `darwin/amd64`, and Windows builds produce a `.zip` archive for `windows/amd64`. Use `RELEASE_ARCHES=amd64` to limit a build to one architecture.

### License

Alpha Force CLI is released under the [MIT License](LICENSE).

## 中文

Alpha Force CLI 是一款使用 Go 和 Bubble Tea 构建的终端战术射击游戏。它支持离线 `Solo Mode` 和局域网 `Online Room Mode`，采用半实时固定 tick 的上帝视角 PvPvE 规则：移动、射击、装弹、AI 和胜负结算都由核心模拟统一推进。

> 当前项目处于可玩原型阶段，已覆盖一局完整 Solo Mode 和双人 LAN 房间流程。

### 项目概览

| 项目 | 说明 |
| --- | --- |
| 游戏类型 | 终端上帝视角战术射击 |
| 主要模式 | `Solo Mode`、LAN `Online Room Mode` |
| 联机规则 | Host-authoritative，客户端只发送输入 |
| 推荐下载 | [GitHub Releases](https://github.com/jonaxliang/alpha-force-cli/releases/latest) |

### 截图

主菜单：

![Alpha Force CLI 主菜单](docs/assets/readme/main-menu-zh.svg)

Pixel 模式下的雨夜零号大坝

![Pixel 模式与开场提示](docs/assets/readme/pixel-zh.svg)

Classic 模式下的完整地图和事件日志

![Alpha Force CLI Solo Mode 战术地图](docs/assets/readme/solo-mode-zh.svg)

截图由真实 TUI 渲染输出生成。需要刷新截图时运行：

```sh
go run -buildvcs=false ./scripts/render_readme_screenshots.go
```

### 功能

- `Solo Mode` 与 `Online Room Mode`：支持离线单人或 Host 权威局域网联机，作战地图为 40x18「零号大坝」（行政楼、变电站、沙袋广场、金库、兵营与东南 `EX` 撤离停机坪）。
- 烽火地带搜打撤循环：搜刮曼德尔金砖（`$G` ¥50,000）、加密磁盘（`◈I` ¥25,000）与击杀掉落的干员铭牌箱（`◆D` ¥15,000），进入右下角 `EX` 撤离点坚守 3 秒即可带出资产安全撤离，也可全歼所有 Computer Opponents 获得清场奖励。
- 流畅战术移动与干员技能：`WASD` 移动（支持斜向贴墙滑行）、`C`/`Tab` 瞄准锁定（战术平移不断枪线）、`Shift+WASD` 或 `Z` 战术冲刺（消耗体力突进 2 格并留残影）、方向键 `↑↓←→` 即时 8 向瞄准、`X` 侦察脉冲（雷达扫描并穿透烟雾标记敌人）。
- Basic Rifle：25 damage、8 rounds、0.4 秒冷却、1.5 秒装弹。
- 战术装备（1-5 栏位）：急救包（`+M`）、烟雾弹（`~S`，可隐蔽未标记敌人并阻断弹道）、防弹插板（`[A`，+50 护甲）、破片手雷（`*F`，投掷 3x3 范围爆破）。
- 多类型 Computer Opponent：突击、绕侧、守点、谨慎等 AI 类型，支持掩体战术与建筑绕墙寻路。
- 全新战术 C4ISR 地图与 HUD：实时视线光照阴影、激光瞄准线（锁定敌方自动变红）、物资稀有度配色、血量/护甲/体力/撤离进度条、弹匣格、事件日志和战后结算。
- 本地设置：保存昵称、默认端口、鼠标输入偏好（悬停瞄准、左键开火、右键冲刺）和界面语言。

### 运行要求

- Go `1.24.2` 或更新版本。
- 支持 ANSI 色彩的终端。
- 终端窗口至少 `100x32`；尺寸不足时应用会提示调整。
- LAN 联机时 Host 端口需要在局域网内可访问，默认端口为 `7777`。

### 下载

不想本地构建的话，可以到 [GitHub Releases](https://github.com/jonaxliang/alpha-force-cli/releases/latest) 下载已经打包好的版本。进入最新 Release 后，按自己的系统选择对应文件：

- macOS：下载 `.tar.gz` 包，解压后运行 `alpha-force`。
- Windows：下载 `.zip` 包，解压后运行 `alpha-force.exe`。

如果 Releases 页面暂时没有可用文件，可以先按下面的快速开始命令从源码运行。

### 快速开始

直接运行：

```sh
go run -buildvcs=false ./cmd/alpha-force
```

构建本地二进制：

```sh
go build -buildvcs=false -o bin/alpha-force ./cmd/alpha-force
./bin/alpha-force
```

如果你的仓库是正常 Git checkout，也可以去掉 `-buildvcs=false`。

### 画面模式

自动模式会在终端报告真彩色支持时启用 **Pixel**，其他情况使用 **Classic**。可在「本地设置 → 画面模式」选择，也可以在对局中按 `V` 切换。Pixel 会铺满当前终端可用区域。要隐藏窗口边框，请使用终端自己的全屏功能。无需图片协议，建议使用包含方块和盲文字符的等宽字体。

镜头跟随已确认的角色位置。靠近右上角时雷达会移到左侧，能看到完整地图时雷达自动隐藏。需要查看完整日志、遇到字符错位或远程连接较慢时，可以切回 Classic。两种模式共用结算界面。

### 操作

| 动作 | 按键 |
| --- | --- |
| 切换 Pixel / Classic（自动保存） | `V` 或 `F11` |
| Pixel 放大 / 缩小 / 恢复自动缩放 | `+` 或 `=` / `-` / `0` |
| Pixel 切换雷达 / 切换雨效（雨效自动保存） | `G` / `P` |
| 切换 8-bit 音效（自动保存） | 对局中按 `M` |
| 移动 / 战术平移 | `W` `A` `S` `D` |
| 战术冲刺（突进 2 格） | `Shift+W/A/S/D` 或 `Z`（沿瞄准方向） |
| 切换瞄准锁定（平移不转向） | `C` 或 `Tab` |
| 即时 8 向瞄准 | `↑` `↓` `←` `→`（快速连按相邻方向键可斜向瞄准） |
| 旋转瞄准方向（45°） | `Q` / `E` |
| 侦察脉冲（雷达扫描） | `X` |
| 开火 | `Space` 或 `F`（开启鼠标输入后支持左键开火） |
| 装弹 | `R` |
| 使用战术道具 | `1`-`5` |
| 返回主菜单 / 离开房间 | `Esc` |
| 退出 | `Ctrl+C` |

在 Kitty 等支持松键事件的终端中，按住 WASD 可连续移动，松开即停。其他终端依赖系统按键重复，起步可能有短暂停顿。战斗特效独立刷新，Pixel 目标为 60 FPS，Classic 为 30 FPS，实际帧率取决于终端，联机位置仍以 Host 快照为准。

音效默认开启，可在「本地设置 → 8-bit 音效」提前关闭。macOS 和 Windows 使用系统音频，Linux 需要在运行游戏的机器上安装 `alsa-utils` 提供的 `aplay`。没有可用音频输出时仍可正常游戏。

### Solo Mode

1. 启动应用。
2. 选择 `Solo Mode`。
3. 开场 5 秒内只能观察。找到箭头指向的黄色 `▲`，绿色「行动开始」亮起后即可移动和开火。
4. 使用移动、瞄准、开火和装弹操作淘汰所有 Computer Opponents。

胜利条件：本地 Player 淘汰所有 Computer Opponents。失败条件：本地 Player 被淘汰。

### LAN Online Room Mode

#### 同一台机器双开测试

打开两个终端。

终端 A：

```sh
go run -buildvcs=false ./cmd/alpha-force
```

选择 `Create Room`，默认监听端口为 `7777`。

终端 B：

```sh
go run -buildvcs=false ./cmd/alpha-force
```

选择 `Join Room`，Host IP 输入 `127.0.0.1`，端口输入 Host 显示的端口。回到终端 A，在 `Lobby` 中按 `Enter` 或 `S` 开始对局。

#### 局域网多机联机

Host 选择 `Create Room` 后，把界面显示的局域网 IPv4 和端口发给其他玩家。加入者选择 `Join Room`，输入 Host 的 LAN IP 和端口。

如果无法加入房间，请检查：

- Host 和客户端是否在同一局域网内。
- Host 端口是否被防火墙或安全软件拦截。
- 输入的 Host IP 和端口是否与 Lobby 显示一致。
- 对局是否已经开始；当前版本不支持中途加入正在进行的对局。

### 配置

本地设置会保存到操作系统用户配置目录下的 `AlphaForce/settings.json`。可配置项包括：

- Nickname
- Default Port
- Mouse Input
- Language
- 音效静音状态（`muted`）

项目默认值定义在 `internal/config/defaults.yaml`，构建时会嵌入二进制。

### 开发

常用命令：

```sh
gofmt -w ./cmd ./internal
go test ./...
```

涉及核心模拟、AI、LAN 或 TUI 行为时，建议追加：

```sh
go test -race ./internal/game ./internal/ai ./internal/lan ./internal/tui ./internal/render ./internal/sound
go vet ./...
```

项目结构：

| 路径 | 职责 |
| --- | --- |
| `cmd/alpha-force` | 可执行入口 |
| `internal/app` | 应用启动和顶层编排 |
| `internal/config` | 本地设置和默认配置 |
| `internal/game` | 地图、移动、战斗、胜负和 snapshot |
| `internal/ai` | Computer Opponent Cover AI |
| `internal/lan` | LAN host/client 协议、Lobby 和 snapshot 广播 |
| `internal/sound` | 8-bit PCM 合成与播放 |
| `internal/render` | 像素画布、镜头、环境、特效与雷达 |
| `internal/tui` | Bubble Tea 模型、输入、菜单、HUD 和地图渲染 |
| `docs/verification` | 自动化验收和手动验收清单 |

### 发布打包

生成发布归档到 `release/`：

```sh
./scripts/package.sh mac 0.1.0
./scripts/package.sh win 0.1.0
./scripts/package.sh all 0.1.0
```

macOS 默认生成 `darwin/arm64` 和 `darwin/amd64` 的 `.tar.gz`，Windows 默认生成 `windows/amd64` 的 `.zip`。可以用 `RELEASE_ARCHES=amd64` 限制单次构建架构。

### 许可证

Alpha Force CLI 使用 [MIT License](LICENSE) 开源。
