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
	BasicRifleDamage       = 25
	BasicRifleMagazineSize = 8
)

const (
	BasicRifleCooldown       = 400 * time.Millisecond
	BasicRifleReloadTime     = 1500 * time.Millisecond
	TracerLifetime           = 250 * time.Millisecond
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
	ID                string
	Nickname          string
	Position          Position
	Aim               Direction
	Health            int
	Alive             bool
	Eliminations      int
	ShotsFired        int
	Hits              int
	DamageDealt       int
	DamageTaken       int
	Inventory         []InventoryItem
	AmmoCurrent       int
	AmmoMax           int
	Reloading         bool
	ReloadRemaining   time.Duration
	CooldownRemaining time.Duration
	AIPersonality     ai.Personality
	movementElapsed   time.Duration
	fireElapsed       time.Duration
}

type Match struct {
	arena                     Map
	local                     Combatant
	opponents                 []Combatant
	events                    []string
	tracers                   []Tracer
	language                  i18n.Language
	outcome                   Outcome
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

func PresetMap() Map {
	rows := []string{
		"########################################",
		"#...............#......................#",
		"#..+............#..............+.......#",
		"#...............................#......#",
		"#..........####.................#......#",
		"#...............................#......#",
		"#......+..................+............#",
		"#....................#####.............#",
		"#......................................#",
		"#...............+......................#",
		"#......................................#",
		"#.....######....................+......#",
		"#......................................#",
		"#.....................#................#",
		"#..+..................#............+...#",
		"#.....................#................#",
		"#......................................#",
		"########################################",
	}
	arena := mapFromRows(rows, Position{X: 3, Y: 3}, []Position{
		{X: 34, Y: 3},
		{X: 32, Y: 14},
	})
	arena.PlayerSpawns = []Position{
		{X: 3, Y: 3},
		{X: 5, Y: 3},
		{X: 7, Y: 3},
		{X: 9, Y: 3},
		{X: 11, Y: 3},
		{X: 13, Y: 3},
		{X: 15, Y: 3},
		{X: 17, Y: 3},
	}
	return arena
}

func (m *Match) MoveLocal(direction Direction) bool {
	if m.outcome != OutcomeActive || !m.local.Alive || m.inOpeningCountdown() {
		return false
	}
	m.local.Aim = direction
	next := m.local.Position.Add(direction.Delta())
	if !m.arena.IsPassable(next) || m.isOccupied(next) {
		return false
	}
	m.local.Position = next
	_ = m.PickupLocalItem()
	return true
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
	return m.TileAt(position) == TileFloor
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
