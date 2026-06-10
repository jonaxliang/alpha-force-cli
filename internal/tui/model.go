package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"alpha-force-cli/internal/config"
	"alpha-force-cli/internal/game"
	"alpha-force-cli/internal/lan"
)

const (
	appLogo = "黒猫 ◈"
)

var (
	menuTitleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#F8FAFC")).
			Background(lipgloss.Color("#2563EB")).
			Bold(true).
			Padding(0, 2)
	menuSubtitleStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#67E8F9")).
				Bold(true)
	menuPanelStyle = lipgloss.NewStyle().
			Width(78).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#38BDF8")).
			Background(lipgloss.Color("#111827")).
			Padding(2, 4)
	pagePanelStyle = lipgloss.NewStyle().
			Width(78).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#22D3EE")).
			Background(lipgloss.Color("#0F172A")).
			Padding(2, 4)
	menuSectionStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FACC15")).
				Bold(true)
	menuActiveItemStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#0F172A")).
				Background(lipgloss.Color("#FACC15")).
				Bold(true).
				Padding(0, 1)
	menuItemStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E5E7EB")).
			Padding(0, 1)
	menuMetaStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#A7F3D0"))
	menuStatusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FDE68A"))
	menuWarningStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FDBA74"))
	menuHelpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#94A3B8"))
	appHeaderStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#F8FAFC")).
			Background(lipgloss.Color("#111827")).
			Bold(true).
			Padding(0, 1)
	appLogoStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#020617")).
			Background(lipgloss.Color("#FACC15")).
			Bold(true).
			Padding(0, 1)
	hudTitleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E0F2FE")).
			Background(lipgloss.Color("#0369A1")).
			Bold(true).
			Padding(0, 1)
	hudLabelStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#67E8F9")).
			Bold(true)
	hudGoodStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#86EFAC"))
	hudWarnStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FDE68A")).
			Bold(true)
	hudBadStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FCA5A5")).
			Bold(true)
	countdownBannerStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#020617")).
				Background(lipgloss.Color("#FACC15")).
				Bold(true).
				Padding(0, 2)
	hudMutedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#94A3B8"))
	dashboardMapTitleStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#38BDF8")).
				Bold(true)
	dashboardPlayerTitleStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("#22D3EE")).
					Bold(true)
	dashboardAlertsTitleStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("#FACC15")).
					Bold(true)
	dashboardCombatTitleStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("#FB923C")).
					Bold(true)
	dashboardEventsTitleStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("#C084FC")).
					Bold(true)
	dashboardControlsTitleStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("#86EFAC")).
					Bold(true)
)

type screen int

const (
	screenMenu screen = iota
	screenFirstRunNickname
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
	host    *lan.Host
	state   lan.LobbyState
	lanIPv4 string
	err     error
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
	settings  config.Settings
	appConfig config.AppConfig
	warnings  []string

	screen              screen
	menuCursor          int
	settingsCursor      int
	status              string
	input               textinput.Model
	match               *game.Match
	host                *lan.Host
	client              *lan.Client
	lobby               lan.LobbyState
	lobbyRole           string
	lobbyGeneration     int
	hostLANIPv4         string
	joinHost            string
	onlineSnapshot      *game.OnlineSnapshot
	onlineLocalID       string
	countdownBellSecond int

	width  int
	height int
}

func NewModel(settings config.Settings, warnings []string) Model {
	return NewModelWithConfig(settings, warnings, config.DefaultAppConfig())
}

func NewModelWithConfig(settings config.Settings, warnings []string, appConfig config.AppConfig) Model {
	input := textinput.New()
	configureTextInput(&input, 32)
	appConfig = config.NormalizeAppConfig(appConfig)
	screen := screenMenu
	status := "选择模式，或打开本地设置。"
	if !settings.SetupComplete {
		input.SetValue(settings.Nickname)
		input.CursorEnd()
		input.Focus()
		screen = screenFirstRunNickname
		status = "首次启动，请先设置本机玩家昵称。"
	}

	return Model{
		settings:            settings,
		appConfig:           appConfig,
		warnings:            warnings,
		screen:              screen,
		status:              status,
		input:               input,
		countdownBellSecond: -1,
	}
}

func configureTextInput(input *textinput.Model, limit int) {
	input.Prompt = "> "
	input.CharLimit = limit
	input.TextStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#F8FAFC")).Bold(true)
	input.PromptStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#86EFAC")).Bold(true)
	input.PlaceholderStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))
	input.Cursor.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#020617")).Background(lipgloss.Color("#FACC15"))
	input.Cursor.TextStyle = input.TextStyle
	input.SetCursorMode(textinput.CursorStatic)
}

func (m Model) Init() tea.Cmd {
	if m.settings.MouseInput {
		return tea.EnableMouseCellMotion
	}
	return nil
}

func appHeaderTitle() string {
	return appLogoStyle.Render(appLogo) + " " + appHeaderStyle.Render("ALPHA FORCE")
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case saveSettingsMsg:
		if msg.err != nil {
			m.status = "本地设置保存失败：" + msg.err.Error() + "。请检查配置目录权限后重试。"
			return m, nil
		}
		m.status = "本地设置已保存，下次启动会自动加载。"
		return m, nil
	case hostStartedMsg:
		if msg.err != nil {
			m.status = "房间创建失败：" + msg.err.Error() + "。请检查端口是否被占用，或在本地设置中更换默认端口。"
			return m, nil
		}
		m.host = msg.host
		m.client = nil
		m.lobbyRole = lobbyRoleHost
		m.lobbyGeneration++
		m.hostLANIPv4 = msg.lanIPv4
		if m.hostLANIPv4 == "" {
			m.hostLANIPv4 = localLANIPv4()
		}
		m.lobby = msg.state
		m.screen = screenLobby
		if m.hostLANIPv4 != "" {
			m.status = fmt.Sprintf("房间已创建：%s:%d。把这个局域网 IPv4 和端口发给其他玩家。", m.hostLANIPv4, msg.host.Port())
		} else {
			m.status = fmt.Sprintf("房间已创建，端口 %d。未找到局域网 IPv4，请检查网络连接或用系统网络设置查看本机 IP。", msg.host.Port())
		}
		return m, pollLobbyEvents(msg.host.Events(), msg.host.Done(), m.lobbyGeneration)
	case clientJoinedMsg:
		if msg.err != nil {
			m.status = "加入房间失败：" + msg.err.Error() + "。请检查 Host IP、端口，以及 Host 是否已经创建房间。"
			return m, nil
		}
		m.client = msg.client
		m.host = nil
		m.lobbyRole = lobbyRoleClient
		m.lobbyGeneration++
		m.lobby = lan.LobbyState{}
		m.screen = screenLobby
		m.status = "已连接到房间，正在等待 Host Player 开始。"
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
			m.status = "网络消息异常：" + msg.event.Err.Error()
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
			m.status = "Online 对局运行中，正在渲染 Host snapshot。"
			if msg.event.Snapshot.OpeningCountdownRemaining > 0 {
				m.status = "开场倒计时中：先确认你的 ▲ 标识和敌方 ☠ 位置。"
			}
		} else if m.lobbyRole == lobbyRoleHost {
			if m.lobby.Started {
				m.status = "对局已开始，正在等待 Host snapshot。"
			} else {
				m.status = "Lobby 已更新。准备好后按 Enter 或 S 开始。"
			}
		} else {
			if m.lobby.Started {
				m.status = "对局已开始，正在等待 Host snapshot。"
			} else {
				m.status = "Lobby 已更新，正在等待 Host Player 开始。"
			}
		}
		cmd := m.pollActiveLobby()
		if msg.event.Snapshot != nil {
			cmd = tea.Batch(cmd, m.openingCountdownBell(msg.event.Snapshot.OpeningCountdownRemaining))
		}
		return m, cmd
	case lobbyClosedMsg:
		if (m.screen == screenLobby || m.screen == screenOnline) && msg.generation == m.lobbyGeneration {
			m.screen = screenMenu
			m.status = "Online 房间已关闭。"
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
		case screenFirstRunNickname, screenEditNickname, screenEditPort, screenJoinHost, screenJoinPort:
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
		m.match.Tick(m.soloTickInterval())
		if m.match.Outcome() != game.OutcomeActive {
			m.status = soloOutcomeStatus(m.match.Outcome())
			return m, nil
		}
		if m.match.OpeningCountdownRemaining() > 0 {
			m.status = "开场倒计时中：先确认你的 ▲ 标识和敌方 ☠ 位置。"
		}
		return m, tea.Batch(soloTickCmd(m.soloTickInterval()), m.openingCountdownBell(m.match.OpeningCountdownRemaining()))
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
		return "Host 在对局中断开连接。Online 房间已结束；按 Esc 返回主菜单。"
	}
	return "Host 在对局开始前断开连接。Lobby 已关闭；按 Esc 返回主菜单。"
}

func (m Model) View() string {
	if m.isTooSmall() {
		return m.resizeView()
	}

	if m.screen == screenMenu {
		return m.menuView()
	}
	if m.screen == screenFirstRunNickname {
		return m.panelView(m.editorView("首次设置", "玩家昵称", "输入 1-32 个字符的玩家昵称；之后可在本地设置中修改。"))
	}
	if m.screen == screenSettings {
		return m.panelView(m.settingsView())
	}
	if m.screen == screenEditNickname {
		return m.panelView(m.editorView("本地设置", "当前昵称", "输入 1-32 个字符的玩家昵称。"))
	}
	if m.screen == screenEditPort {
		return m.panelView(m.editorView("本地设置", "默认端口", "输入 1-65535 之间的 LAN 房间端口。"))
	}
	if m.screen == screenJoinHost {
		return m.panelView(m.editorView("加入房间", "Host IP", "输入 Host Player 的局域网 IP，例如 192.168.1.20。"))
	}
	if m.screen == screenJoinPort {
		return m.panelView(m.editorView("加入房间", "Host Port", "确认 Host Player 开放的 LAN 房间端口。"))
	}
	if m.screen == screenLobby {
		return m.panelView(m.lobbyView())
	}

	var b strings.Builder
	b.WriteString(appHeaderTitle())
	b.WriteByte('\n')
	b.WriteString(menuSubtitleStyle.Render("战术地图 / 半实时 PvPvE"))
	b.WriteString("\n\n")

	if len(m.warnings) > 0 {
		for _, warning := range m.warnings {
			b.WriteString("! ")
			b.WriteString(warning)
			b.WriteByte('\n')
		}
		b.WriteByte('\n')
	}

	switch m.screen {
	case screenSolo:
		b.WriteString(m.soloView())
	case screenOnline:
		b.WriteString(m.onlineView())
	}

	b.WriteString("\n\n")
	b.WriteString(m.status)
	b.WriteString("\n\n")
	if m.screen == screenSolo {
		b.WriteString(dashboardControlsTitleStyle.Render("CONTROLS / 操作"))
		b.WriteString("  ")
		b.WriteString(hudGoodStyle.Render("WASD 移动  Q/E 瞄准  Space/F fire 开火  R reload 装弹  Esc 返回主菜单  Ctrl+C 退出"))
	} else if m.screen == screenOnline {
		b.WriteString(dashboardControlsTitleStyle.Render("CONTROLS / 操作"))
		b.WriteString("  ")
		b.WriteString(hudGoodStyle.Render("WASD 移动  Q/E 瞄准  Space/F fire 开火  R reload 装弹  Esc 离开房间  Ctrl+C 退出"))
	} else if m.screen == screenLobby {
		b.WriteString("操作：Host 按 Enter 或 S 开始，Esc 返回主菜单，Ctrl+C 退出。")
	} else {
		b.WriteString("操作：↑/↓ 或 j/k 移动选择，Enter 确认，Esc 返回，Q 退出。")
	}
	view := b.String()
	if m.screen == screenSolo || m.screen == screenOnline {
		return centerBlock(view, m.width)
	}
	return view
}

func (m Model) panelView(body string) string {
	var b strings.Builder
	b.WriteString(appHeaderTitle())
	b.WriteByte('\n')
	b.WriteString(menuSubtitleStyle.Render("战术终端 / LAN PvPvE"))
	b.WriteString("\n\n")
	if len(m.warnings) > 0 {
		for _, warning := range m.warnings {
			b.WriteString(menuWarningStyle.Render("! " + warning))
			b.WriteByte('\n')
		}
		b.WriteByte('\n')
	}
	b.WriteString(body)
	b.WriteString("\n\n")
	b.WriteString(menuStatusStyle.Render(m.status))
	b.WriteString("\n\n")
	b.WriteString(menuHelpStyle.Render(m.panelHelp()))

	panel := pagePanelStyle.Render(b.String())
	if m.width <= 0 || m.height <= 0 {
		return panel
	}
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, panel)
}

func (m Model) panelHelp() string {
	switch m.screen {
	case screenLobby:
		if m.lobbyRole == lobbyRoleHost {
			return "Enter/S 开始对局    Esc 关闭房间    Ctrl+C 退出"
		}
		return "等待 Host Player 开始    Esc 返回主菜单    Ctrl+C 退出"
	case screenFirstRunNickname:
		return "Enter 保存并进入主菜单    Ctrl+C 退出"
	case screenEditNickname, screenEditPort, screenJoinHost, screenJoinPort:
		return "Enter 确认    Esc 取消"
	default:
		return "↑/↓ 或 j/k 选择    Enter 确认    Esc 返回    Q 退出"
	}
}

func centerBlock(view string, width int) string {
	if width <= 0 {
		return view
	}
	lines := strings.Split(view, "\n")
	blockWidth := 0
	for _, line := range lines {
		if lineWidth := lipgloss.Width(line); lineWidth > blockWidth {
			blockWidth = lineWidth
		}
	}
	if blockWidth >= width {
		return view
	}

	padding := strings.Repeat(" ", (width-blockWidth)/2)
	for i, line := range lines {
		if line == "" {
			continue
		}
		lines[i] = padding + line
	}
	return strings.Join(lines, "\n")
}

func (m Model) useCompactMatchMap() bool {
	return m.width > 0 && m.width <= m.appConfig.TUI.MinWidth
}

func (m Model) matchMapCellWidth() int {
	if m.useCompactMatchMap() {
		return compactTacticalCellWidth
	}
	if m.width >= 190 {
		return expandedTacticalCellWidth
	}
	return tacticalCellWidth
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
			m.status = "开场倒计时中：先确认你的 ▲ 标识和敌方 ☠ 位置。"
			return m, tea.Batch(soloTickCmd(m.soloTickInterval()), m.openingCountdownBell(m.match.OpeningCountdownRemaining()))
		case "Create Room":
			m.status = fmt.Sprintf("正在端口 %d 创建房间...", m.settings.DefaultPort)
			return m, startHostCmd(m.settings.DefaultPort, m.settings.Nickname)
		case "Join Room":
			m.startEditor(screenJoinHost, "127.0.0.1", 64)
		case "Local Settings":
			m.screen = screenSettings
			m.status = "编辑昵称、默认端口或鼠标输入偏好。"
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
		m.status = "已返回主菜单。"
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
		case "Reset Settings":
			disableMouse := m.settings.MouseInput
			m.settings = config.DefaultSettings()
			m.settings.SetupComplete = false
			m.settingsCursor = 0
			m.startEditor(screenFirstRunNickname, m.settings.Nickname, 32)
			m.status = "配置已重置，请重新确认本机玩家昵称。"
			if disableMouse {
				return m, tea.Batch(tea.DisableMouse, saveSettings(m.settings))
			}
			return m, saveSettings(m.settings)
		case "Back":
			m.screen = screenMenu
			m.status = "已返回主菜单。"
		}
	}
	return m, nil
}

func (m Model) updateEditor(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		if m.screen == screenFirstRunNickname {
			m.status = "首次启动需要确认本机玩家昵称；也可以按 Ctrl+C 退出。"
			return m, nil
		}
		m.input.Blur()
		if m.screen == screenJoinHost || m.screen == screenJoinPort {
			m.screen = screenMenu
		} else {
			m.screen = screenSettings
		}
		m.status = "已取消编辑。"
		return m, nil
	case "enter":
		value := strings.TrimSpace(m.input.Value())
		switch m.screen {
		case screenFirstRunNickname:
			if value == "" {
				m.status = "昵称不能为空，请输入 1-32 个字符。"
				return m, nil
			}
			m.settings.Nickname = value
			m.settings.SetupComplete = true
			m.input.Blur()
			m.screen = screenMenu
			m.status = "昵称已保存。现在可以选择 Solo Mode 或 Online Room Mode。"
			return m, saveSettings(m.settings)
		case screenEditNickname:
			if value == "" {
				m.status = "昵称不能为空，请输入 1-32 个字符。"
				return m, nil
			}
			m.settings.Nickname = value
			m.input.Blur()
			m.screen = screenSettings
			m.status = "昵称已更新。选择保存设置后会持久化。"
			return m, nil
		case screenEditPort:
			port, err := strconv.Atoi(value)
			if err != nil || port <= 0 || port > 65535 {
				m.status = "默认端口必须是 1 到 65535 之间的数字。"
				return m, nil
			}
			m.settings.DefaultPort = port
			m.input.Blur()
			m.screen = screenSettings
			m.status = "默认端口已更新。选择保存设置后会持久化。"
			return m, nil
		case screenJoinHost:
			if value == "" {
				m.status = "必须输入 Host IP。请输入 Host Player 的局域网 IP，例如 192.168.1.20。"
				return m, nil
			}
			m.joinHost = value
			m.startEditor(screenJoinPort, strconv.Itoa(m.settings.DefaultPort), 5)
			return m, nil
		case screenJoinPort:
			port, err := strconv.Atoi(value)
			if err != nil || port <= 0 || port > 65535 {
				m.status = "Host 端口必须是 1 到 65535 之间的数字。"
				return m, nil
			}
			m.input.Blur()
			m.status = fmt.Sprintf("正在连接 %s:%d...", m.joinHost, port)
			return m, joinRoomCmd(m.joinHost, port, m.settings.Nickname)
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m *Model) startEditor(next screen, value string, limit int) {
	configureTextInput(&m.input, limit)
	m.input.SetValue(value)
	m.input.CursorEnd()
	m.input.Focus()
	m.screen = next
	m.status = "按 Enter 确认，按 Esc 取消。"
}

func (m Model) menuView() string {
	items := []struct {
		label string
		desc  string
	}{
		{label: "单人模式", desc: "离线进入预设地图，对抗电脑敌人"},
		{label: "创建房间", desc: fmt.Sprintf("作为 Host 在端口 %d 开启 LAN 房间", m.settings.DefaultPort)},
		{label: "加入房间", desc: "输入 Host IP 和端口，加入局域网房间"},
		{label: "本地设置", desc: "修改昵称、端口和鼠标输入偏好"},
		{label: "退出", desc: "关闭 Alpha Force"},
	}

	var b strings.Builder
	b.WriteString(appHeaderTitle())
	b.WriteByte('\n')
	b.WriteString(menuSubtitleStyle.Render("战术终端 / LAN PvPvE"))
	b.WriteString("\n\n")
	if len(m.warnings) > 0 {
		for _, warning := range m.warnings {
			b.WriteString(menuWarningStyle.Render("! " + warning))
			b.WriteByte('\n')
		}
		b.WriteByte('\n')
	}
	b.WriteString(menuSectionStyle.Render("主菜单"))
	b.WriteString("\n\n")
	for i, item := range items {
		active := i == m.menuCursor
		cursor := "  "
		if active {
			cursor = "▶ "
		}
		row := fmt.Sprintf("%s%s  %s", cursor, padMenuLabel(item.label), item.desc)
		if active {
			b.WriteString(menuActiveItemStyle.Render(row))
		} else {
			b.WriteString(menuItemStyle.Render(row))
		}
		b.WriteByte('\n')
	}
	b.WriteString("\n")
	b.WriteString(menuMetaStyle.Render(fmt.Sprintf("当前玩家：%s   默认端口：%d   鼠标输入：%s", m.settings.Nickname, m.settings.DefaultPort, onOffCN(m.settings.MouseInput))))
	b.WriteString("\n\n")
	b.WriteString(menuStatusStyle.Render(m.status))
	b.WriteString("\n\n")
	b.WriteString(menuHelpStyle.Render("↑/↓ 或 j/k 选择    Enter 确认    Esc 返回    Q 退出"))

	panel := menuPanelStyle.Render(b.String())
	if m.width <= 0 || m.height <= 0 {
		return panel
	}
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, panel)
}

func (m Model) settingsView() string {
	rows := []string{
		"当前昵称: " + m.settings.Nickname,
		fmt.Sprintf("默认端口: %d", m.settings.DefaultPort),
		"鼠标输入: " + onOffCN(m.settings.MouseInput),
		"保存设置",
		"重置配置",
		"返回",
	}

	var b strings.Builder
	b.WriteString(menuSectionStyle.Render("本地设置"))
	b.WriteString("\n")
	b.WriteString(menuHelpStyle.Render("调整本机玩家资料和 LAN 默认参数。"))
	b.WriteString("\n\n")
	for i, item := range rows {
		row := cursorPrefix(i == m.settingsCursor) + item
		if i == m.settingsCursor {
			b.WriteString(menuActiveItemStyle.Render(row))
		} else {
			b.WriteString(menuItemStyle.Render(row))
		}
		b.WriteByte('\n')
	}
	return strings.TrimRight(b.String(), "\n")
}

func (m Model) editorView(section, field, help string) string {
	var b strings.Builder
	b.WriteString(menuSectionStyle.Render(section))
	b.WriteString("\n")
	b.WriteString(menuHelpStyle.Render(help))
	b.WriteString("\n\n")
	b.WriteString(menuMetaStyle.Render(field))
	b.WriteByte('\n')
	b.WriteString(m.input.View())
	b.WriteString("\n")
	b.WriteString(menuMetaStyle.Render("当前输入："))
	b.WriteString(hudGoodStyle.Render(m.input.Value()))
	return b.String()
}

func (m Model) resizeView() string {
	return fmt.Sprintf(
		"请调整终端尺寸\n\nAlpha Force 至少需要 %dx%d 个终端字符单元。\n当前尺寸：%dx%d。\n\n按 q 退出。",
		m.appConfig.TUI.MinWidth,
		m.appConfig.TUI.MinHeight,
		m.width,
		m.height,
	)
}

func (m Model) isTooSmall() bool {
	return m.width > 0 && m.height > 0 && (m.width < m.appConfig.TUI.MinWidth || m.height < m.appConfig.TUI.MinHeight)
}

func menuItems() []string {
	return []string{"Solo Mode", "Create Room", "Join Room", "Local Settings", "Quit"}
}

func settingsItems() []string {
	return []string{"Nickname", "Default Port", "Mouse Input", "Save Settings", "Reset Settings", "Back"}
}

func padMenuLabel(label string) string {
	const labelColumnWidth = 14
	padding := labelColumnWidth - lipgloss.Width(label)
	if padding <= 0 {
		return label
	}
	return label + strings.Repeat(" ", padding)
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

func onOffCN(value bool) string {
	if value {
		return "开启"
	}
	return "关闭"
}

func localDamageAlert(localName string, health int, events []string) string {
	if hits, damage := damageSummaryFromEvents(localName, events); hits > 0 {
		return fmt.Sprintf("受到攻击：%d 次 / -%d HP", hits, damage)
	}
	if health < game.StartingHealth {
		return fmt.Sprintf("当前受伤：已损失 %d HP", game.StartingHealth-health)
	}
	return ""
}

func damageSummaryFromEvents(localName string, events []string) (int, int) {
	if localName == "" {
		return 0, 0
	}
	hits := 0
	total := 0
	for _, event := range events {
		amount := ""
		if index := strings.Index(event, " 命中 "+localName+"，造成 "); index >= 0 {
			amount = strings.TrimSpace(event[index+len(" 命中 "+localName+"，造成 "):])
			amount = strings.TrimSuffix(amount, "伤害。")
			amount = strings.TrimSpace(amount)
		} else if index := strings.Index(event, " hit "+localName+" for "); index >= 0 {
			amount = strings.TrimSpace(event[index+len(" hit "+localName+" for "):])
			amount = strings.TrimRight(amount, ".")
		} else {
			continue
		}
		damage, err := strconv.Atoi(amount)
		if err == nil && damage > 0 {
			hits++
			total += damage
		}
	}
	return hits, total
}

func soloOutcomeBanner(outcome game.Outcome) string {
	switch outcome {
	case game.OutcomeVictory:
		return "!!! 对局结束：胜利 !!!"
	case game.OutcomeFailure:
		return "!!! 对局结束：失败 !!!"
	default:
		return ""
	}
}

func onlineOutcomeBanner(snapshot game.OnlineSnapshot, localID string) string {
	if snapshot.Outcome == game.OutcomeActive {
		return ""
	}

	result := "失败"
	if snapshot.Outcome == game.OutcomeVictory && (snapshot.WinnerID == "" || snapshot.WinnerID == localID) {
		result = "胜利"
	}
	if snapshot.WinnerName != "" {
		return fmt.Sprintf("!!! 对局结束：%s | 获胜者：%s !!!", result, snapshot.WinnerName)
	}
	return "!!! 对局结束：" + result + " !!!"
}

func styleEvent(event string) string {
	lower := strings.ToLower(event)
	switch {
	case strings.Contains(event, "淘汰") || strings.Contains(event, "失败") || strings.Contains(event, "断线") ||
		strings.Contains(lower, "failed") || strings.Contains(lower, "eliminated") || strings.Contains(lower, "disconnected"):
		return hudBadStyle.Render(event)
	case strings.Contains(event, "命中") || strings.Contains(lower, "hit "):
		return hudWarnStyle.Render(event)
	case strings.Contains(event, "胜利") || strings.Contains(event, "获胜") || strings.Contains(lower, "complete") || strings.Contains(lower, "wins"):
		return hudGoodStyle.Render(event)
	case strings.Contains(event, "阻挡") || strings.Contains(lower, "blocked"):
		return hudMutedStyle.Render(event)
	default:
		return event
	}
}

func saveSettings(settings config.Settings) tea.Cmd {
	return func() tea.Msg {
		return saveSettingsMsg{err: config.Save(settings)}
	}
}
