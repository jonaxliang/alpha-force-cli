package game

import (
	"testing"
	"time"
)

func TestComputerOpponentFiresWhenCoverAIHasClearShot(t *testing.T) {
	match := NewMatch(testArenaForCoverAI(
		[]string{
			"#######",
			"#.....#",
			"#######",
		},
		Position{X: 1, Y: 1},
		[]Position{{X: 5, Y: 1}, {X: 5, Y: 1}},
	), "Ace", 2)
	match.opponents[1].Alive = false

	match.Tick(3 * time.Second)

	if local := match.LocalPlayer(); local.Health != StartingHealth-BasicRifleDamage {
		t.Fatalf("local health = %d, want hit by clear AI shot", local.Health)
	}
	if got := match.opponents[0].AmmoCurrent; got != BasicRifleMagazineSize-1 {
		t.Fatalf("opponent ammo = %d, want one shot spent", got)
	}
}

func TestComputerOpponentFireIsNotBlockedByMovementThrottle(t *testing.T) {
	match := NewMatch(testArenaForCoverAI(
		[]string{
			"#######",
			"#.....#",
			"#######",
		},
		Position{X: 1, Y: 1},
		[]Position{{X: 5, Y: 1}, {X: 5, Y: 1}},
	), "Ace", 2)
	match.opponents[1].Alive = false
	match.opponents[0].CooldownRemaining = 0
	match.opponents[0].fireElapsed = computerOpponentFireInterval

	match.Tick(100 * time.Millisecond)

	if local := match.LocalPlayer(); local.Health != StartingHealth-BasicRifleDamage {
		t.Fatalf("local health = %d, want hit before movement interval elapses", local.Health)
	}
}

func TestComputerOpponentReloadsInPlaceWhenEmptyAndProtectedByCover(t *testing.T) {
	match := NewMatch(testArenaForCoverAI(
		[]string{
			"#######",
			"#..+..#",
			"#######",
		},
		Position{X: 1, Y: 1},
		[]Position{{X: 4, Y: 1}, {X: 5, Y: 1}},
	), "Ace", 2)
	match.opponents[1].Alive = false
	match.opponents[0].AmmoCurrent = 0

	match.Tick(computerOpponentMoveInterval)

	opponent := match.opponents[0]
	if !opponent.Reloading {
		t.Fatalf("opponent should reload while protected: %+v", opponent)
	}
	if opponent.Position != (Position{X: 4, Y: 1}) {
		t.Fatalf("opponent moved while protected reload was available: %+v", opponent.Position)
	}
}

func TestComputerOpponentMovesTowardUsefulCoverBeforeReloadingWhenExposed(t *testing.T) {
	match := NewMatch(testArenaForCoverAI(
		[]string{
			"#######",
			"#..+..#",
			"#.....#",
			"#######",
		},
		Position{X: 1, Y: 1},
		[]Position{{X: 5, Y: 2}, {X: 5, Y: 1}},
	), "Ace", 2)
	match.opponents[1].Alive = false
	match.opponents[0].AmmoCurrent = 0

	match.Tick(computerOpponentMoveInterval)

	opponent := match.opponents[0]
	if opponent.Position != (Position{X: 4, Y: 1}) {
		t.Fatalf("opponent position = %+v, want protected floor next to half cover", opponent.Position)
	}
	if opponent.Reloading {
		t.Fatalf("opponent should move toward cover before starting exposed reload")
	}
}

func TestComputerOpponentMovementWaitsForAccumulatedTickTime(t *testing.T) {
	match := NewMatch(testArenaForCoverAI(
		[]string{
			"#######",
			"#..#..#",
			"#.....#",
			"#######",
		},
		Position{X: 1, Y: 1},
		[]Position{{X: 5, Y: 1}, {X: 5, Y: 2}},
	), "Ace", 2)
	match.opponents[1].Alive = false

	start := match.opponents[0].Position
	for i := 0; i < 3; i++ {
		match.Tick(100 * time.Millisecond)
		if got := match.opponents[0].Position; got != start {
			t.Fatalf("opponent moved after %d00ms to %+v, want throttled at %+v", i+1, got, start)
		}
	}

	match.Tick(100 * time.Millisecond)
	if got := match.opponents[0].Position; got == start {
		t.Fatalf("opponent position = %+v after enough accumulated time, want one movement step", got)
	}
}

func TestComputerOpponentRepositionsWhenBlockedAndNoUsefulCover(t *testing.T) {
	match := NewMatch(testArenaForCoverAI(
		[]string{
			"#######",
			"#..#..#",
			"#.....#",
			"#######",
		},
		Position{X: 1, Y: 1},
		[]Position{{X: 5, Y: 1}, {X: 5, Y: 2}},
	), "Ace", 2)
	match.opponents[1].Alive = false

	match.Tick(computerOpponentMoveInterval)

	if got := match.opponents[0].Position; got == (Position{X: 5, Y: 1}) {
		t.Fatalf("opponent should reposition when wall blocks shot and no useful cover exists")
	}
}

func testArenaForCoverAI(rows []string, localSpawn Position, opponentSpawns []Position) Map {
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
