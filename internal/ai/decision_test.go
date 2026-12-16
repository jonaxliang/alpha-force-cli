package ai_test

import (
	"testing"

	"github.com/jonaxliang/alpha-force-cli/internal/ai"
)

func TestDecideChoosesNearestHostilePlayerTarget(t *testing.T) {
	world := testWorld([]string{
		"#######",
		"#.....#",
		"#.....#",
		"#######",
	}, ai.Position{X: 5, Y: 1})
	world.Hostiles = []ai.Combatant{
		{ID: "far-player", Position: ai.Position{X: 1, Y: 1}, Alive: true},
		{ID: "near-player", Position: ai.Position{X: 4, Y: 2}, Alive: true},
	}

	decision := ai.Decide(world)

	if decision.TargetID != "near-player" {
		t.Fatalf("target = %q, want nearest hostile player", decision.TargetID)
	}
}

func TestDecideMovesTowardHalfCoverThatBlocksTargetShot(t *testing.T) {
	world := testWorld([]string{
		"#######",
		"#..+..#",
		"#.....#",
		"#######",
	}, ai.Position{X: 5, Y: 2})
	world.Hostiles = []ai.Combatant{{ID: "player", Position: ai.Position{X: 1, Y: 1}, Alive: true}}

	decision := ai.Decide(world)

	if decision.Action != ai.ActionMoveTowardCover {
		t.Fatalf("action = %v, want move toward cover; decision: %+v", decision.Action, decision)
	}
	if decision.Cover != (ai.Position{X: 3, Y: 1}) {
		t.Fatalf("cover = %+v, want half cover at x=3 y=1", decision.Cover)
	}
	if decision.MoveTo != (ai.Position{X: 4, Y: 1}) {
		t.Fatalf("move = %+v, want protected adjacent floor tile", decision.MoveTo)
	}
}

func TestDecideFiresWithClearHitscanShot(t *testing.T) {
	world := testWorld([]string{
		"#######",
		"#.....#",
		"#######",
	}, ai.Position{X: 5, Y: 1})
	world.Hostiles = []ai.Combatant{{ID: "player", Position: ai.Position{X: 1, Y: 1}, Alive: true}}

	decision := ai.Decide(world)

	if decision.Action != ai.ActionFire {
		t.Fatalf("action = %v, want fire; decision: %+v", decision.Action, decision)
	}
	if decision.TargetID != "player" {
		t.Fatalf("target = %q, want player", decision.TargetID)
	}
	if decision.Aim != ai.DirectionWest {
		t.Fatalf("aim = %v, want west", decision.Aim)
	}
}

func TestDecideReloadsInPlaceWhenEmptyAndProtectedByHalfCover(t *testing.T) {
	world := testWorld([]string{
		"#######",
		"#..+..#",
		"#######",
	}, ai.Position{X: 4, Y: 1})
	world.Self.AmmoCurrent = 0
	world.Hostiles = []ai.Combatant{{ID: "player", Position: ai.Position{X: 1, Y: 1}, Alive: true}}

	decision := ai.Decide(world)

	if decision.Action != ai.ActionReload {
		t.Fatalf("action = %v, want reload in protected position; decision: %+v", decision.Action, decision)
	}
}

func TestDecideMovesToUsefulCoverBeforeReloadingWhenEmptyAndExposed(t *testing.T) {
	world := testWorld([]string{
		"#######",
		"#..+..#",
		"#.....#",
		"#######",
	}, ai.Position{X: 5, Y: 2})
	world.Self.AmmoCurrent = 0
	world.Hostiles = []ai.Combatant{{ID: "player", Position: ai.Position{X: 1, Y: 1}, Alive: true}}

	decision := ai.Decide(world)

	if decision.Action != ai.ActionMoveTowardCover {
		t.Fatalf("action = %v, want move toward useful cover before reload; decision: %+v", decision.Action, decision)
	}
	if decision.MoveTo != (ai.Position{X: 4, Y: 1}) {
		t.Fatalf("move = %+v, want protected cover tile", decision.MoveTo)
	}
}

func TestDecideStillUsesCrowdedCoverStepWhenNoBetterRouteExists(t *testing.T) {
	world := testWorld([]string{
		"#######",
		"#..+..#",
		"#.....#",
		"#######",
	}, ai.Position{X: 5, Y: 2})
	world.Self.AmmoCurrent = 0
	world.Hostiles = []ai.Combatant{{ID: "player", Position: ai.Position{X: 1, Y: 1}, Alive: true}}
	world.Occupied = map[ai.Position]string{
		{X: 5, Y: 1}: "cpu-ally",
	}

	decision := ai.Decide(world)

	if decision.Action != ai.ActionMoveTowardCover {
		t.Fatalf("action = %v, want move toward cover despite crowded only route; decision: %+v", decision.Action, decision)
	}
	if decision.MoveTo != (ai.Position{X: 4, Y: 1}) {
		t.Fatalf("move = %+v, want only useful cover step", decision.MoveTo)
	}
}

func TestDecideRepositionsWhenNoClearShotAndNoUsefulCover(t *testing.T) {
	world := testWorld([]string{
		"#######",
		"#..#..#",
		"#.....#",
		"#######",
	}, ai.Position{X: 5, Y: 1})
	world.Hostiles = []ai.Combatant{{ID: "player", Position: ai.Position{X: 1, Y: 1}, Alive: true}}

	decision := ai.Decide(world)

	if decision.Action != ai.ActionReposition {
		t.Fatalf("action = %v, want reposition; decision: %+v", decision.Action, decision)
	}
	if decision.MoveTo == world.Self.Position {
		t.Fatalf("reposition move should leave current tile")
	}
}

func TestCautiousPersonalityKeepsDistanceBeforeTakingExposedClearShot(t *testing.T) {
	world := testWorld([]string{
		"########",
		"#......#",
		"########",
	}, ai.Position{X: 5, Y: 1})
	world.Personality = ai.PersonalityCautious
	world.Hostiles = []ai.Combatant{{ID: "player", Position: ai.Position{X: 1, Y: 1}, Alive: true}}

	decision := ai.Decide(world)

	if decision.Action != ai.ActionReposition {
		t.Fatalf("cautious action = %v, want distance-preserving reposition before exposed shot; decision: %+v", decision.Action, decision)
	}
	if decision.MoveTo != (ai.Position{X: 6, Y: 1}) {
		t.Fatalf("cautious move = %+v, want one step away from target", decision.MoveTo)
	}
}

func TestAggressivePersonalityRepositionsInsteadOfSeekingCoverWhenBlocked(t *testing.T) {
	world := testWorld([]string{
		"#######",
		"#..#..#",
		"#..+..#",
		"#.....#",
		"#######",
	}, ai.Position{X: 5, Y: 1})
	world.Personality = ai.PersonalityAggressive
	world.Hostiles = []ai.Combatant{{ID: "player", Position: ai.Position{X: 1, Y: 1}, Alive: true}}

	decision := ai.Decide(world)

	if decision.Action != ai.ActionReposition {
		t.Fatalf("aggressive action = %v, want flanking reposition over cover; decision: %+v", decision.Action, decision)
	}
}

func TestDefenderPersonalityStillRepositionsWhenNoUsefulCoverExists(t *testing.T) {
	world := testWorld([]string{
		"#######",
		"#..#..#",
		"#.....#",
		"#######",
	}, ai.Position{X: 5, Y: 1})
	world.Personality = ai.PersonalityDefender
	world.Hostiles = []ai.Combatant{{ID: "player", Position: ai.Position{X: 1, Y: 1}, Alive: true}}

	decision := ai.Decide(world)

	if decision.Action != ai.ActionReposition {
		t.Fatalf("defender action = %v, want fallback reposition when no useful cover exists; decision: %+v", decision.Action, decision)
	}
}

func TestDecideRepositionAvoidsCrowdingFriendlyOccupiedTiles(t *testing.T) {
	world := testWorld([]string{
		"#########",
		"#.......#",
		"#...#...#",
		"#.......#",
		"#########",
	}, ai.Position{X: 6, Y: 2})
	world.Hostiles = []ai.Combatant{{ID: "player", Position: ai.Position{X: 1, Y: 2}, Alive: true}}
	world.Occupied = map[ai.Position]string{
		{X: 5, Y: 1}: "cpu-ally",
	}

	decision := ai.Decide(world)

	if decision.Action != ai.ActionReposition {
		t.Fatalf("action = %v, want reposition; decision: %+v", decision.Action, decision)
	}
	if adjacentForTest(decision.MoveTo, ai.Position{X: 5, Y: 1}) {
		t.Fatalf("move = %+v crowds friendly AI at x=5 y=1; decision: %+v", decision.MoveTo, decision)
	}
}

func TestDecideNavigatesAroundInteriorWallUsingBFSFallback(t *testing.T) {
	world := testWorld([]string{
		"#########",
		"#.......#",
		"######..#",
		"#.......#",
		"#########",
	}, ai.Position{X: 2, Y: 1})
	world.Hostiles = []ai.Combatant{{ID: "player", Position: ai.Position{X: 2, Y: 3}, Alive: true}}

	decision := ai.Decide(world)
	if decision.Action != ai.ActionReposition {
		t.Fatalf("action = %v, want reposition around interior wall; decision: %+v", decision.Action, decision)
	}
	if decision.MoveTo != (ai.Position{X: 3, Y: 1}) {
		t.Fatalf("move = %+v, want step east toward doorway (3,1)", decision.MoveTo)
	}
}

func testWorld(rows []string, self ai.Position) ai.World {
	height := len(rows)
	width := len(rows[0])
	tiles := make([]ai.Tile, 0, width*height)
	for _, row := range rows {
		for _, cell := range row {
			switch cell {
			case '#':
				tiles = append(tiles, ai.TileWall)
			case '+':
				tiles = append(tiles, ai.TileHalfCover)
			default:
				tiles = append(tiles, ai.TileFloor)
			}
		}
	}
	return ai.World{
		Width:  width,
		Height: height,
		Tiles:  tiles,
		Self: ai.Combatant{
			ID:                 "cpu",
			Position:           self,
			Alive:              true,
			AmmoCurrent:        8,
			AmmoMax:            8,
			CanFireAfterTimers: true,
		},
		SearchRadius: 4,
	}
}

func adjacentForTest(a, b ai.Position) bool {
	dx := a.X - b.X
	if dx < 0 {
		dx = -dx
	}
	dy := a.Y - b.Y
	if dy < 0 {
		dy = -dy
	}
	return a != b && dx <= 1 && dy <= 1
}
