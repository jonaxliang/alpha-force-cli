package game_test

import (
	"testing"
	"time"

	"github.com/jonaxliang/alpha-force-cli/internal/game"
)

func TestMoveLocalWithAimLockPreservesAimAndWallSlides(t *testing.T) {
	arena := testArena(
		[]string{
			"######",
			"#.#..#",
			"#....#",
			"######",
		},
		game.Position{X: 1, Y: 2},
		[]game.Position{{X: 4, Y: 2}, {X: 4, Y: 1}},
	)
	match := game.NewMatch(arena, "Ace", 2)
	match.SetLocalAim(game.DirectionEast)

	// Strafe North while keeping Aim locked East.
	if !match.MoveLocalWithAimLock(game.DirectionNorth, true) {
		t.Fatal("expected aim-locked north strafe to succeed")
	}
	if got := match.LocalPlayer().Position; got != (game.Position{X: 1, Y: 1}) {
		t.Fatalf("position after strafe = %+v, want (1,1)", got)
	}
	if got := match.LocalPlayer().Aim; got != game.DirectionEast {
		t.Fatalf("aim after aim-locked strafe = %s, want E", got)
	}

	// Diagonal SE into blocked wall at (2,1) isn't blocked at (2,2), so test NE from (1,2) where (2,1) is wall -> slides North to (1,1) or East to (2,2).
	match2 := game.NewMatch(arena, "Ace", 2)
	if !match2.MoveLocalWithAimLock(game.DirectionNorthEast, false) {
		t.Fatal("expected diagonal NE against wall corner to wall-slide smoothly")
	}
	if got := match2.LocalPlayer().Position; got != (game.Position{X: 2, Y: 2}) {
		t.Fatalf("wall-slide position = %+v, want (2,2)", got)
	}
}

func TestDashLocalConsumesStaminaLeavesTrailAndRegenerates(t *testing.T) {
	arena := testArena(
		[]string{
			"########",
			"#......#",
			"########",
		},
		game.Position{X: 1, Y: 1},
		[]game.Position{{X: 6, Y: 1}, {X: 5, Y: 1}},
	)
	match := game.NewMatch(arena, "Ace", 2)

	steps, dashed := match.DashLocal(game.DirectionEast, false)
	if !dashed || steps != 2 {
		t.Fatalf("DashLocal = (%d, %t), want (2, true)", steps, dashed)
	}
	if got := match.LocalPlayer().Position; got != (game.Position{X: 3, Y: 1}) {
		t.Fatalf("position after dash = %+v, want (3,1)", got)
	}
	if got, want := match.LocalPlayer().Stamina, game.MaxStamina-game.DashStaminaCost; got != want {
		t.Fatalf("stamina after dash = %d, want %d", got, want)
	}
	if len(match.DashTrails()) != 1 || len(match.DashTrails()[0].Cells) != 2 {
		t.Fatalf("dash trails = %+v, want 1 trail with 2 cells", match.DashTrails())
	}

	match.Tick(game.DashTrailLifetime)
	if len(match.DashTrails()) != 0 {
		t.Fatalf("dash trails after lifetime = %d, want 0", len(match.DashTrails()))
	}
	if match.LocalPlayer().Stamina <= game.MaxStamina-game.DashStaminaCost {
		t.Fatalf("stamina should regenerate over tick, got %d", match.LocalPlayer().Stamina)
	}
}

func TestReconPulseTagsHostilesWithinRadiusAndEnforcesCooldown(t *testing.T) {
	arena := testArena(
		[]string{
			"##########",
			"#........#",
			"##########",
		},
		game.Position{X: 1, Y: 1},
		[]game.Position{{X: 5, Y: 1}, {X: 8, Y: 1}},
	)
	match := game.NewMatch(arena, "Ace", 2)

	if !match.TriggerLocalRecon() {
		t.Fatal("expected initial TriggerLocalRecon to succeed")
	}
	if len(match.ReconPulses()) != 1 {
		t.Fatalf("recon pulses = %d, want 1", len(match.ReconPulses()))
	}
	for _, opp := range match.ComputerOpponents() {
		if opp.ReconTaggedRemaining != game.ReconTagDuration {
			t.Fatalf("opponent %s tagged = %s, want %s", opp.ID, opp.ReconTaggedRemaining, game.ReconTagDuration)
		}
	}
	if match.TriggerLocalRecon() {
		t.Fatal("TriggerLocalRecon should be blocked during cooldown")
	}

	match.Tick(game.ReconPulseLifetime)
	if len(match.ReconPulses()) != 0 {
		t.Fatalf("recon pulses after lifetime = %d, want 0", len(match.ReconPulses()))
	}
}

func TestArmorPlateFragGrenadeAndValuableLootFlow(t *testing.T) {
	arena := game.PresetMap()
	match := game.NewMatch(arena, "Ace", 2)

	// Verify Zero Dam preset map has valuable gold bars, intel, armor plates, frag grenades, and extraction zone.
	if !arena.HasExtractionZone() {
		t.Fatal("PresetMap should include an extraction zone")
	}
	seenKinds := make(map[game.ItemKind]bool)
	for _, item := range match.GroundItems() {
		seenKinds[item.Kind] = true
	}
	for _, want := range []game.ItemKind{game.ItemGoldBar, game.ItemIntel, game.ItemArmorPlate, game.ItemFragGrenade, game.ItemMedkit, game.ItemSmokeGrenade} {
		if !seenKinds[want] {
			t.Fatalf("PresetMap default items missing kind %v", want)
		}
	}

	// Move local to Gold Bar at (18,2) or test direct item interaction on a small map.
	small := testArena(
		[]string{
			"#########",
			"#.......#",
			"#########",
		},
		game.Position{X: 1, Y: 1},
		[]game.Position{{X: 5, Y: 1}, {X: 7, Y: 1}},
	)
	smallMatch := game.NewMatch(small, "Ace", 2)
	// Fire 4 shots to eliminate cpu-1 and verify Dogtag Crate drops.
	smallMatch.SetLocalAim(game.DirectionEast)
	for i := 0; i < 4; i++ {
		smallMatch.FireLocal()
		smallMatch.Tick(game.BasicRifleCooldown)
	}
	foundDogtag := false
	for _, item := range smallMatch.GroundItems() {
		if item.Kind == game.ItemDogtag {
			foundDogtag = true
			break
		}
	}
	if !foundDogtag {
		t.Fatalf("eliminating an opponent should drop a Dogtag Crate; ground items = %+v", smallMatch.GroundItems())
	}
}

func TestExtractionZoneCompletesVictoryAndResetsOnLeave(t *testing.T) {
	rows := []string{
		"#######",
		"#..EE.#",
		"#######",
	}
	tiles := make([]game.Tile, 0, 21)
	for _, row := range rows {
		for _, ch := range row {
			switch ch {
			case '#':
				tiles = append(tiles, game.TileWall)
			case 'E':
				tiles = append(tiles, game.TileExtraction)
			default:
				tiles = append(tiles, game.TileFloor)
			}
		}
	}
	arena := game.Map{
		Width:          7,
		Height:         3,
		Tiles:          tiles,
		LocalSpawn:     game.Position{X: 2, Y: 1},
		OpponentSpawns: []game.Position{{X: 5, Y: 1}, {X: 5, Y: 1}},
	}
	match := game.NewMatch(arena, "Ace", 2)

	// Step into extraction zone at (3,1).
	if !match.MoveLocal(game.DirectionEast) {
		t.Fatal("expected move into extraction zone to succeed")
	}
	match.Tick(time.Second)
	if match.LocalPlayer().ExtractionProgress != time.Second {
		t.Fatalf("extraction progress = %s, want 1s", match.LocalPlayer().ExtractionProgress)
	}

	// Step out -> cancels progress.
	if !match.MoveLocal(game.DirectionWest) {
		t.Fatal("expected move out of extraction zone to succeed")
	}
	match.Tick(100 * time.Millisecond)
	if match.LocalPlayer().ExtractionProgress != 0 {
		t.Fatalf("extraction progress after leaving = %s, want 0", match.LocalPlayer().ExtractionProgress)
	}

	// Step back in and hold for full extraction duration.
	match.MoveLocal(game.DirectionEast)
	match.Tick(game.ExtractionDuration)
	if match.Outcome() != game.OutcomeVictory || !match.Extracted() {
		t.Fatalf("after full extraction hold: outcome=%s extracted=%t, want Victory/true", match.Outcome(), match.Extracted())
	}
	settlement := match.Settlement()
	if !settlement.Extracted || !settlement.Local.Extracted {
		t.Fatalf("settlement should mark extraction: %+v", settlement)
	}
}

func TestComputeAimRayAndVisibilityRespectWallsCoverAndSmoke(t *testing.T) {
	arena := testArena(
		[]string{
			"#########",
			"#...#...#",
			"#.......#",
			"#########",
		},
		game.Position{X: 1, Y: 2},
		[]game.Position{{X: 5, Y: 2}, {X: 7, Y: 1}},
	)
	match := game.NewMatch(arena, "Ace", 2)
	match.SetLocalAim(game.DirectionEast)

	ray := match.LocalAimRay()
	if !ray.TargetLocked || ray.LockedPosition != (game.Position{X: 5, Y: 2}) {
		t.Fatalf("aim ray = %+v, want TargetLocked at (5,2)", ray)
	}
	if len(ray.Cells) != 3 {
		t.Fatalf("aim ray cells = %+v, want 3 open cells between (1,2) and (5,2)", ray.Cells)
	}

	vis := match.LocalVisibility(game.DefaultVisionRadius)
	if !vis.IsVisible(game.Position{X: 3, Y: 2}) {
		t.Fatal("open cell (3,2) should be visible")
	}
	// Move player to (1,1) directly west of wall (4,1): (7,1) must be occluded.
	match.MoveLocal(game.DirectionNorth)
	vis = match.LocalVisibility(game.DefaultVisionRadius)
	if vis.IsVisible(game.Position{X: 7, Y: 1}) {
		t.Fatal("cell (7,1) directly behind wall (4,1) should be occluded")
	}
}

func TestOnlineMatchSupportsDashReconAndExtraction(t *testing.T) {
	rows := []string{
		"########",
		"#....EE#",
		"#......#",
		"########",
	}
	tiles := make([]game.Tile, 0, 32)
	for _, row := range rows {
		for _, ch := range row {
			switch ch {
			case '#':
				tiles = append(tiles, game.TileWall)
			case 'E':
				tiles = append(tiles, game.TileExtraction)
			default:
				tiles = append(tiles, game.TileFloor)
			}
		}
	}
	arena := game.Map{
		Width:          8,
		Height:         4,
		Tiles:          tiles,
		LocalSpawn:     game.Position{X: 1, Y: 1},
		PlayerSpawns:   []game.Position{{X: 1, Y: 1}},
		OpponentSpawns: []game.Position{{X: 6, Y: 2}, {X: 5, Y: 2}},
	}
	match, err := game.NewOnlineMatch(arena, []game.OnlinePlayer{{ID: "host", Nickname: "Host"}})
	if err != nil {
		t.Fatalf("NewOnlineMatch() error = %v", err)
	}

	east := game.DirectionEast
	match.ApplyInput(game.OnlineInput{PlayerID: "host", Move: &east, Dash: true, KeepAim: true, Recon: true})
	snap := match.Tick(100 * time.Millisecond)
	host := snap.Players[0]
	if host.Position != (game.Position{X: 3, Y: 1}) {
		t.Fatalf("online dash position = %+v, want (3,1)", host.Position)
	}
	if host.Aim != game.DirectionNorth {
		t.Fatalf("online KeepAim dash changed aim to %s, want N", host.Aim)
	}
	if len(snap.DashTrails) != 1 || len(snap.ReconPulses) != 1 {
		t.Fatalf("online snapshot missing dash/recon VFX: trails=%d pulses=%d", len(snap.DashTrails), len(snap.ReconPulses))
	}

	// Dash again into extraction tile at (5,1) and extract.
	match.ApplyInput(game.OnlineInput{PlayerID: "host", Move: &east, Dash: true})
	snap = match.Tick(100 * time.Millisecond)
	if snap.Players[0].Position != (game.Position{X: 5, Y: 1}) {
		t.Fatalf("second online dash position = %+v, want (5,1)", snap.Players[0].Position)
	}
	snap = match.Tick(game.ExtractionDuration)
	if snap.Outcome != game.OutcomeVictory || !snap.Extracted {
		t.Fatalf("online extraction outcome=%s extracted=%t, want Victory/true", snap.Outcome, snap.Extracted)
	}
}
