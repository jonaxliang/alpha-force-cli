package ai

const (
	defaultSearchRadius = 5
	crowdingPenalty     = 100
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

type Action int

const (
	ActionHold Action = iota
	ActionFire
	ActionReload
	ActionMoveTowardCover
	ActionReposition
)

type Combatant struct {
	ID                 string
	Position           Position
	Alive              bool
	AmmoCurrent        int
	AmmoMax            int
	Reloading          bool
	CanFireAfterTimers bool
}

type Personality int

const (
	PersonalityBalanced Personality = iota
	PersonalityAggressive
	PersonalityFlanker
	PersonalityDefender
	PersonalityCautious
)

func (p Personality) String() string {
	switch p {
	case PersonalityAggressive:
		return "突击"
	case PersonalityFlanker:
		return "绕侧"
	case PersonalityDefender:
		return "守点"
	case PersonalityCautious:
		return "谨慎"
	default:
		return "均衡"
	}
}

type World struct {
	Width        int
	Height       int
	Tiles        []Tile
	Self         Combatant
	Hostiles     []Combatant
	Occupied     map[Position]string
	Smoke        map[Position]bool
	SearchRadius int
	Personality  Personality
}

type Decision struct {
	Action   Action
	TargetID string
	Aim      Direction
	MoveTo   Position
	Cover    Position
}

type CoverOption struct {
	MoveTo Position
	Cover  Position
}

func Decide(world World) Decision {
	self := world.Self
	decision := Decision{
		Action: ActionHold,
		MoveTo: self.Position,
	}
	if !self.Alive || self.Reloading {
		return decision
	}

	target, ok := ChooseTarget(self.Position, world.Hostiles)
	if !ok {
		return decision
	}
	decision.TargetID = target.ID

	if self.AmmoCurrent <= 0 {
		if IsProtectedByHalfCover(world, target, self.Position) {
			decision.Action = ActionReload
			return decision
		}
		if cover, ok := FindUsefulCover(world, target); ok {
			if step, ok := stepToward(world, cover.MoveTo); ok {
				decision.Action = ActionMoveTowardCover
				decision.MoveTo = step
				decision.Cover = cover.Cover
				return decision
			}
		}
		decision.Action = ActionReload
		return decision
	}

	personality := world.Personality
	if self.CanFireAfterTimers && personality == PersonalityCautious && !IsProtectedByHalfCover(world, target, self.Position) {
		if step, ok := retreatStep(world, target); ok {
			decision.Action = ActionReposition
			decision.MoveTo = step
			return decision
		}
	}

	if self.CanFireAfterTimers {
		if aim, ok := ClearShotDirection(world, self.Position, target); ok {
			decision.Action = ActionFire
			decision.Aim = aim
			return decision
		}
	} else if _, ok := ClearShotDirection(world, self.Position, target); ok {
		return decision
	}

	switch personality {
	case PersonalityAggressive:
		if step, ok := repositionStep(world, target); ok {
			decision.Action = ActionReposition
			decision.MoveTo = step
			return decision
		}
	case PersonalityFlanker:
		if step, ok := flankStep(world, target); ok {
			decision.Action = ActionReposition
			decision.MoveTo = step
			return decision
		}
	case PersonalityDefender:
		if cover, ok := FindUsefulCover(world, target); ok {
			if step, ok := stepToward(world, cover.MoveTo); ok {
				decision.Action = ActionMoveTowardCover
				decision.MoveTo = step
				decision.Cover = cover.Cover
				return decision
			}
		}
	}

	if cover, ok := FindUsefulCover(world, target); ok {
		if step, ok := stepToward(world, cover.MoveTo); ok {
			decision.Action = ActionMoveTowardCover
			decision.MoveTo = step
			decision.Cover = cover.Cover
			return decision
		}
	}

	if step, ok := repositionStep(world, target); ok {
		decision.Action = ActionReposition
		decision.MoveTo = step
		return decision
	}

	return decision
}

func ChooseTarget(from Position, hostiles []Combatant) (Combatant, bool) {
	var best Combatant
	found := false
	bestDistance := 0
	for _, hostile := range hostiles {
		if !hostile.Alive {
			continue
		}
		distance := distance(from, hostile.Position)
		if !found || distance < bestDistance || distance == bestDistance && hostile.ID < best.ID {
			best = hostile
			bestDistance = distance
			found = true
		}
	}
	return best, found
}

func ClearShotDirection(world World, from Position, target Combatant) (Direction, bool) {
	direction, aligned := directionBetween(from, target.Position)
	if !aligned {
		return DirectionNorth, false
	}

	position := from
	for {
		position = position.Add(direction.Delta())
		if position == target.Position {
			return direction, true
		}
		if world.TileAt(position) == TileWall || world.TileAt(position) == TileHalfCover {
			return DirectionNorth, false
		}
		if world.IsSmoke(position) {
			return DirectionNorth, false
		}
		if occupantID, occupied := world.Occupied[position]; occupied && occupantID != "" && occupantID != target.ID {
			return DirectionNorth, false
		}
	}
}

func FindUsefulCover(world World, target Combatant) (CoverOption, bool) {
	radius := searchRadius(world)
	self := world.Self.Position
	var best CoverOption
	bestDistance := 0
	bestTargetDistance := 0
	found := false

	for y := self.Y - radius; y <= self.Y+radius; y++ {
		for x := self.X - radius; x <= self.X+radius; x++ {
			candidate := Position{X: x, Y: y}
			if distance(self, candidate) > radius || !world.IsPassable(candidate) {
				continue
			}
			if candidate != self && world.IsOccupied(candidate) {
				continue
			}
			cover, protected := protectingHalfCover(world, target, candidate)
			if !protected || !isAdjacent(candidate, cover) {
				continue
			}

			selfDistance := distance(self, candidate) + friendlyCrowdingPenalty(world, candidate)
			targetDistance := distance(target.Position, candidate)
			if !found ||
				selfDistance < bestDistance ||
				selfDistance == bestDistance && targetDistance < bestTargetDistance ||
				selfDistance == bestDistance && targetDistance == bestTargetDistance && lessPosition(candidate, best.MoveTo) {
				best = CoverOption{MoveTo: candidate, Cover: cover}
				bestDistance = selfDistance
				bestTargetDistance = targetDistance
				found = true
			}
		}
	}

	return best, found
}

func IsProtectedByHalfCover(world World, target Combatant, position Position) bool {
	_, protected := protectingHalfCover(world, target, position)
	return protected
}

func protectingHalfCover(world World, target Combatant, position Position) (Position, bool) {
	direction, aligned := directionBetween(target.Position, position)
	if !aligned {
		return Position{}, false
	}

	cursor := target.Position
	for {
		cursor = cursor.Add(direction.Delta())
		if cursor == position {
			return Position{}, false
		}
		switch world.TileAt(cursor) {
		case TileHalfCover:
			return cursor, true
		case TileWall:
			return Position{}, false
		}
	}
}

func stepToward(world World, destination Position) (Position, bool) {
	self := world.Self.Position
	if destination == self {
		return self, false
	}

	best := self
	currentDistance := distance(self, destination)
	bestDistance := currentDistance
	bestScore := currentDistance
	found := false
	for _, direction := range directionsToward(self, destination) {
		next := self.Add(direction.Delta())
		if !world.IsPassable(next) || world.IsOccupied(next) {
			continue
		}
		nextDistance := distance(next, destination)
		nextScore := nextDistance + friendlyCrowdingPenalty(world, next)
		if !found || nextScore < bestScore {
			best = next
			bestDistance = nextDistance
			bestScore = nextScore
			found = true
		}
	}
	if !found || bestDistance >= currentDistance {
		if step, ok := bfsNextStep(world, destination, false); ok {
			return step, true
		}
		return self, false
	}
	return best, true
}

func repositionStep(world World, target Combatant) (Position, bool) {
	self := world.Self.Position
	currentDistance := distance(self, target.Position)
	var best Position
	bestDistance := 0
	found := false

	for _, direction := range directionsToward(self, target.Position) {
		next := self.Add(direction.Delta())
		if next == target.Position || !world.IsPassable(next) || world.IsOccupied(next) {
			continue
		}
		clearShotBonus := 0
		if _, ok := ClearShotDirection(world, next, target); ok {
			clearShotBonus = -1000
		}
		nextDistance := distance(next, target.Position) + clearShotBonus + friendlyCrowdingPenalty(world, next)
		if !found || nextDistance < bestDistance {
			best = next
			bestDistance = nextDistance
			found = true
		}
	}

	if found && (distance(best, target.Position) < currentDistance || bestDistance < 0) {
		return best, true
	}
	if step, ok := bfsNextStep(world, target.Position, true); ok {
		return step, true
	}
	return best, found
}

func bfsNextStep(world World, destination Position, stopAdjacent bool) (Position, bool) {
	self := world.Self.Position
	if self == destination || world.Width <= 0 || world.Height <= 0 {
		return self, false
	}
	type node struct {
		pos       Position
		firstStep Position
	}
	visited := make(map[Position]bool, 64)
	visited[self] = true
	queue := make([]node, 0, 64)

	for _, direction := range directionsToward(self, destination) {
		next := self.Add(direction.Delta())
		if next == destination && !stopAdjacent {
			if world.IsPassable(next) && !world.IsOccupied(next) {
				return next, true
			}
			continue
		}
		if next == destination || !world.IsPassable(next) || world.IsOccupied(next) {
			continue
		}
		if stopAdjacent && isAdjacent(next, destination) {
			return next, true
		}
		visited[next] = true
		queue = append(queue, node{pos: next, firstStep: next})
	}

	const maxExpanded = 160
	expanded := 0
	for len(queue) > 0 && expanded < maxExpanded {
		current := queue[0]
		queue = queue[1:]
		expanded++

		for _, direction := range directionsToward(current.pos, destination) {
			next := current.pos.Add(direction.Delta())
			if visited[next] {
				continue
			}
			if next == destination {
				if stopAdjacent {
					return current.firstStep, true
				}
				if world.IsPassable(next) && !world.IsOccupied(next) {
					return current.firstStep, true
				}
				continue
			}
			if !world.IsPassable(next) || world.IsOccupied(next) {
				continue
			}
			if stopAdjacent && isAdjacent(next, destination) {
				return current.firstStep, true
			}
			visited[next] = true
			queue = append(queue, node{pos: next, firstStep: current.firstStep})
		}
	}
	return self, false
}

func flankStep(world World, target Combatant) (Position, bool) {
	self := world.Self.Position
	primaryDx := compare(target.Position.X, self.X)
	primaryDy := compare(target.Position.Y, self.Y)
	candidates := []Position{
		{X: self.X - primaryDy, Y: self.Y + primaryDx},
		{X: self.X + primaryDy, Y: self.Y - primaryDx},
	}
	for _, candidate := range candidates {
		if candidate == self || candidate == target.Position || !world.IsPassable(candidate) || world.IsOccupied(candidate) {
			continue
		}
		return candidate, true
	}
	return repositionStep(world, target)
}

func retreatStep(world World, target Combatant) (Position, bool) {
	self := world.Self.Position
	currentDistance := distance(self, target.Position)
	var best Position
	bestDistance := currentDistance
	found := false
	for _, direction := range []Direction{
		DirectionNorth, DirectionNorthEast, DirectionEast, DirectionSouthEast,
		DirectionSouth, DirectionSouthWest, DirectionWest, DirectionNorthWest,
	} {
		next := self.Add(direction.Delta())
		if next == target.Position || !world.IsPassable(next) || world.IsOccupied(next) {
			continue
		}
		nextDistance := distance(next, target.Position)
		if nextDistance <= currentDistance {
			continue
		}
		if !found || nextDistance > bestDistance || nextDistance == bestDistance && lessPosition(next, best) {
			best = next
			bestDistance = nextDistance
			found = true
		}
	}
	return best, found
}

func directionsToward(from, to Position) []Direction {
	dx := compare(to.X, from.X)
	dy := compare(to.Y, from.Y)
	primary := DirectionFromDelta(dx, dy)
	directions := []Direction{primary}
	for _, direction := range []Direction{
		DirectionNorth, DirectionNorthEast, DirectionEast, DirectionSouthEast,
		DirectionSouth, DirectionSouthWest, DirectionWest, DirectionNorthWest,
	} {
		if direction != primary {
			directions = append(directions, direction)
		}
	}
	return directions
}

func (world World) TileAt(position Position) Tile {
	if position.X < 0 || position.Y < 0 || position.X >= world.Width || position.Y >= world.Height {
		return TileWall
	}
	index := position.Y*world.Width + position.X
	if index < 0 || index >= len(world.Tiles) {
		return TileWall
	}
	return world.Tiles[index]
}

func (world World) IsPassable(position Position) bool {
	return world.TileAt(position) == TileFloor
}

func (world World) IsOccupied(position Position) bool {
	if position == world.Self.Position {
		return false
	}
	if world.Occupied == nil {
		return false
	}
	_, occupied := world.Occupied[position]
	return occupied
}

func (world World) IsSmoke(position Position) bool {
	if world.Smoke == nil {
		return false
	}
	return world.Smoke[position]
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

func searchRadius(world World) int {
	if world.SearchRadius > 0 {
		return world.SearchRadius
	}
	return defaultSearchRadius
}

func isAdjacent(a, b Position) bool {
	return a != b && distance(a, b) == 1
}

func friendlyCrowdingPenalty(world World, position Position) int {
	for occupied, occupantID := range world.Occupied {
		if occupantID == "" || isHostileID(world, occupantID) {
			continue
		}
		if isAdjacent(position, occupied) {
			return crowdingPenalty
		}
	}
	return 0
}

func isHostileID(world World, id string) bool {
	for _, hostile := range world.Hostiles {
		if hostile.ID == id {
			return true
		}
	}
	return false
}

func lessPosition(a, b Position) bool {
	if a.Y != b.Y {
		return a.Y < b.Y
	}
	return a.X < b.X
}

func distance(a, b Position) int {
	dx := abs(a.X - b.X)
	dy := abs(a.Y - b.Y)
	if dx > dy {
		return dx
	}
	return dy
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
