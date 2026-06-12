package tui

import (
	"fmt"
	stdnet "net"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jonaxliang/alpha-force-cli/internal/i18n"
	"github.com/jonaxliang/alpha-force-cli/internal/lan"
)

func (m Model) updateLobby(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		m.closeOnline()
		return m, tea.Quit
	case "esc":
		m.closeOnline()
		m.screen = screenMenu
		m.status = m.tr("已关闭在线房间并返回主菜单。", "Closed online room and returned to main menu.")
		return m, nil
	case "enter", "s", "S":
		if m.lobbyRole != lobbyRoleHost || m.host == nil {
			m.status = m.tr("只有 Host Player 可以开始对局。", "Only the Host Player can start the match.")
			return m, nil
		}
		if err := m.host.Start(); err != nil {
			m.status = m.tr("对局启动失败："+err.Error(), "Failed to start match: "+err.Error())
			return m, nil
		}
		m.onlineLocalID = "host"
		m.status = m.tr("对局已开始，正在等待 Host snapshot。", "Match started. Waiting for Host snapshot.")
		return m, nil
	}
	return m, nil
}

func (m Model) lobbyView() string {
	var b strings.Builder
	title := m.tr("加入房间 / Lobby", "Join Room / Lobby")
	if m.lobbyRole == lobbyRoleHost {
		title = m.tr("创建房间 / Lobby", "Create Room / Lobby")
	}
	b.WriteString(menuSectionStyle.Render(title))
	b.WriteString("\n")

	if m.lobbyRole == lobbyRoleHost {
		b.WriteString(menuMetaStyle.Render(m.tr("身份：Host Player", "Role: Host Player")))
		b.WriteByte('\n')
		if m.hostLANIPv4 != "" {
			b.WriteString(fmt.Sprintf(m.tr("局域网 IPv4：%s\n", "LAN IPv4: %s\n"), m.hostLANIPv4))
		} else {
			b.WriteString(m.tr("局域网 IPv4：未找到（请检查网络连接）\n", "LAN IPv4: not found (check network connection)\n"))
		}
		if m.host != nil {
			b.WriteString(fmt.Sprintf(m.tr("端口：%d\n", "Port: %d\n"), m.host.Port()))
		}
		b.WriteString(m.tr("开始：Enter 或 S\n", "Start: Enter or S\n"))
	} else {
		b.WriteString(menuMetaStyle.Render(m.tr("身份：Joining Player", "Role: Joining Player")))
		b.WriteByte('\n')
		b.WriteString(m.tr("开始：仅 Host Player 可开始\n", "Start: Host Player only\n"))
	}

	if m.lobby.Started {
		b.WriteString(m.tr("状态：已开始\n", "Status: started\n"))
	} else {
		b.WriteString(m.tr("状态：Lobby 等待中\n", "Status: waiting in Lobby\n"))
	}

	b.WriteString("\n")
	b.WriteString(hudLabelStyle.Render("Players"))
	b.WriteByte('\n')
	if len(m.lobby.Players) == 0 {
		b.WriteString(menuHelpStyle.Render(m.tr("正在等待 Lobby snapshot...", "Waiting for Lobby snapshot...")))
		b.WriteByte('\n')
		return b.String()
	}
	for _, player := range m.lobby.Players {
		name := player.Nickname
		if player.Host {
			name += " (Host)"
		}
		b.WriteString(menuItemStyle.Render("• " + name))
		b.WriteByte('\n')
	}
	return strings.TrimRight(b.String(), "\n")
}

func startHostCmd(port int, nickname string, language i18n.Language) tea.Cmd {
	return func() tea.Msg {
		host, err := lan.StartHostWithLanguage(port, nickname, language)
		if err != nil {
			return hostStartedMsg{err: err}
		}
		return hostStartedMsg{
			host:    host,
			lanIPv4: localLANIPv4(),
			state: lan.LobbyState{
				Players: host.Players(),
				SelfID:  "host",
			},
		}
	}
}

func joinRoomCmd(host string, port int, nickname string) tea.Cmd {
	return func() tea.Msg {
		client, err := lan.Join(host, port, nickname)
		if err != nil {
			return clientJoinedMsg{err: err}
		}
		return clientJoinedMsg{client: client}
	}
}

func pollLobbyEvents(events <-chan lan.Event, done <-chan struct{}, generation int) tea.Cmd {
	return func() tea.Msg {
		select {
		case event := <-events:
			return lobbyEventMsg{event: event, generation: generation}
		default:
		}
		select {
		case event := <-events:
			return lobbyEventMsg{event: event, generation: generation}
		case <-done:
			return lobbyClosedMsg{generation: generation}
		}
	}
}

func (m Model) pollActiveLobby() tea.Cmd {
	if m.lobbyRole == lobbyRoleHost && m.host != nil {
		return pollLobbyEvents(m.host.Events(), m.host.Done(), m.lobbyGeneration)
	}
	if m.lobbyRole == lobbyRoleClient && m.client != nil {
		return pollLobbyEvents(m.client.Events(), m.client.Done(), m.lobbyGeneration)
	}
	return nil
}

func (m *Model) closeOnline() {
	if m.client != nil {
		m.client.Close()
		m.client = nil
	}
	if m.host != nil {
		m.host.Close()
		m.host = nil
	}
	m.lobby = lan.LobbyState{}
	m.lobbyRole = ""
	m.lobbyGeneration++
	m.hostLANIPv4 = ""
	m.onlineSnapshot = nil
	m.onlineLocalID = ""
}

func localLANIPv4() string {
	ifaces, err := stdnet.Interfaces()
	if err != nil {
		return ""
	}
	for _, iface := range ifaces {
		if iface.Flags&stdnet.FlagUp == 0 || iface.Flags&stdnet.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			var ip stdnet.IP
			switch addr := addr.(type) {
			case *stdnet.IPNet:
				ip = addr.IP
			case *stdnet.IPAddr:
				ip = addr.IP
			}
			ip = ip.To4()
			if ip == nil {
				continue
			}
			return ip.String()
		}
	}
	return ""
}
