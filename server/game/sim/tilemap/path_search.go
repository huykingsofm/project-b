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
	tileMap *TileMap, from, to state.Vec, radius int32, wholeMap bool) *searchWindow {
	lastI, lastJ := tileMap.cols, tileMap.rows // the places of the edge of the map are in the grid
	minI, minJ, maxI, maxJ := int32(0), int32(0), lastI, lastJ
	if !wholeMap {
		lo, hi := cellOf(state.Vec{X: min(from.X, to.X), Y: min(from.Y, to.Y)}),
			cellOf(state.Vec{X: max(from.X, to.X), Y: max(from.Y, to.Y)})
		minI, minJ = max(0, lo.X-windowMargin), max(0, lo.Y-windowMargin)
		maxI, maxJ = min(lastI, hi.X+windowMargin+1), min(lastJ, hi.Y+windowMargin+1)
	}
	w := &searchWindow{
		m: tileMap, radius: radius, minI: minI, minJ: minJ,
		columns: maxI - minI + 1, rows: maxJ - minJ + 1,
	}
	size := int(w.columns) * int(w.rows)
	w.fit = make([]int8, size)
	return w
}

// fits says whether a body of the radius fits at the place (i, j) of the whole grid.
func (searchWindow *searchWindow) fits(i, j int32) bool {
	if i < searchWindow.minI || j < searchWindow.minJ ||
		i >= searchWindow.minI+searchWindow.columns || j >= searchWindow.minJ+searchWindow.rows {
		return false
	}
	k := searchWindow.index(i, j)
	if searchWindow.fit[k] == 0 {
		searchWindow.fit[k] = 2
		if searchWindow.m.FreeForBody(state.Vec{X: i * CellSize, Y: j * CellSize},
			searchWindow.radius) {
			searchWindow.fit[k] = 1
		}
	}
	return searchWindow.fit[k] == 1
}

// index is the number of the place (i, j) in the window, row by row, so that the order of the
// numbers is the order of the places in the whole grid.
func (searchWindow *searchWindow) index(i, j int32) int {
	return int(j-searchWindow.minJ)*int(searchWindow.columns) + int(i-searchWindow.minI)
}

// placeOf is the position of the place with the number in the window.
func (searchWindow *searchWindow) placeOf(index int) state.Vec {
	return state.Vec{
		X: (searchWindow.minI + int32(index%int(searchWindow.columns))) * CellSize,
		Y: (searchWindow.minJ + int32(index/int(searchWindow.columns))) * CellSize,
	}
}

// near is the numbers of the places round a position where the body fits and that `sees` says yes
// to: the four by four places that the position is in the middle of.
func (searchWindow *searchWindow) near(point state.Vec, sees func(place state.Vec) bool) []int {
	var found []int
	at := cellOf(point)
	for j := at.Y - 1; j <= at.Y+2; j++ {
		for i := at.X - 1; i <= at.X+2; i++ {
			if searchWindow.fits(i, j) && sees(state.Vec{X: i * CellSize, Y: j * CellSize}) {
				found = append(found, searchWindow.index(i, j))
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
	tileMap *TileMap, from, to state.Vec, radius int32, wholeMap bool,
) ([]state.Vec, bool) {
	w := newSearchWindow(tileMap, from, to, radius, wholeMap)
	sources := w.near(from, func(place state.Vec) bool { return tileMap.Sees(from, place, radius) })
	reachable := w.near(to, func(place state.Vec) bool { return tileMap.Sees(place, to, radius) })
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
func (searchWindow *searchWindow) search(
	from, to state.Vec, sources []int, goals map[int]bool, turnCost, stepCost, diagonalCost float64,
) ([]state.Vec, bool) {
	size := len(searchWindow.fit)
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
		at := searchWindow.placeOf(index)
		dx, dy := math.Abs(float64(at.X-to.X)), math.Abs(float64(at.Y-to.Y))
		return math.Max(dx, dy) + float64((diagonalCost/stepCost-1)*math.Min(dx, dy))
	}
	var queue placeQueue
	for _, source := range sources {
		at := searchWindow.placeOf(source)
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
		i, j := searchWindow.minI+int32(current%int(searchWindow.columns)),
			searchWindow.minJ+int32(current/int(searchWindow.columns))
		for dj := int32(-1); dj <= 1; dj++ {
			for di := int32(-1); di <= 1; di++ {
				if di == 0 && dj == 0 {
					continue
				}
				a, b := i+di, j+dj
				if !searchWindow.fits(a, b) || closed[searchWindow.index(a, b)] {
					continue
				}
				if di != 0 && dj != 0 &&
					!(searchWindow.fits(i+di, j) && searchWindow.fits(i, j+dj)) {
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
				next := searchWindow.index(a, b)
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
		found = append(found, searchWindow.placeOf(at))
	}
	for l, r := 0, len(found)-1; l < r; l, r = l+1, r-1 {
		found[l], found[r] = found[r], found[l]
	}
	return found, true
}

// placeAtRandomDistance is one of the places, taken from a ring of them: the places that are a
// number of cells from `from`, the number being chosen by chance from 1 to maxSteps (or the nearest
// one that has a place, when that has none). A ring is measured from `from` itself, not from the
// grid places near it, so that the places of a ring are on every side of the body and the choice
// favours no way: the walk of a body that is always at a place of the grid does not drift.
func (searchWindow *searchWindow) placeAtRandomDistance(
	reached []int, from state.Vec, maxSteps int, random Random,
) state.Vec {
	ringOf := func(index int) int {
		place := searchWindow.placeOf(index)
		dx, dy := int(place.X)-int(from.X), int(place.Y)-int(from.Y)
		return (max(abs(dx), abs(dy)) + int(CellSize)/2) / int(CellSize)
	}
	wanted := 1 + random.IntN(max(maxSteps, 1))
	var ring []int
	for gap := 0; len(ring) == 0 && gap <= maxSteps+1; gap++ {
		for _, distance := range []int{wanted - gap, wanted + gap} {
			if distance < 1 {
				continue
			}
			for _, index := range reached {
				if ringOf(index) == distance {
					ring = append(ring, index)
				}
			}
			if len(ring) > 0 {
				break
			}
		}
	}
	if len(ring) == 0 {
		ring = reached
	}
	return searchWindow.placeOf(ring[random.IntN(len(ring))])
}

// placeQueue is the places waiting to be looked at, the one with the least estimate first, and of
// two with the same estimate the one with the least number.
type placeQueue struct{ items []queuedPlace }

type queuedPlace struct {
	index    int
	estimate float64
}

func (placeQueue *placeQueue) len() int { return len(placeQueue.items) }

func (a queuedPlace) before(b queuedPlace) bool {
	if a.estimate != b.estimate {
		return a.estimate < b.estimate
	}
	return a.index < b.index
}

func (placeQueue *placeQueue) push(index int, estimate float64) {
	placeQueue.items = append(placeQueue.items, queuedPlace{index, estimate})
	child := len(placeQueue.items) - 1
	for child > 0 {
		parent := (child - 1) / 2
		if !placeQueue.items[child].before(placeQueue.items[parent]) {
			break
		}
		placeQueue.items[child], placeQueue.items[parent] = placeQueue.items[parent],
			placeQueue.items[child]
		child = parent
	}
}

func (placeQueue *placeQueue) pop() int {
	top := placeQueue.items[0]
	last := len(placeQueue.items) - 1
	placeQueue.items[0] = placeQueue.items[last]
	placeQueue.items = placeQueue.items[:last]
	parent := 0
	for {
		left, right, least := parent*2+1, parent*2+2, parent
		if left < len(placeQueue.items) && placeQueue.items[left].before(placeQueue.items[least]) {
			least = left
		}
		if right < len(placeQueue.items) &&
			placeQueue.items[right].before(placeQueue.items[least]) {
			least = right
		}
		if least == parent {
			break
		}
		placeQueue.items[parent], placeQueue.items[least] = placeQueue.items[least],
			placeQueue.items[parent]
		parent = least
	}
	return top.index
}
