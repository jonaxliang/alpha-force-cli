# Alpha Force CLI

Alpha Force CLI 是一款使用 Go 和 Bubble Tea 构建的终端战术射击游戏。它支持离线 `Solo Mode` 和局域网 `Online Room Mode`，采用半实时固定 tick 的上帝视角 PvPvE 规则：移动、射击、装弹、AI 和胜负结算都由核心模拟统一推进。

> 当前项目处于可玩原型阶段，已覆盖一局完整 Solo Mode 和双人 LAN 房间流程。

## Screenshots

主菜单：

![Alpha Force CLI main menu](docs/assets/readme/main-menu.svg)

Solo Mode 对局：

![Alpha Force CLI Solo Mode tactical map](docs/assets/readme/solo-mode.svg)

截图由真实 TUI 渲染输出生成。需要刷新截图时运行：

```sh
go run -buildvcs=false ./scripts/render_readme_screenshots.go
```

## Features

- `Solo Mode`：本地玩家进入预设地图，对抗 Computer Opponents。
- `Online Room Mode`：Host 创建 LAN 房间，客户端只发送输入，Host 负责权威模拟和 snapshot 广播。
- 半实时固定 tick：对局持续推进，不依赖回合确认。
- Basic Rifle：25 damage、8 rounds、0.4 秒冷却、1.5 秒装弹。
- 轻量 Cover AI：Computer Opponents 会寻找 Half Cover、射击、装弹和重新定位。
- 战术地图 HUD：显示墙体、半掩体、玩家、AI、射击轨迹、事件日志和战后结算。
- 本地设置：保存昵称、默认端口和鼠标输入偏好。

## Requirements

- Go `1.24.2` 或更新版本。
- 支持 ANSI 色彩的终端。
- 终端窗口至少 `100x32`；尺寸不足时应用会提示调整。
- LAN 联机时 Host 端口需要在局域网内可访问，默认端口为 `7777`。

## Quick Start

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

## Controls

| Action | Key |
| --- | --- |
| 移动 | `W` `A` `S` `D` |
| 旋转瞄准方向 | `Q` / `E` |
| 开火 | `Space` 或 `F` |
| 装弹 | `R` |
| 返回主菜单 / 离开房间 | `Esc` |
| 退出 | `Ctrl+C` |

## Solo Mode

1. 启动应用。
2. 选择 `Solo Mode`。
3. 在开场倒计时中确认自己的 `▲` 标识和敌方 `☠` 位置。
4. 使用移动、瞄准、开火和装弹操作淘汰所有 Computer Opponents。

胜利条件：本地 Player 淘汰所有 Computer Opponents。失败条件：本地 Player 被淘汰。

## LAN Online Room Mode

### 同一台机器双开测试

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

### 局域网多机联机

Host 选择 `Create Room` 后，把界面显示的局域网 IPv4 和端口发给其他玩家。加入者选择 `Join Room`，输入 Host 的 LAN IP 和端口。

如果无法加入房间，请检查：

- Host 和客户端是否在同一局域网内。
- Host 端口是否被防火墙或安全软件拦截。
- 输入的 Host IP 和端口是否与 Lobby 显示一致。
- 对局是否已经开始；当前版本不支持中途加入正在进行的对局。

## Configuration

本地设置会保存到操作系统用户配置目录下的 `AlphaForce/settings.json`。可配置项包括：

- Nickname
- Default Port
- Mouse Input

项目默认值定义在 `internal/config/defaults.yaml`，构建时会嵌入二进制。

## Development

常用命令：

```sh
gofmt -w ./cmd ./internal
go test ./...
```

涉及核心模拟、AI、LAN 或 TUI 行为时，建议追加：

```sh
go test -race ./internal/game ./internal/ai ./internal/lan ./internal/tui
go vet ./...
```

项目结构：

| Path | Purpose |
| --- | --- |
| `cmd/alpha-force` | 可执行入口 |
| `internal/app` | 应用启动和顶层编排 |
| `internal/config` | 本地设置和默认配置 |
| `internal/game` | 地图、移动、战斗、胜负和 snapshot |
| `internal/ai` | Computer Opponent Cover AI |
| `internal/lan` | LAN host/client 协议、Lobby 和 snapshot 广播 |
| `internal/tui` | Bubble Tea 模型、输入、菜单、HUD 和地图渲染 |
| `docs/verification` | 自动化验收和手动验收清单 |

## Release Packaging

生成发布归档到 `release/`：

```sh
./scripts/package.sh mac 0.1.0
./scripts/package.sh win 0.1.0
./scripts/package.sh all 0.1.0
```

macOS 默认生成 `darwin/arm64` 和 `darwin/amd64` 的 `.tar.gz`，Windows 默认生成 `windows/amd64` 的 `.zip`。可以用 `RELEASE_ARCHES=amd64` 限制单次构建架构。

## Contributing

欢迎提交 issue 和 pull request。贡献代码时请保持以下约束：

- 核心模拟保持独立，不依赖 Bubble Tea 或网络层。
- Online Room Mode 保持 Host-authoritative：客户端只发送输入，不做位置预测。
- Online Room Mode 最多 8 名人类 Player。
- Computer Opponent 数量至少 2，通常每名 Player 2 个，最多 12。
- 不要随意修改 Basic Rifle 参数。
- 新增用户可见文案优先使用中文，必要时保留现有英文术语。

提交 PR 前请至少运行：

```sh
gofmt -w ./cmd ./internal
go test ./...
```

## License

仓库当前尚未包含 `LICENSE` 文件。正式开源发布前请由仓库所有者确认许可证，并添加对应的 `LICENSE` 文件；在此之前，外部用户不应假设本项目已授予开源使用权。
