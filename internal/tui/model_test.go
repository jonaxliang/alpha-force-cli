package tui

import (
	"errors"
	stdnet "net"
	"strconv"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/jonaxliang/alpha-force-cli/internal/config"
	"github.com/jonaxliang/alpha-force-cli/internal/game"
	"github.com/jonaxliang/alpha-force-cli/internal/i18n"
	"github.com/jonaxliang/alpha-force-cli/internal/lan"
)

func TestMenuViewShowsRequiredEntries(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	model = updated.(Model)

	view := model.View().Content
	for _, entry := range []string{"ALPHA FORCE", "战术终端", "主菜单", "单人模式", "创建房间", "加入房间", "本地设置", "当前玩家", "↑/↓ 或 j/k 选择"} {
		if !strings.Contains(view, entry) {
			t.Fatalf("menu view missing %q:\n%s", entry, view)
		}
	}
}

func TestEnglishLanguageRendersMenuAndSettingsWithoutChineseLabels(t *testing.T) {
	settings := config.DefaultSettings()
	settings.Language = i18n.LanguageEnglish
	model := NewModel(settings, nil)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	model = updated.(Model)

	view := model.View().Content
	for _, want := range []string{"Tactical terminal", "Main Menu", "Single Player", "Create Room", "Join Room", "Settings", "Current player"} {
		if !strings.Contains(view, want) {
			t.Fatalf("English menu missing %q:\n%s", want, view)
		}
	}
	for _, unwanted := range []string{"主菜单", "单人模式", "本地设置", "当前玩家"} {
		if strings.Contains(view, unwanted) {
			t.Fatalf("English menu should not show Chinese label %q:\n%s", unwanted, view)
		}
	}

	model.menuCursor = 3
	updated, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model = updated.(Model)
	settingsView := model.View().Content
	for _, want := range []string{"Settings", "Nickname", "Default Port", "Mouse Input", "Language: English"} {
		if !strings.Contains(settingsView, want) {
			t.Fatalf("English settings view missing %q:\n%s", want, settingsView)
		}
	}
	if strings.Contains(settingsView, "Save Settings") {
		t.Fatalf("English settings view should not include redundant save action:\n%s", settingsView)
	}
}

func TestSettingsCanSwitchLanguageToEnglish(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	model.screen = screenSettings
	model.settingsCursor = 4

	updated, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model = updated.(Model)

	if model.settings.Language != i18n.LanguageEnglish {
		t.Fatalf("language after toggle = %q, want English", model.settings.Language)
	}
	if !strings.Contains(model.status, "Language switched to English") {
		t.Fatalf("language toggle status = %q", model.status)
	}
	view := model.View().Content
	if !strings.Contains(view, "Language: English") || !strings.Contains(view, "Settings") {
		t.Fatalf("settings view should rerender in English after language switch:\n%s", view)
	}
	if cmd == nil {
		t.Fatal("language toggle should persist settings automatically")
	}
}

func TestEnglishSoloFireFeedbackUsesEnglish(t *testing.T) {
	settings := config.DefaultSettings()
	settings.Language = i18n.LanguageEnglish
	model := NewModel(settings, nil)
	model.screen = screenSolo
	model.match = game.NewMatchWithLanguage(tuiTestArena(
		[]string{
			"#######",
			"#.....#",
			"#######",
		},
		game.Position{X: 1, Y: 1},
		[]game.Position{{X: 3, Y: 1}, {X: 5, Y: 1}},
	), "Ace", 2, i18n.LanguageEnglish)
	model.match.SetLocalAim(game.DirectionEast)

	updated, _ := model.Update(tea.KeyPressMsg{Code: 'f', Text: "f"})
	model = updated.(Model)

	if !strings.Contains(model.status, "Shot fired") {
		t.Fatalf("English fire status = %q, want English shot feedback", model.status)
	}
	if strings.Contains(model.status, "射击") || strings.Contains(model.status, "开火") {
		t.Fatalf("English fire status should not contain Chinese copy: %q", model.status)
	}
}

func TestMenuViewAlignsDescriptionsAfterChineseLabels(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)

	view := ansi.Strip(model.menuView())
	descriptions := []string{
		"离线进入预设地图，对抗电脑敌人",
		"作为 Host 在端口 7777 开启 LAN 房间",
		"输入 Host IP 和端口，加入局域网房间",
		"修改昵称、端口和鼠标输入偏好",
		"关闭 Alpha Force",
	}

	wantColumn := -1
	for _, desc := range descriptions {
		line := lineContaining(view, desc)
		if line == "" {
			t.Fatalf("menu view missing description %q:\n%s", desc, view)
		}
		column := lipgloss.Width(line[:strings.Index(line, desc)])
		if wantColumn == -1 {
			wantColumn = column
			continue
		}
		if column != wantColumn {
			t.Fatalf("description %q starts at column %d, want %d in line %q", desc, column, wantColumn, line)
		}
	}
}

func TestAppHeaderIncludesBlackCatLogo(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	view := model.View().Content
	for _, want := range []string{"黒猫", "ALPHA FORCE"} {
		if !strings.Contains(view, want) {
			t.Fatalf("app header should include %q:\n%s", want, view)
		}
	}
}

func TestFirstRunRequiresNicknameAndSavesBeforeMenu(t *testing.T) {
	settings := config.DefaultSettings()
	settings.SetupComplete = false
	model := NewModel(settings, nil)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	model = updated.(Model)

	view := model.View().Content
	if !strings.Contains(view, "首次设置") || !strings.Contains(view, "玩家昵称") || !strings.Contains(view, "Player") {
		t.Fatalf("first-run view should ask for nickname before menu:\n%s", view)
	}

	model.input.SetValue("Nova")
	updated, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model = updated.(Model)

	if model.screen != screenMenu {
		t.Fatalf("screen = %v, want menu after first-run nickname", model.screen)
	}
	if model.settings.Nickname != "Nova" || !model.settings.SetupComplete {
		t.Fatalf("settings after first-run nickname = %+v", model.settings)
	}
	if cmd == nil {
		t.Fatal("first-run nickname confirmation should save settings")
	}
}

func TestViewShowsResizeMessageWhenTerminalIsTooSmall(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 99, Height: 31})
	model = updated.(Model)

	view := model.View().Content
	if !strings.Contains(view, "请调整终端尺寸") {
		t.Fatalf("small terminal view should ask user to resize:\n%s", view)
	}
	if !strings.Contains(view, "100x32") {
		t.Fatalf("small terminal view should mention minimum size:\n%s", view)
	}
}

func TestNewModelWithConfigUsesConfiguredMinimumTerminalSize(t *testing.T) {
	appConfig := config.DefaultAppConfig()
	appConfig.TUI.MinWidth = 120
	appConfig.TUI.MinHeight = 40
	model := NewModelWithConfig(config.DefaultSettings(), nil, appConfig)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 119, Height: 39})
	model = updated.(Model)

	view := model.View().Content
	if !strings.Contains(view, "120x40") {
		t.Fatalf("resize view should use configured minimum size:\n%s", view)
	}
}

func TestNewModelWithConfigUsesConfiguredSoloTickInterval(t *testing.T) {
	appConfig := config.DefaultAppConfig()
	appConfig.Solo.TickIntervalMS = 250
	model := NewModelWithConfig(config.DefaultSettings(), nil, appConfig)

	if got := model.soloTickInterval(); got != 250*time.Millisecond {
		t.Fatalf("solo tick interval = %s, want 250ms", got)
	}
}

func TestNicknameEditorEchoesTypedValueBeforeSaving(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	model.screen = screenSettings
	model.settingsCursor = 0
	updated, _ := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model = updated.(Model)

	updated, _ = model.Update(tea.KeyPressMsg{Text: "Nova"})
	model = updated.(Model)

	view := ansi.Strip(model.View().Content)
	if !strings.Contains(view, "当前输入：PlayerNova") {
		t.Fatalf("nickname editor should echo typed value before saving:\n%s", view)
	}
}

func TestSettingsChangesPersistAutomatically(t *testing.T) {
	t.Run("nickname", func(t *testing.T) {
		model := NewModel(config.DefaultSettings(), nil)
		model.screen = screenEditNickname
		model.input.SetValue("Nova")

		updated, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		model = updated.(Model)

		if model.settings.Nickname != "Nova" {
			t.Fatalf("nickname = %q, want Nova", model.settings.Nickname)
		}
		if cmd == nil {
			t.Fatal("nickname update should persist settings automatically")
		}
		if strings.Contains(model.status, "保存设置") || strings.Contains(model.status, "Save Settings") {
			t.Fatalf("nickname update status should not ask for manual save: %q", model.status)
		}
	})

	t.Run("default port", func(t *testing.T) {
		model := NewModel(config.DefaultSettings(), nil)
		model.screen = screenEditPort
		model.input.SetValue("45678")

		updated, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		model = updated.(Model)

		if model.settings.DefaultPort != 45678 {
			t.Fatalf("default port = %d, want 45678", model.settings.DefaultPort)
		}
		if cmd == nil {
			t.Fatal("default port update should persist settings automatically")
		}
		if strings.Contains(model.status, "保存设置") || strings.Contains(model.status, "Save Settings") {
			t.Fatalf("default port update status should not ask for manual save: %q", model.status)
		}
	})

	t.Run("mouse input", func(t *testing.T) {
		model := NewModel(config.DefaultSettings(), nil)
		model.screen = screenSettings
		model.settingsCursor = 2

		updated, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		model = updated.(Model)

		if !model.settings.MouseInput {
			t.Fatal("mouse input should be enabled")
		}
		if cmd == nil {
			t.Fatal("mouse input toggle should persist settings automatically")
		}
	})
}

func TestSoloModeViewIncludesMapHUDAndNickname(t *testing.T) {
	settings := config.DefaultSettings()
	settings.Nickname = "Ace"
	model := NewModel(settings, nil)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 160, Height: 40})
	model = updated.(Model)

	updated, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model = updated.(Model)

	view := model.View().Content
	for _, want := range []string{
		"ALPHA FORCE", "Solo Mode", "战术地图", "列=每5格数字", "01", "1", "█", "▰", "▲", "☠", "│", "Ace",
		"生命值", "弹药", "淘汰数", "对局结果", "Computer Opponents",
		"事件日志", "图例", "▲ 本地 Player", "☠ Computer Opponent",
		"█ 墙", "▰ 掩体", "━ 轨迹", "✧ 命中", "K! 击杀", "## 阻挡",
	} {
		if !strings.Contains(view, want) {
			t.Fatalf("solo mode view missing %q:\n%s", want, view)
		}
	}
}

func TestTacticalMapRendersReadableItemMarkersAndLegend(t *testing.T) {
	arena := tuiTestArena(
		[]string{
			"#####",
			"#...#",
			"#####",
		},
		game.Position{X: 1, Y: 1},
		nil,
	)
	items := []game.GroundItem{
		{ID: "med-1", Kind: game.ItemMedkit, Position: game.Position{X: 1, Y: 1}},
		{ID: "smoke-1", Kind: game.ItemSmokeGrenade, Position: game.Position{X: 3, Y: 1}},
	}

	mapView := strings.Join(renderTacticalMapStateWithOverlay(arena, nil, nil, items, nil, "", tacticalCellWidth), "\n")
	for _, want := range []string{"+M", "~S"} {
		if !strings.Contains(mapView, want) {
			t.Fatalf("tactical map should render readable item marker %q:\n%s", want, mapView)
		}
	}

	model := NewModel(config.DefaultSettings(), nil)
	model.screen = screenSolo
	model.match = game.NewMatch(arena, "Ace", 0)
	statusView := strings.Join(model.renderStatusPanel(), "\n")
	for _, want := range []string{"+M 医疗包", "~S 烟雾弹"} {
		if !strings.Contains(statusView, want) {
			t.Fatalf("solo status panel should explain item marker %q:\n%s", want, statusView)
		}
	}
}

func TestSoloOpeningCountdownViewIsProminentAndIdentifiesUnits(t *testing.T) {
	settings := config.DefaultSettings()
	settings.Nickname = "Ace"
	model := NewModel(settings, nil)
	model.screen = screenSolo
	model.match = game.NewSoloMatch(settings.Nickname)
	model.match.StartOpeningCountdown(game.OpeningCountdownDuration)

	view := model.View().Content
	for _, want := range []string{"开场倒计时", "5", "你是 ▲ Ace", "☠ 是电脑敌人", "只能观察", "淘汰全部电脑敌人", "WASD 移动"} {
		if !strings.Contains(view, want) {
			t.Fatalf("solo opening countdown view missing %q:\n%s", want, view)
		}
	}

	mapView := strings.Join(model.renderMap(), "\n")
	if strings.Contains(mapView, "开场") || strings.Count(view, "开场倒计时") != 1 {
		t.Fatalf("countdown should appear once, outside map: %s", view)
	}
}

func TestSoloLocalEliminationOverlaysKillMessageOnMap(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	model.screen = screenSolo
	model.match = game.NewMatch(tuiTestArena(
		[]string{
			"#######",
			"#.....#",
			"#######",
		},
		game.Position{X: 1, Y: 1},
		[]game.Position{{X: 4, Y: 1}, {X: 5, Y: 1}},
	), "Ace", 2)

	for i := 0; i < 20 && model.match.Outcome() == game.OutcomeActive; i++ {
		model.match.Tick(game.BasicRifleCooldown)
	}

	mapView := strings.Join(model.renderMap(), "\n")
	if !strings.Contains(mapView, "你被击杀") {
		t.Fatalf("solo tactical map should overlay local elimination message:\n%s", mapView)
	}
}

func TestSoloModeViewUsesTacticalDashboardSections(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	model.screen = screenSolo
	model.match = game.NewSoloMatch("Ace")

	view := model.View().Content
	for _, want := range []string{
		"MAP / 地图",
		"PLAYER / 本地状态",
		"COMBAT / 战斗反馈",
		"EVENTS / 事件日志",
		"CONTROLS / 操作",
		"WASD 移动",
	} {
		if !strings.Contains(view, want) {
			t.Fatalf("solo dashboard should include section %q:\n%s", want, view)
		}
	}
}

func TestSoloModeViewCentersLargeTacticalMapAndShowsUnitOutline(t *testing.T) {
	settings := config.DefaultSettings()
	settings.Nickname = "Ace"
	model := NewModel(settings, nil)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 180, Height: 40})
	model = updated.(Model)

	updated, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model = updated.(Model)
	model.match.Tick(game.OpeningCountdownDuration)
	model.match.SetLocalAim(game.DirectionEast)

	view := model.View().Content
	if !strings.Contains(view, "▶") {
		t.Fatalf("solo mode should render local directional token:\n%s", view)
	}
	if !strings.Contains(view, "☠") {
		t.Fatalf("solo mode should render evil computer opponent token:\n%s", view)
	}
	if !strings.Contains(view, "██") || !strings.Contains(view, "··") {
		t.Fatalf("solo mode should render a larger two-column tactical grid:\n%s", view)
	}
	if !hasIndentedLineContaining(view, "Solo Mode") {
		t.Fatalf("solo mode battle view should be centered in wide terminals:\n%s", view)
	}
}

func TestWideSoloViewUsesExpandedMapCellsAndSoundIndicator(t *testing.T) {
	settings := config.DefaultSettings()
	settings.Nickname = "Ace"
	model := NewModel(settings, nil)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 190, Height: 42})
	model = updated.(Model)
	model.screen = screenSolo
	model.match = game.NewSoloMatch(settings.Nickname)

	view := model.View().Content
	for _, want := range []string{"███", "···", "M 音效 开", "PLAYER / 本地状态"} {
		if !strings.Contains(view, want) {
			t.Fatalf("wide solo view missing expanded app UI element %q:\n%s", want, view)
		}
	}
	assertNoRenderedLineWiderThan(t, view, 190)
}

func TestOnlineOpeningCountdownViewIsProminentAndHighlightsLocalPlayer(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	model.screen = screenOnline
	model.onlineLocalID = "p1"
	model.onlineSnapshot = &game.OnlineSnapshot{
		Map: tuiTestArena(
			[]string{
				"#####",
				"#...#",
				"#...#",
				"#####",
			},
			game.Position{X: 1, Y: 1},
			nil,
		),
		Players: []game.OnlinePlayerSnapshot{
			{ID: "host", Nickname: "Host", Position: game.Position{X: 1, Y: 1}, Aim: game.DirectionEast, Alive: true, Health: game.StartingHealth, IsHost: true},
			{ID: "p1", Nickname: "Guest", Position: game.Position{X: 2, Y: 1}, Aim: game.DirectionNorth, Alive: true, Health: game.StartingHealth},
		},
		Computers: []game.OnlineComputerSnapshot{
			{ID: "cpu-1", Nickname: "AI-1", Position: game.Position{X: 3, Y: 1}, Aim: game.DirectionWest, Alive: true, Health: game.StartingHealth},
		},
		OpeningCountdownRemaining: game.OpeningCountdownDuration,
	}

	view := model.View().Content
	for _, want := range []string{"开场倒计时", "5", "你是 ▲ Guest", "☠ 是电脑敌人", "只能观察", "成为最后存活的玩家", "● 是其他玩家"} {
		if !strings.Contains(view, want) {
			t.Fatalf("online opening countdown view missing %q:\n%s", want, view)
		}
	}

	mapView := strings.Join(renderOnlineMap(*model.onlineSnapshot, model.onlineLocalID), "\n")
	if !strings.Contains(mapView, "▲") {
		t.Fatalf("online map should render the local player with the prominent local token:\n%s", mapView)
	}
	if strings.Contains(mapView, "开场") || strings.Count(view, "开场倒计时") != 1 {
		t.Fatalf("countdown should appear once, outside map: %s", view)
	}
}

func TestTacticalMapDoesNotRenderUnitNamesInsideGrid(t *testing.T) {
	settings := config.DefaultSettings()
	settings.Nickname = "Ace"
	model := NewModel(settings, nil)
	model.screen = screenSolo
	model.match = game.NewSoloMatch(settings.Nickname)

	mapView := strings.Join(model.renderMap(), "\n")
	for _, name := range []string{"Ace", "AI-1", "AI-2"} {
		if strings.Contains(mapView, name) {
			t.Fatalf("tactical map should use symbols only and keep %q out of the grid:\n%s", name, mapView)
		}
	}

	snapshot := game.OnlineSnapshot{
		Map: game.Map{
			Width:  5,
			Height: 4,
			Tiles: []game.Tile{
				game.TileWall, game.TileWall, game.TileWall, game.TileWall, game.TileWall,
				game.TileWall, game.TileFloor, game.TileFloor, game.TileFloor, game.TileWall,
				game.TileWall, game.TileFloor, game.TileHalfCover, game.TileFloor, game.TileWall,
				game.TileWall, game.TileWall, game.TileWall, game.TileWall, game.TileWall,
			},
		},
		Players: []game.OnlinePlayerSnapshot{
			{ID: "host", Nickname: "HostPlay", Position: game.Position{X: 1, Y: 1}, Aim: game.DirectionEast, Alive: true, Health: game.StartingHealth, IsHost: true},
			{ID: "p1", Nickname: "LongNick", Position: game.Position{X: 2, Y: 2}, Aim: game.DirectionNorth, Alive: true, Health: game.StartingHealth},
		},
		Computers: []game.OnlineComputerSnapshot{
			{ID: "cpu-1", Nickname: "AI-1", Position: game.Position{X: 3, Y: 1}, Aim: game.DirectionWest, Alive: true, Health: game.StartingHealth},
		},
	}
	onlineMapView := strings.Join(renderOnlineMap(snapshot, ""), "\n")
	for _, name := range []string{"HostPlay", "LongNick", "AI-1"} {
		if strings.Contains(onlineMapView, name) {
			t.Fatalf("online tactical map should use symbols only and keep %q out of the grid:\n%s", name, onlineMapView)
		}
	}
}

func TestTacticalMapUsesReadableNumericColumnTicks(t *testing.T) {
	arena := tuiTestArena(
		[]string{
			"#####",
			"#...#",
			"#####",
		},
		game.Position{X: 1, Y: 1},
		nil,
	)

	lines := renderTacticalMap(arena, nil, nil)
	if len(lines) < 2 {
		t.Fatalf("tactical map lines = %d, want title and header rows", len(lines))
	}
	header := lines[1]
	for _, want := range []string{"01", "05"} {
		if !strings.Contains(header, want) {
			t.Fatalf("tactical map header missing numeric coordinate %q:\n%s", want, strings.Join(lines, "\n"))
		}
	}
	for _, dense := range []string{"0102", "0203", "0304", "0405"} {
		if strings.Contains(header, dense) {
			t.Fatalf("tactical map header should not render dense adjacent coordinates %q:\n%s", dense, strings.Join(lines, "\n"))
		}
	}
	for _, old := range []string{" A", " B", " C", " D", " E"} {
		if strings.Contains(header, old) {
			t.Fatalf("tactical map header should not use letter coordinate %q:\n%s", old, strings.Join(lines, "\n"))
		}
	}
	if !strings.Contains(lines[0], "战术地图") || !strings.Contains(lines[0], "列=每5格数字") {
		t.Fatalf("tactical map should render a stronger title and coordinate hint:\n%s", strings.Join(lines, "\n"))
	}
}

func TestStatusPanelEventLogEntriesAlignWithHeading(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	model.screen = screenSolo
	model.match = game.NewSoloMatch("Ace")

	lines := model.renderStatusPanel()
	heading := indexOfLineContaining(lines, "事件日志")
	if heading < 0 || heading+1 >= len(lines) {
		t.Fatalf("status panel should render event log heading followed by entries:\n%s", strings.Join(lines, "\n"))
	}
	if strings.HasPrefix(lines[heading+1], " ") {
		t.Fatalf("event log entry should align with heading, got %q after %q", lines[heading+1], lines[heading])
	}

	model.screen = screenOnline
	model.onlineLocalID = "p1"
	model.onlineSnapshot = &game.OnlineSnapshot{
		Map: game.PresetMap(),
		Players: []game.OnlinePlayerSnapshot{
			{ID: "p1", Nickname: "Ace", Alive: true, Health: game.StartingHealth},
		},
		Events: []string{"Ace 命中 AI-1，造成 25 伤害。"},
	}
	lines = model.renderOnlineStatusPanel()
	heading = indexOfLineContaining(lines, "事件日志")
	if heading < 0 || heading+1 >= len(lines) {
		t.Fatalf("online status panel should render event log heading followed by entries:\n%s", strings.Join(lines, "\n"))
	}
	if strings.HasPrefix(lines[heading+1], " ") {
		t.Fatalf("online event log entry should align with heading, got %q after %q", lines[heading+1], lines[heading])
	}
}

func TestSoloEndedViewShowsPostMatchSettlement(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	model.screen = screenSolo
	model.match = game.NewMatch(tuiTestArena(
		[]string{
			"########",
			"#......#",
			"########",
		},
		game.Position{X: 1, Y: 1},
		[]game.Position{{X: 3, Y: 1}, {X: 5, Y: 1}},
	), "Ace", 2)
	model.match.SetLocalAim(game.DirectionEast)

	for model.match.Outcome() == game.OutcomeActive {
		model.match.FireLocal()
		if model.match.Outcome() == game.OutcomeActive {
			model.match.Tick(game.BasicRifleCooldown)
		}
	}

	view := model.View().Content
	for _, want := range []string{"战后结算", "胜者: Ace", "开火 8", "命中 8", "造成 200", "承受 0", "AI 结算"} {
		if !strings.Contains(view, want) {
			t.Fatalf("solo settlement view missing %q:\n%s", want, view)
		}
	}
}

func TestSoloEndedMatchCanRestartOrReturnToMainMenu(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	model.screen = screenSolo
	model.match = game.NewMatch(tuiTestArena(
		[]string{
			"########",
			"#......#",
			"########",
		},
		game.Position{X: 1, Y: 1},
		[]game.Position{{X: 3, Y: 1}, {X: 5, Y: 1}},
	), "Ace", 2)
	model.match.SetLocalAim(game.DirectionEast)
	for model.match.Outcome() == game.OutcomeActive {
		model.match.FireLocal()
		if model.match.Outcome() == game.OutcomeActive {
			model.match.Tick(game.BasicRifleCooldown)
		}
	}

	view := model.View().Content
	for _, want := range []string{"重新开游戏", "R 重开", "Esc 返回主界面"} {
		if !strings.Contains(view, want) {
			t.Fatalf("solo ended view missing restart option %q:\n%s", want, view)
		}
	}

	updated, cmd := model.Update(tea.KeyPressMsg{Code: 'r', Text: "r"})
	model = updated.(Model)
	if cmd == nil {
		t.Fatal("solo restart should resume ticking")
	}
	if model.screen != screenSolo || model.match == nil || model.match.Outcome() != game.OutcomeActive {
		t.Fatalf("model after solo restart = screen %v match outcome %v", model.screen, model.match.Outcome())
	}
	if !strings.Contains(model.status, "已重新开始 Solo Mode") {
		t.Fatalf("solo restart status = %q", model.status)
	}

	updated, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	model = updated.(Model)
	if model.screen != screenMenu {
		t.Fatalf("screen = %v, want main menu", model.screen)
	}
}

func TestOnlineEndedViewShowsSnapshotSettlement(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	model.screen = screenOnline
	model.onlineLocalID = "host"
	model.onlineSnapshot = &game.OnlineSnapshot{
		Outcome:    game.OutcomeVictory,
		WinnerID:   "host",
		WinnerName: "Host",
		Map:        game.PresetMap(),
		Players: []game.OnlinePlayerSnapshot{
			{ID: "host", Nickname: "Host", Alive: true, Health: game.StartingHealth, AmmoCurrent: 4, AmmoMax: game.BasicRifleMagazineSize},
			{ID: "p1", Nickname: "Guest", Alive: false, Health: 0, AmmoCurrent: 8, AmmoMax: game.BasicRifleMagazineSize},
		},
		Settlement: &game.MatchSettlement{
			Outcome:    game.OutcomeVictory,
			WinnerName: "Host",
			Players: []game.CombatantSettlement{
				{ID: "host", Nickname: "Host", Alive: true, ShotsFired: 4, Hits: 4, DamageDealt: 100, Eliminations: 1},
				{ID: "p1", Nickname: "Guest", Alive: false, DamageTaken: 100},
			},
		},
	}

	view := model.View().Content
	for _, want := range []string{"战后结算", "胜者: Host", "Host", "开火 4", "命中 4", "造成 100"} {
		if !strings.Contains(view, want) {
			t.Fatalf("online settlement view missing %q:\n%s", want, view)
		}
	}
}

func TestOnlineEndedMatchShowsRestartActionsByRole(t *testing.T) {
	hostModel := NewModel(config.DefaultSettings(), nil)
	hostModel.screen = screenOnline
	hostModel.lobbyRole = lobbyRoleHost
	hostModel.onlineLocalID = "host"
	hostModel.onlineSnapshot = &game.OnlineSnapshot{
		Outcome:    game.OutcomeVictory,
		WinnerID:   "host",
		WinnerName: "Host",
		Map:        game.PresetMap(),
		Players: []game.OnlinePlayerSnapshot{
			{ID: "host", Nickname: "Host", Alive: true, Health: game.StartingHealth, IsHost: true},
		},
	}
	hostView := hostModel.View().Content
	for _, want := range []string{"重新开游戏", "R 重开", "Enter 重开", "Esc 返回主界面"} {
		if !strings.Contains(hostView, want) {
			t.Fatalf("host online ended view missing %q:\n%s", want, hostView)
		}
	}

	clientModel := hostModel
	clientModel.lobbyRole = lobbyRoleClient
	clientModel.onlineLocalID = "p1"
	clientModel.onlineSnapshot.Players = append(clientModel.onlineSnapshot.Players, game.OnlinePlayerSnapshot{
		ID: "p1", Nickname: "Guest", Alive: false, Health: 0,
	})
	clientView := clientModel.View().Content
	for _, want := range []string{"等待 Host 重开", "Esc 返回主界面"} {
		if !strings.Contains(clientView, want) {
			t.Fatalf("client online ended view missing %q:\n%s", want, clientView)
		}
	}

	updated, _ := clientModel.Update(tea.KeyPressMsg{Code: 'r', Text: "r"})
	clientModel = updated.(Model)
	if !strings.Contains(clientModel.status, "只有 Host Player 可以重新开游戏") {
		t.Fatalf("client restart status = %q", clientModel.status)
	}
}

func TestHostOnlineRestartFailureShowsDisconnectedPlayerAction(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	model.screen = screenOnline
	model.lobbyRole = lobbyRoleHost
	model.onlineLocalID = "host"
	model.onlineSnapshot = &game.OnlineSnapshot{
		Outcome:    game.OutcomeVictory,
		WinnerID:   "host",
		WinnerName: "Host",
		Map:        game.PresetMap(),
		Players: []game.OnlinePlayerSnapshot{
			{ID: "host", Nickname: "Host", Alive: true, Health: game.StartingHealth, IsHost: true},
			{ID: "p1", Nickname: "Guest", Alive: false, Health: 0, Disconnected: true},
		},
	}

	updated, _ := model.Update(tea.KeyPressMsg{Code: 'r', Text: "r"})
	model = updated.(Model)

	if !strings.Contains(model.status, "房间内有玩家已断线") || !strings.Contains(model.status, "返回主界面") {
		t.Fatalf("restart failure status should mention disconnected players and main menu action, got %q", model.status)
	}
}

func TestCombatFeedbackHighlightsLatestChinesePriorityEvent(t *testing.T) {
	got := combatSummaryFromEvents([]string{"Ace 淘汰 AI-1。"}, game.StartingHealth, true)
	if !strings.Contains(ansi.Strip(got), "K! 淘汰事件") {
		t.Fatalf("combat summary = %q, want kill highlight", got)
	}

	got = combatSummaryFromEvents([]string{"AI-1 命中 Ace，造成 25 伤害。"}, game.StartingHealth-game.BasicRifleDamage, true)
	if !strings.Contains(ansi.Strip(got), "!! 命中 / 受击") {
		t.Fatalf("combat summary = %q, want hit highlight", got)
	}
}

func indexOfLineContaining(lines []string, text string) int {
	for i, line := range lines {
		if strings.Contains(line, text) {
			return i
		}
	}
	return -1
}

func lineContaining(view, text string) string {
	for _, line := range strings.Split(view, "\n") {
		if strings.Contains(line, text) {
			return line
		}
	}
	return ""
}

func hasIndentedLineContaining(view, text string) bool {
	for _, line := range strings.Split(view, "\n") {
		if strings.HasPrefix(line, " ") && strings.Contains(line, text) {
			return true
		}
	}
	return false
}

func assertNoRenderedLineWiderThan(t *testing.T, view string, width int) {
	t.Helper()
	for _, line := range strings.Split(view, "\n") {
		if got := lipgloss.Width(ansi.Strip(line)); got > width {
			t.Fatalf("rendered line width = %d, want <= %d for line %q\n%s", got, width, ansi.Strip(line), view)
		}
	}
}

func firstNonLoopbackIPv4ForTest(t *testing.T) string {
	t.Helper()
	ifaces, err := stdnet.Interfaces()
	if err != nil {
		t.Fatalf("Interfaces() error = %v", err)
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
	t.Skip("no non-loopback IPv4 address available")
	return ""
}

func TestSoloModeFireReloadAndTracerRender(t *testing.T) {
	settings := config.DefaultSettings()
	settings.Nickname = "Ace"
	model := NewModel(settings, nil)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	model = updated.(Model)

	updated, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model = updated.(Model)
	model.match.Tick(game.OpeningCountdownDuration)
	model.match.SetLocalAim(model.match.LocalPlayer().Aim.Rotate(2))

	updated, _ = model.Update(tea.KeyPressMsg{Code: 'f', Text: "f"})
	model = updated.(Model)

	view := model.View().Content
	if !strings.Contains(view, "✦") {
		t.Fatalf("solo mode should render shot tracer after fire:\n%s", view)
	}
	if !strings.Contains(view, "弹药: 7/8") {
		t.Fatalf("solo mode should update ammo after fire:\n%s", view)
	}

	updated, _ = model.Update(tea.KeyPressMsg{Code: 'r', Text: "r"})
	model = updated.(Model)
	view = model.View().Content
	if !strings.Contains(view, "装弹中") {
		t.Fatalf("solo mode should show reload state:\n%s", view)
	}
}

func TestTacticalMapRendersTracerImpactFeedback(t *testing.T) {
	arena := tuiTestArena(
		[]string{
			"#######",
			"#.....#",
			"#.....#",
			"#######",
		},
		game.Position{X: 1, Y: 1},
		nil,
	)
	tracers := []game.Tracer{
		{
			Cells:          []game.Position{{X: 1, Y: 1}, {X: 2, Y: 1}},
			Impact:         game.ShotImpactCombatant,
			ImpactPosition: game.Position{X: 2, Y: 1},
		},
		{
			Cells:          []game.Position{{X: 1, Y: 2}, {X: 2, Y: 2}, {X: 3, Y: 2}},
			Impact:         game.ShotImpactCombatant,
			ImpactPosition: game.Position{X: 3, Y: 2},
			Eliminated:     true,
		},
		{
			Cells:          []game.Position{{X: 4, Y: 1}, {X: 5, Y: 1}, {X: 6, Y: 1}},
			Impact:         game.ShotImpactWall,
			ImpactPosition: game.Position{X: 6, Y: 1},
		},
	}

	view := strings.Join(renderTacticalMap(arena, tracers, nil), "\n")
	for _, want := range []string{"!!", "##", "K!", "✹"} {
		if !strings.Contains(view, want) {
			t.Fatalf("tactical map should render tracer impact marker %q:\n%s", want, view)
		}
	}
}

func TestSoloLocalKillShowsCenteredKillBannerAndExplosion(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	model.screen = screenSolo
	model.match = game.NewMatch(tuiTestArena(
		[]string{
			"#######",
			"#.....#",
			"#######",
		},
		game.Position{X: 1, Y: 1},
		[]game.Position{{X: 3, Y: 1}, {X: 5, Y: 1}},
	), "Ace", 2)
	model.match.SetLocalAim(game.DirectionEast)

	var result game.ShotResult
	for i := 0; i < 4; i++ {
		result = model.match.FireLocal()
		if !result.Eliminated {
			model.match.Tick(game.BasicRifleCooldown)
		}
	}
	if !result.Eliminated {
		t.Fatal("test setup should eliminate the first target")
	}

	mapView := strings.Join(model.renderMap(), "\n")
	for _, want := range []string{"击杀 AI-1", "K!", "✹"} {
		if !strings.Contains(mapView, want) {
			t.Fatalf("solo local kill map should show %q:\n%s", want, mapView)
		}
	}
}

func TestFireStatusUsesStrongEliminationCopy(t *testing.T) {
	got := fireStatus(game.ShotResult{
		Fired:      true,
		Impact:     game.ShotImpactCombatant,
		Damage:     game.BasicRifleDamage,
		Eliminated: true,
	})
	if got != "目标击杀！+1" {
		t.Fatalf("fireStatus lethal copy = %q, want strong kill feedback", got)
	}
}

func TestSoloModeViewWarnsWhenLocalPlayerIsHit(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	model.screen = screenSolo
	model.match = game.NewMatch(tuiTestArena(
		[]string{
			"#######",
			"#.....#",
			"#######",
		},
		game.Position{X: 1, Y: 1},
		[]game.Position{{X: 4, Y: 1}, {X: 5, Y: 1}},
	), "Ace", 2)

	model.match.Tick(3 * time.Second)

	view := model.View().Content
	if !strings.Contains(view, "受到攻击：1 次 / -25 HP") {
		t.Fatalf("solo mode should show a strong hit warning for local damage:\n%s", view)
	}
}

func TestSoloModeFailureViewFitsMinimumHeightAndExplainsTotalDamage(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 100, Height: 32})
	model = updated.(Model)
	model.screen = screenSolo
	model.match = game.NewMatch(tuiTestArena(
		[]string{
			"#######",
			"#.....#",
			"#######",
		},
		game.Position{X: 1, Y: 1},
		[]game.Position{{X: 4, Y: 1}, {X: 5, Y: 1}},
	), "Ace", 2)

	for i := 0; i < 20 && model.match.Outcome() == game.OutcomeActive; i++ {
		model.match.Tick(game.BasicRifleCooldown)
	}

	view := model.View().Content
	minHeight := config.DefaultAppConfig().TUI.MinHeight
	if got := len(strings.Split(view, "\n")); got > minHeight {
		t.Fatalf("solo failure view line count = %d, want at most %d:\n%s", got, minHeight, view)
	}
	assertNoRenderedLineWiderThan(t, view, config.DefaultAppConfig().TUI.MinWidth)
	if !strings.Contains(view, "受到攻击：4 次 / -100 HP") {
		t.Fatalf("solo failure view should explain cumulative lethal damage:\n%s", view)
	}
	if got := strings.Count(view, "命中 Ace，造成 25 伤害。"); got < 4 {
		t.Fatalf("solo failure event log should keep all four lethal hits, got %d:\n%s", got, view)
	}
}

func TestSoloModeFailureViewExplainsEliminationAndNextAction(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	model.screen = screenSolo
	model.match = game.NewMatch(tuiTestArena(
		[]string{
			"#######",
			"#.....#",
			"#######",
		},
		game.Position{X: 1, Y: 1},
		[]game.Position{{X: 4, Y: 1}, {X: 5, Y: 1}},
	), "Ace", 2)

	for i := 0; i < 20 && model.match.Outcome() == game.OutcomeActive; i++ {
		model.match.Tick(game.BasicRifleCooldown)
	}

	view := model.View().Content
	for _, want := range []string{"你已被淘汰", "不能继续行动", "按 Esc 返回主菜单", "按 Ctrl+C 退出"} {
		if !strings.Contains(view, want) {
			t.Fatalf("solo failure view should explain elimination and next action %q:\n%s", want, view)
		}
	}
}

func TestSoloModeViewShowsEndBannerWhenMatchEnds(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	model.screen = screenSolo
	model.match = game.NewMatch(tuiTestArena(
		[]string{
			"#######",
			"#.....#",
			"#######",
		},
		game.Position{X: 1, Y: 1},
		[]game.Position{{X: 4, Y: 1}, {X: 5, Y: 1}},
	), "Ace", 2)

	for i := 0; i < 20 && model.match.Outcome() == game.OutcomeActive; i++ {
		model.match.Tick(game.BasicRifleCooldown)
	}

	view := model.View().Content
	for _, want := range []string{"对局结束", "失败"} {
		if !strings.Contains(view, want) {
			t.Fatalf("solo mode ended match should show %q banner text:\n%s", want, view)
		}
	}
}

func TestJoinRoomAcceptsHostAndPortInput(t *testing.T) {
	settings := config.DefaultSettings()
	settings.DefaultPort = 45678
	model := NewModel(settings, nil)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	model = updated.(Model)

	model.menuCursor = 2
	updated, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model = updated.(Model)

	view := model.View().Content
	if !strings.Contains(view, "Host IP") || !strings.Contains(view, "127.0.0.1") {
		t.Fatalf("join room should ask for host IP:\n%s", view)
	}

	model.input.SetValue("203.0.113.20")
	updated, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model = updated.(Model)

	view = model.View().Content
	if !strings.Contains(view, "Host Port") || !strings.Contains(view, "45678") {
		t.Fatalf("join room should ask for host port:\n%s", view)
	}
}

func TestHostLobbyShowsCurrentLANIPv4(t *testing.T) {
	wantIP := firstNonLoopbackIPv4ForTest(t)
	host, err := lan.StartHost(0, "Host")
	if err != nil {
		t.Fatalf("StartHost() error = %v", err)
	}
	defer host.Close()

	model := NewModel(config.DefaultSettings(), nil)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	model = updated.(Model)

	updated, _ = model.Update(hostStartedMsg{
		host: host,
		state: lan.LobbyState{
			Players: host.Players(),
			SelfID:  "host",
		},
	})
	model = updated.(Model)

	view := model.View().Content
	for _, want := range []string{"局域网 IPv4", wantIP} {
		if !strings.Contains(view, want) {
			t.Fatalf("host lobby should show LAN IPv4 %q:\n%s", want, view)
		}
	}
}

func TestSettingsJoinAndLobbyViewsUseCenteredColorPanels(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	model = updated.(Model)

	model.menuCursor = 3
	updated, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model = updated.(Model)
	settingsView := model.View().Content
	for _, want := range []string{"╭", "ALPHA FORCE", "本地设置", "当前昵称", "重置配置"} {
		if !strings.Contains(settingsView, want) {
			t.Fatalf("settings view missing centered panel text %q:\n%s", want, settingsView)
		}
	}
	if strings.Contains(settingsView, "保存设置") {
		t.Fatalf("settings view should not include redundant save action:\n%s", settingsView)
	}
	if !hasIndentedLineContaining(settingsView, "本地设置") {
		t.Fatalf("settings view should be centered:\n%s", settingsView)
	}

	model = NewModel(config.DefaultSettings(), nil)
	updated, _ = model.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	model = updated.(Model)
	model.menuCursor = 2
	updated, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model = updated.(Model)
	joinView := model.View().Content
	for _, want := range []string{"╭", "ALPHA FORCE", "加入房间", "Host IP", "127.0.0.1"} {
		if !strings.Contains(joinView, want) {
			t.Fatalf("join host view missing centered panel text %q:\n%s", want, joinView)
		}
	}
	if !hasIndentedLineContaining(joinView, "加入房间") {
		t.Fatalf("join host view should be centered:\n%s", joinView)
	}

	model = NewModel(config.DefaultSettings(), nil)
	updated, _ = model.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	model = updated.(Model)
	model.screen = screenLobby
	model.lobbyRole = lobbyRoleHost
	model.lobby = lan.LobbyState{
		Players: []lan.Player{
			{Nickname: "Host", Host: true},
			{Nickname: "Guest"},
		},
	}
	lobbyView := model.View().Content
	for _, want := range []string{"╭", "ALPHA FORCE", "创建房间", "Lobby", "Host", "Guest"} {
		if !strings.Contains(lobbyView, want) {
			t.Fatalf("lobby view missing centered panel text %q:\n%s", want, lobbyView)
		}
	}
	if !hasIndentedLineContaining(lobbyView, "创建房间") {
		t.Fatalf("lobby view should be centered:\n%s", lobbyView)
	}
}

func TestSettingsResetReturnsToFirstRunAndSavesDefaults(t *testing.T) {
	settings := config.DefaultSettings()
	settings.Nickname = "Nova"
	settings.DefaultPort = 45678
	settings.MouseInput = true
	model := NewModel(settings, nil)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	model = updated.(Model)

	model.menuCursor = 3
	updated, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model = updated.(Model)

	view := model.View().Content
	if !strings.Contains(view, "重置配置") {
		t.Fatalf("settings view should include reset action:\n%s", view)
	}

	model.settingsCursor = 3
	updated, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model = updated.(Model)

	if model.screen != screenFirstRunNickname {
		t.Fatalf("screen = %v, want first-run nickname after reset", model.screen)
	}
	if model.settings.Nickname != "Player" || model.settings.DefaultPort != config.DefaultPort || model.settings.MouseInput || model.settings.SetupComplete {
		t.Fatalf("settings after reset = %+v", model.settings)
	}
	if model.input.Value() != "Player" {
		t.Fatalf("reset nickname input = %q, want Player", model.input.Value())
	}
	if cmd == nil {
		t.Fatal("reset should persist default settings")
	}
}

func TestClientLobbyCannotStartMatch(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	model.screen = screenLobby
	model.lobbyRole = lobbyRoleClient
	model.lobby = lan.LobbyState{
		Players: []lan.Player{
			{Nickname: "Host", Host: true},
			{Nickname: "Guest"},
		},
	}

	updated, _ := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model = updated.(Model)

	if !strings.Contains(model.status, "只有 Host Player 可以开始对局") {
		t.Fatalf("client lobby start status = %q", model.status)
	}
}

func TestOnlineMatchViewRendersSnapshotNicknamesAndDoesNotPredictMovement(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	model.screen = screenOnline
	model.onlineLocalID = "p1"
	model.onlineSnapshot = &game.OnlineSnapshot{
		Map: game.Map{
			Width:  5,
			Height: 4,
			Tiles: []game.Tile{
				game.TileWall, game.TileWall, game.TileWall, game.TileWall, game.TileWall,
				game.TileWall, game.TileFloor, game.TileFloor, game.TileFloor, game.TileWall,
				game.TileWall, game.TileFloor, game.TileHalfCover, game.TileFloor, game.TileWall,
				game.TileWall, game.TileWall, game.TileWall, game.TileWall, game.TileWall,
			},
		},
		Players: []game.OnlinePlayerSnapshot{
			{ID: "host", Nickname: "HostPlay", Position: game.Position{X: 1, Y: 1}, Aim: game.DirectionEast, Alive: true, Health: game.StartingHealth, AmmoCurrent: 7, AmmoMax: game.BasicRifleMagazineSize, Eliminations: 1},
			{ID: "p1", Nickname: "LongNick", Position: game.Position{X: 2, Y: 2}, Aim: game.DirectionNorth, Alive: true, Health: game.StartingHealth - game.BasicRifleDamage, AmmoCurrent: 6, AmmoMax: game.BasicRifleMagazineSize, Reloading: true},
		},
		Computers: []game.OnlineComputerSnapshot{
			{ID: "cpu-1", Nickname: "AI-1", Position: game.Position{X: 3, Y: 1}, Aim: game.DirectionWest, Alive: true, Health: game.StartingHealth, AmmoCurrent: 8, AmmoMax: 8},
		},
		Tracers:    []game.Tracer{{Cells: []game.Position{{X: 2, Y: 1}}}},
		Events:     []string{"HostPlay 命中 AI-1，造成 25 伤害。"},
		Connection: "Connected",
	}

	view := model.View().Content
	for _, want := range []string{
		"ALPHA FORCE", "Online Room Mode", "战术地图", "列=每5格数字", "01", "1", "█", "▰", "▲", "●", "☠", "✦", "│",
		"HostPlay", "LongNick", "AI-1", "连接状态: 已连接",
		"生命值: 75/100", "弹药: 6/8", "装弹", "淘汰数",
		"事件日志", "HostPlay 命中 AI-1，造成 25 伤害。",
		"图例", "▲ 你", "● 其他 Player/Host", "☠ Computer Opponent",
		"█ 墙", "▰ 掩体", "━ 轨迹", "✧ 命中", "K! 击杀", "## 阻挡", "* LongNick", "AI: 1/1",
	} {
		if !strings.Contains(view, want) {
			t.Fatalf("online view missing %q:\n%s", want, view)
		}
	}
	if !strings.Contains(view, "Space/F 开火") || !strings.Contains(view, "R 装弹") {
		t.Fatalf("online view should show fire and reload controls:\n%s", view)
	}

	updated, _ := model.Update(tea.KeyPressMsg{Code: 'd', Text: "d"})
	model = updated.(Model)
	if got := model.onlineSnapshot.Players[1].Position; got != (game.Position{X: 2, Y: 2}) {
		t.Fatalf("online key input predicted local movement to %+v", got)
	}
}

func TestOnlineMatchViewHighlightsLocalDamageAndOutcome(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	model.screen = screenOnline
	model.onlineLocalID = "p1"
	model.onlineSnapshot = &game.OnlineSnapshot{
		Map: tuiTestArena(
			[]string{
				"#####",
				"#...#",
				"#####",
			},
			game.Position{X: 1, Y: 1},
			nil,
		),
		Players: []game.OnlinePlayerSnapshot{
			{ID: "host", Nickname: "HostPlay", Position: game.Position{X: 1, Y: 1}, Aim: game.DirectionEast, Alive: true, Health: game.StartingHealth, AmmoCurrent: 7, AmmoMax: game.BasicRifleMagazineSize, IsHost: true},
			{ID: "p1", Nickname: "Guest", Position: game.Position{X: 2, Y: 1}, Aim: game.DirectionWest, Alive: false, Health: game.StartingHealth - game.BasicRifleDamage, AmmoCurrent: 6, AmmoMax: game.BasicRifleMagazineSize},
		},
		Events:     []string{"HostPlay 命中 Guest，造成 25 伤害。"},
		Outcome:    game.OutcomeVictory,
		WinnerID:   "host",
		WinnerName: "HostPlay",
	}

	view := model.View().Content
	for _, want := range []string{"受到攻击：1 次 / -25 HP", "对局结束", "获胜者: HostPlay"} {
		if !strings.Contains(view, want) {
			t.Fatalf("online ended match should show %q alert text:\n%s", want, view)
		}
	}
}

func TestOnlineModeViewUsesTacticalDashboardSections(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	model.screen = screenOnline
	model.onlineLocalID = "host"
	model.onlineSnapshot = &game.OnlineSnapshot{
		Map: game.PresetMap(),
		Players: []game.OnlinePlayerSnapshot{
			{ID: "host", Nickname: "HostPlay", Alive: true, Health: game.StartingHealth, AmmoCurrent: game.BasicRifleMagazineSize, AmmoMax: game.BasicRifleMagazineSize, IsHost: true},
		},
		Outcome: game.OutcomeActive,
	}

	view := model.View().Content
	for _, want := range []string{
		"MAP / 地图",
		"PLAYER / 本地状态",
		"COMBAT / 战斗反馈",
		"EVENTS / 事件日志",
		"CONTROLS / 操作",
		"WASD 移动",
	} {
		if !strings.Contains(view, want) {
			t.Fatalf("online dashboard should include section %q:\n%s", want, view)
		}
	}
}

func TestOnlineMatchViewExplainsLocalEliminationAndNextAction(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	model.screen = screenOnline
	model.onlineLocalID = "p1"
	model.onlineSnapshot = &game.OnlineSnapshot{
		Map: tuiTestArena(
			[]string{
				"#####",
				"#...#",
				"#####",
			},
			game.Position{X: 1, Y: 1},
			nil,
		),
		Players: []game.OnlinePlayerSnapshot{
			{ID: "host", Nickname: "HostPlay", Position: game.Position{X: 1, Y: 1}, Aim: game.DirectionEast, Alive: true, Health: game.StartingHealth, AmmoCurrent: 7, AmmoMax: game.BasicRifleMagazineSize, IsHost: true},
			{ID: "p1", Nickname: "Guest", Position: game.Position{X: 2, Y: 1}, Aim: game.DirectionWest, Alive: false, Health: 0, AmmoCurrent: 6, AmmoMax: game.BasicRifleMagazineSize},
		},
		Events:  []string{"HostPlay 淘汰 Guest。"},
		Outcome: game.OutcomeActive,
	}

	view := model.View().Content
	for _, want := range []string{"你已被淘汰", "等待本局结束", "按 Esc 离开房间", "按 Ctrl+C 退出"} {
		if !strings.Contains(view, want) {
			t.Fatalf("online view should explain local elimination and next action %q:\n%s", want, view)
		}
	}
}

func TestOnlineLocalEliminationOverlaysKillMessageAndKeepsBackgroundUnits(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	model.screen = screenOnline
	model.onlineLocalID = "p1"
	model.onlineSnapshot = &game.OnlineSnapshot{
		Map: tuiTestArena(
			[]string{
				"#######",
				"#.....#",
				"#.....#",
				"#.....#",
				"#######",
			},
			game.Position{X: 1, Y: 1},
			nil,
		),
		Players: []game.OnlinePlayerSnapshot{
			{ID: "host", Nickname: "HostPlay", Position: game.Position{X: 1, Y: 1}, Aim: game.DirectionEast, Alive: true, Health: game.StartingHealth, IsHost: true},
			{ID: "p1", Nickname: "Guest", Position: game.Position{X: 3, Y: 3}, Aim: game.DirectionWest, Alive: false, Health: 0},
		},
		Computers: []game.OnlineComputerSnapshot{
			{ID: "cpu-1", Nickname: "AI-1", Position: game.Position{X: 5, Y: 1}, Aim: game.DirectionWest, Alive: true, Health: game.StartingHealth},
		},
		Events:  []string{"HostPlay 淘汰 Guest。"},
		Outcome: game.OutcomeActive,
	}

	mapView := strings.Join(renderOnlineMap(*model.onlineSnapshot, model.onlineLocalID), "\n")
	for _, want := range []string{"你被击杀", "●", "☠"} {
		if !strings.Contains(mapView, want) {
			t.Fatalf("online map should keep active background units while overlaying %q:\n%s", want, mapView)
		}
	}
}

func TestOnlineLocalKillShowsCenteredKillBannerAndExplosion(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	model.screen = screenOnline
	model.onlineLocalID = "host"
	model.onlineSnapshot = &game.OnlineSnapshot{
		Map: tuiTestArena(
			[]string{
				"#######",
				"#.....#",
				"#.....#",
				"#######",
			},
			game.Position{X: 1, Y: 1},
			nil,
		),
		Players: []game.OnlinePlayerSnapshot{
			{ID: "host", Nickname: "Ace", Position: game.Position{X: 1, Y: 1}, Aim: game.DirectionEast, Alive: true, Health: game.StartingHealth, IsHost: true},
			{ID: "p1", Nickname: "Guest", Position: game.Position{X: 3, Y: 1}, Aim: game.DirectionWest, Alive: false, Health: 0},
		},
		Computers: []game.OnlineComputerSnapshot{
			{ID: "cpu-1", Nickname: "AI-1", Position: game.Position{X: 5, Y: 2}, Aim: game.DirectionWest, Alive: true, Health: game.StartingHealth},
		},
		Tracers: []game.Tracer{
			{
				Cells:          []game.Position{{X: 2, Y: 1}, {X: 3, Y: 1}},
				Impact:         game.ShotImpactCombatant,
				ImpactPosition: game.Position{X: 3, Y: 1},
				Eliminated:     true,
			},
		},
		Events:  []string{"Ace 淘汰 Guest。"},
		Outcome: game.OutcomeActive,
	}

	mapView := strings.Join(renderOnlineMap(*model.onlineSnapshot, model.onlineLocalID), "\n")
	for _, want := range []string{"击杀 Guest", "K!", "✹", "☠"} {
		if !strings.Contains(mapView, want) {
			t.Fatalf("online local kill map should show %q and keep background units:\n%s", want, mapView)
		}
	}
}

func TestOnlineViewFitsMinimumHeightWithFullRoomSnapshot(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 100, Height: 32})
	model = updated.(Model)
	model.screen = screenOnline
	model.onlineLocalID = "p1"

	snapshot := game.OnlineSnapshot{
		Map:        game.PresetMap(),
		Connection: "Connected",
		Events: []string{
			"AI-1 命中 Player，造成 25 伤害。",
			"AI-2 开火，未命中目标。",
			"HostPlay 命中 AI-1，造成 25 伤害。",
			"AI-3 的射击被半掩体阻挡。",
		},
	}
	for i := 0; i < game.MaxOnlinePlayers; i++ {
		id := "p" + strconv.Itoa(i)
		if i == 0 {
			id = "host"
		}
		if i == 1 {
			id = "p1"
		}
		snapshot.Players = append(snapshot.Players, game.OnlinePlayerSnapshot{
			ID:          id,
			Nickname:    "Player",
			Position:    game.Position{X: 3 + i*2, Y: 3},
			Aim:         game.DirectionEast,
			Alive:       true,
			Health:      game.StartingHealth,
			AmmoCurrent: game.BasicRifleMagazineSize,
			AmmoMax:     game.BasicRifleMagazineSize,
			IsHost:      i == 0,
		})
	}
	for i := 0; i < 12; i++ {
		snapshot.Computers = append(snapshot.Computers, game.OnlineComputerSnapshot{
			ID:          "cpu",
			Nickname:    "AI",
			Position:    game.Position{X: 34 - i%4, Y: 3 + i},
			Aim:         game.DirectionWest,
			Alive:       i < 10,
			Health:      game.StartingHealth,
			AmmoCurrent: game.BasicRifleMagazineSize,
			AmmoMax:     game.BasicRifleMagazineSize,
		})
	}
	model.onlineSnapshot = &snapshot

	view := model.View().Content
	minHeight := config.DefaultAppConfig().TUI.MinHeight
	if got := len(strings.Split(view, "\n")); got > minHeight {
		t.Fatalf("online view line count = %d, want at most %d:\n%s", got, minHeight, view)
	}
	assertNoRenderedLineWiderThan(t, view, config.DefaultAppConfig().TUI.MinWidth)
	if !strings.Contains(view, "Players: 8/8") || !strings.Contains(view, "AI: 10/12") {
		t.Fatalf("online compact view should summarize full room players and AIs:\n%s", view)
	}
}

func TestClientLobbyHostDisconnectShowsActionableMessage(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	model.screen = screenLobby
	model.lobbyRole = lobbyRoleClient
	model.lobbyGeneration = 1

	updated, _ := model.Update(lobbyEventMsg{
		event:      lan.Event{Err: errors.New("host disconnected: EOF")},
		generation: 1,
	})
	model = updated.(Model)

	if !strings.Contains(model.status, "Host 在对局开始前断开连接") {
		t.Fatalf("lobby host disconnect status = %q", model.status)
	}
}

func TestClientMatchHostDisconnectShowsActionableMessage(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	model.screen = screenOnline
	model.lobbyRole = lobbyRoleClient
	model.lobbyGeneration = 1
	model.onlineSnapshot = &game.OnlineSnapshot{}

	updated, _ := model.Update(lobbyEventMsg{
		event:      lan.Event{Err: errors.New("host disconnected: EOF")},
		generation: 1,
	})
	model = updated.(Model)

	if !strings.Contains(model.status, "Host 在对局中断开连接") {
		t.Fatalf("match host disconnect status = %q", model.status)
	}
}

func TestRoomShutdownMessageDoesNotCrashTUI(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	model.screen = screenOnline
	model.lobbyRole = lobbyRoleClient
	model.lobbyGeneration = 1
	model.onlineSnapshot = &game.OnlineSnapshot{}

	updated, cmd := model.Update(lobbyClosedMsg{generation: 1})
	model = updated.(Model)

	if cmd != nil {
		t.Fatalf("lobby closed command = %v, want nil", cmd)
	}
	if model.screen != screenMenu {
		t.Fatalf("screen = %v, want menu", model.screen)
	}
	if !strings.Contains(model.status, "Online 房间已关闭") {
		t.Fatalf("room shutdown status = %q", model.status)
	}
}

func tuiTestArena(rows []string, localSpawn game.Position, opponentSpawns []game.Position) game.Map {
	height := len(rows)
	width := len(rows[0])
	tiles := make([]game.Tile, 0, width*height)
	for _, row := range rows {
		for _, cell := range row {
			switch cell {
			case '#':
				tiles = append(tiles, game.TileWall)
			case '+':
				tiles = append(tiles, game.TileHalfCover)
			default:
				tiles = append(tiles, game.TileFloor)
			}
		}
	}
	return game.Map{
		Width:          width,
		Height:         height,
		Tiles:          tiles,
		LocalSpawn:     localSpawn,
		OpponentSpawns: opponentSpawns,
	}
}
