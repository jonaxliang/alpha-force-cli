package tui

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func openingCountdownSeconds(remaining time.Duration) int {
	if remaining <= 0 {
		return 0
	}
	return int((remaining + time.Second - time.Nanosecond) / time.Second)
}

func openingCountdownBanner(mode, identity string, remaining time.Duration) string {
	seconds := openingCountdownSeconds(remaining)
	if seconds <= 0 {
		return ""
	}
	return countdownBannerStyle.Render(fmt.Sprintf("开场倒计时 %d  %s  敌方 ☠ 已标出  倒计时内只能观察", seconds, identity)) +
		"\n" + hudWarnStyle.Render(openingCountdownGoalText(mode))
}

func openingCountdownGoalText(mode string) string {
	if mode == "Online" {
		return "目标：成为最后存活的 Player，或和队友淘汰所有 Computer Opponents。"
	}
	return "目标：淘汰所有 Computer Opponents 即可获胜。"
}

func openingCountdownPanelText(nickname string, remaining time.Duration) string {
	return fmt.Sprintf("开场倒计时: %ds。你是 ▲ %s，敌方 ☠ 已标出。", openingCountdownSeconds(remaining), nickname)
}

func openingCountdownMapText(remaining time.Duration) string {
	seconds := openingCountdownSeconds(remaining)
	if seconds <= 0 {
		return ""
	}
	return fmt.Sprintf("开场 %d  你是 ▲  敌方 ☠", seconds)
}

func localEliminatedMapText() string {
	return "你被击杀"
}

func localIdentityText(nickname string) string {
	return "你是 ▲ " + nickname
}

func (m *Model) openingCountdownBell(remaining time.Duration) tea.Cmd {
	seconds := openingCountdownSeconds(remaining)
	if seconds <= 0 {
		m.countdownBellSecond = -1
		return nil
	}
	if seconds == m.countdownBellSecond {
		return nil
	}
	m.countdownBellSecond = seconds
	return openingCountdownBellCmd()
}

func openingCountdownBellCmd() tea.Cmd {
	return tea.Printf("\a")
}
