package tui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/jonaxliang/alpha-force-cli/internal/config"
	"github.com/jonaxliang/alpha-force-cli/internal/game"
	"github.com/jonaxliang/alpha-force-cli/internal/i18n"
	"github.com/jonaxliang/alpha-force-cli/internal/lan"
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
	menuArtStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#38BDF8")).
			Bold(true)
	menuEmblemStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FACC15")).
			Bold(true)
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
	aimLock             bool
	lastMoveDir         game.Direction
	hasLastMoveDir      bool
	lastAimArrow        game.Direction
	lastAimArrowAt      time.Time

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
	settings.Language = i18n.NormalizeLanguage(settings.Language)
	screen := screenMenu
	status := "选择模式，或打开本地设置。"
	if settings.Language.IsEnglish() {
		status = "Choose a mode or open local settings."
	}
	if !settings.SetupComplete {
		input.SetValue(settings.Nickname)
		input.CursorEnd()
		input.Focus()
		screen = screenFirstRunNickname
		status = "首次启动，请先设置本机玩家昵称。"
		if settings.Language.IsEnglish() {
			status = "First launch: set your local player nickname."
		}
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
			m.status = m.tr("本地设置保存失败："+msg.err.Error()+"。请检查配置目录权限后重试。", "Failed to save local settings: "+msg.err.Error()+". Check config directory permissions and retry.")
			return m, nil
		}
		m.status = m.tr("本地设置已保存，下次启动会自动加载。", "Local settings saved. They will load automatically next time.")
		return m, nil
	case hostStartedMsg:
		if msg.err != nil {
			m.status = m.tr("房间创建失败："+msg.err.Error()+"。请检查端口是否被占用，或在本地设置中更换默认端口。", "Failed to create room: "+msg.err.Error()+". Check whether the port is occupied, or change the default port in Settings.")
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
			m.status = fmt.Sprintf(m.tr("房间已创建：%s:%d。把这个局域网 IPv4 和端口发给其他玩家。", "Room created at %s:%d. Share this LAN IPv4 and port with other players."), m.hostLANIPv4, msg.host.Port())
		} else {
			m.status = fmt.Sprintf(m.tr("房间已创建，端口 %d。未找到局域网 IPv4，请检查网络连接或用系统网络设置查看本机 IP。", "Room created on port %d. No LAN IPv4 was found; check your network connection or system network settings."), msg.host.Port())
		}
		return m, pollLobbyEvents(msg.host.Events(), msg.host.Done(), m.lobbyGeneration)
	case clientJoinedMsg:
		if msg.err != nil {
			m.status = m.tr("加入房间失败："+msg.err.Error()+"。请检查 Host IP、端口，以及 Host 是否已经创建房间。", "Failed to join room: "+msg.err.Error()+". Check Host IP, port, and whether the Host has created a room.")
			return m, nil
		}
		m.client = msg.client
		m.host = nil
		m.lobbyRole = lobbyRoleClient
		m.lobbyGeneration++
		m.lobby = lan.LobbyState{}
		m.screen = screenLobby
		m.status = m.tr("已连接到房间，正在等待 Host Player 开始。", "Connected to room. Waiting for the Host Player to start.")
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
			m.status = m.tr("网络消息异常："+msg.event.Err.Error(), "Network message error: "+msg.event.Err.Error())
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
			m.status = m.tr("Online 对局运行中，正在渲染 Host snapshot。", "Online match running. Rendering Host snapshot.")
			if msg.event.Snapshot.OpeningCountdownRemaining > 0 {
				m.status = m.tr("开场倒计时中：先确认你的 ▲ 标识和敌方 ☠ 位置。", "Opening countdown: confirm your ▲ marker and enemy ☠ positions.")
			}
		} else if m.lobbyRole == lobbyRoleHost {
			if m.lobby.Started {
				m.status = m.tr("对局已开始，正在等待 Host snapshot。", "Match started. Waiting for Host snapshot.")
			} else {
				m.status = m.tr("Lobby 已更新。准备好后按 Enter 或 S 开始。", "Lobby updated. Press Enter or S when ready to start.")
			}
		} else {
			if m.lobby.Started {
				m.status = m.tr("对局已开始，正在等待 Host snapshot。", "Match started. Waiting for Host snapshot.")
			} else {
				m.status = m.tr("Lobby 已更新，正在等待 Host Player 开始。", "Lobby updated. Waiting for Host Player to start.")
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
			m.status = m.tr("Online 房间已关闭。", "Online room closed.")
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
			m.status = m.tr("开场倒计时中：先确认你的 ▲ 标识和敌方 ☠ 位置。", "Opening countdown: confirm your ▲ marker and enemy ☠ positions.")
		}
		return m, tea.Batch(soloTickCmd(m.soloTickInterval()), m.openingCountdownBell(m.match.OpeningCountdownRemaining()))
	case tea.MouseMsg:
		if !m.isTooSmall() && m.settings.MouseInput {
			if m.screen == screenSolo {
				return m.updateSoloMouse(msg)
			}
			if m.screen == screenOnline {
				return m.updateOnlineMouse(msg)
			}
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
		return m.tr("Host 在对局中断开连接。Online 房间已结束；按 Esc 返回主菜单。", "Host disconnected during the match. The Online room has ended; press Esc to return to the main menu.")
	}
	return m.tr("Host 在对局开始前断开连接。Lobby 已关闭；按 Esc 返回主菜单。", "Host disconnected before the match started. The Lobby is closed; press Esc to return to the main menu.")
}

func (m Model) View() string {
	if m.isTooSmall() {
		return m.resizeView()
	}

	if m.screen == screenMenu {
		return m.menuView()
	}
	if m.screen == screenFirstRunNickname {
		return m.panelView(m.editorView(m.tr("首次设置", "First Setup"), m.tr("玩家昵称", "Player Nickname"), m.tr("输入 1-32 个字符的玩家昵称；之后可在本地设置中修改。", "Enter a 1-32 character player nickname. You can change it later in Settings.")))
	}
	if m.screen == screenSettings {
		return m.panelView(m.settingsView())
	}
	if m.screen == screenEditNickname {
		return m.panelView(m.editorView(m.tr("本地设置", "Settings"), m.tr("当前昵称", "Current Nickname"), m.tr("输入 1-32 个字符的玩家昵称。", "Enter a 1-32 character player nickname.")))
	}
	if m.screen == screenEditPort {
		return m.panelView(m.editorView(m.tr("本地设置", "Settings"), m.tr("默认端口", "Default Port"), m.tr("输入 1-65535 之间的 LAN 房间端口。", "Enter a LAN room port from 1 to 65535.")))
	}
	if m.screen == screenJoinHost {
		return m.panelView(m.editorView(m.tr("加入房间", "Join Room"), "Host IP", m.tr("输入 Host Player 的局域网 IP，以 Host Lobby 显示为准。", "Enter the Host Player's LAN IP shown in the Host Lobby.")))
	}
	if m.screen == screenJoinPort {
		return m.panelView(m.editorView(m.tr("加入房间", "Join Room"), "Host Port", m.tr("确认 Host Player 开放的 LAN 房间端口。", "Confirm the LAN room port opened by the Host Player.")))
	}
	if m.screen == screenLobby {
		return m.panelView(m.lobbyView())
	}

	var b strings.Builder
	b.WriteString(appHeaderTitle())
	b.WriteByte('\n')
	b.WriteString(menuSubtitleStyle.Render(m.tr("战术地图 / 半实时 PvPvE", "Tactical map / semi-real-time PvPvE")))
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
		b.WriteString(dashboardControlsTitleStyle.Render(m.tr("CONTROLS / 操作", "CONTROLS")))
		b.WriteString("  ")
		if m.useCompactMatchMap() {
			b.WriteString(hudGoodStyle.Render(m.tr("WASD 移动 Shift冲刺 C锁瞄 ↑↓←→/QE瞄准 X侦察 Space/F开火 R装弹 1-5道具 Esc", "WASD move Shift dash C lock Arrows/QE aim X recon Space/F fire R reload 1-5 Esc")))
		} else {
			b.WriteString(hudGoodStyle.Render(m.tr("WASD 移动  Shift+WASD/Z 冲刺  C/Tab 锁瞄  ↑↓←→/QE 瞄准  X 侦察  Space/F 开火  R 装弹  1-5 道具  Esc 返回", "WASD move  Shift+WASD/Z dash  C/Tab aim-lock  Arrows/QE aim  X recon  Space/F fire  R reload  1-5 item  Esc menu")))
		}
	} else if m.screen == screenOnline {
		b.WriteString(dashboardControlsTitleStyle.Render(m.tr("CONTROLS / 操作", "CONTROLS")))
		b.WriteString("  ")
		if m.useCompactMatchMap() {
			b.WriteString(hudGoodStyle.Render(m.tr("WASD 移动 Shift冲刺 C锁瞄 ↑↓←→/QE瞄准 X侦察 Space/F fire R reload 1-5道具 Esc", "WASD move Shift dash C lock Arrows/QE aim X recon Space/F fire R reload 1-5 Esc")))
		} else {
			b.WriteString(hudGoodStyle.Render(m.tr("WASD 移动  Shift+WASD/Z 冲刺  C/Tab 锁瞄  ↑↓←→/QE 瞄准  X 侦察  Space/F fire  R reload  1-5 道具  Esc 离开", "WASD move  Shift+WASD/Z dash  C/Tab aim-lock  Arrows/QE aim  X recon  Space/F fire  R reload  1-5 item  Esc leave")))
		}
	} else if m.screen == screenLobby {
		b.WriteString(m.tr("操作：Host 按 Enter 或 S 开始，Esc 返回主菜单，Ctrl+C 退出。", "Controls: Host presses Enter or S to start, Esc returns to main menu, Ctrl+C quits."))
	} else {
		b.WriteString(m.tr("操作：↑/↓ 或 j/k 移动选择，Enter 确认，Esc 返回，Q 退出。", "Controls: ↑/↓ or j/k to choose, Enter confirms, Esc goes back, Q quits."))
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
	b.WriteString(menuSubtitleStyle.Render(m.tr("战术终端 / LAN PvPvE", "Tactical terminal / LAN PvPvE")))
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
			return m.tr("Enter/S 开始对局    Esc 关闭房间    Ctrl+C 退出", "Enter/S start match    Esc close room    Ctrl+C quit")
		}
		return m.tr("等待 Host Player 开始    Esc 返回主菜单    Ctrl+C 退出", "Waiting for Host Player    Esc main menu    Ctrl+C quit")
	case screenFirstRunNickname:
		return m.tr("Enter 保存并进入主菜单    Ctrl+C 退出", "Enter save and open main menu    Ctrl+C quit")
	case screenEditNickname, screenEditPort, screenJoinHost, screenJoinPort:
		return m.tr("Enter 确认    Esc 取消", "Enter confirm    Esc cancel")
	default:
		return m.tr("↑/↓ 或 j/k 选择    Enter 确认    Esc 返回    Q 退出", "↑/↓ or j/k choose    Enter confirm    Esc back    Q quit")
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

func (m Model) matchViewLeftPadding(arenaWidth int) int {
	if m.width <= 0 || arenaWidth <= 0 {
		return 0
	}
	mapWidth := tacticalMapGridOffsetX + arenaWidth*m.matchMapCellWidth()
	var panelLines []string
	switch m.screen {
	case screenSolo:
		panelLines = m.renderStatusPanel()
	case screenOnline:
		panelLines = m.renderOnlineStatusPanel()
	default:
		return 0
	}
	panelWidth := 0
	for _, line := range panelLines {
		if w := lipgloss.Width(line); w > panelWidth {
			panelWidth = w
		}
	}
	blockWidth := mapWidth + lipgloss.Width("  │  ") + panelWidth
	if blockWidth >= m.width {
		return 0
	}
	return (m.width - blockWidth) / 2
}

func (m Model) mouseToMapCell(mouse tea.MouseEvent, arena game.Map) (int, int, bool) {
	if arena.Width <= 0 || arena.Height <= 0 {
		return 0, 0, false
	}
	originX := mapOriginX + m.matchViewLeftPadding(arena.Width)
	mapY := mouse.Y - m.soloMapOriginY() - tacticalMapGridOffsetY
	mapX := (mouse.X - originX - tacticalMapGridOffsetX) / m.matchMapCellWidth()
	if mapX < 0 || mapY < 0 || mapX >= arena.Width || mapY >= arena.Height {
		return 0, 0, false
	}
	return mapX, mapY, true
}

func (m *Model) toggleAimLock() {
	m.aimLock = !m.aimLock
	if m.aimLock {
		m.status = m.tr("瞄准锁定已开启：移动时保持当前瞄准方向（战术平移）。", "Aim lock ON: strafing preserves your current aim direction.")
	} else {
		m.status = m.tr("瞄准锁定已关闭：移动时自动面向前进方向。", "Aim lock OFF: movement turns your aim toward travel direction.")
	}
}

func (m *Model) snapAimArrow(arrowDir game.Direction) game.Direction {
	dir, stamp := resolveArrowAimDirection(arrowDir, m.lastAimArrow, m.lastAimArrowAt, time.Now())
	m.lastAimArrow = arrowDir
	m.lastAimArrowAt = stamp
	return dir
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
			m.match = game.NewSoloMatchWithLanguage(m.settings.Nickname, m.language())
			m.hasLastMoveDir = false
			m.lastAimArrowAt = time.Time{}
			m.screen = screenSolo
			m.status = m.tr("开场倒计时中：先确认你的 ▲ 标识和敌方 ☠ 位置。", "Opening countdown: confirm your ▲ marker and enemy ☠ positions.")
			return m, tea.Batch(soloTickCmd(m.soloTickInterval()), m.openingCountdownBell(m.match.OpeningCountdownRemaining()))
		case "Create Room":
			m.status = fmt.Sprintf(m.tr("正在端口 %d 创建房间...", "Creating room on port %d..."), m.settings.DefaultPort)
			return m, startHostCmd(m.settings.DefaultPort, m.settings.Nickname, m.language())
		case "Join Room":
			m.startEditor(screenJoinHost, "127.0.0.1", 64)
		case "Local Settings":
			m.screen = screenSettings
			m.status = m.tr("编辑昵称、默认端口、鼠标输入或语言。", "Edit nickname, default port, mouse input, or language.")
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
		m.status = m.tr("已返回主菜单。", "Returned to main menu.")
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
				m.status = m.tr("鼠标输入已开启，正在保存。", "Mouse input preference enabled. Saving.")
				return m, tea.Batch(tea.EnableMouseCellMotion, saveSettings(m.settings))
			}
			m.status = m.tr("鼠标输入已关闭，正在保存。", "Mouse input preference disabled. Saving.")
			return m, tea.Batch(tea.DisableMouse, saveSettings(m.settings))
		case "Language":
			m.settings.Language = m.settings.Language.Toggle()
			if m.settings.Language.IsEnglish() {
				m.status = "Language switched to English. Saving."
			} else {
				m.status = "语言已切换为中文，正在保存。"
			}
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
			m.status = m.tr("已返回主菜单。", "Returned to main menu.")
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
			m.status = m.tr("首次启动需要确认本机玩家昵称；也可以按 Ctrl+C 退出。", "First launch requires a local player nickname. Press Ctrl+C to quit.")
			return m, nil
		}
		m.input.Blur()
		if m.screen == screenJoinHost || m.screen == screenJoinPort {
			m.screen = screenMenu
		} else {
			m.screen = screenSettings
		}
		m.status = m.tr("已取消编辑。", "Edit cancelled.")
		return m, nil
	case "enter":
		value := strings.TrimSpace(m.input.Value())
		switch m.screen {
		case screenFirstRunNickname:
			if value == "" {
				m.status = m.tr("昵称不能为空，请输入 1-32 个字符。", "Nickname cannot be empty. Enter 1-32 characters.")
				return m, nil
			}
			m.settings.Nickname = value
			m.settings.SetupComplete = true
			m.input.Blur()
			m.screen = screenMenu
			m.status = m.tr("昵称已保存。现在可以选择 Solo Mode 或 Online Room Mode。", "Nickname saved. You can now choose Solo Mode or Online Room Mode.")
			return m, saveSettings(m.settings)
		case screenEditNickname:
			if value == "" {
				m.status = m.tr("昵称不能为空，请输入 1-32 个字符。", "Nickname cannot be empty. Enter 1-32 characters.")
				return m, nil
			}
			m.settings.Nickname = value
			m.input.Blur()
			m.screen = screenSettings
			m.status = m.tr("昵称已更新，正在保存。", "Nickname updated. Saving.")
			return m, saveSettings(m.settings)
		case screenEditPort:
			port, err := strconv.Atoi(value)
			if err != nil || port <= 0 || port > 65535 {
				m.status = m.tr("默认端口必须是 1 到 65535 之间的数字。", "Default port must be a number from 1 to 65535.")
				return m, nil
			}
			m.settings.DefaultPort = port
			m.input.Blur()
			m.screen = screenSettings
			m.status = m.tr("默认端口已更新，正在保存。", "Default port updated. Saving.")
			return m, saveSettings(m.settings)
		case screenJoinHost:
			if value == "" {
				m.status = m.tr("必须输入 Host IP。请输入 Host Lobby 显示的局域网 IP。", "Host IP is required. Enter the LAN IP shown in the Host Lobby.")
				return m, nil
			}
			m.joinHost = value
			m.startEditor(screenJoinPort, strconv.Itoa(m.settings.DefaultPort), 5)
			return m, nil
		case screenJoinPort:
			port, err := strconv.Atoi(value)
			if err != nil || port <= 0 || port > 65535 {
				m.status = m.tr("Host 端口必须是 1 到 65535 之间的数字。", "Host port must be a number from 1 to 65535.")
				return m, nil
			}
			m.input.Blur()
			m.status = fmt.Sprintf(m.tr("正在连接 %s:%d...", "Connecting to %s:%d..."), m.joinHost, port)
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
	m.status = m.tr("按 Enter 确认，按 Esc 取消。", "Press Enter to confirm, Esc to cancel.")
}

func (m Model) menuView() string {
	items := m.mainMenuItems()

	var b strings.Builder
	b.WriteString(appHeaderTitle())
	b.WriteByte('\n')
	b.WriteString(menuSubtitleStyle.Render(m.tr("战术终端 / LAN PvPvE", "Tactical terminal / LAN PvPvE")))
	b.WriteString("\n")
	b.WriteString(menuArtStyle.Render("▄▀█ █░░ █▀█ █░█ ▄▀█   █▀▀ █▀█ █▀█ █▀▀ █▀▀"))
	b.WriteByte('\n')
	b.WriteString(menuArtStyle.Render("█▀█ █▄▄ █▀▀ █▀█ █▀█   █▀░ █▄█ █▀▄ █▄▄ ██▄"))
	b.WriteByte('\n')
	b.WriteString(menuEmblemStyle.Render(m.tr("══════════ ╾━╤╦══▀  零号大坝 · 烽火地带 ══════════", "══════════ ╾━╤╦══▀  ZERO DAM · HAZARD OPS ══════════")))
	b.WriteString("\n\n")
	if len(m.warnings) > 0 {
		for _, warning := range m.warnings {
			b.WriteString(menuWarningStyle.Render("! " + warning))
			b.WriteByte('\n')
		}
		b.WriteByte('\n')
	}
	b.WriteString(menuSectionStyle.Render(m.tr("主菜单", "Main Menu")))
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
	b.WriteString(menuMetaStyle.Render(fmt.Sprintf(m.tr("当前玩家：%s   默认端口：%d   鼠标输入：%s   语言：%s", "Current player: %s   Default port: %d   Mouse input: %s   Language: %s"), m.settings.Nickname, m.settings.DefaultPort, m.onOff(m.settings.MouseInput), m.language().DisplayName())))
	b.WriteString("\n\n")
	b.WriteString(menuStatusStyle.Render(m.status))
	b.WriteString("\n\n")
	b.WriteString(menuHelpStyle.Render(m.tr("↑/↓ 或 j/k 选择    Enter 确认    Esc 返回    Q 退出", "↑/↓ or j/k choose    Enter confirm    Esc back    Q quit")))

	panel := menuPanelStyle.Render(b.String())
	if m.width <= 0 || m.height <= 0 {
		return panel
	}
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, panel)
}

func (m Model) settingsView() string {
	rows := []string{
		m.tr("当前昵称: ", "Nickname: ") + m.settings.Nickname,
		fmt.Sprintf(m.tr("默认端口: %d", "Default Port: %d"), m.settings.DefaultPort),
		m.tr("鼠标输入: ", "Mouse Input: ") + m.onOff(m.settings.MouseInput),
		m.tr("重置配置", "Reset Settings"),
		m.tr("语言: ", "Language: ") + m.language().DisplayName(),
		m.tr("返回", "Back"),
	}

	var b strings.Builder
	b.WriteString(menuSectionStyle.Render(m.tr("本地设置", "Settings")))
	b.WriteString("\n")
	b.WriteString(menuHelpStyle.Render(m.tr("调整本机玩家资料、LAN 默认参数和语言。", "Adjust local player profile, LAN defaults, and language.")))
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
	b.WriteString(menuMetaStyle.Render(m.tr("当前输入：", "Current input: ")))
	b.WriteString(hudGoodStyle.Render(m.input.Value()))
	return b.String()
}

func (m Model) resizeView() string {
	if m.english() {
		return fmt.Sprintf(
			"Resize the terminal\n\nAlpha Force requires at least %dx%d terminal cells.\nCurrent size: %dx%d.\n\nPress q to quit.",
			m.appConfig.TUI.MinWidth,
			m.appConfig.TUI.MinHeight,
			m.width,
			m.height,
		)
	}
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
	return []string{"Nickname", "Default Port", "Mouse Input", "Reset Settings", "Language", "Back"}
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
	return soloOutcomeBannerDetailed(outcome, false, false)
}

func soloOutcomeBannerDetailed(outcome game.Outcome, extracted bool, english bool) string {
	switch outcome {
	case game.OutcomeVictory:
		if extracted {
			if english {
				return "!!! MATCH COMPLETE: EXTRACTED SAFELY !!!"
			}
			return "!!! 对局结束：安全撤离（胜利） !!!"
		}
		if english {
			return "!!! MATCH COMPLETE: VICTORY !!!"
		}
		return "!!! 对局结束：胜利 !!!"
	case game.OutcomeFailure:
		if english {
			return "!!! MATCH COMPLETE: DEFEAT !!!"
		}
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
		if snapshot.Extracted {
			result = "安全撤离"
		}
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
	case strings.Contains(event, "成功撤离") || strings.Contains(lower, "extracted safely"):
		return meterExtStyle.Render(event)
	case strings.Contains(event, "搜刮") || strings.Contains(lower, "secured "):
		return meterLootStyle.Render(event)
	case strings.Contains(event, "侦察脉冲") || strings.Contains(lower, "recon pulse"):
		return meterArmorStyle.Render(event)
	case strings.Contains(event, "撤离") || strings.Contains(lower, "extraction"):
		return meterExtStyle.Render(event)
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
