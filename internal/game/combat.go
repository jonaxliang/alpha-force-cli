package game

import (
	"time"

	"github.com/jonaxliang/alpha-force-cli/internal/ai"
	"github.com/jonaxliang/alpha-force-cli/internal/i18n"
)

type Outcome int

const (
	OutcomeActive Outcome = iota
	OutcomeVictory
	OutcomeFailure
)

type ShotImpact int

const (
	ShotImpactNone ShotImpact = iota
	ShotImpactWall
	ShotImpactHalfCover
	ShotImpactCombatant
	ShotImpactSmoke
)

type ShotResult struct {
	Fired      bool
	Reason     string
	ShooterID  string
	TargetID   string
	Impact     ShotImpact
	Position   Position
	Tracer     []Position
	Damage     int
	Eliminated bool
}

type Tracer struct {
	Cells          []Position
	Impact         ShotImpact
	ImpactPosition Position
	Eliminated     bool
	Remaining      time.Duration
}

func (m *Match) FireLocal() ShotResult {
	if m.inOpeningCountdown() {
		return ShotResult{ShooterID: m.local.ID, Reason: "opening countdown"}
	}
	return m.fireCombatant(&m.local)
}

func (m *Match) ReloadLocal() bool {
	if m.outcome != OutcomeActive || !m.local.Alive || m.inOpeningCountdown() {
		return false
	}
	started := startReload(&m.local)
	if started {
		m.addEvent(reloadStartedEvent(m.language, m.local.Nickname))
	}
	return started
}

func (m *Match) Tick(delta time.Duration) {
	if delta <= 0 {
		return
	}

	m.advanceTracers(delta)
	m.dashTrails = advanceDashTrails(m.dashTrails, delta)
	m.reconPulses = advanceReconPulses(m.reconPulses, delta)
	m.blasts = advanceBlasts(m.blasts, delta)
	m.smokes = advanceSmokeClouds(m.smokes, delta)
	if m.outcome != OutcomeActive {
		return
	}
	if m.inOpeningCountdown() {
		m.advanceOpeningCountdown(delta)
		return
	}
	m.elapsed += delta

	advanceWeaponTimers(&m.local, delta)
	advanceTacticalTimers(&m.local, delta)
	for i := range m.opponents {
		advanceWeaponTimers(&m.opponents[i], delta)
		advanceTacticalTimers(&m.opponents[i], delta)
		advanceComputerMovementTimer(&m.opponents[i], delta)
		advanceComputerFireTimer(&m.opponents[i], delta)
	}

	m.runComputerOpponents()
	m.advanceLocalExtraction(delta)
	m.updateOutcome()
}

func (m *Match) Outcome() Outcome {
	return m.outcome
}

func (m *Match) Tracers() []Tracer {
	tracers := make([]Tracer, len(m.tracers))
	for i, tracer := range m.tracers {
		tracers[i] = Tracer{
			Cells:          append([]Position(nil), tracer.Cells...),
			Impact:         tracer.Impact,
			ImpactPosition: tracer.ImpactPosition,
			Eliminated:     tracer.Eliminated,
			Remaining:      tracer.Remaining,
		}
	}
	return tracers
}

func (m *Match) AliveOpponentCount() int {
	count := 0
	for _, opponent := range m.opponents {
		if opponent.Alive {
			count++
		}
	}
	return count
}

func (m *Match) fireCombatant(shooter *Combatant) ShotResult {
	return resolveCombatantFire(
		m.outcome,
		shooter,
		m.traceShot,
		m.combatantByID,
		&m.items,
		m.addEvent,
		m.addTracer,
		m.updateOutcome,
		m.language,
	)
}

func resolveCombatantFire(
	outcome Outcome,
	shooter *Combatant,
	traceShot func(string, Position, Direction) shotTrace,
	combatantByID func(string) *Combatant,
	items *[]GroundItem,
	addEvent func(string),
	addTracer func(shotTrace),
	updateOutcome func(),
	language i18n.Language,
) ShotResult {
	result := ShotResult{ShooterID: shooter.ID}
	if outcome != OutcomeActive {
		result.Reason = "match ended"
		return result
	}
	if !shooter.Alive {
		result.Reason = "eliminated"
		return result
	}
	if shooter.Reloading {
		result.Reason = "reloading"
		return result
	}
	if shooter.CooldownRemaining > 0 {
		result.Reason = "cooldown"
		return result
	}
	if shooter.AmmoCurrent <= 0 {
		result.Reason = "empty"
		return result
	}

	shooter.AmmoCurrent--
	shooter.CooldownRemaining = BasicRifleCooldown
	shooter.ShotsFired++
	result.Fired = true

	trace := traceShot(shooter.ID, shooter.Position, shooter.Aim)
	result.Impact = trace.Impact
	result.Position = trace.Position
	result.TargetID = trace.TargetID
	result.Tracer = append([]Position(nil), trace.Cells...)

	if trace.Impact == ShotImpactCombatant {
		target := combatantByID(trace.TargetID)
		if target != nil && target.Alive {
			beforeTotal := target.Health + target.Armor
			result.Damage = BasicRifleDamage
			result.Eliminated = applyDamage(target, BasicRifleDamage)
			actualDamage := beforeTotal - (target.Health + target.Armor)
			shooter.Hits++
			shooter.DamageDealt += actualDamage
			target.DamageTaken += actualDamage
			trace.Eliminated = result.Eliminated
			addEvent(hitEvent(language, shooter.Nickname, target.Nickname, actualDamage))
			if result.Eliminated {
				shooter.Eliminations++
				dropEnemyLoot(items, target.Position)
				addEvent(eliminatedEvent(language, shooter.Nickname, target.Nickname))
			}
		}
	} else if trace.Impact == ShotImpactWall || trace.Impact == ShotImpactHalfCover || trace.Impact == ShotImpactSmoke {
		addEvent(blockedShotEvent(language, shooter.Nickname, trace.Impact))
	} else {
		addEvent(missedShotEvent(language, shooter.Nickname))
	}

	addTracer(trace)
	updateOutcome()
	return result
}

func (m *Match) runComputerOpponents() {
	if !m.local.Alive {
		return
	}
	for i := range m.opponents {
		opponent := &m.opponents[i]
		if !opponent.Alive {
			continue
		}

		decision := ai.Decide(m.aiWorldFor(opponent))
		m.applyComputerDecision(opponent, decision)
	}
}

func (m *Match) applyComputerDecision(opponent *Combatant, decision ai.Decision) {
	switch decision.Action {
	case ai.ActionFire:
		if !computerFireReady(opponent) {
			return
		}
		opponent.Aim = directionFromAI(decision.Aim)
		result := m.fireCombatant(opponent)
		if result.Fired {
			consumeComputerFire(opponent)
		}
	case ai.ActionReload:
		startReload(opponent)
	case ai.ActionMoveTowardCover, ai.ActionReposition:
		next := positionFromAI(decision.MoveTo)
		if next == opponent.Position || !m.arena.IsPassable(next) || m.isOccupied(next) {
			return
		}
		if !consumeComputerMovement(opponent) {
			return
		}
		if direction, aligned := directionBetween(opponent.Position, next); aligned {
			opponent.Aim = direction
		}
		opponent.Position = next
	}
}

func advanceComputerMovementTimer(combatant *Combatant, delta time.Duration) {
	combatant.movementElapsed += delta
	interval := computerMoveIntervalFor(combatant.AIPersonality)
	if combatant.movementElapsed > interval {
		combatant.movementElapsed = interval
	}
}

func consumeComputerMovement(combatant *Combatant) bool {
	interval := computerMoveIntervalFor(combatant.AIPersonality)
	if combatant.movementElapsed < interval {
		return false
	}
	combatant.movementElapsed -= interval
	return true
}

func advanceComputerFireTimer(combatant *Combatant, delta time.Duration) {
	combatant.fireElapsed += delta
	interval := computerFireIntervalFor(combatant.AIPersonality)
	if combatant.fireElapsed > interval {
		combatant.fireElapsed = interval
	}
}

func computerFireReady(combatant *Combatant) bool {
	return combatant.fireElapsed >= computerFireIntervalFor(combatant.AIPersonality)
}

func consumeComputerFire(combatant *Combatant) {
	combatant.fireElapsed = 0
}

func (m *Match) aiWorldFor(opponent *Combatant) ai.World {
	occupied := make(map[ai.Position]string)
	if m.local.Alive {
		occupied[positionToAI(m.local.Position)] = m.local.ID
	}
	for i := range m.opponents {
		other := &m.opponents[i]
		if !other.Alive || other.ID == opponent.ID {
			continue
		}
		occupied[positionToAI(other.Position)] = other.ID
	}

	hostiles := []ai.Combatant{}
	if m.local.Alive {
		hostiles = append(hostiles, ai.Combatant{
			ID:       m.local.ID,
			Position: positionToAI(m.local.Position),
			Alive:    true,
		})
	}

	return ai.World{
		Width:    m.arena.Width,
		Height:   m.arena.Height,
		Tiles:    tilesToAI(m.arena.Tiles),
		Occupied: occupied,
		Smoke:    smokesToAI(m.smokes),
		Self: ai.Combatant{
			ID:                 opponent.ID,
			Position:           positionToAI(opponent.Position),
			Alive:              opponent.Alive,
			AmmoCurrent:        opponent.AmmoCurrent,
			AmmoMax:            opponent.AmmoMax,
			Reloading:          opponent.Reloading,
			CanFireAfterTimers: opponent.CooldownRemaining <= 0,
		},
		Hostiles:     hostiles,
		SearchRadius: 5,
		Personality:  opponent.AIPersonality,
	}
}

func tilesToAI(tiles []Tile) []ai.Tile {
	converted := make([]ai.Tile, len(tiles))
	for i, tile := range tiles {
		switch tile {
		case TileWall:
			converted[i] = ai.TileWall
		case TileHalfCover:
			converted[i] = ai.TileHalfCover
		default:
			converted[i] = ai.TileFloor
		}
	}
	return converted
}

func smokesToAI(smokes []SmokeCloud) map[ai.Position]bool {
	if len(smokes) == 0 {
		return nil
	}
	blocked := make(map[ai.Position]bool)
	for _, smoke := range smokes {
		if smoke.Remaining <= 0 {
			continue
		}
		for y := smoke.Position.Y - smoke.Radius; y <= smoke.Position.Y+smoke.Radius; y++ {
			for x := smoke.Position.X - smoke.Radius; x <= smoke.Position.X+smoke.Radius; x++ {
				position := Position{X: x, Y: y}
				if smokeBlocksPosition([]SmokeCloud{smoke}, position) {
					blocked[positionToAI(position)] = true
				}
			}
		}
	}
	return blocked
}

func positionToAI(position Position) ai.Position {
	return ai.Position{X: position.X, Y: position.Y}
}

func positionFromAI(position ai.Position) Position {
	return Position{X: position.X, Y: position.Y}
}

func directionFromAI(direction ai.Direction) Direction {
	switch direction {
	case ai.DirectionNorth:
		return DirectionNorth
	case ai.DirectionNorthEast:
		return DirectionNorthEast
	case ai.DirectionEast:
		return DirectionEast
	case ai.DirectionSouthEast:
		return DirectionSouthEast
	case ai.DirectionSouth:
		return DirectionSouth
	case ai.DirectionSouthWest:
		return DirectionSouthWest
	case ai.DirectionWest:
		return DirectionWest
	case ai.DirectionNorthWest:
		return DirectionNorthWest
	default:
		return DirectionNorth
	}
}

type shotTrace struct {
	Impact     ShotImpact
	Position   Position
	TargetID   string
	Cells      []Position
	Eliminated bool
}

func (m *Match) traceShot(shooterID string, start Position, direction Direction) shotTrace {
	delta := direction.Delta()
	position := start
	trace := shotTrace{Impact: ShotImpactNone}

	for {
		position = position.Add(delta)
		trace.Cells = append(trace.Cells, position)

		switch m.arena.TileAt(position) {
		case TileWall:
			trace.Impact = ShotImpactWall
			trace.Position = position
			return trace
		case TileHalfCover:
			trace.Impact = ShotImpactHalfCover
			trace.Position = position
			return trace
		}
		if smokeBlocksPosition(m.smokes, position) {
			trace.Impact = ShotImpactSmoke
			trace.Position = position
			return trace
		}

		if target := m.aliveCombatantAt(position, shooterID); target != nil {
			trace.Impact = ShotImpactCombatant
			trace.Position = position
			trace.TargetID = target.ID
			return trace
		}
	}
}

func (m *Match) aliveCombatantAt(position Position, excludeID string) *Combatant {
	if m.local.ID != excludeID && m.local.Alive && m.local.Position == position {
		return &m.local
	}
	for i := range m.opponents {
		if m.opponents[i].ID != excludeID && m.opponents[i].Alive && m.opponents[i].Position == position {
			return &m.opponents[i]
		}
	}
	return nil
}

func (m *Match) combatantByID(id string) *Combatant {
	if m.local.ID == id {
		return &m.local
	}
	for i := range m.opponents {
		if m.opponents[i].ID == id {
			return &m.opponents[i]
		}
	}
	return nil
}

func (m *Match) isOccupied(position Position) bool {
	return m.aliveCombatantAt(position, "") != nil
}

func (m *Match) addTracer(trace shotTrace) {
	if len(trace.Cells) == 0 {
		return
	}
	m.tracers = append(m.tracers, Tracer{
		Cells:          append([]Position(nil), trace.Cells...),
		Impact:         trace.Impact,
		ImpactPosition: trace.Position,
		Eliminated:     trace.Eliminated,
		Remaining:      TracerLifetime,
	})
}

func (m *Match) advanceTracers(delta time.Duration) {
	active := m.tracers[:0]
	for _, tracer := range m.tracers {
		tracer.Remaining -= delta
		if tracer.Remaining > 0 {
			active = append(active, tracer)
		}
	}
	m.tracers = active
}

func (m *Match) allCombatants() []*Combatant {
	all := make([]*Combatant, 0, 1+len(m.opponents))
	all = append(all, &m.local)
	for i := range m.opponents {
		all = append(all, &m.opponents[i])
	}
	return all
}

func (m *Match) advanceLocalExtraction(delta time.Duration) {
	if m.outcome != OutcomeActive || !m.local.Alive {
		return
	}
	if !m.arena.IsExtraction(m.local.Position) {
		if m.local.ExtractionProgress > 0 {
			m.local.ExtractionProgress = 0
			m.addEvent(extractionCancelledEvent(m.language, m.local.Nickname))
		}
		return
	}
	if m.local.ExtractionProgress == 0 {
		m.addEvent(extractionStartedEvent(m.language, m.local.Nickname))
	}
	m.local.ExtractionProgress += delta
	if m.local.ExtractionProgress >= ExtractionDuration {
		m.local.ExtractionProgress = ExtractionDuration
		m.local.Extracted = true
		m.extracted = true
		m.outcome = OutcomeVictory
		m.addEvent(extractedVictoryEvent(m.language, m.local.Nickname, m.local.LootValue))
	}
}

func (m *Match) updateOutcome() {
	if m.outcome != OutcomeActive {
		return
	}
	if !m.local.Alive {
		m.outcome = OutcomeFailure
		m.addEvent(soloFailureEvent(m.language))
		return
	}
	if m.AliveOpponentCount() == 0 {
		m.outcome = OutcomeVictory
		m.local.LootValue += FullClearLootBonus
		m.addEvent(soloVictoryEvent(m.language))
	}
}

func (m *Match) addEvent(event string) {
	m.events = append([]string{event}, m.events...)
	if len(m.events) > 8 {
		m.events = m.events[:8]
	}
}

func advanceWeaponTimers(combatant *Combatant, delta time.Duration) {
	if combatant.CooldownRemaining > 0 {
		combatant.CooldownRemaining -= delta
		if combatant.CooldownRemaining < 0 {
			combatant.CooldownRemaining = 0
		}
	}
	if combatant.Reloading {
		combatant.ReloadRemaining -= delta
		if combatant.ReloadRemaining <= 0 {
			combatant.Reloading = false
			combatant.ReloadRemaining = 0
			combatant.AmmoCurrent = combatant.AmmoMax
		}
	}
}

func startReload(combatant *Combatant) bool {
	if !combatant.Alive || combatant.Reloading || combatant.AmmoCurrent >= combatant.AmmoMax {
		return false
	}
	combatant.Reloading = true
	combatant.ReloadRemaining = BasicRifleReloadTime
	return true
}

func advanceTacticalTimers(combatant *Combatant, delta time.Duration) {
	if combatant.ReconCooldown > 0 {
		combatant.ReconCooldown -= delta
		if combatant.ReconCooldown < 0 {
			combatant.ReconCooldown = 0
		}
	}
	if combatant.ReconTaggedRemaining > 0 {
		combatant.ReconTaggedRemaining -= delta
		if combatant.ReconTaggedRemaining < 0 {
			combatant.ReconTaggedRemaining = 0
		}
	}
	if combatant.Alive && combatant.Stamina < MaxStamina {
		combatant.staminaCarry += delta
		stepInterval := time.Second / StaminaRegenPerSecond
		if stepInterval > 0 {
			gained := int(combatant.staminaCarry / stepInterval)
			if gained > 0 {
				combatant.staminaCarry -= time.Duration(gained) * stepInterval
				combatant.Stamina += gained
				if combatant.Stamina > MaxStamina {
					combatant.Stamina = MaxStamina
					combatant.staminaCarry = 0
				}
			}
		}
	} else {
		combatant.staminaCarry = 0
	}
}

func advanceDashTrails(trails []DashTrail, delta time.Duration) []DashTrail {
	active := trails[:0]
	for _, trail := range trails {
		trail.Remaining -= delta
		if trail.Remaining > 0 {
			active = append(active, trail)
		}
	}
	return active
}

func advanceReconPulses(pulses []ReconPulse, delta time.Duration) []ReconPulse {
	active := pulses[:0]
	for _, pulse := range pulses {
		pulse.Remaining -= delta
		if pulse.Remaining > 0 {
			if pulse.Duration > 0 {
				progress := 1.0 - float64(pulse.Remaining)/float64(pulse.Duration)
				if progress < 0 {
					progress = 0
				}
				if progress > 1 {
					progress = 1
				}
				radius := int(progress*float64(pulse.MaxRadius)) + 1
				if radius > pulse.MaxRadius {
					radius = pulse.MaxRadius
				}
				pulse.Radius = radius
			}
			active = append(active, pulse)
		}
	}
	return active
}

func advanceBlasts(blasts []BlastEffect, delta time.Duration) []BlastEffect {
	active := blasts[:0]
	for _, blast := range blasts {
		blast.Remaining -= delta
		if blast.Remaining > 0 {
			active = append(active, blast)
		}
	}
	return active
}

func cloneDashTrails(trails []DashTrail) []DashTrail {
	if len(trails) == 0 {
		return nil
	}
	cloned := make([]DashTrail, len(trails))
	for i, trail := range trails {
		cloned[i] = DashTrail{
			Cells:     append([]Position(nil), trail.Cells...),
			Direction: trail.Direction,
			Remaining: trail.Remaining,
		}
	}
	return cloned
}

func chebyshevDistance(a, b Position) int {
	dx := abs(a.X - b.X)
	dy := abs(a.Y - b.Y)
	if dx > dy {
		return dx
	}
	return dy
}

func applyDamage(combatant *Combatant, damage int) bool {
	if damage <= 0 {
		return false
	}
	if combatant.Armor > 0 {
		absorbed := damage
		if absorbed > combatant.Armor {
			absorbed = combatant.Armor
		}
		combatant.Armor -= absorbed
		damage -= absorbed
	}
	combatant.Health -= damage
	if combatant.Health > 0 {
		return false
	}
	combatant.Health = 0
	combatant.Alive = false
	combatant.Reloading = false
	combatant.ReloadRemaining = 0
	combatant.ExtractionProgress = 0
	return true
}

func directionBetween(from, to Position) (Direction, bool) {
	dx := compare(to.X, from.X)
	dy := compare(to.Y, from.Y)
	if dx == 0 && dy == 0 {
		return DirectionNorth, false
	}

	deltaX := to.X - from.X
	deltaY := to.Y - from.Y
	if deltaX != 0 && deltaY != 0 && abs(deltaX) != abs(deltaY) {
		return DirectionNorth, false
	}
	return DirectionFromDelta(dx, dy), true
}

func compare(a, b int) int {
	switch {
	case a > b:
		return 1
	case a < b:
		return -1
	default:
		return 0
	}
}

func abs(value int) int {
	if value < 0 {
		return -value
	}
	return value
}

func (o Outcome) String() string {
	switch o {
	case OutcomeActive:
		return "Active"
	case OutcomeVictory:
		return "Victory"
	case OutcomeFailure:
		return "Failure"
	default:
		return "Unknown"
	}
}

func (s ShotImpact) String() string {
	switch s {
	case ShotImpactWall:
		return "wall"
	case ShotImpactHalfCover:
		return "half cover"
	case ShotImpactCombatant:
		return "combatant"
	case ShotImpactSmoke:
		return "smoke"
	default:
		return "nothing"
	}
}

func shotImpactChinese(impact ShotImpact) string {
	switch impact {
	case ShotImpactWall:
		return "墙体"
	case ShotImpactHalfCover:
		return "半掩体"
	case ShotImpactSmoke:
		return "烟雾"
	default:
		return "目标"
	}
}

func computerMoveIntervalFor(personality ai.Personality) time.Duration {
	switch personality {
	case ai.PersonalityAggressive:
		return 400 * time.Millisecond
	case ai.PersonalityFlanker:
		return 450 * time.Millisecond
	case ai.PersonalityDefender:
		return 550 * time.Millisecond
	case ai.PersonalityCautious:
		return 650 * time.Millisecond
	default:
		return computerOpponentMoveInterval
	}
}

func computerFireIntervalFor(personality ai.Personality) time.Duration {
	switch personality {
	case ai.PersonalityAggressive:
		return 900 * time.Millisecond
	case ai.PersonalityFlanker:
		return 1100 * time.Millisecond
	case ai.PersonalityDefender:
		return 1300 * time.Millisecond
	case ai.PersonalityCautious:
		return 1500 * time.Millisecond
	default:
		return computerOpponentFireInterval
	}
}
