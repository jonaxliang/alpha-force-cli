package game_test

import (
	"testing"
	"time"

	"github.com/jonaxliang/alpha-force-cli/internal/game"
	"github.com/jonaxliang/alpha-force-cli/internal/i18n"
)

func TestLocalPlayerMovementBlockedByWallAndHalfCover(t *testing.T) {
	match := game.NewMatch(game.Map{
		Width:      3,
		Height:     3,
		LocalSpawn: game.Position{X: 1, Y: 1},
		Tiles: []game.Tile{
			game.TileFloor, game.TileWall, game.TileFloor,
			game.TileHalfCover, game.TileFloor, game.TileFloor,
			game.TileFloor, game.TileFloor, game.TileFloor,
		},
	}, "Ace", 2)

	if moved := match.MoveLocal(game.DirectionNorth); moved {
		t.Fatalf("expected wall tile to block movement")
	}
	if got := match.LocalPlayer().Position; got != (game.Position{X: 1, Y: 1}) {
		t.Fatalf("wall movement changed position to %+v", got)
	}

	if moved := match.MoveLocal(game.DirectionWest); moved {
		t.Fatalf("expected half cover tile to block movement")
	}
	if got := match.LocalPlayer().Position; got != (game.Position{X: 1, Y: 1}) {
		t.Fatalf("half cover movement changed position to %+v", got)
	}
}

func TestLocalPlayerMovementAllowedOnFloor(t *testing.T) {
	match := game.NewMatch(game.Map{
		Width:      3,
		Height:     3,
		LocalSpawn: game.Position{X: 1, Y: 1},
		Tiles: []game.Tile{
			game.TileFloor, game.TileFloor, game.TileFloor,
			game.TileFloor, game.TileFloor, game.TileFloor,
			game.TileFloor, game.TileFloor, game.TileFloor,
		},
	}, "Ace", 2)

	if moved := match.MoveLocal(game.DirectionEast); !moved {
		t.Fatalf("expected floor tile to allow movement")
	}
	if got, want := match.LocalPlayer().Position, (game.Position{X: 2, Y: 1}); got != want {
		t.Fatalf("position = %+v, want %+v", got, want)
	}
	if got := match.LocalPlayer().Aim; got != game.DirectionEast {
		t.Fatalf("aim after east movement = %s, want %s", got, game.DirectionEast)
	}
}

func TestLocalPlayerMovementInputControlsAimWhenBlocked(t *testing.T) {
	match := game.NewMatch(game.Map{
		Width:      3,
		Height:     3,
		LocalSpawn: game.Position{X: 1, Y: 1},
		Tiles: []game.Tile{
			game.TileFloor, game.TileWall, game.TileFloor,
			game.TileHalfCover, game.TileFloor, game.TileFloor,
			game.TileFloor, game.TileFloor, game.TileFloor,
		},
	}, "Ace", 2)
	match.SetLocalAim(game.DirectionEast)

	if moved := match.MoveLocal(game.DirectionWest); moved {
		t.Fatalf("expected half cover tile to block movement")
	}
	if got := match.LocalPlayer().Aim; got != game.DirectionWest {
		t.Fatalf("aim after blocked west input = %s, want %s", got, game.DirectionWest)
	}
}

func TestAimRotationAdjustsDirection(t *testing.T) {
	match := game.NewMatch(game.Map{
		Width:      3,
		Height:     3,
		LocalSpawn: game.Position{X: 1, Y: 1},
		Tiles: []game.Tile{
			game.TileFloor, game.TileFloor, game.TileFloor,
			game.TileFloor, game.TileFloor, game.TileFloor,
			game.TileFloor, game.TileFloor, game.TileFloor,
		},
	}, "Ace", 2)

	if got := match.LocalPlayer().Aim; got != game.DirectionNorth {
		t.Fatalf("initial aim = %s, want %s", got, game.DirectionNorth)
	}

	match.RotateLocalAim(1)
	if got := match.LocalPlayer().Aim; got != game.DirectionNorthEast {
		t.Fatalf("clockwise aim = %s, want %s", got, game.DirectionNorthEast)
	}

	match.RotateLocalAim(-1)
	if got := match.LocalPlayer().Aim; got != game.DirectionNorth {
		t.Fatalf("counter-clockwise aim = %s, want %s", got, game.DirectionNorth)
	}
}

func TestSoloMatchCreatesPresetMapAndOpponents(t *testing.T) {
	match := game.NewSoloMatch("LongNickname")

	if match.Map().Width == 0 || match.Map().Height == 0 {
		t.Fatalf("solo match should use a non-empty preset map")
	}
	if match.LocalPlayer().Health != 100 {
		t.Fatalf("local health = %d, want 100", match.LocalPlayer().Health)
	}
	if got := match.LocalPlayer().Nickname; got != "LongNick" {
		t.Fatalf("nickname = %q, want truncated visible nickname", got)
	}
	if len(match.ComputerOpponents()) < 2 {
		t.Fatalf("computer opponent count = %d, want at least 2", len(match.ComputerOpponents()))
	}
	if got := match.ComputerOpponents()[0].Nickname; got != "AI-1" {
		t.Fatalf("computer opponent nickname = %q, want AI-1", got)
	}
}

func TestSoloOpeningCountdownFreezesLocalInputsAndComputerOpponents(t *testing.T) {
	match := game.NewMatch(testArena(
		[]string{
			"#######",
			"#.....#",
			"#######",
		},
		game.Position{X: 1, Y: 1},
		[]game.Position{{X: 4, Y: 1}, {X: 5, Y: 1}},
	), "Ace", 2)
	match.StartOpeningCountdown(game.OpeningCountdownDuration)

	startLocal := match.LocalPlayer()
	startOpponents := match.ComputerOpponents()
	if got := match.OpeningCountdownRemaining(); got != game.OpeningCountdownDuration {
		t.Fatalf("opening countdown = %s, want %s", got, game.OpeningCountdownDuration)
	}

	if moved := match.MoveLocal(game.DirectionEast); moved {
		t.Fatalf("local movement should be frozen during opening countdown")
	}
	match.RotateLocalAim(1)
	match.SetLocalAim(game.DirectionEast)
	if result := match.FireLocal(); result.Fired || result.Reason != "opening countdown" {
		t.Fatalf("fire during opening countdown = %+v, want blocked by countdown", result)
	}
	if reloading := match.ReloadLocal(); reloading {
		t.Fatalf("reload should be frozen during opening countdown")
	}
	if local := match.LocalPlayer(); local.Position != startLocal.Position || local.Aim != startLocal.Aim || local.AmmoCurrent != startLocal.AmmoCurrent {
		t.Fatalf("local changed during opening countdown: start %+v got %+v", startLocal, local)
	}

	match.Tick(3 * time.Second)
	if got := match.OpeningCountdownRemaining(); got != 2*time.Second {
		t.Fatalf("opening countdown after 3s = %s, want 2s", got)
	}
	if local := match.LocalPlayer(); local.Health != startLocal.Health {
		t.Fatalf("local health changed during opening countdown: %d", local.Health)
	}
	for i, opponent := range match.ComputerOpponents() {
		if opponent.Position != startOpponents[i].Position || opponent.AmmoCurrent != startOpponents[i].AmmoCurrent {
			t.Fatalf("opponent %d changed during opening countdown: start %+v got %+v", i, startOpponents[i], opponent)
		}
	}

	match.Tick(2 * time.Second)
	if got := match.OpeningCountdownRemaining(); got != 0 {
		t.Fatalf("opening countdown after full duration = %s, want 0", got)
	}
	match.SetLocalAim(game.DirectionEast)
	if result := match.FireLocal(); !result.Fired {
		t.Fatalf("fire after opening countdown should be allowed: %+v", result)
	}
}

func TestMatchOpponentCountFollowsV1Bounds(t *testing.T) {
	arena := game.Map{
		Width:      3,
		Height:     3,
		LocalSpawn: game.Position{X: 1, Y: 1},
		Tiles: []game.Tile{
			game.TileFloor, game.TileFloor, game.TileFloor,
			game.TileFloor, game.TileFloor, game.TileFloor,
			game.TileFloor, game.TileFloor, game.TileFloor,
		},
	}

	if got := len(game.NewMatch(arena, "Ace", 0).ComputerOpponents()); got != 2 {
		t.Fatalf("opponent count lower bound = %d, want 2", got)
	}
	if got := len(game.NewMatch(arena, "Ace", 20).ComputerOpponents()); got != 12 {
		t.Fatalf("opponent count upper bound = %d, want 12", got)
	}
}

func TestOnlineMatchCreatesOnePlayerPerLobbyPlayerUpToEight(t *testing.T) {
	players := []game.OnlinePlayer{
		{ID: "host", Nickname: "HostPlayer"},
		{ID: "p1", Nickname: "Bravo"},
		{ID: "p2", Nickname: "Charlie"},
		{ID: "p3", Nickname: "Delta"},
		{ID: "p4", Nickname: "Echo"},
		{ID: "p5", Nickname: "Foxtrot"},
		{ID: "p6", Nickname: "Golf"},
		{ID: "p7", Nickname: "Hotel"},
	}

	match, err := game.NewOnlineMatch(game.PresetMap(), players)
	if err != nil {
		t.Fatalf("NewOnlineMatch() error = %v", err)
	}
	snapshot := match.Snapshot()
	if len(snapshot.Players) != 8 {
		t.Fatalf("online players = %d, want 8", len(snapshot.Players))
	}
	if snapshot.Players[0].Nickname != "HostPlay" {
		t.Fatalf("nickname = %q, want visible 8-rune nickname", snapshot.Players[0].Nickname)
	}
	if got := len(snapshot.Computers); got != 12 {
		t.Fatalf("online computer opponents = %d, want capped at 12 for 8 players", got)
	}

	tooMany := append(players, game.OnlinePlayer{ID: "p8", Nickname: "India"})
	if _, err := game.NewOnlineMatch(game.PresetMap(), tooMany); err == nil {
		t.Fatalf("NewOnlineMatch() accepted %d players, want max 8 error", len(tooMany))
	}
}

func TestOnlineMatchComputerOpponentCountFollowsPlayerCountBounds(t *testing.T) {
	for _, tt := range []struct {
		name    string
		arena   game.Map
		players []game.OnlinePlayer
		want    int
	}{
		{name: "single player minimum", arena: onlineCombatArena(), players: []game.OnlinePlayer{{ID: "host", Nickname: "Host"}}, want: 2},
		{name: "two per player", arena: onlineCombatArena(), players: []game.OnlinePlayer{{ID: "host", Nickname: "Host"}, {ID: "p1", Nickname: "Guest"}}, want: 4},
		{name: "maximum twelve", players: []game.OnlinePlayer{
			{ID: "host", Nickname: "Host"},
			{ID: "p1", Nickname: "P1"},
			{ID: "p2", Nickname: "P2"},
			{ID: "p3", Nickname: "P3"},
			{ID: "p4", Nickname: "P4"},
			{ID: "p5", Nickname: "P5"},
			{ID: "p6", Nickname: "P6"},
			{ID: "p7", Nickname: "P7"},
		}, arena: game.PresetMap(), want: 12},
	} {
		t.Run(tt.name, func(t *testing.T) {
			match, err := game.NewOnlineMatch(tt.arena, tt.players)
			if err != nil {
				t.Fatalf("NewOnlineMatch() error = %v", err)
			}
			if got := len(match.Snapshot().Computers); got != tt.want {
				t.Fatalf("computer opponents = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestOnlineOpeningCountdownBroadcastsRemainingTimeAndIgnoresInput(t *testing.T) {
	arena := onlineCombatArena()
	match, err := game.NewOnlineMatch(arena, []game.OnlinePlayer{
		{ID: "host", Nickname: "Host"},
		{ID: "p1", Nickname: "Guest"},
	})
	if err != nil {
		t.Fatalf("NewOnlineMatch() error = %v", err)
	}
	match.StartOpeningCountdown(game.OpeningCountdownDuration)

	start := match.Snapshot()
	hostStart := onlinePlayerSnapshot(t, start, "host")
	if got := start.OpeningCountdownRemaining; got != game.OpeningCountdownDuration {
		t.Fatalf("snapshot opening countdown = %s, want %s", got, game.OpeningCountdownDuration)
	}

	east := game.DirectionEast
	match.ApplyInput(game.OnlineInput{PlayerID: "host", Move: &east, Aim: &east, Fire: true})
	snapshot := match.Tick(time.Second)
	host := onlinePlayerSnapshot(t, snapshot, "host")
	if host.Position != hostStart.Position || host.Aim != hostStart.Aim || host.AmmoCurrent != hostStart.AmmoCurrent {
		t.Fatalf("host changed during opening countdown: start %+v got %+v", hostStart, host)
	}
	if got := snapshot.OpeningCountdownRemaining; got != 4*time.Second {
		t.Fatalf("snapshot opening countdown after 1s = %s, want 4s", got)
	}

	match.Tick(4 * time.Second)
	match.ApplyInput(game.OnlineInput{PlayerID: "host", Move: &east, Aim: &east})
	snapshot = match.Tick()
	if got := onlinePlayerPosition(t, snapshot, "host"); got == hostStart.Position {
		t.Fatalf("host did not move after opening countdown ended; position = %+v", got)
	}
}

func TestOnlineMatchUsesAIComputerOpponentNames(t *testing.T) {
	match, err := game.NewOnlineMatch(onlineCombatArena(), []game.OnlinePlayer{{ID: "host", Nickname: "Host"}})
	if err != nil {
		t.Fatalf("NewOnlineMatch() error = %v", err)
	}

	snapshot := match.Snapshot()
	if len(snapshot.Computers) == 0 {
		t.Fatalf("online match should create computer opponents")
	}
	if got := snapshot.Computers[0].Nickname; got != "AI-1" {
		t.Fatalf("computer opponent nickname = %q, want AI-1", got)
	}
}

func TestComputerOpponentsHaveDistinctBehaviorTypesInSnapshots(t *testing.T) {
	match, err := game.NewOnlineMatch(onlineCombatArena(), []game.OnlinePlayer{
		{ID: "host", Nickname: "Host"},
		{ID: "p1", Nickname: "Guest"},
	})
	if err != nil {
		t.Fatalf("NewOnlineMatch() error = %v", err)
	}

	snapshot := match.Snapshot()
	seen := map[string]bool{}
	for _, computer := range snapshot.Computers {
		if computer.Behavior == "" {
			t.Fatalf("computer snapshot missing behavior type: %+v", computer)
		}
		seen[computer.Behavior] = true
	}
	if len(seen) < 3 {
		t.Fatalf("computer behavior types = %+v, want at least 3 distinct types", seen)
	}
}

func TestOnlineMatchComputerOpponentMovementWaitsForAccumulatedTickTime(t *testing.T) {
	arena := testArena(
		[]string{
			"#######",
			"#..#..#",
			"#.....#",
			"#######",
		},
		game.Position{X: 1, Y: 1},
		[]game.Position{{X: 5, Y: 1}, {X: 5, Y: 2}},
	)
	arena.PlayerSpawns = []game.Position{{X: 1, Y: 1}}
	match, err := game.NewOnlineMatch(arena, []game.OnlinePlayer{{ID: "host", Nickname: "Host"}})
	if err != nil {
		t.Fatalf("NewOnlineMatch() error = %v", err)
	}

	start := onlineComputerPosition(t, match.Snapshot(), "cpu-1")
	for i := 0; i < 3; i++ {
		snapshot := match.Tick(100 * time.Millisecond)
		if got := onlineComputerPosition(t, snapshot, "cpu-1"); got != start {
			t.Fatalf("computer moved after %d00ms to %+v, want throttled at %+v", i+1, got, start)
		}
	}

	snapshot := match.Tick(100 * time.Millisecond)
	if got := onlineComputerPosition(t, snapshot, "cpu-1"); got == start {
		t.Fatalf("computer position = %+v after enough accumulated time, want one movement step", got)
	}
}

func TestOnlineMatchAppliesInputAndBlocksWallHalfCoverAndOccupied(t *testing.T) {
	arena := testArena(
		[]string{
			"#######",
			"#.+...#",
			"#.....#",
			"#.....#",
			"#######",
		},
		game.Position{X: 1, Y: 1},
		[]game.Position{{X: 5, Y: 1}, {X: 5, Y: 2}, {X: 5, Y: 3}, {X: 4, Y: 1}, {X: 4, Y: 2}, {X: 4, Y: 3}},
	)
	arena.PlayerSpawns = []game.Position{{X: 1, Y: 1}, {X: 2, Y: 2}, {X: 3, Y: 2}}
	match, err := game.NewOnlineMatch(arena, []game.OnlinePlayer{
		{ID: "host", Nickname: "Host"},
		{ID: "p1", Nickname: "Guest"},
		{ID: "p2", Nickname: "Third"},
	})
	if err != nil {
		t.Fatalf("NewOnlineMatch() error = %v", err)
	}

	aimEast := game.DirectionEast
	match.ApplyInput(game.OnlineInput{PlayerID: "host", Move: &aimEast, Aim: &aimEast})
	match.Tick()
	if got := onlinePlayerPosition(t, match.Snapshot(), "host"); got != (game.Position{X: 1, Y: 1}) {
		t.Fatalf("host moved into half cover: %+v", got)
	}
	if got := onlinePlayerAim(t, match.Snapshot(), "host"); got != game.DirectionEast {
		t.Fatalf("host aim = %s, want east", got)
	}

	north := game.DirectionNorth
	match.ApplyInput(game.OnlineInput{PlayerID: "host", Move: &north})
	match.Tick()
	if got := onlinePlayerPosition(t, match.Snapshot(), "host"); got != (game.Position{X: 1, Y: 1}) {
		t.Fatalf("host moved into wall: %+v", got)
	}

	match.ApplyInput(game.OnlineInput{PlayerID: "p1", Move: &aimEast})
	match.Tick()
	if got := onlinePlayerPosition(t, match.Snapshot(), "p1"); got != (game.Position{X: 2, Y: 2}) {
		t.Fatalf("p1 moved into occupied tile: %+v", got)
	}

	south := game.DirectionSouth
	match.ApplyInput(game.OnlineInput{PlayerID: "host", Move: &south})
	match.Tick()
	if got := onlinePlayerPosition(t, match.Snapshot(), "host"); got != (game.Position{X: 1, Y: 2}) {
		t.Fatalf("host position = %+v, want floor movement", got)
	}
}

func TestOnlineMatchHostResolvesPlayerFireHealthEliminationTracerAndVictory(t *testing.T) {
	match, err := game.NewOnlineMatch(onlineCombatArena(), []game.OnlinePlayer{
		{ID: "host", Nickname: "Host"},
		{ID: "p1", Nickname: "Guest"},
	})
	if err != nil {
		t.Fatalf("NewOnlineMatch() error = %v", err)
	}

	east := game.DirectionEast
	match.ApplyInput(game.OnlineInput{PlayerID: "host", Aim: &east, Fire: true})
	snapshot := match.Tick(game.BasicRifleCooldown)

	guest := onlinePlayerSnapshot(t, snapshot, "p1")
	if got, want := guest.Health, game.StartingHealth-game.BasicRifleDamage; got != want {
		t.Fatalf("guest health = %d, want %d", got, want)
	}
	host := onlinePlayerSnapshot(t, snapshot, "host")
	if got := host.AmmoCurrent; got != game.BasicRifleMagazineSize-1 {
		t.Fatalf("host ammo = %d, want one shot spent", got)
	}
	if len(snapshot.Tracers) != 1 || len(snapshot.Tracers[0].Cells) == 0 {
		t.Fatalf("snapshot should broadcast a shot tracer: %+v", snapshot.Tracers)
	}
	if !containsEvent(snapshot.Events, "Host 命中 Guest，造成 25 伤害。") {
		t.Fatalf("snapshot events missing hit log: %+v", snapshot.Events)
	}

	for i := 0; i < 3; i++ {
		match.ApplyInput(game.OnlineInput{PlayerID: "host", Aim: &east, Fire: true})
		snapshot = match.Tick(game.BasicRifleCooldown)
	}
	guest = onlinePlayerSnapshot(t, snapshot, "p1")
	if guest.Alive || guest.Health != 0 {
		t.Fatalf("guest after lethal PvP fire = %+v, want eliminated", guest)
	}
	host = onlinePlayerSnapshot(t, snapshot, "host")
	if got := host.Eliminations; got != 1 {
		t.Fatalf("host eliminations = %d, want 1", got)
	}
	if snapshot.Outcome != game.OutcomeVictory || snapshot.WinnerID != "host" || snapshot.WinnerName != "Host" {
		t.Fatalf("snapshot victory = outcome %s winner %q/%q, want Host player win", snapshot.Outcome, snapshot.WinnerID, snapshot.WinnerName)
	}
}

func TestOnlineMatchRejectsAddPlayerAfterOutcome(t *testing.T) {
	match, err := game.NewOnlineMatch(onlineCombatArena(), []game.OnlinePlayer{
		{ID: "host", Nickname: "Host"},
		{ID: "p1", Nickname: "Guest"},
	})
	if err != nil {
		t.Fatalf("NewOnlineMatch() error = %v", err)
	}

	east := game.DirectionEast
	for i := 0; i < 4; i++ {
		match.ApplyInput(game.OnlineInput{PlayerID: "host", Aim: &east, Fire: true})
		match.Tick(game.BasicRifleCooldown)
	}
	if got := match.Snapshot().Outcome; got != game.OutcomeVictory {
		t.Fatalf("outcome = %s, want victory before late add", got)
	}

	if err := match.AddPlayer(game.OnlinePlayer{ID: "late", Nickname: "Late"}); err == nil {
		t.Fatal("AddPlayer after outcome succeeded, want error")
	}
	if got := len(match.Snapshot().Players); got != 2 {
		t.Fatalf("players after rejected late add = %d, want 2", got)
	}
}

func TestOnlineMatchHostResolvesReloadStateFromInput(t *testing.T) {
	match, err := game.NewOnlineMatch(onlineCombatArena(), []game.OnlinePlayer{{ID: "host", Nickname: "Host"}})
	if err != nil {
		t.Fatalf("NewOnlineMatch() error = %v", err)
	}

	east := game.DirectionEast
	match.ApplyInput(game.OnlineInput{PlayerID: "host", Aim: &east, Fire: true})
	match.Tick(game.BasicRifleCooldown)
	match.ApplyInput(game.OnlineInput{PlayerID: "host", Reload: true})
	snapshot := match.Tick(time.Millisecond)
	host := onlinePlayerSnapshot(t, snapshot, "host")
	if !host.Reloading || host.AmmoCurrent != game.BasicRifleMagazineSize-1 {
		t.Fatalf("host reload snapshot = %+v, want reloading with spent magazine", host)
	}

	snapshot = match.Tick(game.BasicRifleReloadTime)
	host = onlinePlayerSnapshot(t, snapshot, "host")
	if host.Reloading || host.AmmoCurrent != game.BasicRifleMagazineSize {
		t.Fatalf("host after reload = %+v, want full magazine and not reloading", host)
	}
}

func TestOnlineMatchComputerOpponentsCanWinWhenAllPlayersEliminated(t *testing.T) {
	match, err := game.NewOnlineMatch(onlineCombatArena(), []game.OnlinePlayer{{ID: "host", Nickname: "Host"}})
	if err != nil {
		t.Fatalf("NewOnlineMatch() error = %v", err)
	}

	var snapshot game.OnlineSnapshot
	for i := 0; i < 20; i++ {
		snapshot = match.Tick(game.BasicRifleCooldown)
		if snapshot.Outcome != game.OutcomeActive {
			break
		}
	}

	host := onlinePlayerSnapshot(t, snapshot, "host")
	if host.Alive || host.Health != 0 {
		t.Fatalf("host after AI assault = %+v, want eliminated", host)
	}
	if snapshot.Outcome != game.OutcomeFailure || snapshot.WinnerID != "computers" || snapshot.WinnerName != "Computer Opponents" {
		t.Fatalf("snapshot outcome = %s winner %q/%q, want computer opponents win", snapshot.Outcome, snapshot.WinnerID, snapshot.WinnerName)
	}
}

func TestBasicRifleConstants(t *testing.T) {
	if game.BasicRifleDamage != 25 {
		t.Fatalf("damage = %d, want 25", game.BasicRifleDamage)
	}
	if game.BasicRifleMagazineSize != 8 {
		t.Fatalf("magazine = %d, want 8", game.BasicRifleMagazineSize)
	}
	if game.BasicRifleCooldown != 400*time.Millisecond {
		t.Fatalf("cooldown = %s, want 400ms", game.BasicRifleCooldown)
	}
	if game.BasicRifleReloadTime != 1500*time.Millisecond {
		t.Fatalf("reload time = %s, want 1.5s", game.BasicRifleReloadTime)
	}
}

func TestFireLocalHitsFirstCombatantBeforeLaterTargets(t *testing.T) {
	match := game.NewMatch(testArena(
		[]string{
			"#######",
			"#.....#",
			"#######",
		},
		game.Position{X: 1, Y: 1},
		[]game.Position{{X: 3, Y: 1}, {X: 5, Y: 1}},
	), "Ace", 2)
	match.SetLocalAim(game.DirectionEast)

	result := match.FireLocal()
	if !result.Fired {
		t.Fatalf("expected local fire to succeed")
	}
	if result.Impact != game.ShotImpactCombatant {
		t.Fatalf("impact = %v, want combatant", result.Impact)
	}
	if result.TargetID != "cpu-1" {
		t.Fatalf("target = %q, want cpu-1", result.TargetID)
	}

	opponents := match.ComputerOpponents()
	if got, want := opponents[0].Health, game.StartingHealth-game.BasicRifleDamage; got != want {
		t.Fatalf("first opponent health = %d, want %d", got, want)
	}
	if got := opponents[1].Health; got != game.StartingHealth {
		t.Fatalf("second opponent health = %d, want untouched", got)
	}
	if len(match.Tracers()) != 1 || len(match.Tracers()[0].Cells) == 0 {
		t.Fatalf("expected a visible tracer after firing")
	}
}

func TestFireLocalStopsAtHalfCoverAndWallBeforeCombatants(t *testing.T) {
	tests := []struct {
		name       string
		row        string
		wantImpact game.ShotImpact
		wantHit    game.Position
	}{
		{name: "half cover", row: "#..+.C.#", wantImpact: game.ShotImpactHalfCover, wantHit: game.Position{X: 3, Y: 1}},
		{name: "wall", row: "#..#.C.#", wantImpact: game.ShotImpactWall, wantHit: game.Position{X: 3, Y: 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			match := game.NewMatch(testArena(
				[]string{
					"########",
					tt.row,
					"########",
				},
				game.Position{X: 1, Y: 1},
				[]game.Position{{X: 5, Y: 1}, {X: 6, Y: 1}},
			), "Ace", 2)
			match.SetLocalAim(game.DirectionEast)

			result := match.FireLocal()
			if !result.Fired {
				t.Fatalf("expected local fire to succeed")
			}
			if result.Impact != tt.wantImpact {
				t.Fatalf("impact = %v, want %v", result.Impact, tt.wantImpact)
			}
			if result.Position != tt.wantHit {
				t.Fatalf("hit position = %+v, want %+v", result.Position, tt.wantHit)
			}
			if got := match.ComputerOpponents()[0].Health; got != game.StartingHealth {
				t.Fatalf("blocked opponent health = %d, want untouched", got)
			}
		})
	}
}

func TestLocalRifleAmmoCooldownAndReloadTiming(t *testing.T) {
	match := game.NewMatch(testArena(
		[]string{
			"###########",
			"#..+......#",
			"###########",
		},
		game.Position{X: 1, Y: 1},
		[]game.Position{{X: 8, Y: 1}, {X: 9, Y: 1}},
	), "Ace", 2)
	match.SetLocalAim(game.DirectionEast)

	if result := match.FireLocal(); !result.Fired {
		t.Fatalf("first shot should fire")
	}
	if got := match.LocalPlayer().AmmoCurrent; got != game.BasicRifleMagazineSize-1 {
		t.Fatalf("ammo after first shot = %d, want %d", got, game.BasicRifleMagazineSize-1)
	}
	if result := match.FireLocal(); result.Fired {
		t.Fatalf("shot during cooldown should not fire")
	}
	match.Tick(game.BasicRifleCooldown - time.Millisecond)
	if result := match.FireLocal(); result.Fired {
		t.Fatalf("shot before cooldown completes should not fire")
	}
	match.Tick(time.Millisecond)
	if result := match.FireLocal(); !result.Fired {
		t.Fatalf("shot after cooldown should fire")
	}

	for match.LocalPlayer().AmmoCurrent > 0 {
		match.Tick(game.BasicRifleCooldown)
		match.FireLocal()
	}
	if result := match.FireLocal(); result.Fired {
		t.Fatalf("empty rifle should not fire")
	}

	match.ReloadLocal()
	if !match.LocalPlayer().Reloading {
		t.Fatalf("expected reload to start")
	}
	match.Tick(game.BasicRifleReloadTime - time.Millisecond)
	if got := match.LocalPlayer().AmmoCurrent; got != 0 {
		t.Fatalf("ammo before reload completes = %d, want 0", got)
	}
	match.Tick(time.Millisecond)
	if local := match.LocalPlayer(); local.Reloading || local.AmmoCurrent != game.BasicRifleMagazineSize {
		t.Fatalf("local after reload = %+v, want full magazine and not reloading", local)
	}
}

func TestEliminatingAllOpponentsEndsSoloInVictory(t *testing.T) {
	match := game.NewMatch(testArena(
		[]string{
			"########",
			"#......#",
			"########",
		},
		game.Position{X: 1, Y: 1},
		[]game.Position{{X: 3, Y: 1}, {X: 5, Y: 1}},
	), "Ace", 2)
	match.SetLocalAim(game.DirectionEast)

	fireUntilReady := func() {
		t.Helper()
		result := match.FireLocal()
		if !result.Fired {
			t.Fatalf("expected shot to fire, result: %+v", result)
		}
		match.Tick(game.BasicRifleCooldown)
	}
	for i := 0; i < 8; i++ {
		fireUntilReady()
	}

	if got := match.Outcome(); got != game.OutcomeVictory {
		t.Fatalf("outcome = %v, want victory", got)
	}
	if got := match.LocalPlayer().Eliminations; got != 2 {
		t.Fatalf("local eliminations = %d, want 2", got)
	}
	for _, opponent := range match.ComputerOpponents() {
		if opponent.Alive {
			t.Fatalf("opponent should be eliminated: %+v", opponent)
		}
	}
}

func TestComputerOpponentsCanEliminateLocalPlayerForSoloFailure(t *testing.T) {
	match := game.NewMatch(testArena(
		[]string{
			"#######",
			"#.....#",
			"#######",
		},
		game.Position{X: 1, Y: 1},
		[]game.Position{{X: 4, Y: 1}, {X: 5, Y: 1}},
	), "Ace", 2)

	for i := 0; i < 20 && match.Outcome() == game.OutcomeActive; i++ {
		match.Tick(game.BasicRifleCooldown)
	}

	if got := match.Outcome(); got != game.OutcomeFailure {
		t.Fatalf("outcome = %v, want failure", got)
	}
	if local := match.LocalPlayer(); local.Alive || local.Health != 0 {
		t.Fatalf("local = %+v, want eliminated with zero health", local)
	}
}

func TestComputerOpponentFireCadenceIsSlowerThanBasicRifleCooldown(t *testing.T) {
	match := game.NewMatch(testArena(
		[]string{
			"#######",
			"#.....#",
			"#######",
		},
		game.Position{X: 1, Y: 1},
		[]game.Position{{X: 4, Y: 1}, {X: 5, Y: 1}},
	), "Ace", 2)

	match.Tick(3 * time.Second)
	afterFirstShot := match.LocalPlayer().Health
	if afterFirstShot != game.StartingHealth-game.BasicRifleDamage {
		t.Fatalf("local health after first AI shot = %d, want %d", afterFirstShot, game.StartingHealth-game.BasicRifleDamage)
	}

	match.Tick(game.BasicRifleCooldown)
	if got := match.LocalPlayer().Health; got != afterFirstShot {
		t.Fatalf("AI fired again after only BasicRifleCooldown: health = %d, want %d", got, afterFirstShot)
	}

	match.Tick(800 * time.Millisecond)
	if got, want := match.LocalPlayer().Health, afterFirstShot-game.BasicRifleDamage; got != want {
		t.Fatalf("AI did not fire after slower cadence elapsed: health = %d, want %d", got, want)
	}
}

func TestTracersDecayOverTicks(t *testing.T) {
	match := game.NewMatch(testArena(
		[]string{
			"#######",
			"#.....#",
			"#######",
		},
		game.Position{X: 1, Y: 1},
		[]game.Position{{X: 4, Y: 1}, {X: 5, Y: 1}},
	), "Ace", 2)
	match.SetLocalAim(game.DirectionEast)

	match.FireLocal()
	if len(match.Tracers()) == 0 {
		t.Fatalf("expected tracer to be visible immediately")
	}
	match.Tick(game.TracerLifetime)
	if len(match.Tracers()) != 0 {
		t.Fatalf("expected tracer to expire after %s", game.TracerLifetime)
	}
}

func TestShotTracerIncludesImpactFeedback(t *testing.T) {
	match := game.NewMatch(testArena(
		[]string{
			"######",
			"#....#",
			"######",
		},
		game.Position{X: 1, Y: 1},
		[]game.Position{{X: 3, Y: 1}, {X: 4, Y: 1}},
	), "Ace", 2)
	match.SetLocalAim(game.DirectionEast)

	var result game.ShotResult
	for i := 0; i < game.StartingHealth/game.BasicRifleDamage; i++ {
		result = match.FireLocal()
		if !result.Fired {
			t.Fatalf("expected local fire %d to succeed", i+1)
		}
		if !result.Eliminated {
			match.Tick(game.BasicRifleCooldown)
		}
	}
	if !result.Eliminated {
		t.Fatalf("final shot should eliminate target: %+v", result)
	}

	tracers := match.Tracers()
	if len(tracers) != 1 {
		t.Fatalf("tracer count = %d, want 1", len(tracers))
	}
	if tracers[0].Impact != game.ShotImpactCombatant {
		t.Fatalf("tracer impact = %v, want combatant", tracers[0].Impact)
	}
	if got, want := tracers[0].ImpactPosition, (game.Position{X: 3, Y: 1}); got != want {
		t.Fatalf("tracer impact position = %+v, want %+v", got, want)
	}
	if !tracers[0].Eliminated {
		t.Fatalf("lethal tracer should be marked eliminated: %+v", tracers[0])
	}
}

func TestCombatEventsUseChineseActionableCopy(t *testing.T) {
	match := game.NewMatch(testArena(
		[]string{
			"#######",
			"#.....#",
			"#######",
		},
		game.Position{X: 1, Y: 1},
		[]game.Position{{X: 3, Y: 1}, {X: 5, Y: 1}},
	), "Ace", 2)
	match.SetLocalAim(game.DirectionEast)

	match.FireLocal()
	if !containsEvent(match.Events(), "Ace 命中 AI-1，造成 25 伤害。") {
		t.Fatalf("events missing Chinese hit copy: %+v", match.Events())
	}

	for i := 0; i < 3; i++ {
		match.Tick(game.BasicRifleCooldown)
		match.FireLocal()
	}
	if !containsEvent(match.Events(), "Ace 淘汰 AI-1。") {
		t.Fatalf("events missing Chinese elimination copy: %+v", match.Events())
	}
}

func TestCombatEventsUseEnglishWhenMatchLanguageIsEnglish(t *testing.T) {
	match := game.NewMatchWithLanguage(testArena(
		[]string{
			"#######",
			"#.....#",
			"#######",
		},
		game.Position{X: 1, Y: 1},
		[]game.Position{{X: 3, Y: 1}, {X: 5, Y: 1}},
	), "Ace", 2, i18n.LanguageEnglish)
	match.SetLocalAim(game.DirectionEast)

	match.FireLocal()
	if !containsEvent(match.Events(), "Ace hit AI-1 for 25 damage.") {
		t.Fatalf("events missing English hit copy: %+v", match.Events())
	}
	if containsEvent(match.Events(), "Ace 命中 AI-1，造成 25 伤害。") {
		t.Fatalf("English match should not emit Chinese hit copy: %+v", match.Events())
	}

	for i := 0; i < 3; i++ {
		match.Tick(game.BasicRifleCooldown)
		match.FireLocal()
	}
	if !containsEvent(match.Events(), "Ace eliminated AI-1.") {
		t.Fatalf("events missing English elimination copy: %+v", match.Events())
	}
}

func TestSoloSettlementTracksPostMatchStats(t *testing.T) {
	match := game.NewMatch(testArena(
		[]string{
			"########",
			"#......#",
			"########",
		},
		game.Position{X: 1, Y: 1},
		[]game.Position{{X: 3, Y: 1}, {X: 5, Y: 1}},
	), "Ace", 2)
	match.SetLocalAim(game.DirectionEast)

	for match.Outcome() == game.OutcomeActive {
		result := match.FireLocal()
		if !result.Fired {
			t.Fatalf("settlement flow shot did not fire: %+v", result)
		}
		if match.Outcome() == game.OutcomeActive {
			match.Tick(game.BasicRifleCooldown)
		}
	}

	settlement := match.Settlement()
	if settlement.Outcome != game.OutcomeVictory {
		t.Fatalf("settlement outcome = %s, want victory", settlement.Outcome)
	}
	if settlement.WinnerName != "Ace" {
		t.Fatalf("settlement winner = %q, want Ace", settlement.WinnerName)
	}
	if settlement.Local.ShotsFired != 8 || settlement.Local.Hits != 8 || settlement.Local.DamageDealt != 200 || settlement.Local.Eliminations != 2 {
		t.Fatalf("local settlement stats = %+v, want 8 shots, 8 hits, 200 damage, 2 eliminations", settlement.Local)
	}
	if settlement.Duration <= 0 {
		t.Fatalf("settlement duration = %s, want positive match time", settlement.Duration)
	}
	if len(settlement.Computers) != 2 {
		t.Fatalf("settlement computers = %d, want 2", len(settlement.Computers))
	}
}

func TestOnlineShotTracerIncludesImpactFeedback(t *testing.T) {
	match, err := game.NewOnlineMatch(onlineCombatArena(), []game.OnlinePlayer{
		{ID: "host", Nickname: "Host"},
		{ID: "p1", Nickname: "Guest"},
	})
	if err != nil {
		t.Fatalf("NewOnlineMatch() error = %v", err)
	}

	aim := game.DirectionEast
	var snapshot game.OnlineSnapshot
	for i := 0; i < game.StartingHealth/game.BasicRifleDamage; i++ {
		match.ApplyInput(game.OnlineInput{PlayerID: "host", Aim: &aim, Fire: true})
		snapshot = match.Tick(game.BasicRifleCooldown)
	}

	if len(snapshot.Tracers) != 1 {
		t.Fatalf("snapshot tracer count = %d, want 1", len(snapshot.Tracers))
	}
	if snapshot.Tracers[0].Impact != game.ShotImpactCombatant {
		t.Fatalf("snapshot tracer impact = %v, want combatant", snapshot.Tracers[0].Impact)
	}
	if got, want := snapshot.Tracers[0].ImpactPosition, (game.Position{X: 3, Y: 1}); got != want {
		t.Fatalf("snapshot tracer impact position = %+v, want %+v", got, want)
	}
	if !snapshot.Tracers[0].Eliminated {
		t.Fatalf("lethal snapshot tracer should be marked eliminated: %+v", snapshot.Tracers[0])
	}
}

func TestOnlineSnapshotIncludesSettlementAfterOutcome(t *testing.T) {
	match, err := game.NewOnlineMatch(onlineCombatArena(), []game.OnlinePlayer{
		{ID: "host", Nickname: "Host"},
		{ID: "p1", Nickname: "Guest"},
	})
	if err != nil {
		t.Fatalf("NewOnlineMatch() error = %v", err)
	}

	east := game.DirectionEast
	var snapshot game.OnlineSnapshot
	for i := 0; i < game.StartingHealth/game.BasicRifleDamage; i++ {
		match.ApplyInput(game.OnlineInput{PlayerID: "host", Aim: &east, Fire: true})
		snapshot = match.Tick(game.BasicRifleCooldown)
	}

	if snapshot.Settlement == nil {
		t.Fatalf("ended online snapshot missing settlement: %+v", snapshot)
	}
	if snapshot.Settlement.WinnerName != "Host" {
		t.Fatalf("settlement winner = %q, want Host", snapshot.Settlement.WinnerName)
	}
	host := settlementCombatant(t, snapshot.Settlement.Players, "host")
	if host.ShotsFired != 4 || host.Hits != 4 || host.DamageDealt != 100 || host.Eliminations != 1 {
		t.Fatalf("host settlement stats = %+v, want lethal PvP stats", host)
	}
}

func onlinePlayerPosition(t *testing.T, snapshot game.OnlineSnapshot, id string) game.Position {
	t.Helper()
	for _, player := range snapshot.Players {
		if player.ID == id {
			return player.Position
		}
	}
	t.Fatalf("snapshot missing player %q: %+v", id, snapshot.Players)
	return game.Position{}
}

func onlinePlayerAim(t *testing.T, snapshot game.OnlineSnapshot, id string) game.Direction {
	t.Helper()
	for _, player := range snapshot.Players {
		if player.ID == id {
			return player.Aim
		}
	}
	t.Fatalf("snapshot missing player %q: %+v", id, snapshot.Players)
	return game.DirectionNorth
}

func onlinePlayerSnapshot(t *testing.T, snapshot game.OnlineSnapshot, id string) game.OnlinePlayerSnapshot {
	t.Helper()
	for _, player := range snapshot.Players {
		if player.ID == id {
			return player
		}
	}
	t.Fatalf("snapshot missing player %q: %+v", id, snapshot.Players)
	return game.OnlinePlayerSnapshot{}
}

func onlineComputerPosition(t *testing.T, snapshot game.OnlineSnapshot, id string) game.Position {
	t.Helper()
	for _, computer := range snapshot.Computers {
		if computer.ID == id {
			return computer.Position
		}
	}
	t.Fatalf("snapshot missing computer %q: %+v", id, snapshot.Computers)
	return game.Position{}
}

func containsEvent(events []string, want string) bool {
	for _, event := range events {
		if event == want {
			return true
		}
	}
	return false
}

func settlementCombatant(t *testing.T, combatants []game.CombatantSettlement, id string) game.CombatantSettlement {
	t.Helper()
	for _, combatant := range combatants {
		if combatant.ID == id {
			return combatant
		}
	}
	t.Fatalf("settlement missing combatant %q: %+v", id, combatants)
	return game.CombatantSettlement{}
}

func onlineCombatArena() game.Map {
	arena := testArena(
		[]string{
			"#########",
			"#.....+.#",
			"#.......#",
			"#########",
		},
		game.Position{X: 1, Y: 1},
		[]game.Position{{X: 5, Y: 1}, {X: 6, Y: 2}, {X: 7, Y: 2}, {X: 5, Y: 2}},
	)
	arena.PlayerSpawns = []game.Position{{X: 1, Y: 1}, {X: 3, Y: 1}, {X: 1, Y: 2}, {X: 2, Y: 2}, {X: 3, Y: 2}, {X: 4, Y: 2}, {X: 5, Y: 2}, {X: 6, Y: 2}}
	return arena
}

func testArena(rows []string, localSpawn game.Position, opponentSpawns []game.Position) game.Map {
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
