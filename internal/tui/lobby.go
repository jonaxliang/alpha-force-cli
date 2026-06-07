package tui

import (
	"fmt"
	stdnet "net"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	lan "alpha-force-cli/internal/net"
)

func (m Model) updateLobby(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		m.closeOnline()
		return m, tea.Quit
	case "esc":
		m.closeOnline()
		m.screen = screenMenu
		m.status = "Closed online room and returned to main menu."
		return m, nil
	case "enter", "s", "S":
		if m.lobbyRole != lobbyRoleHost || m.host == nil {
			m.status = "Only the Host Player can start the match."
			return m, nil
		}
		if err := m.host.Start(); err != nil {
			m.status = "Could not start match: " + err.Error()
			return m, nil
		}
		m.onlineLocalID = "host"
		m.status = "Match started. Waiting for Host snapshot."
		return m, nil
	}
	return m, nil
}

func (m Model) lobbyView() string {
	var b strings.Builder
	title := "加入房间 / Lobby"
	if m.lobbyRole == lobbyRoleHost {
		title = "创建房间 / Lobby"
	}
	b.WriteString(menuSectionStyle.Render(title))
	b.WriteString("\n")

	if m.lobbyRole == lobbyRoleHost {
		b.WriteString(menuMetaStyle.Render("身份：Host Player"))
		b.WriteByte('\n')
		if m.hostLANIPv4 != "" {
			b.WriteString(fmt.Sprintf("局域网 IPv4：%s\n", m.hostLANIPv4))
		} else {
			b.WriteString("局域网 IPv4：未找到（请检查网络连接）\n")
		}
		if m.host != nil {
			b.WriteString(fmt.Sprintf("端口：%d\n", m.host.Port()))
		}
		b.WriteString("开始：Enter 或 S\n")
	} else {
		b.WriteString(menuMetaStyle.Render("身份：Joining Player"))
		b.WriteByte('\n')
		b.WriteString("开始：仅 Host Player 可开始\n")
	}

	if m.lobby.Started {
		b.WriteString("状态：已开始\n")
	} else {
		b.WriteString("状态：Lobby 等待中\n")
	}

	b.WriteString("\n")
	b.WriteString(hudLabelStyle.Render("Players"))
	b.WriteByte('\n')
	if len(m.lobby.Players) == 0 {
		b.WriteString(menuHelpStyle.Render("正在等待 Lobby snapshot..."))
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

func startHostCmd(port int, nickname string) tea.Cmd {
	return func() tea.Msg {
		host, err := lan.StartHost(port, nickname)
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
