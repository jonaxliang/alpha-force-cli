package tui

import (
	"fmt"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/jonaxliang/alpha-force-cli/internal/game"
)

func openingCountdownSeconds(remaining time.Duration) int {
	if remaining <= 0 {
		return 0
	}
	return int((remaining + time.Second - time.Nanosecond) / time.Second)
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

// Keep the map and its mouse coordinates fixed while the briefing is visible.
var countdownDigits = [...][5]string{
	1: {"  ██  ", "████  ", "  ██  ", "  ██  ", "██████"},
	2: {"██████", "    ██", "██████", "██    ", "██████"},
	3: {"██████", "    ██", "██████", "    ██", "██████"},
	4: {"██  ██", "██  ██", "██████", "    ██", "    ██"},
	5: {"██████", "██    ", "██████", "    ██", "██████"},
}
var launchStyle = countdownBannerStyle.Background(lipgloss.Color("#34D399"))

func (m Model) openingHUD(width int, nickname string, remaining time.Duration, panel []string) (string, []string) {
	seconds := openingCountdownSeconds(remaining)
	headline := fmt.Sprintf(m.tr("开场倒计时  %d 秒   │   现在只能观察，归零后即可移动和开火", "Opening countdown  %ds   │   Look around. Movement and firing unlock at zero."), seconds)
	banner := countdownBannerStyle.Width(width).Align(lipgloss.Center).Render(headline)

	markers := m.tr("☠ 是电脑敌人", "☠ Computer Opponent")
	goal := m.tr("淘汰全部电脑敌人，或前往 EX 撤离", "Clear all enemies or extract at EX")
	if m.screen == screenOnline {
		markers = m.tr("☠ 是电脑敌人   ● 是其他玩家", "☠ Computer Opponent   ● Other Player")
		goal = m.tr("成为最后存活的玩家、淘汰全部电脑敌人或撤离", "Be last alive, clear all AI or extract")
	}
	instructions := [5]string{
		hudWarnStyle.Render(m.tr("你是 ▲ ", "You are ▲ ") + ansi.Truncate(nickname, 22, "…")),
		m.tr("先找地图上箭头指向的黄色标记", "Find the yellow marker between arrows"),
		markers,
		hudGoodStyle.Render(m.tr("开始后按 WASD 移动，方向键瞄准", "At zero: WASD to move, arrows to aim")),
		renderMeterBar(int(remaining.Milliseconds()), int(game.OpeningCountdownDuration.Milliseconds()), 32, hudWarnStyle),
	}
	digit := countdownDigits[min(seconds, len(countdownDigits)-1)]
	lines := make([]string, 0, len(panel)+9)
	for i, row := range digit {
		lines = append(lines, "  "+hudWarnStyle.Render(row)+"   "+instructions[i])
	}
	lines = append(lines, "", hudGoodStyle.Render(goal), fmt.Sprintf(m.tr("撤离时，在右下角绿色 EX 区内停留 %d 秒", "To extract, stay in the green EX zone for %ds."), int(game.ExtractionDuration/time.Second)), "")
	return banner, append(lines, panel...)
}
