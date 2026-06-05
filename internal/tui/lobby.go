package tui

import (
	"fmt"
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
	b.WriteString("Lobby\n\n")

	if m.lobbyRole == lobbyRoleHost {
		b.WriteString("Role: Host Player\n")
		if m.host != nil {
			b.WriteString(fmt.Sprintf("Port: %d\n", m.host.Port()))
		}
		b.WriteString("Start: Enter or S\n")
	} else {
		b.WriteString("Role: Joining Player\n")
		b.WriteString("Start: Only the Host Player can start\n")
	}

	if m.lobby.Started {
		b.WriteString("State: Started\n")
	} else {
		b.WriteString("State: Waiting in Lobby\n")
	}

	b.WriteString("\nPlayers\n")
	b.WriteString("-------\n")
	if len(m.lobby.Players) == 0 {
		b.WriteString("Waiting for lobby snapshot...\n")
		return b.String()
	}
	for _, player := range m.lobby.Players {
		name := player.Nickname
		if player.Host {
			name += " (Host)"
		}
		b.WriteString("- ")
		b.WriteString(name)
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
			host: host,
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
	m.onlineSnapshot = nil
	m.onlineLocalID = ""
}
