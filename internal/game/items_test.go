package game

import (
	"testing"
	"time"

	"github.com/jonaxliang/alpha-force-cli/internal/ai"
)

func TestLocalPickupStoresItemsInFirstFiveSlots(t *testing.T) {
	match := NewMatch(testItemArena(
		[]string{
			"#####",
			"#...#",
			"#####",
		},
		Position{X: 1, Y: 1},
		[]Position{{X: 3, Y: 1}, {X: 2, Y: 1}},
	), "Ace", 2)
	match.items = []GroundItem{
		{ID: "smoke-1", Kind: ItemSmokeGrenade, Position: match.local.Position},
		{ID: "med-1", Kind: ItemMedkit, Position: match.local.Position},
		{ID: "smoke-2", Kind: ItemSmokeGrenade, Position: match.local.Position},
		{ID: "med-2", Kind: ItemMedkit, Position: match.local.Position},
		{ID: "smoke-3", Kind: ItemSmokeGrenade, Position: match.local.Position},
		{ID: "med-3", Kind: ItemMedkit, Position: match.local.Position},
	}

	for i := 0; i < MaxInventorySlots; i++ {
		if result := match.PickupLocalItem(); !result.PickedUp {
			t.Fatalf("pickup %d failed: %+v", i+1, result)
		}
	}
	if result := match.PickupLocalItem(); result.PickedUp || result.Reason != "inventory full" {
		t.Fatalf("sixth pickup = %+v, want inventory full", result)
	}

	local := match.LocalPlayer()
	if got := len(local.Inventory); got != MaxInventorySlots {
		t.Fatalf("inventory slots = %d, want %d", got, MaxInventorySlots)
	}
	if got := len(match.GroundItems()); got != 1 {
		t.Fatalf("ground items = %d, want 1 item left on the tile", got)
	}
}

func TestLocalMedkitHealsAndConsumesInventorySlot(t *testing.T) {
	match := NewMatch(testItemArena(
		[]string{
			"#####",
			"#...#",
			"#####",
		},
		Position{X: 1, Y: 1},
		[]Position{{X: 3, Y: 1}, {X: 2, Y: 1}},
	), "Ace", 2)
	match.local.Health = 70
	match.local.Inventory = []InventoryItem{{Kind: ItemMedkit}}

	result := match.UseLocalInventorySlot(1)
	if !result.Used || result.Kind != ItemMedkit {
		t.Fatalf("UseLocalInventorySlot(1) = %+v, want used medkit", result)
	}
	if got, want := match.LocalPlayer().Health, StartingHealth; got != want {
		t.Fatalf("health after medkit = %d, want %d", got, want)
	}
	if got := len(match.LocalPlayer().Inventory); got != 0 {
		t.Fatalf("inventory after medkit = %d, want empty", got)
	}
}

func TestSmokeGrenadeCreatesTemporaryLineOfSightBlocker(t *testing.T) {
	match := NewMatch(testItemArena(
		[]string{
			"#######",
			"#.....#",
			"#######",
		},
		Position{X: 1, Y: 1},
		[]Position{{X: 5, Y: 1}, {X: 4, Y: 1}},
	), "Ace", 2)
	match.local.Inventory = []InventoryItem{{Kind: ItemSmokeGrenade}}

	if result := match.UseLocalInventorySlot(1); !result.Used || result.Kind != ItemSmokeGrenade {
		t.Fatalf("UseLocalInventorySlot(1) = %+v, want used smoke grenade", result)
	}
	smokes := match.SmokeClouds()
	if len(smokes) != 1 {
		t.Fatalf("smoke clouds = %d, want 1", len(smokes))
	}
	if smokes[0].Position != match.LocalPlayer().Position {
		t.Fatalf("smoke position = %+v, want local position %+v", smokes[0].Position, match.LocalPlayer().Position)
	}

	match.SetLocalAim(DirectionEast)
	before := match.ComputerOpponents()[0].Health
	result := match.FireLocal()
	if !result.Fired || result.Impact != ShotImpactSmoke {
		t.Fatalf("fire through smoke = %+v, want smoke impact", result)
	}
	if got := match.ComputerOpponents()[0].Health; got != before {
		t.Fatalf("opponent health through smoke = %d, want unchanged %d", got, before)
	}

	match.Tick(SmokeCloudDuration)
	if got := len(match.SmokeClouds()); got != 0 {
		t.Fatalf("smoke clouds after duration = %d, want expired", got)
	}
}

func TestSmokeBlocksComputerOpponentClearShot(t *testing.T) {
	match := NewMatch(testItemArena(
		[]string{
			"#######",
			"#.....#",
			"#######",
		},
		Position{X: 1, Y: 1},
		[]Position{{X: 5, Y: 1}, {X: 4, Y: 1}},
	), "Ace", 2)
	match.smokes = []SmokeCloud{{
		ID:        "smoke-1",
		Position:  Position{X: 3, Y: 1},
		Radius:    SmokeCloudRadius,
		Remaining: SmokeCloudDuration,
	}}

	opponent := &match.opponents[0]
	world := match.aiWorldFor(opponent)
	_, ok := ai.ClearShotDirection(world, positionToAI(opponent.Position), ai.Combatant{
		ID:       match.local.ID,
		Position: positionToAI(match.local.Position),
		Alive:    true,
	})
	if ok {
		t.Fatalf("AI clear shot through smoke = true, want blocked")
	}
}

func TestComputerOpponentTypesHaveDistinctPacing(t *testing.T) {
	aggressiveMove := computerMoveIntervalFor(ai.PersonalityAggressive)
	cautiousMove := computerMoveIntervalFor(ai.PersonalityCautious)
	aggressiveFire := computerFireIntervalFor(ai.PersonalityAggressive)
	defenderFire := computerFireIntervalFor(ai.PersonalityDefender)

	if !(aggressiveMove < cautiousMove) {
		t.Fatalf("aggressive move interval = %s, cautious = %s, want aggressive faster", aggressiveMove, cautiousMove)
	}
	if !(aggressiveFire < defenderFire) {
		t.Fatalf("aggressive fire interval = %s, defender = %s, want aggressive faster", aggressiveFire, defenderFire)
	}
}

func testItemArena(rows []string, localSpawn Position, opponentSpawns []Position) Map {
	height := len(rows)
	width := len(rows[0])
	tiles := make([]Tile, 0, width*height)
	for _, row := range rows {
		for _, cell := range row {
			switch cell {
			case '#':
				tiles = append(tiles, TileWall)
			case '+':
				tiles = append(tiles, TileHalfCover)
			default:
				tiles = append(tiles, TileFloor)
			}
		}
	}
	return Map{
		Width:          width,
		Height:         height,
		Tiles:          tiles,
		LocalSpawn:     localSpawn,
		OpponentSpawns: opponentSpawns,
	}
}

func TestOnlineInputUsesInventorySlot(t *testing.T) {
	match, err := NewOnlineMatch(testItemArena(
		[]string{
			"#####",
			"#...#",
			"#####",
		},
		Position{X: 1, Y: 1},
		[]Position{{X: 3, Y: 1}, {X: 2, Y: 1}},
	), []OnlinePlayer{{ID: "host", Nickname: "Host"}})
	if err != nil {
		t.Fatalf("NewOnlineMatch() error = %v", err)
	}
	match.players[0].Health = 70
	match.players[0].Inventory = []InventoryItem{{Kind: ItemMedkit}}

	match.ApplyInput(OnlineInput{PlayerID: "host", UseSlot: 1})
	snapshot := match.Tick(100 * time.Millisecond)
	if got, want := snapshot.Players[0].Health, StartingHealth; got != want {
		t.Fatalf("online health after medkit = %d, want %d", got, want)
	}
	if got := len(snapshot.Players[0].Inventory); got != 0 {
		t.Fatalf("online inventory after medkit = %d, want empty", got)
	}
}
