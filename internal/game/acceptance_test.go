package game_test

import (
	"testing"

	"github.com/jonaxliang/alpha-force-cli/internal/game"
)

func TestAcceptanceSoloFlowCoversMovementCombatReloadEliminationAndVictory(t *testing.T) {
	match := game.NewMatch(testArena(
		[]string{
			"##########",
			"#........#",
			"##########",
		},
		game.Position{X: 1, Y: 1},
		[]game.Position{{X: 4, Y: 1}, {X: 6, Y: 1}},
	), "Ace", 2)

	if moved := match.MoveLocal(game.DirectionEast); !moved {
		t.Fatal("acceptance flow expected local movement to succeed")
	}
	match.SetLocalAim(game.DirectionEast)

	firstShot := match.FireLocal()
	if !firstShot.Fired {
		t.Fatalf("opening shot did not fire: %+v", firstShot)
	}
	if firstShot.Impact != game.ShotImpactCombatant || firstShot.Damage != game.BasicRifleDamage {
		t.Fatalf("opening shot = %+v, want health-changing hitscan hit", firstShot)
	}

	if match.Outcome() != game.OutcomeActive {
		t.Fatalf("match ended before reload phase: %s", match.Outcome())
	}
	if got := match.LocalPlayer().AmmoCurrent; got != game.BasicRifleMagazineSize-1 {
		t.Fatalf("ammo before reload = %d, want one spent round", got)
	}
	if !match.ReloadLocal() {
		t.Fatal("acceptance flow expected reload to start")
	}
	match.Tick(game.BasicRifleReloadTime)
	if local := match.LocalPlayer(); local.Reloading || local.AmmoCurrent != game.BasicRifleMagazineSize {
		t.Fatalf("local after reload = %+v, want full magazine and not reloading", local)
	}

	sawElimination := false
	for match.Outcome() == game.OutcomeActive {
		result := match.FireLocal()
		if !result.Fired {
			t.Fatalf("post-reload shot did not fire: %+v", result)
		}
		if result.Eliminated {
			sawElimination = true
		}
		match.Tick(game.BasicRifleCooldown)
	}

	if !sawElimination {
		t.Fatal("acceptance flow did not eliminate any computer opponent")
	}
	if got := match.Outcome(); got != game.OutcomeVictory {
		t.Fatalf("solo acceptance outcome = %s, want victory", got)
	}
	if got := match.LocalPlayer().Eliminations; got != 2 {
		t.Fatalf("local eliminations = %d, want 2", got)
	}
	if !containsEvent(match.Events(), "胜利：所有 Computer Opponents 已被淘汰。") {
		t.Fatalf("events missing victory log: %+v", match.Events())
	}
}
