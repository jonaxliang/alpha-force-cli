package game

import (
	"strconv"
	"strings"
	"time"

	"github.com/jonaxliang/alpha-force-cli/internal/ai"
	"github.com/jonaxliang/alpha-force-cli/internal/i18n"
)

const (
	LocalPlayerID    = "local"
	MaxNameWidth     = 8
	MaxOnlinePlayers = 8

	StartingHealth         = 100
	MaxArmor               = 50
	MaxStamina             = 100
	DashStaminaCost        = 35
	StaminaRegenPerSecond  = 20
	FullClearLootBonus     = 20000
	BasicRifleDamage       = 25
	BasicRifleMagazineSize = 8
)

const (
	BasicRifleCooldown       = 400 * time.Millisecond
	BasicRifleReloadTime     = 1500 * time.Millisecond
	TracerLifetime           = 250 * time.Millisecond
	DashTrailLifetime        = 250 * time.Millisecond
	ReconCooldownDuration    = 8 * time.Second
	ReconPulseLifetime       = 800 * time.Millisecond
	ReconPulseMaxRadius      = 14
	ReconTagDuration         = 4 * time.Second
	ExtractionDuration       = 3 * time.Second
	BlastLifetime            = 450 * time.Millisecond
	OpeningCountdownDuration = 5 * time.Second
)

const (
	computerOpponentMoveInterval = 400 * time.Millisecond
	computerOpponentFireInterval = 1200 * time.Millisecond
)

type Tile int

const (
	TileFloor Tile = iota
	TileWall
	TileHalfCover
	TileExtraction
)

type Position struct {
	X int
	Y int
}

type Direction int

const (
	DirectionNorth Direction = iota
	DirectionNorthEast
	DirectionEast
	DirectionSouthEast
	DirectionSouth
	DirectionSouthWest
	DirectionWest
	DirectionNorthWest
)

type Map struct {
	Width          int
	Height         int
	Tiles          []Tile
	LocalSpawn     Position
	OpponentSpawns []Position
	PlayerSpawns   []Position
}

type Combatant struct {
	ID                   string
	Nickname             string
	Position             Position
	Aim                  Direction
	Health               int
	Armor                int
	Stamina              int
	Alive                bool
	Eliminations         int
	ShotsFired           int
	Hits                 int
	DamageDealt          int
	DamageTaken          int
	LootValue            int
	LootCount            int
	Inventory            []InventoryItem
	AmmoCurrent          int
	AmmoMax              int
	Reloading            bool
	ReloadRemaining      time.Duration
	CooldownRemaining    time.Duration
	ReconCooldown        time.Duration
	ReconTaggedRemaining time.Duration
	ExtractionProgress   time.Duration
	Extracted            bool
	AIPersonality        ai.Personality
	movementElapsed      time.Duration
	fireElapsed          time.Duration
	staminaCarry         time.Duration
}

type DashTrail struct {
	Cells     []Position    `json:"cells"`
	Direction Direction     `json:"direction"`
	Remaining time.Duration `json:"remaining"`
}

type ReconPulse struct {
	Origin    Position      `json:"origin"`
	Radius    int           `json:"radius"`
	MaxRadius int           `json:"max_radius"`
	Duration  time.Duration `json:"duration"`
	Remaining time.Duration `json:"remaining"`
}

type BlastEffect struct {
	Center    Position      `json:"center"`
	Radius    int           `json:"radius"`
	Remaining time.Duration `json:"remaining"`
}

type Match struct {
	arena                     Map
	local                     Combatant
	opponents                 []Combatant
	events                    []string
	tracers                   []Tracer
	dashTrails                []DashTrail
	reconPulses               []ReconPulse
	blasts                    []BlastEffect
	language                  i18n.Language
	outcome                   Outcome
	extracted                 bool
	openingCountdownRemaining time.Duration
	elapsed                   time.Duration
	items                     []GroundItem
	smokes                    []SmokeCloud
}

func NewSoloMatch(localNickname string) *Match {
	return NewSoloMatchWithLanguage(localNickname, i18n.LanguageChinese)
}

func NewSoloMatchWithLanguage(localNickname string, language i18n.Language) *Match {
	match := NewMatchWithLanguage(PresetMap(), localNickname, 2, language)
	match.StartOpeningCountdown(OpeningCountdownDuration)
	return match
}

func NewMatch(arena Map, localNickname string, opponentCount int) *Match {
	return NewMatchWithLanguage(arena, localNickname, opponentCount, i18n.LanguageChinese)
}

func NewMatchWithLanguage(arena Map, localNickname string, opponentCount int, language i18n.Language) *Match {
	if opponentCount < 2 {
		opponentCount = 2
	}
	if opponentCount > 12 {
		opponentCount = 12
	}

	match := &Match{
		arena: arena,
		local: Combatant{
			ID:          LocalPlayerID,
			Nickname:    visibleName(localNickname),
			Position:    arena.LocalSpawn,
			Aim:         DirectionNorth,
			Health:      StartingHealth,
			Stamina:     MaxStamina,
			Alive:       true,
			AmmoCurrent: BasicRifleMagazineSize,
			AmmoMax:     BasicRifleMagazineSize,
		},
		language: i18n.NormalizeLanguage(language),
		items:    defaultGroundItems(arena),
	}

	for i := 0; i < opponentCount; i++ {
		spawn := arena.LocalSpawn
		if i < len(arena.OpponentSpawns) {
			spawn = arena.OpponentSpawns[i]
		}
		number := strconv.Itoa(i + 1)
		match.opponents = append(match.opponents, Combatant{
			ID:                "cpu-" + number,
			Nickname:          visibleName("AI-" + number),
			Position:          spawn,
			Aim:               DirectionSouth,
			Health:            StartingHealth,
			Stamina:           MaxStamina,
			Alive:             true,
			AmmoCurrent:       BasicRifleMagazineSize,
			AmmoMax:           BasicRifleMagazineSize,
			CooldownRemaining: 3 * time.Second,
			AIPersonality:     computerPersonalityFor(i),
		})
	}
	match.events = []string{match.computerOpponentsDeployedEvent(), match.soloMatchStartedEvent()}

	return match
}

func computerPersonalityFor(index int) ai.Personality {
	cycle := []ai.Personality{
		ai.PersonalityAggressive,
		ai.PersonalityFlanker,
		ai.PersonalityDefender,
		ai.PersonalityCautious,
	}
	if index < 0 {
		index = 0
	}
	return cycle[index%len(cycle)]
}

// PresetMap returns the 40x18 Zero Dam tactical extraction arena:
// West Admin compound, North Substation, East Barracks, Central sandbag plaza,
// South Vault alcove, and Southeast Dam Extraction helipad (EEE).
func PresetMap() Map {
	rows := []string{
		"########################################",
		"#..........#..............#............#",
		"#..+.......#...+....+.....#......+.....#",
		"#..........#..............#............#",
		"#.....+................+...............#",
		"####...#####....####......#####...######",
		"#...............+......................#",
		"#....+....####........####.....+.......#",
		"#......................................#",
		"#.........+......++......+.............#",
		"#......................................#",
		"#....####.......+.........####.........#",
		"#....#.......................#....+....#",
		"#....#...+.......###.........#.........#",
		"#................#.#.............EEE...#",
		"#..+......+......#.#.............EEE...#",
		"#......................................#",
		"########################################",
	}
	arena := mapFromRows(rows, Position{X: 3, Y: 3}, []Position{
		{X: 32, Y: 3},
		{X: 24, Y: 14},
		{X: 18, Y: 3},
		{X: 19, Y: 8},
		{X: 35, Y: 8},
		{X: 12, Y: 14},
		{X: 28, Y: 6},
		{X: 22, Y: 12},
		{X: 31, Y: 11},
		{X: 14, Y: 2},
		{X: 36, Y: 3},
		{X: 28, Y: 16},
	})
	arena.PlayerSpawns = []Position{
		{X: 3, Y: 3},
		{X: 5, Y: 3},
		{X: 7, Y: 3},
		{X: 9, Y: 3},
		{X: 2, Y: 6},
		{X: 5, Y: 8},
		{X: 2, Y: 12},
		{X: 2, Y: 16},
	}
	return arena
}

func (m *Match) MoveLocal(direction Direction) bool {
	return m.MoveLocalWithAimLock(direction, false)
}

func (m *Match) MoveLocalWithAimLock(direction Direction, keepAim bool) bool {
	if m.outcome != OutcomeActive || !m.local.Alive || m.inOpeningCountdown() {
		return false
	}
	if !keepAim {
		m.local.Aim = direction
	}
	next, ok := m.resolveMoveTarget(m.local.Position, direction)
	if !ok {
		return false
	}
	m.local.Position = next
	_ = m.PickupLocalItem()
	return true
}

func (m *Match) DashLocal(direction Direction, keepAim bool) (int, bool) {
	if m.outcome != OutcomeActive || !m.local.Alive || m.inOpeningCountdown() {
		return 0, false
	}
	if !keepAim {
		m.local.Aim = direction
	}
	if m.local.Stamina < DashStaminaCost {
		if m.MoveLocalWithAimLock(direction, keepAim) {
			return 1, false
		}
		return 0, false
	}

	trail := make([]Position, 0, 2)
	steps := 0
	for i := 0; i < 2; i++ {
		next, ok := m.resolveMoveTarget(m.local.Position, direction)
		if !ok {
			break
		}
		trail = append(trail, m.local.Position)
		m.local.Position = next
		steps++
		_ = m.PickupLocalItem()
	}
	if steps == 0 {
		return 0, false
	}
	m.local.Stamina -= DashStaminaCost
	if m.local.Stamina < 0 {
		m.local.Stamina = 0
	}
	m.dashTrails = append(m.dashTrails, DashTrail{
		Cells:     trail,
		Direction: direction,
		Remaining: DashTrailLifetime,
	})
	return steps, true
}

func (m *Match) TriggerLocalRecon() bool {
	if m == nil || m.outcome != OutcomeActive || !m.local.Alive || m.inOpeningCountdown() {
		return false
	}
	if m.local.ReconCooldown > 0 {
		return false
	}
	m.local.ReconCooldown = ReconCooldownDuration
	m.reconPulses = append(m.reconPulses, ReconPulse{
		Origin:    m.local.Position,
		Radius:    1,
		MaxRadius: ReconPulseMaxRadius,
		Duration:  ReconPulseLifetime,
		Remaining: ReconPulseLifetime,
	})
	tagged := 0
	for i := range m.opponents {
		if !m.opponents[i].Alive {
			continue
		}
		if chebyshevDistance(m.local.Position, m.opponents[i].Position) <= ReconPulseMaxRadius {
			m.opponents[i].ReconTaggedRemaining = ReconTagDuration
			tagged++
		}
	}
	m.addEvent(reconPulseEvent(m.language, m.local.Nickname, tagged))
	return true
}

func (m *Match) resolveMoveTarget(origin Position, direction Direction) (Position, bool) {
	delta := direction.Delta()
	next := origin.Add(delta)
	if m.arena.IsPassable(next) && !m.isOccupied(next) {
		return next, true
	}
	// Wall-slide assist for diagonal movement: if the diagonal cell is blocked,
	// try sliding smoothly along one of its cardinal components.
	if delta.X != 0 && delta.Y != 0 {
		slideX := Position{X: origin.X + delta.X, Y: origin.Y}
		if m.arena.IsPassable(slideX) && !m.isOccupied(slideX) {
			return slideX, true
		}
		slideY := Position{X: origin.X, Y: origin.Y + delta.Y}
		if m.arena.IsPassable(slideY) && !m.isOccupied(slideY) {
			return slideY, true
		}
	}
	return origin, false
}

func (m *Match) RotateLocalAim(steps int) {
	if m.outcome != OutcomeActive || !m.local.Alive || m.inOpeningCountdown() {
		return
	}
	m.local.Aim = m.local.Aim.Rotate(steps)
}

func (m *Match) SetLocalAim(direction Direction) {
	if m.outcome != OutcomeActive || !m.local.Alive || m.inOpeningCountdown() {
		return
	}
	m.local.Aim = direction
}

func (m *Match) StartOpeningCountdown(duration time.Duration) {
	if m == nil {
		return
	}
	if duration < 0 {
		duration = 0
	}
	m.openingCountdownRemaining = duration
	if duration > 0 {
		m.addEvent(m.openingCountdownStartedEvent())
	}
}

func (m *Match) OpeningCountdownRemaining() time.Duration {
	if m == nil || m.openingCountdownRemaining <= 0 {
		return 0
	}
	return m.openingCountdownRemaining
}

func (m *Match) inOpeningCountdown() bool {
	return m != nil && m.openingCountdownRemaining > 0
}

func (m *Match) advanceOpeningCountdown(delta time.Duration) {
	if !m.inOpeningCountdown() {
		return
	}
	m.openingCountdownRemaining -= delta
	if m.openingCountdownRemaining <= 0 {
		m.openingCountdownRemaining = 0
		m.addEvent(m.openingCountdownEndedEvent())
	}
}

func (m *Match) LocalPlayer() Combatant {
	return m.local
}

func (m *Match) ComputerOpponents() []Combatant {
	return append([]Combatant(nil), m.opponents...)
}

func (m *Match) Map() Map {
	return m.arena
}

func (m *Match) Events() []string {
	return append([]string(nil), m.events...)
}

func (m *Match) DashTrails() []DashTrail {
	if m == nil {
		return nil
	}
	return cloneDashTrails(m.dashTrails)
}

func (m *Match) ReconPulses() []ReconPulse {
	if m == nil {
		return nil
	}
	return append([]ReconPulse(nil), m.reconPulses...)
}

func (m *Match) Blasts() []BlastEffect {
	if m == nil {
		return nil
	}
	return append([]BlastEffect(nil), m.blasts...)
}

func (m *Match) Extracted() bool {
	return m != nil && m.extracted
}

func (m Map) TileAt(position Position) Tile {
	if position.X < 0 || position.Y < 0 || position.X >= m.Width || position.Y >= m.Height {
		return TileWall
	}
	index := position.Y*m.Width + position.X
	if index < 0 || index >= len(m.Tiles) {
		return TileWall
	}
	return m.Tiles[index]
}

func (m Map) IsPassable(position Position) bool {
	tile := m.TileAt(position)
	return tile == TileFloor || tile == TileExtraction
}

func (m Map) IsExtraction(position Position) bool {
	return m.TileAt(position) == TileExtraction
}

func (m Map) HasExtractionZone() bool {
	for _, tile := range m.Tiles {
		if tile == TileExtraction {
			return true
		}
	}
	return false
}

func (p Position) Add(delta Position) Position {
	return Position{X: p.X + delta.X, Y: p.Y + delta.Y}
}

func (d Direction) Delta() Position {
	switch d {
	case DirectionNorth:
		return Position{Y: -1}
	case DirectionNorthEast:
		return Position{X: 1, Y: -1}
	case DirectionEast:
		return Position{X: 1}
	case DirectionSouthEast:
		return Position{X: 1, Y: 1}
	case DirectionSouth:
		return Position{Y: 1}
	case DirectionSouthWest:
		return Position{X: -1, Y: 1}
	case DirectionWest:
		return Position{X: -1}
	case DirectionNorthWest:
		return Position{X: -1, Y: -1}
	default:
		return Position{}
	}
}

func (d Direction) Rotate(steps int) Direction {
	const count = int(DirectionNorthWest) + 1
	next := (int(d) + steps) % count
	if next < 0 {
		next += count
	}
	return Direction(next)
}

func (d Direction) String() string {
	switch d {
	case DirectionNorth:
		return "N"
	case DirectionNorthEast:
		return "NE"
	case DirectionEast:
		return "E"
	case DirectionSouthEast:
		return "SE"
	case DirectionSouth:
		return "S"
	case DirectionSouthWest:
		return "SW"
	case DirectionWest:
		return "W"
	case DirectionNorthWest:
		return "NW"
	default:
		return "?"
	}
}

func DirectionFromDelta(dx, dy int) Direction {
	switch {
	case dx == 0 && dy < 0:
		return DirectionNorth
	case dx > 0 && dy < 0:
		return DirectionNorthEast
	case dx > 0 && dy == 0:
		return DirectionEast
	case dx > 0 && dy > 0:
		return DirectionSouthEast
	case dx == 0 && dy > 0:
		return DirectionSouth
	case dx < 0 && dy > 0:
		return DirectionSouthWest
	case dx < 0 && dy == 0:
		return DirectionWest
	case dx < 0 && dy < 0:
		return DirectionNorthWest
	default:
		return DirectionNorth
	}
}

func mapFromRows(rows []string, localSpawn Position, opponentSpawns []Position) Map {
	height := len(rows)
	width := 0
	if height > 0 {
		width = len(rows[0])
	}

	tiles := make([]Tile, 0, width*height)
	for _, row := range rows {
		for _, cell := range row {
			switch cell {
			case '#':
				tiles = append(tiles, TileWall)
			case '+':
				tiles = append(tiles, TileHalfCover)
			case 'E':
				tiles = append(tiles, TileExtraction)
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

func visibleName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "Player"
	}

	runes := []rune(name)
	if len(runes) > MaxNameWidth {
		runes = runes[:MaxNameWidth]
	}
	return string(runes)
}
