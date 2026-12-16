package game

const DefaultVisionRadius = 11

// AimRay describes the local player's current tactical laser sightline.
type AimRay struct {
	Cells          []Position
	Direction      Direction
	TargetLocked   bool
	LockedPosition Position
	BlockedBy      ShotImpact
}

// VisibilityGrid stores flat row-major line-of-sight visibility without hash map allocations.
// A zero-value VisibilityGrid treats every cell as visible.
type VisibilityGrid struct {
	Width  int
	Height int
	Cells  []bool
}

func (v VisibilityGrid) IsVisible(pos Position) bool {
	if len(v.Cells) == 0 {
		return true
	}
	if pos.X < 0 || pos.Y < 0 || pos.X >= v.Width || pos.Y >= v.Height {
		return false
	}
	return v.Cells[pos.Y*v.Width+pos.X]
}

// LocalAimRay computes the live laser sightline for the local player.
func (m *Match) LocalAimRay() AimRay {
	if m == nil || !m.local.Alive {
		return AimRay{}
	}
	hostiles := make([]Position, 0, len(m.opponents))
	for _, opponent := range m.opponents {
		if opponent.Alive {
			hostiles = append(hostiles, opponent.Position)
		}
	}
	return ComputeAimRay(m.arena, m.local.Position, m.local.Aim, m.smokes, hostiles)
}

// LocalVisibility computes the line-of-sight illuminated cells around the local player.
func (m *Match) LocalVisibility(maxRadius int) VisibilityGrid {
	if m == nil || !m.local.Alive {
		return VisibilityGrid{}
	}
	return ComputeVisibility(m.arena, m.local.Position, m.smokes, maxRadius)
}

// AimRayForPlayer computes the live laser sightline for a player from an authoritative snapshot.
func (s OnlineSnapshot) AimRayForPlayer(playerID string) AimRay {
	var origin Position
	var aim Direction
	found := false
	hostiles := make([]Position, 0, len(s.Players)+len(s.Computers))
	for _, player := range s.Players {
		if !player.Alive {
			continue
		}
		if player.ID == playerID {
			origin = player.Position
			aim = player.Aim
			found = true
			continue
		}
		hostiles = append(hostiles, player.Position)
	}
	if !found {
		return AimRay{}
	}
	for _, computer := range s.Computers {
		if computer.Alive {
			hostiles = append(hostiles, computer.Position)
		}
	}
	return ComputeAimRay(s.Map, origin, aim, s.SmokeClouds, hostiles)
}

// VisibilityForPlayer computes the line-of-sight illuminated cells for a player in an authoritative snapshot.
func (s OnlineSnapshot) VisibilityForPlayer(playerID string, maxRadius int) VisibilityGrid {
	for _, player := range s.Players {
		if player.ID == playerID && player.Alive {
			return ComputeVisibility(s.Map, player.Position, s.SmokeClouds, maxRadius)
		}
	}
	return VisibilityGrid{}
}

// ComputeAimRay traces a sightline using the exact same wall/cover/smoke/target rules as gunfire.
func ComputeAimRay(arena Map, origin Position, direction Direction, smokes []SmokeCloud, hostilePositions []Position) AimRay {
	delta := direction.Delta()
	if delta == (Position{}) || arena.Width <= 0 || arena.Height <= 0 {
		return AimRay{Direction: direction}
	}
	hostileSet := make(map[Position]bool, len(hostilePositions))
	for _, pos := range hostilePositions {
		hostileSet[pos] = true
	}

	ray := AimRay{
		Direction: direction,
		BlockedBy: ShotImpactNone,
	}
	current := origin
	maxSteps := arena.Width + arena.Height
	for step := 0; step < maxSteps; step++ {
		current = current.Add(delta)
		if current.X < 0 || current.Y < 0 || current.X >= arena.Width || current.Y >= arena.Height {
			break
		}
		switch arena.TileAt(current) {
		case TileWall:
			ray.BlockedBy = ShotImpactWall
			return ray
		case TileHalfCover:
			ray.BlockedBy = ShotImpactHalfCover
			return ray
		}
		if smokeBlocksPosition(smokes, current) {
			ray.BlockedBy = ShotImpactSmoke
			return ray
		}
		if hostileSet[current] {
			ray.TargetLocked = true
			ray.LockedPosition = current
			ray.BlockedBy = ShotImpactCombatant
			return ray
		}
		ray.Cells = append(ray.Cells, current)
	}
	return ray
}

// ComputeVisibility returns cells with unobstructed tactical line of sight from origin within maxRadius.
func ComputeVisibility(arena Map, origin Position, smokes []SmokeCloud, maxRadius int) VisibilityGrid {
	if arena.Width <= 0 || arena.Height <= 0 {
		return VisibilityGrid{}
	}
	if maxRadius <= 0 {
		maxRadius = DefaultVisionRadius
	}
	grid := VisibilityGrid{
		Width:  arena.Width,
		Height: arena.Height,
		Cells:  make([]bool, arena.Width*arena.Height),
	}
	if origin.X >= 0 && origin.Y >= 0 && origin.X < arena.Width && origin.Y < arena.Height {
		grid.Cells[origin.Y*arena.Width+origin.X] = true
	}

	minX := origin.X - maxRadius
	if minX < 0 {
		minX = 0
	}
	maxX := origin.X + maxRadius
	if maxX >= arena.Width {
		maxX = arena.Width - 1
	}
	minY := origin.Y - maxRadius
	if minY < 0 {
		minY = 0
	}
	maxY := origin.Y + maxRadius
	if maxY >= arena.Height {
		maxY = arena.Height - 1
	}

	radiusSq := maxRadius * maxRadius
	for y := minY; y <= maxY; y++ {
		rowOffset := y * arena.Width
		dy := y - origin.Y
		dyTerm := dy * dy * 2
		for x := minX; x <= maxX; x++ {
			dx := x - origin.X
			// Slightly elliptical aspect adjustment for rectangular terminal map proportions.
			if dx*dx+dyTerm > radiusSq*2 {
				continue
			}
			if hasLineOfSight(arena, origin, Position{X: x, Y: y}, smokes) {
				grid.Cells[rowOffset+x] = true
			}
		}
	}
	return grid
}

func hasLineOfSight(arena Map, from, to Position, smokes []SmokeCloud) bool {
	if from == to {
		return true
	}
	x0, y0 := from.X, from.Y
	x1, y1 := to.X, to.Y
	dx := abs(x1 - x0)
	dy := abs(y1 - y0)
	sx := -1
	if x0 < x1 {
		sx = 1
	}
	sy := -1
	if y0 < y1 {
		sy = 1
	}
	err := dx - dy

	for {
		if x0 == x1 && y0 == y1 {
			return true
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x0 += sx
		}
		if e2 < dx {
			err += dx
			y0 += sy
		}
		current := Position{X: x0, Y: y0}
		if current == to {
			return true
		}
		if arena.TileAt(current) == TileWall {
			return false
		}
		if smokeBlocksPosition(smokes, current) {
			return false
		}
	}
}
