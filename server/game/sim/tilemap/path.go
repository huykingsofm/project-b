package tilemap

import (
	"math"

	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// The way that a body takes from a position to another, which the server works out for a character
// that moves by itself (a monster). It is the way that the client works out for the player's own
// character (client/src/game/pathfinding.ts), made to be the same way, and tested on the same
// vectors: A* on the places a cell apart, the stretches that the rule of the walk goes to their end
// kept as they are and the corners that are not needed left out, two turns made one where that is
// not much longer, and a point put on every stretch so that a body that is a little off the way is
// back on it. What differs is the search, which keeps to a window around the two positions and
// finds no piece of the map to tell that a place cannot be reached: a way that must go round
// farther than the window is not found.
//
// A decision of the search is worked out with floating-point numbers, as the client does, so only
// the operations that are exact to the last bit are used (R9): a product that is added to something
// is converted to float64 first, so that it is not fused with the sum; the length of a line is the
// square root of the sum of its squares; halves are rounded up.

const (
	// waypointSpacing is how far apart the points that are put on the stretches of a way are, in
	// units: a body that begins a few steps off the way is back on it at the first point.
	waypointSpacing int32 = 64
	// turnCells is how many cells of length a turn of 45 degrees costs the way, and detourShare how
	// much longer than the shortest way the way that turns less may be (1.2 is a fifth).
	turnCells   = 2
	detourShare = 1.2
	// lookahead is how many places beyond the farthest that a stretch sees are looked at for one
	// that it sees as well: a wall can be in the way of the next few places, not of the ones after.
	lookahead = 12
	// turnsMax is how many corners the way has at most, before the points between them are put on
	// it.
	turnsMax = 128
	// fitReach is how far from a point, in units, the nearest place where the body fits is looked
	// for.
	fitReach int32 = 192
	// windowMargin is how many cells the window of the search reaches beyond the two positions.
	windowMargin int32 = 24
)

// PathOptions are what a way is worked out with besides the positions and the body.
type PathOptions struct {
	// MaxPoints is how many points the way has at most (the server takes 512 in a move); when it
	// would have more, the points that are put on the stretches are put farther apart.
	MaxPoints int
	// Spacing is how far apart the points on a stretch are, in units: 0 is the usual 64, and a
	// negative number puts none.
	Spacing int32
	// WholeMap makes the search look at the whole map and not at a window around the positions,
	// as the client does; the tests that hold the server to the client use it.
	WholeMap bool
}

// FindPath returns the points to go through from a position to a point, the last of which is where
// the move ends: the point itself when it can be stood on and reached, else the place nearest to it
// where the body fits. It returns no point when the body is already there or when there is no way
// that the search finds.
func (m *TileMap) FindPath(
	from, target state.Vec, radius, speed int32, o PathOptions,
) []state.Vec {
	spacing := o.Spacing
	if spacing == 0 {
		spacing = waypointSpacing
	}
	to := m.nearestFit(target, radius)
	if from == to {
		return nil
	}
	first := stepsOf(speed)
	direct := append(waypointsOn(from, to, spacing), to)
	if _, ok := m.walksTo(from, direct, radius, speed, first); ok {
		if len(direct) <= o.MaxPoints {
			return direct
		}
		return []state.Vec{to}
	}
	places, ok := m.placesOfWay(from, to, radius, o.WholeMap)
	if !ok {
		return nil
	}
	// the point itself is a candidate like the places of the way, so that a stretch goes straight
	// to it when it sees it, and the way does not go to a place and a few units back to the point
	candidates := make([]state.Vec, 0, len(places)+1)
	for _, place := range places {
		if place != from {
			candidates = append(candidates, place)
		}
	}
	candidates = append(candidates, to)
	every := spacing
	for {
		corners := m.stretchesOf(from, candidates, radius, speed, every)
		// the shortest of the ways turns where it must, at the corners of what is in the way; a way
		// that turns once where it would turn twice is longer, and is taken when it is not by more
		// than a fifth
		turned := corners
		if len(corners) > 2 {
			turned = mergeTurns(
				from, corners, float64(detourShare*lengthOf(from, corners)),
				func(merged []state.Vec) bool {
					_, ok := m.walksTo(from, expand(from, merged, every), radius, speed, first)
					return ok
				},
			)
		}
		points := expand(from, turned, every)
		if len(points) <= o.MaxPoints || every > 1<<20 {
			return points[:min(len(points), o.MaxPoints)]
		}
		every *= 2
	}
}

// stepsOf is how far a body goes in a tick: its speed, never as far as a cell.
func stepsOf(speed int32) int32 { return min(speed, CellSize-1) }

// walkEnd is where a walk through points ended.
type walkEnd struct {
	reached bool  // the body is on the last point
	first   int32 // how much of its speed it has in the tick that it reached it in
}

// walkThrough is the end of a walk through the points from a position, whose first tick has `first`
// units to go. It stops when the body is at the last point or a step is blocked.
func (m *TileMap) walkThrough(
	from state.Vec, points []state.Vec, radius, speed, first int32,
) walkEnd {
	walk := NewWalk(points)
	at, budget, last := from, first, from
	if len(points) > 0 {
		last = points[len(points)-1]
	}
	full := stepsOf(speed)
	for {
		next, path, _, left := m.stepWalkWithBudget(walk, at, budget, radius)
		budget = full
		walk = next
		if len(path) > 0 {
			at = path[len(path)-1]
		}
		if walk.Done() || len(path) == 0 {
			end := walkEnd{reached: at == last, first: full}
			if left > 0 {
				end.first = left
			}
			return end
		}
	}
}

// walksTo is how much of its speed a body has left in the tick that it reaches the last of the
// points at, walking them from a position with `first` units to go in the first tick, and false
// when it does not reach it.
func (m *TileMap) walksTo(
	from state.Vec, points []state.Vec, radius, speed, first int32,
) (int32, bool) {
	end := m.walkThrough(from, points, radius, speed, first)
	return end.first, end.reached
}

// stretchesOf takes the places of a way and leaves out the ones that are not needed: from each
// point the next is the farthest place that the body sees in a straight line and that the rule of
// the walk goes to its end (with the points between put on the stretch for that); it returns the
// corners. The speed that is left of a tick at the end of a stretch is the speed that the next
// stretch begins with, since the walk goes on along it in the same tick.
func (m *TileMap) stretchesOf(
	from state.Vec, candidates []state.Vec, radius, speed, spacing int32,
) []state.Vec {
	var corners []state.Vec
	at, first, index := from, stepsOf(speed), 0
	for turns := 0; index < len(candidates) && turns < turnsMax; turns++ {
		best, bestFirst, hasBest := index, int32(0), false
		for i := index; i < len(candidates); i++ {
			left, ok := int32(0), false
			if m.Sees(at, candidates[i], radius) {
				stretch := append(waypointsOn(at, candidates[i], spacing), candidates[i])
				left, ok = m.walksTo(at, stretch, radius, speed, first)
			}
			if ok {
				best, bestFirst, hasBest = i, left, true
			} else if i > best+lookahead {
				break
			}
		}
		next := candidates[best]
		stretch := append(waypointsOn(at, next, spacing), next)
		corners = append(corners, next)
		// a stretch that is taken with no sign that it is walked goes on with a whole tick
		if hasBest {
			first = bestFirst
		} else {
			first = m.walkThrough(at, stretch, radius, speed, first).first
		}
		at = next
		index = best + 1
	}
	return corners
}

// expand puts the points of the stretches, one every `spacing` units, between the corners of a way.
func expand(from state.Vec, corners []state.Vec, spacing int32) []state.Vec {
	var points []state.Vec
	at := from
	for _, corner := range corners {
		points = append(points, waypointsOn(at, corner, spacing)...)
		points = append(points, corner)
		at = corner
	}
	return points
}

// waypointsOn are the points that are put between two points of a way, one every `spacing` units
// or farther apart, the stretch cut into equal pieces; the points themselves are not in it.
func waypointsOn(from, to state.Vec, spacing int32) []state.Vec {
	if spacing <= 0 {
		return nil
	}
	dx, dy := float64(to.X-from.X), float64(to.Y-from.Y)
	count := int(math.Floor(lineLength(dx, dy) / float64(spacing)))
	out := make([]state.Vec, 0, count)
	for k := 1; k <= count; k++ {
		share := float64(k) / float64(count+1)
		out = append(out, state.Vec{
			X: roundHalfUp(float64(from.X) + float64(dx*share)),
			Y: roundHalfUp(float64(from.Y) + float64(dy*share)),
		})
	}
	return out
}

// lineLength is the length of the line (dx, dy): the square root of the sum of the squares, which
// is exact to the last bit on every machine, and the products are converted first so that no
// machine fuses them with the sum.
func lineLength(dx, dy float64) float64 {
	a, b := float64(dx*dx), float64(dy*dy)
	return math.Sqrt(a + b)
}

// roundHalfUp is the nearest whole number, halves up.
func roundHalfUp(v float64) int32 { return int32(math.Floor(v + 0.5)) }

// lengthOf is how long a way is, from a position through its points.
func lengthOf(from state.Vec, points []state.Vec) float64 {
	length := 0.0
	at := from
	for _, p := range points {
		length += lineLength(float64(p.X-at.X), float64(p.Y-at.Y))
		at = p
	}
	return length
}

// mergeTurns makes a way turn less. A way round an obstacle goes to one corner of it and then to
// the next, which are two turns; where the lines of the stretch before and the stretch after cross
// a little farther out, one point there makes it one turn, and the way is longer by the corner that
// it cuts off. Two turns are made one when the way that comes of it is walked (`walks`) and is not
// longer than `maxLength` in all. The end of the way stays where it is.
func mergeTurns(
	from state.Vec, corners []state.Vec, maxLength float64, walks func([]state.Vec) bool,
) []state.Vec {
	way := append([]state.Vec(nil), corners...)
	for i := 0; i+2 < len(way); {
		a := from
		if i > 0 {
			a = way[i-1]
		}
		if apex, ok := crossing(a, way[i], way[i+1], way[i+2]); ok {
			merged := append(append(append([]state.Vec(nil), way[:i]...), apex), way[i+2:]...)
			if lengthOf(from, merged) <= maxLength && walks(merged) {
				way = merged
				i = max(0, i-1)
				continue
			}
		}
		i++
	}
	return way
}

// crossing is the point where the line a to b and the line c to d cross, when it is on the far
// side of b along the first and on the near side of c along the second: where the way that goes
// a, b, c, d would go if it turned once.
func crossing(a, b, c, d state.Vec) (state.Vec, bool) {
	rx, ry := float64(b.X-a.X), float64(b.Y-a.Y)
	sx, sy := float64(d.X-c.X), float64(d.Y-c.Y)
	denominator := float64(rx*sy) - float64(ry*sx)
	if math.Abs(denominator) < 1e-6*lineLength(rx, ry)*lineLength(sx, sy) {
		return state.Vec{}, false // parallel
	}
	cax, cay := float64(c.X-a.X), float64(c.Y-a.Y)
	t := (float64(cax*sy) - float64(cay*sx)) / denominator
	u := (float64(cax*ry) - float64(cay*rx)) / denominator
	if t < 1 || u > 0 {
		return state.Vec{}, false
	}
	return state.Vec{
		X: roundHalfUp(float64(a.X) + float64(t*rx)),
		Y: roundHalfUp(float64(a.Y) + float64(t*ry)),
	}, true
}

// nearestFit is the place nearest to a point where the body fits: the point itself when it does,
// else the nearest of the places around it (the edge of the map, a wall, a tree), found by rings of
// growing size. A point with no place for the body within fitReach is left as it is.
func (m *TileMap) nearestFit(point state.Vec, radius int32) state.Vec {
	if m.FreeForBody(point, radius) {
		return point
	}
	best, bestDistance, found := point, math.Inf(1), false
	reach := fitReach
	for ring := int32(1); ring <= reach; ring++ {
		for step := -ring; step <= ring; step++ {
			around := [4][2]int32{{step, -ring}, {step, ring}, {-ring, step}, {ring, step}}
			for _, d := range around {
				candidate := state.Vec{X: point.X + d[0], Y: point.Y + d[1]}
				distance := lineLength(float64(candidate.X-point.X), float64(candidate.Y-point.Y))
				if distance >= bestDistance || !m.FreeForBody(candidate, radius) {
					continue
				}
				best, bestDistance, found = candidate, distance, true
				// a farther ring cannot hold a nearer place once the ring is beyond the distance
				reach = min(reach, int32(math.Ceil(distance)))
			}
		}
	}
	if !found {
		return point
	}
	return best
}
