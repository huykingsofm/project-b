package tilemap

import "github.com/huykingsofm/project-b/server/game/sim/state"

// Random is what the choice of a place asks for: IntN(n) is a number from 0 to n - 1. A generator
// of math/rand/v2 is one, and the one that an action is given is seeded, so the choice is repeated
// by a replay.
type Random interface{ IntN(n int) int }

// PlaceLimit says where the body may be taken by RandomNearbyPlace: not farther than MaxDistance
// from where it is, and not farther than Range from Center.
type PlaceLimit struct {
	Center      state.Vec
	Range       int32
	MaxDistance int32
}

// RandomNearbyPlace is a place near a body, for a body that walks about by itself. It does not
// choose a place: it spreads from the body over the places a cell apart where the body fits, one
// ring of places after another (breadth first), within the limit, and stops after a ring by chance,
// the more likely the nearer the ring is to the end that the limit allows, or at that end; the
// place is one of the last ring. The way to it is the work of FindPath. It says no when the body
// has no place to go to within the limit.
func (m *TileMap) RandomNearbyPlace(
	from state.Vec, radius int32, limit PlaceLimit, random Random,
) (state.Vec, bool) {
	w := m.newSearchWindow(from, from, radius, false)
	allowed := func(place state.Vec) bool {
		return distanceSquared(place, limit.Center) <= int64(limit.Range)*int64(limit.Range) &&
			distanceSquared(place, from) <= int64(limit.MaxDistance)*int64(limit.MaxDistance)
	}
	var frontier []int
	visited := make([]bool, len(w.fit))
	sees := func(place state.Vec) bool { return m.Sees(from, place, radius) }
	for _, source := range w.near(from, sees) {
		if allowed(w.placeOf(source)) {
			frontier = append(frontier, source)
			visited[source] = true
		}
	}
	if len(frontier) == 0 {
		return state.Vec{}, false
	}
	maxSteps := int(limit.MaxDistance / CellSize)
	reached := frontier
	for depth := 1; depth <= maxSteps; depth++ {
		var next []int
		for _, current := range frontier {
			i, j := w.minI+int32(current%int(w.columns)), w.minJ+int32(current/int(w.columns))
			for dj := int32(-1); dj <= 1; dj++ {
				for di := int32(-1); di <= 1; di++ {
					a, b := i+di, j+dj
					if (di == 0 && dj == 0) || !w.fits(a, b) || visited[w.index(a, b)] {
						continue
					}
					if di != 0 && dj != 0 && !(w.fits(i+di, j) && w.fits(i, j+dj)) {
						continue
					}
					place := state.Vec{X: a * CellSize, Y: b * CellSize}
					if !allowed(place) {
						continue
					}
					visited[w.index(a, b)] = true
					next = append(next, w.index(a, b))
				}
			}
		}
		if len(next) == 0 {
			break
		}
		reached, frontier = next, next
		if random.IntN(maxSteps-depth+1) == 0 {
			break
		}
	}
	return w.placeOf(reached[random.IntN(len(reached))]), true
}

// distanceSquared is the square of the distance between two positions, in units.
func distanceSquared(a, b state.Vec) int64 {
	dx, dy := int64(a.X)-int64(b.X), int64(a.Y)-int64(b.Y)
	return dx*dx + dy*dy
}
