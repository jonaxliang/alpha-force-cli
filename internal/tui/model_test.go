package tui

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"alpha-force-cli/internal/config"
	"alpha-force-cli/internal/game"
	lan "alpha-force-cli/internal/net"
)

func TestMenuViewShowsRequiredEntries(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	model = updated.(Model)

	view := model.View()
	for _, entry := range []string{"ALPHA FORCE", "战术终端", "主菜单", "单人模式", "创建房间", "加入房间", "本地设置", "当前玩家", "↑/↓ 或 j/k 选择"} {
		if !strings.Contains(view, entry) {
			t.Fatalf("menu view missing %q:\n%s", entry, view)
		}
	}
}

func TestViewShowsResizeMessageWhenTerminalIsTooSmall(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 99, Height: 31})
	model = updated.(Model)

	view := model.View()
	if !strings.Contains(view, "Resize terminal") {
		t.Fatalf("small terminal view should ask user to resize:\n%s", view)
	}
	if !strings.Contains(view, "100x32") {
		t.Fatalf("small terminal view should mention minimum size:\n%s", view)
	}
}

func TestSoloModeViewIncludesMapHUDAndNickname(t *testing.T) {
	settings := config.DefaultSettings()
	settings.Nickname = "Ace"
	model := NewModel(settings, nil)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	model = updated.(Model)

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)

	view := model.View()
	for _, want := range []string{
		"Solo Mode", "A", "1", "█", "▰", "▲", "▿", "Ace",
		"生命值", "弹药", "淘汰数", "对局结果", "Computer Opponents",
		"事件日志", "图例", "▲ 本地 Player", "▵ Computer Opponent",
		"█ Wall", "▰ Half Cover", "× 射击轨迹",
	} {
		if !strings.Contains(view, want) {
			t.Fatalf("solo mode view missing %q:\n%s", want, view)
		}
	}
}

func TestSoloModeViewCentersLargeTacticalMapAndShowsUnitOutline(t *testing.T) {
	settings := config.DefaultSettings()
	settings.Nickname = "Ace"
	model := NewModel(settings, nil)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 180, Height: 40})
	model = updated.(Model)

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	model.match.SetLocalAim(game.DirectionEast)

	view := model.View()
	if !strings.Contains(view, "▶") {
		t.Fatalf("solo mode should render local directional token:\n%s", view)
	}
	if !strings.Contains(view, "◃") && !strings.Contains(view, "▿") && !strings.Contains(view, "▵") {
		t.Fatalf("solo mode should render computer directional token:\n%s", view)
	}
	if !strings.Contains(view, "██") || !strings.Contains(view, "··") {
		t.Fatalf("solo mode should render a larger two-column tactical grid:\n%s", view)
	}
	if !hasIndentedLineContaining(view, "Solo Mode") {
		t.Fatalf("solo mode battle view should be centered in wide terminals:\n%s", view)
	}
}

func TestTacticalMapDoesNotRenderUnitNamesInsideGrid(t *testing.T) {
	settings := config.DefaultSettings()
	settings.Nickname = "Ace"
	model := NewModel(settings, nil)
	model.screen = screenSolo
	model.match = game.NewSoloMatch(settings.Nickname)

	mapView := strings.Join(model.renderMap(), "\n")
	for _, name := range []string{"Ace", "CPU-1", "CPU-2"} {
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
			{ID: "cpu-1", Nickname: "CPU-1", Position: game.Position{X: 3, Y: 1}, Aim: game.DirectionWest, Alive: true, Health: game.StartingHealth},
		},
	}
	onlineMapView := strings.Join(renderOnlineMap(snapshot), "\n")
	for _, name := range []string{"HostPlay", "LongNick", "CPU-1"} {
		if strings.Contains(onlineMapView, name) {
			t.Fatalf("online tactical map should use symbols only and keep %q out of the grid:\n%s", name, onlineMapView)
		}
	}
}

func hasIndentedLineContaining(view, text string) bool {
	for _, line := range strings.Split(view, "\n") {
		if strings.HasPrefix(line, " ") && strings.Contains(line, text) {
			return true
		}
	}
	return false
}

func TestSoloModeFireReloadAndTracerRender(t *testing.T) {
	settings := config.DefaultSettings()
	settings.Nickname = "Ace"
	model := NewModel(settings, nil)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	model = updated.(Model)

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	model.match.SetLocalAim(model.match.LocalPlayer().Aim.Rotate(2))

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}})
	model = updated.(Model)

	view := model.View()
	if !strings.Contains(view, "×") {
		t.Fatalf("solo mode should render shot tracer after fire:\n%s", view)
	}
	if !strings.Contains(view, "弹药: 7/8") {
		t.Fatalf("solo mode should update ammo after fire:\n%s", view)
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	model = updated.(Model)
	view = model.View()
	if !strings.Contains(view, "Reloading") {
		t.Fatalf("solo mode should show reload state:\n%s", view)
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

	view := model.View()
	if !strings.Contains(view, "受到攻击！-25 HP") {
		t.Fatalf("solo mode should show a strong hit warning for local damage:\n%s", view)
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

	view := model.View()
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
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)

	view := model.View()
	if !strings.Contains(view, "Host IP") || !strings.Contains(view, "127.0.0.1") {
		t.Fatalf("join room should ask for host IP:\n%s", view)
	}

	model.input.SetValue("192.168.1.20")
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)

	view = model.View()
	if !strings.Contains(view, "Host Port") || !strings.Contains(view, "45678") {
		t.Fatalf("join room should ask for host port:\n%s", view)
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

	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)

	if !strings.Contains(model.status, "Only the Host Player can start") {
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
			{ID: "cpu-1", Nickname: "CPU-1", Position: game.Position{X: 3, Y: 1}, Aim: game.DirectionWest, Alive: true, Health: game.StartingHealth, AmmoCurrent: 8, AmmoMax: 8},
		},
		Tracers:    []game.Tracer{{Cells: []game.Position{{X: 2, Y: 1}}}},
		Events:     []string{"HostPlay hit CPU-1 for 25."},
		Connection: "Connected",
	}

	view := model.View()
	for _, want := range []string{
		"Online Room Mode", "A", "1", "█", "▰", "▶", "●", "◃", "×",
		"HostPlay", "LongNick", "CPU-1", "Connection: Connected",
		"生命值: 75/100", "弹药: 6/8", "Reloading", "淘汰数",
		"事件日志", "HostPlay hit CPU-1 for 25.",
		"图例", "▲ Host Player", "● 其他 Player", "▵ Computer Opponent",
		"█ Wall", "▰ Half Cover", "× 射击轨迹", "* LongNick", "CPU CPU-1",
	} {
		if !strings.Contains(view, want) {
			t.Fatalf("online view missing %q:\n%s", want, view)
		}
	}
	if !strings.Contains(view, "Space/F fire") || !strings.Contains(view, "R reload") {
		t.Fatalf("online view should show fire and reload controls:\n%s", view)
	}

	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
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
		Events:     []string{"HostPlay hit Guest for 25."},
		Outcome:    game.OutcomeVictory,
		WinnerID:   "host",
		WinnerName: "HostPlay",
	}

	view := model.View()
	for _, want := range []string{"受到攻击！-25 HP", "对局结束", "Winner: HostPlay"} {
		if !strings.Contains(view, want) {
			t.Fatalf("online ended match should show %q alert text:\n%s", want, view)
		}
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

	if !strings.Contains(model.status, "Host disconnected before the match started") {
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

	if !strings.Contains(model.status, "Host disconnected during the match") {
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
	if !strings.Contains(model.status, "Online room closed") {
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
