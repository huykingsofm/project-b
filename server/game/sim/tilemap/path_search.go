package tilemap

import (
	"math"

	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// searchWindow is the places that a search looks at: the ones of a rectangle of the grid of places
// that are a cell apart (the multiples of a cell, from the edge of the map to the other), with, for
// each, whether a body of the radius fits there, worked out the first time it is asked.
type searchWindow struct {
	m             *TileMap
	radius        int32
	minI, minJ    int32 // the place of the first column and of the first row, in the whole grid
	columns, rows int32
	fit           []int8 // 0 is not known, 1 fits, 2 does not
}

// newSearchWindow makes the window that holds the two positions and the cells round them, or the
// whole grid.
func newSearchWindow(
	m *TileMap, from, to state.Vec, radius int32, wholeMap bool) *searchWindow {
	lastI, lastJ := m.cols, m.rows // the places of the edge of the map are in the grid
	minI, minJ, maxI, maxJ := int32(0), int32(0), lastI, lastJ
	if !wholeMap {
		lo, hi := cellOf(state.Vec{X: min(from.X, to.X), Y: min(from.Y, to.Y)}),
			cellOf(state.Vec{X: max(from.X, to.X), Y: max(from.Y, to.Y)})
		minI, minJ = max(0, lo.X-windowMargin), max(0, lo.Y-windowMargin)
		maxI, maxJ = min(lastI, hi.X+windowMargin+1), min(lastJ, hi.Y+windowMargin+1)
	}
	w := &searchWindow{
		m: m, radius: radius, minI: minI, minJ: minJ,
		columns: maxI - minI + 1, rows: maxJ - minJ + 1,
	}
	size := int(w.columns) * int(w.rows)
	w.fit = make([]int8, size)
	return w
}

// fits says whether a body of the radius fits at the place (i, j) of the whole grid.
func (w *searchWindow) fits(i, j int32) bool {
	if i < w.minI || j < w.minJ || i >= w.minI+w.columns || j >= w.minJ+w.rows {
		return false
	}
	k := w.index(i, j)
	if w.fit[k] == 0 {
		w.fit[k] = 2
		if w.m.FreeForBody(state.Vec{X: i * CellSize, Y: j * CellSize}, w.radius) {
			w.fit[k] = 1
		}
	}
	return w.fit[k] == 1
}

// index is the number of the place (i, j) in the window, row by row, so that the order of the
// numbers is the order of the places in the whole grid.
func (w *searchWindow) index(i, j int32) int {
	return int(j-w.minJ)*int(w.columns) + int(i-w.minI)
}

// placeOf is the position of the place with the number in the window.
func (w *searchWindow) placeOf(index int) state.Vec {
	return state.Vec{
		X: (w.minI + int32(index%int(w.columns))) * CellSize,
		Y: (w.minJ + int32(index/int(w.columns))) * CellSize,
	}
}

// near is the numbers of the places round a position where the body fits and that `sees` says yes
// to: the four by four places that the position is in the middle of.
func (w *searchWindow) near(point state.Vec, sees func(place state.Vec) bool) []int {
	var found []int
	at := cellOf(point)
	for j := at.Y - 1; j <= at.Y+2; j++ {
		for i := at.X - 1; i <= at.X+2; i++ {
			if w.fits(i, j) && sees(state.Vec{X: i * CellSize, Y: j * CellSize}) {
				found = append(found, w.index(i, j))
			}
		}
	}
	return found
}

// placesOfWay is A* on the places of the grid: the places that a body fits at, a step to the place
// beside another being made when the two fit (and, across a corner, the two places at the corner as
// well). The way starts from a place near `from` that the body sees in a straight line and ends at
// a place near `to` that sees it. It says no way when the search comes to no such place within the
// window.
func placesOfWay(
	m *TileMap, from, to state.Vec, radius int32, wholeMap bool,
) ([]state.Vec, bool) {
	w := newSearchWindow(m, from, to, radius, wholeMap)
	sources := w.near(from, func(place state.Vec) bool { return m.Sees(from, place, radius) })
	reachable := w.near(to, func(place state.Vec) bool { return m.Sees(place, to, radius) })
	if len(sources) == 0 || len(reachable) == 0 {
		return nil, false
	}
	goals := map[int]bool{}
	for _, g := range reachable {
		goals[g] = true
	}
	// the lengths of a step to the place beside another, and to the one across a corner, in units
	cell := CellSize
	stepCost := float64(cell)
	diagonalCost := math.Sqrt2 * stepCost
	turnCost := float64(turnCells) * stepCost
	places, found := w.search(from, to, sources, goals, turnCost, stepCost, diagonalCost)
	if !found {
		return nil, false
	}
	// a way that turns less may be longer, but not by more than `detourShare` of the shortest: when
	// it is longer than that of a straight line, the shortest way is looked for too, to tell
	straight := lineLength(float64(to.X-from.X), float64(to.Y-from.Y))
	if turnCost > 0 && lengthOf(from, places) > float64(detourShare*straight) {
		shortest, ok := w.search(from, to, sources, goals, 0, stepCost, diagonalCost)
		if ok && lengthOf(from, places) > float64(detourShare*lengthOf(from, shortest)) {
			places = shortest
		}
	}
	return places, true
}

// directions is the number, 0 to 7 round the circle by 45 degrees, of a step (di, dj) of the grid,
// by (dj + 1) * 3 + di + 1; the middle, no step, is not used.
var directions = [9]int8{5, 6, 7, 4, 0, 0, 3, 2, 1}

// turnSteps is how many 45 degrees there are between two directions, 0 to 4.
func turnSteps(a, b int8) int8 {
	apart := a - b
	if apart < 0 {
		apart = -apart
	}
	return min(apart, 8-apart)
}

// search is A* with `turnCost` units added for each 45 degrees that the way turns at a place, so
// that of the ways that are about as long it takes the one that turns least; with 0 it is the
// shortest. The turn is looked at from the step that came to the place with the least cost, which
// makes it a heuristic and not a search of every way of coming to a place, and is enough to
// straighten a way.
func (w *searchWindow) search(
	from, to state.Vec, sources []int, goals map[int]bool, turnCost, stepCost, diagonalCost float64,
) ([]state.Vec, bool) {
	size := len(w.fit)
	cost := make([]float64, size)
	for k := range cost {
		cost[k] = math.Inf(1)
	}
	parent := make([]int32, size)
	came := make([]int8, size)
	closed := make([]bool, size)
	for k := range parent {
		parent[k], came[k] = -1, -1
	}
	estimate := func(index int) float64 {
		at := w.placeOf(index)
		dx, dy := math.Abs(float64(at.X-to.X)), math.Abs(float64(at.Y-to.Y))
		return math.Max(dx, dy) + float64((diagonalCost/stepCost-1)*math.Min(dx, dy))
	}
	var queue placeQueue
	for _, source := range sources {
		at := w.placeOf(source)
		cost[source] = lineLength(float64(at.X-from.X), float64(at.Y-from.Y))
		queue.push(source, cost[source]+estimate(source))
	}
	end := -1
	for queue.len() > 0 {
		current := queue.pop()
		if closed[current] {
			continue
		}
		closed[current] = true
		if goals[current] {
			end = current
			break
		}
		i, j := w.minI+int32(current%int(w.columns)), w.minJ+int32(current/int(w.columns))
		for dj := int32(-1); dj <= 1; dj++ {
			for di := int32(-1); di <= 1; di++ {
				if di == 0 && dj == 0 {
					continue
				}
				a, b := i+di, j+dj
				if !w.fits(a, b) || closed[w.index(a, b)] {
					continue
				}
				if di != 0 && dj != 0 && !(w.fits(i+di, j) && w.fits(i, j+dj)) {
					continue
				}
				direction := directions[(dj+1)*3+di+1]
				var turn int8
				if before := came[current]; before >= 0 {
					turn = turnSteps(before, direction)
				}
				step := stepCost
				if di != 0 && dj != 0 {
					step = diagonalCost
				}
				through := cost[current] + step + float64(float64(turn)*turnCost)
				next := w.index(a, b)
				if through < cost[next] {
					cost[next] = through
					parent[next] = int32(current)
					came[next] = direction
					queue.push(next, through+estimate(next))
				}
			}
		}
	}
	if end < 0 {
		return nil, false
	}
	var found []state.Vec
	for at := end; at >= 0; at = int(parent[at]) {
		found = append(found, w.placeOf(at))
	}
	for l, r := 0, len(found)-1; l < r; l, r = l+1, r-1 {
		found[l], found[r] = found[r], found[l]
	}
	return found, true
}

// placeQueue is the places waiting to be looked at, the one with the least estimate first, and of
// two with the same estimate the one with the least number.
type placeQueue struct{ items []queuedPlace }

type queuedPlace struct {
	index    int
	estimate float64
}

func (q *placeQueue) len() int { return len(q.items) }

func (a queuedPlace) before(b queuedPlace) bool {
	if a.estimate != b.estimate {
		return a.estimate < b.estimate
	}
	return a.index < b.index
}

func (q *placeQueue) push(index int, estimate float64) {
	q.items = append(q.items, queuedPlace{index, estimate})
	child := len(q.items) - 1
	for child > 0 {
		parent := (child - 1) / 2
		if !q.items[child].before(q.items[parent]) {
			break
		}
		q.items[child], q.items[parent] = q.items[parent], q.items[child]
		child = parent
	}
}

func (q *placeQueue) pop() int {
	top := q.items[0]
	last := len(q.items) - 1
	q.items[0] = q.items[last]
	q.items = q.items[:last]
	parent := 0
	for {
		left, right, least := parent*2+1, parent*2+2, parent
		if left < len(q.items) && q.items[left].before(q.items[least]) {
			least = left
		}
		if right < len(q.items) && q.items[right].before(q.items[least]) {
			least = right
		}
		if least == parent {
			break
		}
		q.items[parent], q.items[least] = q.items[least], q.items[parent]
		parent = least
	}
	return top.index
}
