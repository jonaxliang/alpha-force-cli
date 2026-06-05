package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"alpha-force-cli/internal/config"
	"alpha-force-cli/internal/game"
	lan "alpha-force-cli/internal/net"
)

const (
	minWidth  = 100
	minHeight = 32
)

type screen int

const (
	screenMenu screen = iota
	screenSettings
	screenEditNickname
	screenEditPort
	screenSolo
	screenJoinHost
	screenJoinPort
	screenLobby
	screenOnline
)

const (
	lobbyRoleHost   = "host"
	lobbyRoleClient = "client"
)

type saveSettingsMsg struct {
	err error
}

type hostStartedMsg struct {
	host  *lan.Host
	state lan.LobbyState
	err   error
}

type clientJoinedMsg struct {
	client *lan.Client
	err    error
}

type lobbyEventMsg struct {
	event      lan.Event
	generation int
}

type lobbyClosedMsg struct {
	generation int
}

type Model struct {
	settings config.Settings
	warnings []string

	screen          screen
	menuCursor      int
	settingsCursor  int
	status          string
	input           textinput.Model
	match           *game.Match
	host            *lan.Host
	client          *lan.Client
	lobby           lan.LobbyState
	lobbyRole       string
	lobbyGeneration int
	joinHost        string
	onlineSnapshot  *game.OnlineSnapshot
	onlineLocalID   string

	width  int
	height int
}

func NewModel(settings config.Settings, warnings []string) Model {
	input := textinput.New()
	input.Prompt = "> "
	input.CharLimit = 32

	return Model{
		settings: settings,
		warnings: warnings,
		screen:   screenMenu,
		status:   "Select a mode or open Local Settings.",
		input:    input,
	}
}

func (m Model) Init() tea.Cmd {
	if m.settings.MouseInput {
		return tea.EnableMouseCellMotion
	}
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case saveSettingsMsg:
		if msg.err != nil {
			m.status = "Could not save settings: " + msg.err.Error()
			return m, nil
		}
		m.status = "Settings saved. They will be loaded next time Alpha Force starts."
		return m, nil
	case hostStartedMsg:
		if msg.err != nil {
			m.status = "Could not create room: " + msg.err.Error() + ". Check that the port is free or change Default Port in Local Settings."
			return m, nil
		}
		m.host = msg.host
		m.client = nil
		m.lobbyRole = lobbyRoleHost
		m.lobbyGeneration++
		m.lobby = msg.state
		m.screen = screenLobby
		m.status = fmt.Sprintf("Room created on port %d. Share your LAN IP and port with other players.", msg.host.Port())
		return m, pollLobbyEvents(msg.host.Events(), msg.host.Done(), m.lobbyGeneration)
	case clientJoinedMsg:
		if msg.err != nil {
			m.status = "Could not join room: " + msg.err.Error() + ". Check the Host IP, port, and that the Host has created a room."
			return m, nil
		}
		m.client = msg.client
		m.host = nil
		m.lobbyRole = lobbyRoleClient
		m.lobbyGeneration++
		m.lobby = lan.LobbyState{}
		m.screen = screenLobby
		m.status = "Connected to room. Waiting for the Host Player to start."
		return m, pollLobbyEvents(msg.client.Events(), msg.client.Done(), m.lobbyGeneration)
	case lobbyEventMsg:
		if (m.screen != screenLobby && m.screen != screenOnline) || msg.generation != m.lobbyGeneration {
			return m, nil
		}
		if msg.event.Err != nil {
			if m.lobbyRole == lobbyRoleClient && isHostDisconnectedError(msg.event.Err) {
				m.status = m.hostDisconnectedStatus()
				if m.client != nil {
					m.client.Close()
					m.client = nil
				}
				m.lobbyGeneration++
				return m, nil
			}
			m.status = "Network message: " + msg.event.Err.Error()
			return m, m.pollActiveLobby()
		}
		if msg.event.State.Players != nil {
			m.lobby = msg.event.State
			if msg.event.State.SelfID != "" {
				m.onlineLocalID = msg.event.State.SelfID
			}
		}
		if msg.event.Snapshot != nil {
			m.onlineSnapshot = msg.event.Snapshot
			if m.onlineLocalID == "" {
				m.onlineLocalID = "host"
			}
			m.screen = screenOnline
			m.status = "Online match running. Rendering Host snapshots."
		} else if m.lobbyRole == lobbyRoleHost {
			if m.lobby.Started {
				m.status = "Match started. Waiting for Host snapshot."
			} else {
				m.status = "Lobby updated. Press Enter or S to start when ready."
			}
		} else {
			if m.lobby.Started {
				m.status = "Match started. Waiting for Host snapshot."
			} else {
				m.status = "Lobby updated. Waiting for the Host Player to start."
			}
		}
		return m, m.pollActiveLobby()
	case lobbyClosedMsg:
		if (m.screen == screenLobby || m.screen == screenOnline) && msg.generation == m.lobbyGeneration {
			m.screen = screenMenu
			m.status = "Online room closed."
		}
		return m, nil
	case tea.KeyMsg:
		if m.isTooSmall() {
			switch msg.String() {
			case "ctrl+c", "q":
				return m, tea.Quit
			default:
				return m, nil
			}
		}

		switch m.screen {
		case screenMenu:
			return m.updateMenu(msg)
		case screenSettings:
			return m.updateSettings(msg)
		case screenEditNickname, screenEditPort, screenJoinHost, screenJoinPort:
			return m.updateEditor(msg)
		case screenSolo:
			return m.updateSolo(msg)
		case screenLobby:
			return m.updateLobby(msg)
		case screenOnline:
			return m.updateOnline(msg)
		default:
			return m, nil
		}
	case soloTickMsg:
		if m.screen != screenSolo || m.match == nil {
			return m, nil
		}
		m.match.Tick(soloTickInterval)
		if m.match.Outcome() != game.OutcomeActive {
			m.status = soloOutcomeStatus(m.match.Outcome())
			return m, nil
		}
		return m, soloTickCmd()
	case tea.MouseMsg:
		if !m.isTooSmall() && m.screen == screenSolo && m.settings.MouseInput {
			return m.updateSoloMouse(msg)
		}
		return m, nil
	default:
		return m, nil
	}
}

func isHostDisconnectedError(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(strings.ToLower(err.Error()), "host disconnected")
}

func (m Model) hostDisconnectedStatus() string {
	if m.screen == screenOnline || m.onlineSnapshot != nil || m.lobby.Started {
		return "Host disconnected during the match. The online room has ended; press Esc to return to the main menu."
	}
	return "Host disconnected before the match started. The lobby is closed; press Esc to return to the main menu."
}

func (m Model) View() string {
	if m.isTooSmall() {
		return m.resizeView()
	}

	var b strings.Builder
	b.WriteString("Alpha Force\n")
	b.WriteString("===========\n\n")

	if len(m.warnings) > 0 {
		for _, warning := range m.warnings {
			b.WriteString("! ")
			b.WriteString(warning)
			b.WriteByte('\n')
		}
		b.WriteByte('\n')
	}

	switch m.screen {
	case screenMenu:
		b.WriteString(m.menuView())
	case screenSettings:
		b.WriteString(m.settingsView())
	case screenEditNickname:
		b.WriteString(m.editorView("Nickname", "Enter your local player nickname."))
	case screenEditPort:
		b.WriteString(m.editorView("Default Port", "Enter the default LAN room port."))
	case screenSolo:
		b.WriteString(m.soloView())
	case screenJoinHost:
		b.WriteString(m.editorView("Host IP", "Enter the Host Player LAN IP address."))
	case screenJoinPort:
		b.WriteString(m.editorView("Host Port", "Enter the Host Player LAN room port."))
	case screenLobby:
		b.WriteString(m.lobbyView())
	case screenOnline:
		b.WriteString(m.onlineView())
	}

	b.WriteString("\n\n")
	b.WriteString(m.status)
	b.WriteString("\n\n")
	if m.screen == screenSolo {
		b.WriteString("Controls: WASD move, Q/E aim, Space/F fire, R reload, mouse aim when enabled, esc back to menu, ctrl+c quit.")
	} else if m.screen == screenOnline {
		b.WriteString("Controls: WASD move, Q/E aim, Space/F fire, R reload, esc closes online room, ctrl+c quit.")
	} else if m.screen == screenLobby {
		b.WriteString("Controls: host presses Enter or S to start, esc returns to menu, ctrl+c quits.")
	} else {
		b.WriteString("Controls: up/down or j/k to move, enter to select, esc to go back, q to quit.")
	}
	return b.String()
}

func (m Model) updateMenu(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "up", "k":
		m.menuCursor = moveCursor(m.menuCursor, -1, len(menuItems()))
	case "down", "j":
		m.menuCursor = moveCursor(m.menuCursor, 1, len(menuItems()))
	case "enter":
		switch menuItems()[m.menuCursor] {
		case "Solo Mode":
			m.match = game.NewSoloMatch(m.settings.Nickname)
			m.screen = screenSolo
			m.status = "Solo match started."
			return m, soloTickCmd()
		case "Create Room":
			m.status = fmt.Sprintf("Creating room on port %d...", m.settings.DefaultPort)
			return m, startHostCmd(m.settings.DefaultPort, m.settings.Nickname)
		case "Join Room":
			m.startEditor(screenJoinHost, "127.0.0.1", 64)
		case "Local Settings":
			m.screen = screenSettings
			m.status = "Edit nickname, default port, or mouse input preference."
		case "Quit":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m Model) updateSettings(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "esc", "left", "h":
		m.screen = screenMenu
		m.status = "Back at main menu."
	case "up", "k":
		m.settingsCursor = moveCursor(m.settingsCursor, -1, len(settingsItems()))
	case "down", "j":
		m.settingsCursor = moveCursor(m.settingsCursor, 1, len(settingsItems()))
	case "enter":
		switch settingsItems()[m.settingsCursor] {
		case "Nickname":
			m.startEditor(screenEditNickname, m.settings.Nickname, 32)
		case "Default Port":
			m.startEditor(screenEditPort, strconv.Itoa(m.settings.DefaultPort), 5)
		case "Mouse Input":
			m.settings.MouseInput = !m.settings.MouseInput
			if m.settings.MouseInput {
				m.status = "Mouse input preference enabled."
				return m, tea.EnableMouseCellMotion
			}
			m.status = "Mouse input preference disabled."
			return m, tea.DisableMouse
		case "Save Settings":
			m.status = "Saving settings..."
			return m, saveSettings(m.settings)
		case "Back":
			m.screen = screenMenu
			m.status = "Back at main menu."
		}
	}
	return m, nil
}

func (m Model) updateEditor(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.input.Blur()
		if m.screen == screenJoinHost || m.screen == screenJoinPort {
			m.screen = screenMenu
		} else {
			m.screen = screenSettings
		}
		m.status = "Edit cancelled."
		return m, nil
	case "enter":
		value := strings.TrimSpace(m.input.Value())
		switch m.screen {
		case screenEditNickname:
			if value == "" {
				m.status = "Nickname cannot be empty."
				return m, nil
			}
			m.settings.Nickname = value
			m.input.Blur()
			m.screen = screenSettings
			m.status = "Nickname updated. Choose Save Settings to persist it."
			return m, nil
		case screenEditPort:
			port, err := strconv.Atoi(value)
			if err != nil || port <= 0 || port > 65535 {
				m.status = "Default port must be a number from 1 to 65535."
				return m, nil
			}
			m.settings.DefaultPort = port
			m.input.Blur()
			m.screen = screenSettings
			m.status = "Default port updated. Choose Save Settings to persist it."
			return m, nil
		case screenJoinHost:
			if value == "" {
				m.status = "Host IP is required. Enter the Host Player LAN IP, for example 192.168.1.20."
				return m, nil
			}
			m.joinHost = value
			m.startEditor(screenJoinPort, strconv.Itoa(m.settings.DefaultPort), 5)
			return m, nil
		case screenJoinPort:
			port, err := strconv.Atoi(value)
			if err != nil || port <= 0 || port > 65535 {
				m.status = "Host port must be a number from 1 to 65535."
				return m, nil
			}
			m.input.Blur()
			m.status = fmt.Sprintf("Connecting to %s:%d...", m.joinHost, port)
			return m, joinRoomCmd(m.joinHost, port, m.settings.Nickname)
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m *Model) startEditor(next screen, value string, limit int) {
	m.input.SetValue(value)
	m.input.CursorEnd()
	m.input.CharLimit = limit
	m.input.Focus()
	m.screen = next
	m.status = "Press enter to accept or esc to cancel."
}

func (m Model) menuView() string {
	var b strings.Builder
	b.WriteString("Main Menu\n\n")
	for i, item := range menuItems() {
		b.WriteString(cursorPrefix(i == m.menuCursor))
		b.WriteString(item)
		b.WriteByte('\n')
	}
	b.WriteString("\nCurrent player: ")
	b.WriteString(m.settings.Nickname)
	return b.String()
}

func (m Model) settingsView() string {
	rows := []string{
		"Nickname: " + m.settings.Nickname,
		fmt.Sprintf("Default Port: %d", m.settings.DefaultPort),
		"Mouse Input: " + onOff(m.settings.MouseInput),
		"Save Settings",
		"Back",
	}

	var b strings.Builder
	b.WriteString("Local Settings\n\n")
	for i, item := range rows {
		b.WriteString(cursorPrefix(i == m.settingsCursor))
		b.WriteString(item)
		b.WriteByte('\n')
	}
	return b.String()
}

func (m Model) editorView(title, help string) string {
	var b strings.Builder
	b.WriteString(title)
	b.WriteString("\n\n")
	b.WriteString(help)
	b.WriteString("\n\n")
	b.WriteString(m.input.View())
	return b.String()
}

func (m Model) resizeView() string {
	return fmt.Sprintf(
		"Resize terminal\n\nAlpha Force requires at least %dx%d terminal cells.\nCurrent size: %dx%d.\n\nPress q to quit.",
		minWidth,
		minHeight,
		m.width,
		m.height,
	)
}

func (m Model) isTooSmall() bool {
	return m.width > 0 && m.height > 0 && (m.width < minWidth || m.height < minHeight)
}

func menuItems() []string {
	return []string{"Solo Mode", "Create Room", "Join Room", "Local Settings", "Quit"}
}

func settingsItems() []string {
	return []string{"Nickname", "Default Port", "Mouse Input", "Save Settings", "Back"}
}

func cursorPrefix(active bool) string {
	if active {
		return "> "
	}
	return "  "
}

func moveCursor(cursor, delta, total int) int {
	if total == 0 {
		return 0
	}
	cursor = (cursor + delta) % total
	if cursor < 0 {
		cursor += total
	}
	return cursor
}

func onOff(value bool) string {
	if value {
		return "On"
	}
	return "Off"
}

func saveSettings(settings config.Settings) tea.Cmd {
	return func() tea.Msg {
		return saveSettingsMsg{err: config.Save(settings)}
	}
}
