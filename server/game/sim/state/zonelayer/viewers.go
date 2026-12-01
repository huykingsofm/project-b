package zonelayer

import (
	"iter"
	"maps"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/spatialgrid"
)

// Viewer is a character that sees: where it is, and how far it sees.
type Viewer struct {
	ID    state.CharacterID
	At    state.Vec
	Sight int32
}

// Viewers is where the characters of a zonelayer are, to find the ones that see a position without
// looking at all of them. Each is filed at the position of its body, so the area asked for is grown
// by the farthest that any of them sees. It is kept with the characters and never written. The
// state of a zonelayer and the delivery of its events each hold one.
type Viewers struct {
	at     spatialgrid.Points[state.CharacterID]
	sights map[state.CharacterID]int32
	// counts is how many characters see each distance, and least and most the nearest and the
	// farthest of them
	counts      map[int32]int32
	least, most int32
}

// NewViewers makes an empty index.
func NewViewers() (Viewers, error) {
	at, err := spatialgrid.NewPoints[state.CharacterID](GridCellUnits)
	if err != nil {
		return Viewers{}, err
	}
	return Viewers{at: at, sights: map[state.CharacterID]int32{}, counts: map[int32]int32{}}, nil
}

// Set puts a character at a position, seeing `sight` units: one that is in the index is moved.
func (v *Viewers) Set(id state.CharacterID, at state.Vec, sight int32) {
	old, known := v.sights[id]
	if known && old != sight {
		v.uncount(old)
	}
	if !known || old != sight {
		v.counts[sight]++
		if len(v.counts) == 1 {
			v.least, v.most = sight, sight
		} else {
			v.least, v.most = min(v.least, sight), max(v.most, sight)
		}
	}
	v.sights[id] = sight
	v.at.Set(id, at.X, at.Y)
}

// Remove takes a character out of the index.
func (v *Viewers) Remove(id state.CharacterID) {
	if old, known := v.sights[id]; known {
		v.uncount(old)
		delete(v.sights, id)
		v.at.Remove(id)
	}
}

// Sight is how far the character sees, when it is in the index.
func (v *Viewers) Sight(id state.CharacterID) (int32, bool) {
	sight, ok := v.sights[id]
	return sight, ok
}

// Near gives the characters that may see something in the area: the ones whose position is within
// the farthest sight of it. The sight of each chooses among them (Sees). The index must not change
// while they are read.
func (v *Viewers) Near(area state.Rect) iter.Seq[Viewer] {
	return func(yield func(Viewer) bool) {
		for _, list := range v.at.Cells(gridBox(area.Grown(v.most))) {
			for _, point := range list {
				if !yield(v.viewer(point)) {
					return
				}
			}
		}
	}
}

// Seeing gives the characters whose sight reaches the position. A cell of the grid that holds
// characters that all see it, whatever their sight, is given as it is, and one that none sees is
// left out, without a look at each character.
func (v *Viewers) Seeing(at state.Vec) iter.Seq[state.CharacterID] {
	return func(yield func(state.CharacterID) bool) {
		area := gridBox(state.Rect{Min: at, Max: at}.Grown(v.most))
		for cell, list := range v.at.Cells(area) {
			rect := rectOf(cell)
			if !SeesSome(at, v.most, rect) {
				continue
			}
			whole := SeesWhole(at, v.least, rect)
			for _, point := range list {
				viewer := v.viewer(point)
				if (whole || Sees(viewer.At, viewer.Sight, at)) && !yield(viewer.ID) {
					return
				}
			}
		}
	}
}

// Crossing gives the characters for whom seeing the position `to` may not be what seeing the
// position `from` was: the ones in the cells that are not wholly in sight of both, nor wholly out
// of sight of both. The sight of each chooses among them (Sees).
func (v *Viewers) Crossing(from, to state.Vec) iter.Seq[Viewer] {
	return func(yield func(Viewer) bool) {
		area := gridBox(state.RectCovering(from, to).Grown(v.most))
		for cell, list := range v.at.Cells(area) {
			rect := rectOf(cell)
			if SeesWhole(from, v.least, rect) && SeesWhole(to, v.least, rect) ||
				!SeesSome(from, v.most, rect) && !SeesSome(to, v.most, rect) {
				continue
			}
			for _, point := range list {
				if !yield(v.viewer(point)) {
					return
				}
			}
		}
	}
}

func (v *Viewers) viewer(point spatialgrid.Point[state.CharacterID]) Viewer {
	return Viewer{
		ID: point.Key, At: state.Vec{X: point.X, Y: point.Y}, Sight: v.sights[point.Key],
	}
}

func rectOf(b spatialgrid.Box) state.Rect {
	return state.Rect{Min: state.Vec{X: b.MinX, Y: b.MinY}, Max: state.Vec{X: b.MaxX, Y: b.MaxY}}
}

// Clone returns an index that shares nothing with this one.
func (v *Viewers) Clone() Viewers {
	return Viewers{
		at: v.at.Clone(), sights: maps.Clone(v.sights), counts: maps.Clone(v.counts),
		least: v.least, most: v.most,
	}
}

// uncount takes a character of that sight out of the count, and finds the nearest and the farthest
// again when it was the last of either.
func (v *Viewers) uncount(sight int32) {
	if v.counts[sight]--; v.counts[sight] > 0 {
		return
	}
	delete(v.counts, sight)
	if sight > v.least && sight < v.most {
		return
	}
	v.least, v.most = 0, 0
	first := true
	for other := range v.counts {
		if first {
			v.least, v.most, first = other, other, false
			continue
		}
		v.least, v.most = min(v.least, other), max(v.most, other)
	}
}
