package game

import (
	"time"

	"github.com/jonaxliang/alpha-force-cli/internal/i18n"
)

const maxEventLogEntries = 8

func resolveMoveTargetWith(arena Map, origin Position, direction Direction, isOccupied func(Position) bool) (Position, bool) {
	delta := direction.Delta()
	next := origin.Add(delta)
	if arena.IsPassable(next) && !isOccupied(next) {
		return next, true
	}
	// Wall-slide assist for diagonal movement: if the diagonal cell is blocked,
	// try sliding smoothly along one of its cardinal components.
	if delta.X != 0 && delta.Y != 0 {
		slideX := Position{X: origin.X + delta.X, Y: origin.Y}
		if arena.IsPassable(slideX) && !isOccupied(slideX) {
			return slideX, true
		}
		slideY := Position{X: origin.X, Y: origin.Y + delta.Y}
		if arena.IsPassable(slideY) && !isOccupied(slideY) {
			return slideY, true
		}
	}
	return origin, false
}

func performDash(
	arena Map,
	actor *Combatant,
	direction Direction,
	keepAim bool,
	fallbackWalk bool,
	isOccupied func(Position) bool,
	onStep func(),
	dashTrails *[]DashTrail,
) (int, bool) {
	if actor == nil || !actor.Alive {
		return 0, false
	}
	if !keepAim {
		actor.Aim = direction
	}
	if actor.Stamina < DashStaminaCost {
		if !fallbackWalk {
			return 0, false
		}
		next, ok := resolveMoveTargetWith(arena, actor.Position, direction, isOccupied)
		if !ok {
			return 0, false
		}
		actor.Position = next
		if onStep != nil {
			onStep()
		}
		return 1, false
	}

	trail := make([]Position, 0, 2)
	steps := 0
	for i := 0; i < 2; i++ {
		next, ok := resolveMoveTargetWith(arena, actor.Position, direction, isOccupied)
		if !ok {
			break
		}
		trail = append(trail, actor.Position)
		actor.Position = next
		steps++
		if onStep != nil {
			onStep()
		}
	}
	if steps == 0 {
		return 0, false
	}
	actor.Stamina -= DashStaminaCost
	if actor.Stamina < 0 {
		actor.Stamina = 0
	}
	if dashTrails != nil {
		*dashTrails = append(*dashTrails, DashTrail{
			Cells:     trail,
			Direction: direction,
			Remaining: DashTrailLifetime,
		})
	}
	return steps, true
}

func triggerReconPulse(
	actor *Combatant,
	hostiles []*Combatant,
	pulses *[]ReconPulse,
	language i18n.Language,
	addEvent func(string),
) bool {
	if actor == nil || !actor.Alive || actor.ReconCooldown > 0 {
		return false
	}
	actor.ReconCooldown = ReconCooldownDuration
	if pulses != nil {
		*pulses = append(*pulses, ReconPulse{
			Origin:    actor.Position,
			Radius:    1,
			MaxRadius: ReconPulseMaxRadius,
			Duration:  ReconPulseLifetime,
			Remaining: ReconPulseLifetime,
		})
	}
	tagged := 0
	for _, target := range hostiles {
		if target == nil || !target.Alive || target.ID == actor.ID {
			continue
		}
		if chebyshevDistance(actor.Position, target.Position) <= ReconPulseMaxRadius {
			target.ReconTaggedRemaining = ReconTagDuration
			tagged++
		}
	}
	if addEvent != nil {
		addEvent(reconPulseEvent(language, actor.Nickname, tagged))
	}
	return true
}

func advanceCombatantExtraction(
	arena Map,
	combatant *Combatant,
	delta time.Duration,
	language i18n.Language,
	addEvent func(string),
) bool {
	if combatant == nil || !combatant.Alive {
		return false
	}
	if !arena.IsExtraction(combatant.Position) {
		if combatant.ExtractionProgress > 0 {
			combatant.ExtractionProgress = 0
			if addEvent != nil {
				addEvent(extractionCancelledEvent(language, combatant.Nickname))
			}
		}
		return false
	}
	if combatant.ExtractionProgress == 0 && addEvent != nil {
		addEvent(extractionStartedEvent(language, combatant.Nickname))
	}
	combatant.ExtractionProgress += delta
	if combatant.ExtractionProgress >= ExtractionDuration {
		combatant.ExtractionProgress = ExtractionDuration
		combatant.Extracted = true
		if addEvent != nil {
			addEvent(extractedVictoryEvent(language, combatant.Nickname, combatant.LootValue))
		}
		return true
	}
	return false
}

func traceShotRay(
	arena Map,
	smokes []SmokeCloud,
	shooterID string,
	start Position,
	direction Direction,
	aliveAt func(Position, string) *Combatant,
) shotTrace {
	delta := direction.Delta()
	position := start
	trace := shotTrace{ShooterID: shooterID, Impact: ShotImpactNone}

	for {
		position = position.Add(delta)
		trace.Cells = append(trace.Cells, position)

		switch arena.TileAt(position) {
		case TileWall:
			trace.Impact = ShotImpactWall
			trace.Position = position
			return trace
		case TileHalfCover:
			trace.Impact = ShotImpactHalfCover
			trace.Position = position
			return trace
		}
		if smokeBlocksPosition(smokes, position) {
			trace.Impact = ShotImpactSmoke
			trace.Position = position
			return trace
		}

		if target := aliveAt(position, shooterID); target != nil {
			trace.Impact = ShotImpactCombatant
			trace.Position = position
			trace.TargetID = target.ID
			return trace
		}
	}
}

func appendTracer(tracers *[]Tracer, trace shotTrace) {
	if tracers == nil || len(trace.Cells) == 0 {
		return
	}
	*tracers = append(*tracers, Tracer{
		ShooterID:      trace.ShooterID,
		Cells:          append([]Position(nil), trace.Cells...),
		Impact:         trace.Impact,
		ImpactPosition: trace.Position,
		Eliminated:     trace.Eliminated,
		Remaining:      TracerLifetime,
	})
}

func advanceTracersSlice(tracers []Tracer, delta time.Duration) []Tracer {
	active := tracers[:0]
	for _, tracer := range tracers {
		tracer.Remaining -= delta
		if tracer.Remaining > 0 {
			active = append(active, tracer)
		}
	}
	return active
}

func prependEvent(events []string, event string) []string {
	events = append([]string{event}, events...)
	if len(events) > maxEventLogEntries {
		events = events[:maxEventLogEntries]
	}
	return events
}
