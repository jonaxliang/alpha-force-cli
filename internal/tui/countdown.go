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
	return openingCountdownBannerForLanguage(mode, identity, remaining, false)
}

func openingCountdownBannerForLanguage(mode, identity string, remaining time.Duration, english bool) string {
	seconds := openingCountdownSeconds(remaining)
	if seconds <= 0 {
		return ""
	}
	if english {
		return countdownBannerStyle.Render(fmt.Sprintf("Opening countdown %d  %s  Enemy ☠ marked  Observe only", seconds, identity)) +
			"\n" + hudWarnStyle.Render(openingCountdownGoalTextForLanguage(mode, true))
	}
	return countdownBannerStyle.Render(fmt.Sprintf("开场倒计时 %d  %s  敌方 ☠ 已标出  倒计时内只能观察", seconds, identity)) +
		"\n" + hudWarnStyle.Render(openingCountdownGoalText(mode))
}

func openingCountdownGoalText(mode string) string {
	return openingCountdownGoalTextForLanguage(mode, false)
}

func openingCountdownGoalTextForLanguage(mode string, english bool) string {
	if mode == "Online" {
		if english {
			return "Goal: be the last surviving Player, eliminate all Computer Opponents, or extract at EX with loot."
		}
		return "目标：成为最后存活的 Player，或和队友淘汰所有 Computer Opponents。也可搜刮物资前往 EX 安全撤离。"
	}
	if english {
		return "Goal: eliminate all Computer Opponents to win, or secure loot and extract at EX."
	}
	return "目标：淘汰所有 Computer Opponents 即可获胜。也可搜刮物资前往 EX 安全撤离。"
}

func openingCountdownPanelText(nickname string, remaining time.Duration) string {
	return openingCountdownPanelTextForLanguage(nickname, remaining, false)
}

func openingCountdownPanelTextForLanguage(nickname string, remaining time.Duration, english bool) string {
	if english {
		return fmt.Sprintf("Opening countdown: %ds. You are ▲ %s; enemy ☠ positions are marked.", openingCountdownSeconds(remaining), nickname)
	}
	return fmt.Sprintf("开场倒计时: %ds。你是 ▲ %s，敌方 ☠ 已标出。", openingCountdownSeconds(remaining), nickname)
}

func openingCountdownMapText(remaining time.Duration) string {
	return openingCountdownMapTextForLanguage(remaining, false)
}

func openingCountdownMapTextForLanguage(remaining time.Duration, english bool) string {
	seconds := openingCountdownSeconds(remaining)
	if seconds <= 0 {
		return ""
	}
	if english {
		return fmt.Sprintf("Open %d  You are ▲  Enemy ☠", seconds)
	}
	return fmt.Sprintf("开场 %d  你是 ▲  敌方 ☠", seconds)
}

func localEliminatedMapText() string {
	return localEliminatedMapTextForLanguage(false)
}

func localEliminatedMapTextForLanguage(english bool) string {
	if english {
		return "ELIMINATED"
	}
	return "你被击杀"
}

func localIdentityText(nickname string) string {
	return localIdentityTextForLanguage(nickname, false)
}

func localIdentityTextForLanguage(nickname string, english bool) string {
	if english {
		return "You are ▲ " + nickname
	}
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
