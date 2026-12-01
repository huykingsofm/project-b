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
	// counts is how many characters see each distance, and most the farthest of them
	counts map[int32]int32
	most   int32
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
		v.most = max(v.most, sight)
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
		grown := area.Grown(v.most)
		box := spatialgrid.Box{
			MinX: grown.Min.X, MinY: grown.Min.Y, MaxX: grown.Max.X, MaxY: grown.Max.Y,
		}
		for point := range v.at.Within(box) {
			viewer := Viewer{
				ID: point.Key, At: state.Vec{X: point.X, Y: point.Y}, Sight: v.sights[point.Key],
			}
			if !yield(viewer) {
				return
			}
		}
	}
}

// Seeing gives the characters whose sight reaches the position.
func (v *Viewers) Seeing(at state.Vec) iter.Seq[state.CharacterID] {
	return func(yield func(state.CharacterID) bool) {
		for viewer := range v.Near(state.Rect{Min: at, Max: at}) {
			if Sees(viewer.At, viewer.Sight, at) && !yield(viewer.ID) {
				return
			}
		}
	}
}

// Clone returns an index that shares nothing with this one.
func (v *Viewers) Clone() Viewers {
	return Viewers{
		at: v.at.Clone(), sights: maps.Clone(v.sights), counts: maps.Clone(v.counts), most: v.most,
	}
}

// uncount takes a character of that sight out of the count, and finds the farthest again when it
// was the last of the farthest.
func (v *Viewers) uncount(sight int32) {
	if v.counts[sight]--; v.counts[sight] > 0 {
		return
	}
	delete(v.counts, sight)
	if sight < v.most {
		return
	}
	v.most = 0
	for other := range v.counts {
		v.most = max(v.most, other)
	}
}
