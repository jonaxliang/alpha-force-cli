package game

import (
	"fmt"
	"strconv"
	"time"

	"github.com/jonaxliang/alpha-force-cli/internal/ai"
	"github.com/jonaxliang/alpha-force-cli/internal/i18n"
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
	UseSlot  int        `json:"use_slot,omitempty"`
}

type OnlinePlayerSnapshot struct {
	ID                string          `json:"id"`
	Nickname          string          `json:"nickname"`
	Position          Position        `json:"position"`
	Aim               Direction       `json:"aim"`
	Alive             bool            `json:"alive"`
	Health            int             `json:"health"`
	AmmoCurrent       int             `json:"ammo_current"`
	AmmoMax           int             `json:"ammo_max"`
	Reloading         bool            `json:"reloading,omitempty"`
	ReloadRemaining   time.Duration   `json:"reload_remaining,omitempty"`
	CooldownRemaining time.Duration   `json:"cooldown_remaining,omitempty"`
	Eliminations      int             `json:"eliminations,omitempty"`
	Inventory         []InventoryItem `json:"inventory,omitempty"`
	IsHost            bool            `json:"is_host,omitempty"`
	Disconnected      bool            `json:"disconnected,omitempty"`
}

type OnlineComputerSnapshot struct {
	ID                string        `json:"id"`
	Nickname          string        `json:"nickname"`
	Behavior          string        `json:"behavior,omitempty"`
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
	Tick                      uint64                   `json:"tick"`
	Map                       Map                      `json:"map"`
	Players                   []OnlinePlayerSnapshot   `json:"players"`
	Computers                 []OnlineComputerSnapshot `json:"computers,omitempty"`
	Tracers                   []Tracer                 `json:"tracers,omitempty"`
	Events                    []string                 `json:"events,omitempty"`
	GroundItems               []GroundItem             `json:"ground_items,omitempty"`
	SmokeClouds               []SmokeCloud             `json:"smoke_clouds,omitempty"`
	Outcome                   Outcome                  `json:"outcome,omitempty"`
	WinnerID                  string                   `json:"winner_id,omitempty"`
	WinnerName                string                   `json:"winner_name,omitempty"`
	Connection                string                   `json:"connection,omitempty"`
	OpeningCountdownRemaining time.Duration            `json:"opening_countdown_remaining,omitempty"`
	Settlement                *MatchSettlement         `json:"settlement,omitempty"`
}

type OnlineMatch struct {
	arena                     Map
	players                   []Combatant
	computers                 []Combatant
	pending                   map[string]OnlineInput
	disconnected              map[string]bool
	events                    []string
	tracers                   []Tracer
	language                  i18n.Language
	outcome                   Outcome
	winnerID                  string
	winnerName                string
	tick                      uint64
	openingCountdownRemaining time.Duration
	elapsed                   time.Duration
	items                     []GroundItem
	smokes                    []SmokeCloud
}

func NewOnlineMatch(arena Map, players []OnlinePlayer) (*OnlineMatch, error) {
	return NewOnlineMatchWithLanguage(arena, players, i18n.LanguageChinese)
}

func NewOnlineMatchWithLanguage(arena Map, players []OnlinePlayer, language i18n.Language) (*OnlineMatch, error) {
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
		language:     i18n.NormalizeLanguage(language),
		items:        defaultGroundItems(arena),
	}
	match.events = []string{match.onlineMatchStartedEvent()}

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
	match.addEvent(match.computerOpponentsDeployedEvent())
	return match, nil
}

func (m *OnlineMatch) ApplyInput(input OnlineInput) {
	if m == nil || input.PlayerID == "" || m.playerByID(input.PlayerID) == nil {
		return
	}
	if m.disconnected[input.PlayerID] {
		return
	}
	if m.inOpeningCountdown() {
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
		if input.UseSlot == 0 {
			input.UseSlot = existing.UseSlot
		}
	}
	m.pending[input.PlayerID] = input
}

func (m *OnlineMatch) StartOpeningCountdown(duration time.Duration) {
	if m == nil {
		return
	}
	if duration < 0 {
		duration = 0
	}
	m.openingCountdownRemaining = duration
	clear(m.pending)
	if duration > 0 {
		m.addEvent(m.openingCountdownStartedEvent())
	}
}

func (m *OnlineMatch) OpeningCountdownRemaining() time.Duration {
	if m == nil || m.openingCountdownRemaining <= 0 {
		return 0
	}
	return m.openingCountdownRemaining
}

func (m *OnlineMatch) inOpeningCountdown() bool {
	return m != nil && m.openingCountdownRemaining > 0
}

func (m *OnlineMatch) advanceOpeningCountdown(delta time.Duration) {
	if !m.inOpeningCountdown() {
		return
	}
	m.openingCountdownRemaining -= delta
	if m.openingCountdownRemaining <= 0 {
		m.openingCountdownRemaining = 0
		m.addEvent(m.openingCountdownEndedEvent())
	}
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
	m.addEvent(joinedMatchEvent(m.language, visibleName(player.Nickname)))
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
	m.addEvent(disconnectedEliminatedEvent(m.language, player.Nickname))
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
	m.smokes = advanceSmokeClouds(m.smokes, delta)
	if m.inOpeningCountdown() {
		m.advanceOpeningCountdown(delta)
		clear(m.pending)
		m.tick++
		return m.Snapshot()
	}
	if m.outcome == OutcomeActive {
		m.elapsed += delta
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
				_ = pickupItemAt(m.language, player, player.Position, &m.items, m.addEvent)
			}
		}
		if input.UseSlot > 0 {
			_ = useInventorySlot(m.language, player, input.UseSlot, &m.smokes, m.addEvent)
			_ = pickupItemAt(m.language, player, player.Position, &m.items, m.addEvent)
		}
		if input.Reload {
			if startReload(player) {
				m.addEvent(reloadStartedEvent(m.language, player.Nickname))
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
			Inventory:         append([]InventoryItem(nil), player.Inventory...),
			IsHost:            player.ID == "host",
			Disconnected:      m.disconnected[player.ID],
		}
	}
	computers := make([]OnlineComputerSnapshot, len(m.computers))
	for i, computer := range m.computers {
		computers[i] = OnlineComputerSnapshot{
			ID:                computer.ID,
			Nickname:          computer.Nickname,
			Behavior:          computer.AIPersonality.String(),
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
	snapshot := OnlineSnapshot{
		Tick:                      m.tick,
		Map:                       cloneMap(m.arena),
		Players:                   players,
		Computers:                 computers,
		Tracers:                   cloneTracers(m.tracers),
		Events:                    append([]string(nil), m.events...),
		GroundItems:               append([]GroundItem(nil), m.items...),
		SmokeClouds:               append([]SmokeCloud(nil), m.smokes...),
		Outcome:                   m.outcome,
		WinnerID:                  m.winnerID,
		WinnerName:                m.winnerName,
		Connection:                "Connected",
		OpeningCountdownRemaining: m.OpeningCountdownRemaining(),
	}
	if m.outcome != OutcomeActive {
		settlement := m.Settlement()
		snapshot.Settlement = &settlement
	}
	return snapshot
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
			AIPersonality:     computerPersonalityFor(index),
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
	return resolveCombatantFire(
		m.outcome,
		shooter,
		m.traceOnlineShot,
		m.onlineCombatantByID,
		m.addEvent,
		m.addOnlineTracer,
		m.updateOnlineOutcome,
		m.language,
	)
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
		if smokeBlocksPosition(m.smokes, position) {
			trace.Impact = ShotImpactSmoke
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
			m.addEvent(reloadStartedEvent(m.language, computer.Nickname))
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
		Smoke:    smokesToAI(m.smokes),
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
		Personality:  computer.AIPersonality,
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
		m.addEvent(computersWinEvent(m.language))
		return
	}
	if len(m.players) > 1 && alivePlayers == 1 {
		winner := m.singleAlivePlayer()
		if winner != nil {
			m.outcome = OutcomeVictory
			m.winnerID = winner.ID
			m.winnerName = winner.Nickname
			m.addEvent(lastPlayerWinEvent(m.language, winner.Nickname))
		}
		return
	}
	if m.aliveComputerCount() == 0 {
		winner := m.singleAlivePlayer()
		m.outcome = OutcomeVictory
		if winner != nil {
			m.winnerID = winner.ID
			m.winnerName = winner.Nickname
			m.addEvent(playerEliminatedComputersWinEvent(m.language, winner.Nickname))
		} else {
			m.addEvent(playersEliminatedComputersWinEvent(m.language))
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
