package game

import (
	"fmt"
	"strconv"
	"time"

	"alpha-force-cli/internal/ai"
)

const onlineDefaultTickDuration = 100 * time.Millisecond

type OnlinePlayer struct {
	ID       string
	Nickname string
}

type OnlineInput struct {
	PlayerID string     `json:"player_id,omitempty"`
	Move     *Direction `json:"move,omitempty"`
	Aim      *Direction `json:"aim,omitempty"`
	Fire     bool       `json:"fire,omitempty"`
	Reload   bool       `json:"reload,omitempty"`
}

type OnlinePlayerSnapshot struct {
	ID                string        `json:"id"`
	Nickname          string        `json:"nickname"`
	Position          Position      `json:"position"`
	Aim               Direction     `json:"aim"`
	Alive             bool          `json:"alive"`
	Health            int           `json:"health"`
	AmmoCurrent       int           `json:"ammo_current"`
	AmmoMax           int           `json:"ammo_max"`
	Reloading         bool          `json:"reloading,omitempty"`
	ReloadRemaining   time.Duration `json:"reload_remaining,omitempty"`
	CooldownRemaining time.Duration `json:"cooldown_remaining,omitempty"`
	Eliminations      int           `json:"eliminations,omitempty"`
	IsHost            bool          `json:"is_host,omitempty"`
	Disconnected      bool          `json:"disconnected,omitempty"`
}

type OnlineComputerSnapshot struct {
	ID                string        `json:"id"`
	Nickname          string        `json:"nickname"`
	Position          Position      `json:"position"`
	Aim               Direction     `json:"aim"`
	Alive             bool          `json:"alive"`
	Health            int           `json:"health"`
	AmmoCurrent       int           `json:"ammo_current"`
	AmmoMax           int           `json:"ammo_max"`
	Reloading         bool          `json:"reloading,omitempty"`
	ReloadRemaining   time.Duration `json:"reload_remaining,omitempty"`
	CooldownRemaining time.Duration `json:"cooldown_remaining,omitempty"`
	Eliminations      int           `json:"eliminations,omitempty"`
}

type OnlineSnapshot struct {
	Tick       uint64                   `json:"tick"`
	Map        Map                      `json:"map"`
	Players    []OnlinePlayerSnapshot   `json:"players"`
	Computers  []OnlineComputerSnapshot `json:"computers,omitempty"`
	Tracers    []Tracer                 `json:"tracers,omitempty"`
	Events     []string                 `json:"events,omitempty"`
	Outcome    Outcome                  `json:"outcome,omitempty"`
	WinnerID   string                   `json:"winner_id,omitempty"`
	WinnerName string                   `json:"winner_name,omitempty"`
	Connection string                   `json:"connection,omitempty"`
}

type OnlineMatch struct {
	arena        Map
	players      []Combatant
	computers    []Combatant
	pending      map[string]OnlineInput
	disconnected map[string]bool
	events       []string
	tracers      []Tracer
	outcome      Outcome
	winnerID     string
	winnerName   string
	tick         uint64
}

func NewOnlineMatch(arena Map, players []OnlinePlayer) (*OnlineMatch, error) {
	if len(players) == 0 {
		return nil, fmt.Errorf("online match requires at least one player")
	}
	if len(players) > MaxOnlinePlayers {
		return nil, fmt.Errorf("online match supports at most %d players", MaxOnlinePlayers)
	}
	if arena.Width <= 0 || arena.Height <= 0 || len(arena.Tiles) != arena.Width*arena.Height {
		return nil, fmt.Errorf("online match requires a valid map")
	}

	match := &OnlineMatch{
		arena:        cloneMap(arena),
		pending:      make(map[string]OnlineInput),
		disconnected: make(map[string]bool),
		events:       []string{"Online match started."},
	}

	occupied := make(map[Position]bool)
	for i, player := range players {
		if player.ID == "" {
			return nil, fmt.Errorf("online player id is required")
		}
		spawn := match.spawnFor(i, occupied)
		occupied[spawn] = true
		match.players = append(match.players, Combatant{
			ID:          player.ID,
			Nickname:    visibleName(player.Nickname),
			Position:    spawn,
			Aim:         DirectionNorth,
			Health:      StartingHealth,
			Alive:       true,
			AmmoCurrent: BasicRifleMagazineSize,
			AmmoMax:     BasicRifleMagazineSize,
		})
	}
	match.ensureComputerOpponents(occupied)
	match.addEvent("Computer opponents deployed.")
	return match, nil
}

func (m *OnlineMatch) ApplyInput(input OnlineInput) {
	if m == nil || input.PlayerID == "" || m.playerByID(input.PlayerID) == nil {
		return
	}
	if m.disconnected[input.PlayerID] {
		return
	}
	if existing, ok := m.pending[input.PlayerID]; ok {
		if input.Move == nil {
			input.Move = existing.Move
		}
		if input.Aim == nil {
			input.Aim = existing.Aim
		}
		input.Fire = input.Fire || existing.Fire
		input.Reload = input.Reload || existing.Reload
	}
	m.pending[input.PlayerID] = input
}

func (m *OnlineMatch) AddPlayer(player OnlinePlayer) error {
	if m == nil {
		return fmt.Errorf("online match is not started")
	}
	if m.outcome != OutcomeActive {
		return fmt.Errorf("online match has ended")
	}
	if len(m.players) >= MaxOnlinePlayers {
		return fmt.Errorf("online match supports at most %d players", MaxOnlinePlayers)
	}
	if player.ID == "" {
		return fmt.Errorf("online player id is required")
	}
	if m.playerByID(player.ID) != nil {
		return nil
	}
	occupied := make(map[Position]bool, len(m.players))
	for _, existing := range m.players {
		occupied[existing.Position] = true
	}
	for _, existing := range m.computers {
		if existing.Alive {
			occupied[existing.Position] = true
		}
	}
	spawn := m.spawnFor(len(m.players), occupied)
	m.players = append(m.players, Combatant{
		ID:          player.ID,
		Nickname:    visibleName(player.Nickname),
		Position:    spawn,
		Aim:         DirectionNorth,
		Health:      StartingHealth,
		Alive:       true,
		AmmoCurrent: BasicRifleMagazineSize,
		AmmoMax:     BasicRifleMagazineSize,
	})
	occupied[spawn] = true
	m.ensureComputerOpponents(occupied)
	m.addEvent(visibleName(player.Nickname) + " joined the match.")
	return nil
}

func (m *OnlineMatch) MarkPlayerDisconnected(id string) bool {
	if m == nil || id == "" || m.playerByID(id) == nil {
		return false
	}
	m.disconnected[id] = true
	delete(m.pending, id)
	return true
}

func (m *OnlineMatch) EliminateDisconnectedPlayer(id string) bool {
	if m == nil || id == "" || !m.disconnected[id] {
		return false
	}
	player := m.playerByID(id)
	if player == nil || !player.Alive {
		return false
	}
	player.Alive = false
	player.Health = 0
	delete(m.pending, id)
	m.addEvent(fmt.Sprintf("%s disconnected and was eliminated.", player.Nickname))
	m.updateOnlineOutcome()
	return true
}

func (m *OnlineMatch) Tick(deltas ...time.Duration) OnlineSnapshot {
	if m == nil {
		return OnlineSnapshot{}
	}
	delta := onlineDefaultTickDuration
	if len(deltas) > 0 {
		delta = deltas[0]
	}
	if delta < 0 {
		delta = 0
	}
	m.advanceOnlineTracers(delta)
	if m.outcome == OutcomeActive {
		for i := range m.players {
			advanceWeaponTimers(&m.players[i], delta)
		}
		for i := range m.computers {
			advanceWeaponTimers(&m.computers[i], delta)
			advanceComputerMovementTimer(&m.computers[i], delta)
			advanceComputerFireTimer(&m.computers[i], delta)
		}
	}
	for i := range m.players {
		player := &m.players[i]
		if m.outcome != OutcomeActive || !player.Alive {
			continue
		}
		input, ok := m.pending[player.ID]
		if !ok {
			continue
		}
		if input.Aim != nil {
			player.Aim = *input.Aim
		}
		if input.Move != nil {
			next := player.Position.Add(input.Move.Delta())
			if m.arena.IsPassable(next) && !m.isOccupiedByOther(next, player.ID) {
				player.Position = next
			}
		}
		if input.Reload {
			if startReload(player) {
				m.addEvent(fmt.Sprintf("%s started reloading.", player.Nickname))
			}
		}
		if input.Fire {
			m.fireOnlineCombatant(player)
		}
	}
	clear(m.pending)
	if m.outcome == OutcomeActive {
		m.runOnlineComputerOpponents()
		m.updateOnlineOutcome()
	}
	m.tick++
	return m.Snapshot()
}

func (m *OnlineMatch) Snapshot() OnlineSnapshot {
	if m == nil {
		return OnlineSnapshot{}
	}
	players := make([]OnlinePlayerSnapshot, len(m.players))
	for i, player := range m.players {
		players[i] = OnlinePlayerSnapshot{
			ID:                player.ID,
			Nickname:          player.Nickname,
			Position:          player.Position,
			Aim:               player.Aim,
			Alive:             player.Alive,
			Health:            player.Health,
			AmmoCurrent:       player.AmmoCurrent,
			AmmoMax:           player.AmmoMax,
			Reloading:         player.Reloading,
			ReloadRemaining:   player.ReloadRemaining,
			CooldownRemaining: player.CooldownRemaining,
			Eliminations:      player.Eliminations,
			IsHost:            player.ID == "host",
			Disconnected:      m.disconnected[player.ID],
		}
	}
	computers := make([]OnlineComputerSnapshot, len(m.computers))
	for i, computer := range m.computers {
		computers[i] = OnlineComputerSnapshot{
			ID:                computer.ID,
			Nickname:          computer.Nickname,
			Position:          computer.Position,
			Aim:               computer.Aim,
			Alive:             computer.Alive,
			Health:            computer.Health,
			AmmoCurrent:       computer.AmmoCurrent,
			AmmoMax:           computer.AmmoMax,
			Reloading:         computer.Reloading,
			ReloadRemaining:   computer.ReloadRemaining,
			CooldownRemaining: computer.CooldownRemaining,
			Eliminations:      computer.Eliminations,
		}
	}
	return OnlineSnapshot{
		Tick:       m.tick,
		Map:        cloneMap(m.arena),
		Players:    players,
		Computers:  computers,
		Tracers:    cloneTracers(m.tracers),
		Events:     append([]string(nil), m.events...),
		Outcome:    m.outcome,
		WinnerID:   m.winnerID,
		WinnerName: m.winnerName,
		Connection: "Connected",
	}
}

func (m *OnlineMatch) playerByID(id string) *Combatant {
	for i := range m.players {
		if m.players[i].ID == id {
			return &m.players[i]
		}
	}
	return nil
}

func (m *OnlineMatch) isOccupiedByOther(position Position, id string) bool {
	for _, player := range m.players {
		if player.ID != id && player.Alive && player.Position == position {
			return true
		}
	}
	for _, computer := range m.computers {
		if computer.ID != id && computer.Alive && computer.Position == position {
			return true
		}
	}
	return false
}

func (m *OnlineMatch) ensureComputerOpponents(occupied map[Position]bool) {
	want := onlineComputerOpponentCount(len(m.players))
	for len(m.computers) < want {
		index := len(m.computers)
		spawn, ok := m.computerSpawnFor(index, occupied)
		if !ok {
			return
		}
		occupied[spawn] = true
		number := strconv.Itoa(index + 1)
		m.computers = append(m.computers, Combatant{
			ID:                "cpu-" + number,
			Nickname:          visibleName("AI-" + number),
			Position:          spawn,
			Aim:               DirectionSouth,
			Health:            StartingHealth,
			Alive:             true,
			AmmoCurrent:       BasicRifleMagazineSize,
			AmmoMax:           BasicRifleMagazineSize,
			CooldownRemaining: 3 * time.Second,
		})
	}
}

func onlineComputerOpponentCount(playerCount int) int {
	count := playerCount * 2
	if count < 2 {
		count = 2
	}
	if count > 12 {
		count = 12
	}
	return count
}

func (m *OnlineMatch) spawnFor(index int, occupied map[Position]bool) Position {
	spawns := append([]Position(nil), m.arena.PlayerSpawns...)
	if len(spawns) == 0 {
		spawns = append(spawns, m.arena.LocalSpawn)
		spawns = append(spawns, m.arena.OpponentSpawns...)
	}
	if index < len(spawns) && m.arena.IsPassable(spawns[index]) && !occupied[spawns[index]] {
		return spawns[index]
	}
	for y := 0; y < m.arena.Height; y++ {
		for x := 0; x < m.arena.Width; x++ {
			position := Position{X: x, Y: y}
			if m.arena.IsPassable(position) && !occupied[position] {
				return position
			}
		}
	}
	return m.arena.LocalSpawn
}

func (m *OnlineMatch) computerSpawnFor(index int, occupied map[Position]bool) (Position, bool) {
	if index < len(m.arena.OpponentSpawns) {
		spawn := m.arena.OpponentSpawns[index]
		if m.arena.IsPassable(spawn) && !occupied[spawn] {
			return spawn, true
		}
	}
	for y := m.arena.Height - 1; y >= 0; y-- {
		for x := m.arena.Width - 1; x >= 0; x-- {
			position := Position{X: x, Y: y}
			if m.arena.IsPassable(position) && !occupied[position] {
				return position, true
			}
		}
	}
	return Position{}, false
}

func (m *OnlineMatch) fireOnlineCombatant(shooter *Combatant) ShotResult {
	result := ShotResult{ShooterID: shooter.ID}
	if m.outcome != OutcomeActive {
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
	result.Fired = true

	trace := m.traceOnlineShot(shooter.ID, shooter.Position, shooter.Aim)
	result.Impact = trace.Impact
	result.Position = trace.Position
	result.TargetID = trace.TargetID
	result.Tracer = append([]Position(nil), trace.Cells...)

	if trace.Impact == ShotImpactCombatant {
		target := m.onlineCombatantByID(trace.TargetID)
		if target != nil && target.Alive {
			result.Damage = BasicRifleDamage
			result.Eliminated = applyDamage(target, BasicRifleDamage)
			trace.Eliminated = result.Eliminated
			m.addEvent(fmt.Sprintf("%s hit %s for %d.", shooter.Nickname, target.Nickname, BasicRifleDamage))
			if result.Eliminated {
				shooter.Eliminations++
				m.addEvent(fmt.Sprintf("%s eliminated %s.", shooter.Nickname, target.Nickname))
			}
		}
	} else if trace.Impact == ShotImpactWall || trace.Impact == ShotImpactHalfCover {
		m.addEvent(fmt.Sprintf("%s shot blocked by %s.", shooter.Nickname, trace.Impact.String()))
	} else {
		m.addEvent(fmt.Sprintf("%s fired and missed.", shooter.Nickname))
	}

	m.addOnlineTracer(trace)
	m.updateOnlineOutcome()
	return result
}

func (m *OnlineMatch) traceOnlineShot(shooterID string, start Position, direction Direction) shotTrace {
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

		if target := m.aliveOnlineCombatantAt(position, shooterID); target != nil {
			trace.Impact = ShotImpactCombatant
			trace.Position = position
			trace.TargetID = target.ID
			return trace
		}
	}
}

func (m *OnlineMatch) aliveOnlineCombatantAt(position Position, excludeID string) *Combatant {
	for i := range m.players {
		if m.players[i].ID != excludeID && m.players[i].Alive && m.players[i].Position == position {
			return &m.players[i]
		}
	}
	for i := range m.computers {
		if m.computers[i].ID != excludeID && m.computers[i].Alive && m.computers[i].Position == position {
			return &m.computers[i]
		}
	}
	return nil
}

func (m *OnlineMatch) onlineCombatantByID(id string) *Combatant {
	if player := m.playerByID(id); player != nil {
		return player
	}
	for i := range m.computers {
		if m.computers[i].ID == id {
			return &m.computers[i]
		}
	}
	return nil
}

func (m *OnlineMatch) runOnlineComputerOpponents() {
	if m.alivePlayerCount() == 0 {
		return
	}
	for i := range m.computers {
		computer := &m.computers[i]
		if !computer.Alive {
			continue
		}
		decision := ai.Decide(m.onlineAIWorldFor(computer))
		m.applyOnlineComputerDecision(computer, decision)
	}
}

func (m *OnlineMatch) applyOnlineComputerDecision(computer *Combatant, decision ai.Decision) {
	switch decision.Action {
	case ai.ActionFire:
		if !computerFireReady(computer) {
			return
		}
		computer.Aim = directionFromAI(decision.Aim)
		result := m.fireOnlineCombatant(computer)
		if result.Fired {
			consumeComputerFire(computer)
		}
	case ai.ActionReload:
		if startReload(computer) {
			m.addEvent(fmt.Sprintf("%s started reloading.", computer.Nickname))
		}
	case ai.ActionMoveTowardCover, ai.ActionReposition:
		next := positionFromAI(decision.MoveTo)
		if next == computer.Position || !m.arena.IsPassable(next) || m.isOccupiedByOther(next, computer.ID) {
			return
		}
		if !consumeComputerMovement(computer) {
			return
		}
		if direction, aligned := directionBetween(computer.Position, next); aligned {
			computer.Aim = direction
		}
		computer.Position = next
	}
}

func (m *OnlineMatch) onlineAIWorldFor(computer *Combatant) ai.World {
	occupied := make(map[ai.Position]string)
	for i := range m.players {
		player := &m.players[i]
		if player.Alive {
			occupied[positionToAI(player.Position)] = player.ID
		}
	}
	for i := range m.computers {
		other := &m.computers[i]
		if other.Alive && other.ID != computer.ID {
			occupied[positionToAI(other.Position)] = other.ID
		}
	}

	hostiles := make([]ai.Combatant, 0, len(m.players))
	for i := range m.players {
		player := &m.players[i]
		if !player.Alive {
			continue
		}
		hostiles = append(hostiles, ai.Combatant{
			ID:       player.ID,
			Position: positionToAI(player.Position),
			Alive:    true,
		})
	}

	return ai.World{
		Width:    m.arena.Width,
		Height:   m.arena.Height,
		Tiles:    tilesToAI(m.arena.Tiles),
		Occupied: occupied,
		Self: ai.Combatant{
			ID:                 computer.ID,
			Position:           positionToAI(computer.Position),
			Alive:              computer.Alive,
			AmmoCurrent:        computer.AmmoCurrent,
			AmmoMax:            computer.AmmoMax,
			Reloading:          computer.Reloading,
			CanFireAfterTimers: computer.CooldownRemaining <= 0,
		},
		Hostiles:     hostiles,
		SearchRadius: 5,
	}
}

func (m *OnlineMatch) addOnlineTracer(trace shotTrace) {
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

func (m *OnlineMatch) advanceOnlineTracers(delta time.Duration) {
	active := m.tracers[:0]
	for _, tracer := range m.tracers {
		tracer.Remaining -= delta
		if tracer.Remaining > 0 {
			active = append(active, tracer)
		}
	}
	m.tracers = active
}

func (m *OnlineMatch) updateOnlineOutcome() {
	if m.outcome != OutcomeActive {
		return
	}
	alivePlayers := m.alivePlayerCount()
	if alivePlayers == 0 {
		m.outcome = OutcomeFailure
		m.winnerID = "computers"
		m.winnerName = "Computer Opponents"
		m.addEvent("Computer Opponents win. All Players eliminated.")
		return
	}
	if len(m.players) > 1 && alivePlayers == 1 {
		winner := m.singleAlivePlayer()
		if winner != nil {
			m.outcome = OutcomeVictory
			m.winnerID = winner.ID
			m.winnerName = winner.Nickname
			m.addEvent(fmt.Sprintf("%s wins. Last surviving Player.", winner.Nickname))
		}
		return
	}
	if m.aliveComputerCount() == 0 {
		winner := m.singleAlivePlayer()
		m.outcome = OutcomeVictory
		if winner != nil {
			m.winnerID = winner.ID
			m.winnerName = winner.Nickname
			m.addEvent(fmt.Sprintf("%s wins. All Computer Opponents eliminated.", winner.Nickname))
		} else {
			m.addEvent("Players win. All Computer Opponents eliminated.")
		}
	}
}

func (m *OnlineMatch) alivePlayerCount() int {
	count := 0
	for _, player := range m.players {
		if player.Alive {
			count++
		}
	}
	return count
}

func (m *OnlineMatch) singleAlivePlayer() *Combatant {
	var winner *Combatant
	for i := range m.players {
		if m.players[i].Alive {
			if winner != nil {
				return nil
			}
			winner = &m.players[i]
		}
	}
	return winner
}

func (m *OnlineMatch) aliveComputerCount() int {
	count := 0
	for _, computer := range m.computers {
		if computer.Alive {
			count++
		}
	}
	return count
}

func (m *OnlineMatch) addEvent(event string) {
	m.events = append([]string{event}, m.events...)
	if len(m.events) > 8 {
		m.events = m.events[:8]
	}
}

func cloneMap(arena Map) Map {
	arena.Tiles = append([]Tile(nil), arena.Tiles...)
	arena.OpponentSpawns = append([]Position(nil), arena.OpponentSpawns...)
	arena.PlayerSpawns = append([]Position(nil), arena.PlayerSpawns...)
	return arena
}

func cloneTracers(tracers []Tracer) []Tracer {
	cloned := make([]Tracer, len(tracers))
	for i, tracer := range tracers {
		cloned[i] = Tracer{
			Cells:          append([]Position(nil), tracer.Cells...),
			Impact:         tracer.Impact,
			ImpactPosition: tracer.ImpactPosition,
			Eliminated:     tracer.Eliminated,
			Remaining:      tracer.Remaining,
		}
	}
	return cloned
}
