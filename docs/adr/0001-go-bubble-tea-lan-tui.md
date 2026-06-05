# ADR 0001：使用 Go 和 Bubble Tea 构建 LAN TUI 游戏

## 状态

已采纳

## 背景

第一版是基于终端的上帝视角半实时战术射击游戏。它支持 Solo Mode 和 Online Room Mode。Online Room Mode 面向 LAN 直连，Host Player 负责运行房间并参与对局。

游戏需要响应流畅的 TUI、键盘输入和可选鼠标输入、确定性的模拟 tick，以及简单的本地网络能力。

## 决策

使用 Go 和 Bubble Tea 作为主要技术栈。

## 影响

Go 可以直接产出单一可分发二进制，并内置 LAN Host/客户端通信所需的网络基础能力。Bubble Tea 提供成熟的终端 UI 事件循环，也支持游戏所需的键盘和鼠标输入模式。

这个选择优先考虑快速实现和分发，而不是 Rust/Ratatui 的更底层控制能力，或 Node.js/Ink 更熟悉的包生态。
