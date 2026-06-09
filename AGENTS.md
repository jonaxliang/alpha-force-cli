# Alpha Force CLI 智能体指南

## 项目概览

Alpha Force CLI 是一个 Go + Bubble Tea 终端游戏。应用包含 Solo Mode 和 LAN Online Room Mode，核心规则是半实时固定 tick 的上帝视角战术射击。

## 目录职责

- `cmd/alpha-force`：可执行入口。
- `internal/app`：应用启动和顶层编排。
- `internal/config`：本地设置加载与保存。
- `internal/game`：地图、移动、战斗、胜负、快照等核心模拟。
- `internal/ai`：Computer Opponent 的轻量 Cover AI。
- `internal/lan`：LAN host/client 协议、lobby、快照广播和断线处理。
- `internal/tui`：Bubble Tea 模型、输入翻译、菜单、HUD 和地图渲染。
- `docs/issues/alpha-force-v1`：v1 issue 切片说明。
- `docs/verification`：自动化验收和手动验收清单。

## 运行命令

当前工作区不是 Git checkout 时，运行和构建都使用 `-buildvcs=false`。

```sh
go run -buildvcs=false ./cmd/alpha-force
```

```sh
go build -buildvcs=false -o bin/alpha-force ./cmd/alpha-force
./bin/alpha-force
```

## 验证命令

修改 Go 代码后至少运行：

```sh
gofmt -w ./cmd ./internal
go test ./...
```

涉及模拟、网络或 TUI 行为时，优先追加：

```sh
go test -race ./internal/game ./internal/ai ./internal/lan ./internal/tui
go vet ./...
```

## 实现约束

- 保持核心模拟独立于 Bubble Tea 和网络层。
- Host-authoritative 规则必须保留：客户端只发送输入，Host 负责移动校验、战斗、AI、胜负和快照广播。
- 客户端不得做位置预测，只能渲染 Host snapshot。
- Online Room Mode 最多 8 名 human Players。
- Computer Opponent 数量规则：至少 2，通常为每名 Player 2 个，最多 12。
- Basic Rifle 参数不得随意改变：25 damage、8 rounds、0.4 秒冷却、1.5 秒装弹。
- 最小终端尺寸保持 `100x32`。
- Player 和 Computer Opponent 的终端标识必须清晰区分。

## 文案要求

- 面向用户的新增标识文本、菜单文本、状态文本和错误提示优先使用中文。
- 如果需要保留已有英文术语，如 `Solo Mode`、`Online Room Mode`、`Host`、`Lobby`，可以在中文句子中直接使用。
- 错误提示要可操作，例如说明检查端口、Host IP、终端尺寸或连接状态。

## 特殊触发

- 当用户输入 `/graphify` 时，先调用 `graphify` skill，再执行其他操作。

