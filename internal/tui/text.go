package tui

import (
	"fmt"

	"github.com/jonaxliang/alpha-force-cli/internal/i18n"
)

func (m Model) language() i18n.Language {
	return i18n.NormalizeLanguage(m.settings.Language)
}

func (m Model) english() bool {
	return m.language().IsEnglish()
}

func (m Model) tr(zh string, en string) string {
	if m.english() {
		return en
	}
	return zh
}

func (m Model) onOff(value bool) string {
	if value {
		return m.tr("开启", "On")
	}
	return m.tr("关闭", "Off")
}

func (m Model) mainMenuItems() []struct {
	label string
	desc  string
} {
	if m.english() {
		return []struct {
			label string
			desc  string
		}{
			{label: "Single Player", desc: "Play offline on the preset map against Computer Opponents"},
			{label: "Create Room", desc: fmt.Sprintf("Host a LAN room on port %d", m.settings.DefaultPort)},
			{label: "Join Room", desc: "Enter Host IP and port to join a LAN room"},
			{label: "Settings", desc: "Change nickname, port, mouse input, and language"},
			{label: "Quit", desc: "Close Alpha Force"},
		}
	}
	return []struct {
		label string
		desc  string
	}{
		{label: "单人模式", desc: "离线进入预设地图，对抗电脑敌人"},
		{label: "创建房间", desc: fmt.Sprintf("作为 Host 在端口 %d 开启 LAN 房间", m.settings.DefaultPort)},
		{label: "加入房间", desc: "输入 Host IP 和端口，加入局域网房间"},
		{label: "本地设置", desc: "修改昵称、端口和鼠标输入偏好"},
		{label: "退出", desc: "关闭 Alpha Force"},
	}
}
