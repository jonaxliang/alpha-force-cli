package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/jonaxliang/alpha-force-cli/internal/config"
	"github.com/jonaxliang/alpha-force-cli/internal/game"
)

func TestSoloMovementSupportsAimLockStrafeDashArrowAimAndRecon(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	model.screen = screenSolo
	model.match = game.NewMatch(tuiTestArena(
		[]string{
			"##########",
			"#........#",
			"#........#",
			"##########",
		},
		game.Position{X: 2, Y: 2},
		[]game.Position{{X: 7, Y: 2}, {X: 8, Y: 1}},
	), "Ace", 2)

	// Arrow right snaps aim East immediately.
	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyRight})
	model = updated.(Model)
	if got := model.match.LocalPlayer().Aim; got != game.DirectionEast {
		t.Fatalf("aim after right arrow = %s, want E", got)
	}

	// Quick chord up after right snaps aim NorthEast.
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyUp})
	model = updated.(Model)
	if got := model.match.LocalPlayer().Aim; got != game.DirectionNorthEast {
		t.Fatalf("aim after right+up arrow chord = %s, want NE", got)
	}

	// Reset aim East and toggle Aim Lock via 'c', then strafe North ('w') preserving East aim.
	model.match.SetLocalAim(game.DirectionEast)
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	model = updated.(Model)
	if !model.aimLock {
		t.Fatal("expected 'c' to toggle aimLock ON")
	}
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'w'}})
	model = updated.(Model)
	if got := model.match.LocalPlayer().Position; got != (game.Position{X: 2, Y: 1}) {
		t.Fatalf("position after aim-locked strafe = %+v, want (2,1)", got)
	}
	if got := model.match.LocalPlayer().Aim; got != game.DirectionEast {
		t.Fatalf("aim after aim-locked strafe = %s, want E", got)
	}

	// Shift+D ('D') executes 2-tile tactical dash east while preserving aim.
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'D'}})
	model = updated.(Model)
	if got := model.match.LocalPlayer().Position; got != (game.Position{X: 4, Y: 1}) {
		t.Fatalf("position after Shift+D dash = %+v, want (4,1)", got)
	}
	if len(model.match.DashTrails()) == 0 {
		t.Fatal("expected dash to leave a visible DashTrail")
	}

	// 'x' deploys Recon Pulse and tags nearby hostiles.
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	model = updated.(Model)
	if len(model.match.ReconPulses()) != 1 {
		t.Fatalf("recon pulses after 'x' = %d, want 1", len(model.match.ReconPulses()))
	}
	if model.match.ComputerOpponents()[0].ReconTaggedRemaining <= 0 {
		t.Fatal("expected Recon Pulse to tag nearby computer opponent")
	}
}

func TestTacticalMapRendersDeltaForceZonesLootSightlineAndEffects(t *testing.T) {
	rows := []string{
		"############",
		"#..........#",
		"#........EE#",
		"#..........#",
		"############",
	}
	tiles := make([]game.Tile, 0, len(rows)*len(rows[0]))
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
	arena := game.Map{Width: 12, Height: 5, Tiles: tiles}

	state := tacticalMapState{
		Arena: arena,
		Items: []game.GroundItem{
			{ID: "gold", Kind: game.ItemGoldBar, Position: game.Position{X: 2, Y: 1}},
			{ID: "intel", Kind: game.ItemIntel, Position: game.Position{X: 3, Y: 1}},
			{ID: "armor", Kind: game.ItemArmorPlate, Position: game.Position{X: 4, Y: 1}},
			{ID: "frag", Kind: game.ItemFragGrenade, Position: game.Position{X: 5, Y: 1}},
			{ID: "tag", Kind: game.ItemDogtag, Position: game.Position{X: 6, Y: 1}},
		},
		Smokes: []game.SmokeCloud{
			{ID: "s1", Position: game.Position{X: 3, Y: 3}, Radius: 1, Remaining: time.Second},
		},
		DashTrails: []game.DashTrail{
			{Cells: []game.Position{{X: 1, Y: 2}}, Direction: game.DirectionEast, Remaining: time.Millisecond * 200},
		},
		ReconPulses: []game.ReconPulse{
			{Origin: game.Position{X: 7, Y: 2}, Radius: 1, MaxRadius: 5, Remaining: time.Millisecond * 400},
		},
		Blasts: []game.BlastEffect{
			{Center: game.Position{X: 8, Y: 1}, Radius: 1, Remaining: time.Millisecond * 200},
		},
		AimRay: game.AimRay{
			Cells:        []game.Position{{X: 5, Y: 2}},
			Direction:    game.DirectionEast,
			TargetLocked: true,
		},
		Units: []tacticalUnit{
			// Untagged hostile inside smoke should be concealed.
			{Position: game.Position{X: 3, Y: 3}, Aim: game.DirectionWest, Kind: tacticalUnitComputer, Alive: true, ReconTagged: false},
			// Recon-tagged hostile inside smoke should pierce smoke as "☠!".
			{Position: game.Position{X: 4, Y: 3}, Aim: game.DirectionWest, Kind: tacticalUnitComputer, Alive: true, ReconTagged: true},
		},
		CellWidth: tacticalCellWidth,
	}

	rendered := ansi.Strip(strings.Join(renderTacticalMapState(state), "\n"))
	for _, want := range []string{"EX", "$G", "◈I", "[A", "*F", "◆D", "»", "◎", "✹", "✴", "┄┄", "☠!"} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("tactical map missing Delta Force visual element %q:\n%s", want, rendered)
		}
	}
}

func TestSoloHUDShowsArmorStaminaLootExtractionAndZeroDamSectors(t *testing.T) {
	settings := config.DefaultSettings()
	settings.Nickname = "Ace"
	model := NewModel(settings, nil)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 160, Height: 40})
	model = updated.(Model)
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)

	view := ansi.Strip(model.View())
	for _, want := range []string{"零号大坝", "护甲:", "体力:", "侦察[X]:", "锁瞄[C]:", "战利品:", "撤离点[EX]:", "EX", "╔═", "═╗", "╚═", "═╝", "☠↓", "╾━╤╦══▀", "$G", "◈I", "零号大坝战区:", "(4,4)", " 4▶", "▼", "↓", "↑", "→", "←"} {
		if !strings.Contains(view, want) {
			t.Fatalf("solo Delta Force HUD missing %q:\n%s", want, view)
		}
	}
}

func TestMainMenuIncludesTacticalEmblemAndCarbineArt(t *testing.T) {
	model := NewModel(config.DefaultSettings(), nil)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	model = updated.(Model)

	view := ansi.Strip(model.View())
	for _, want := range []string{"▄▀█", "╾━╤╦══▀", "零号大坝"} {
		if !strings.Contains(view, want) {
			t.Fatalf("main menu missing graphical emblem %q:\n%s", want, view)
		}
	}
}
