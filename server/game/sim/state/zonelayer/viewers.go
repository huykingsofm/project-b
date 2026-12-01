package zonelayer

import (
	"iter"
	"maps"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/spatialgrid"
)

// Viewer is a character that sees: where it is, how far it sees, and the group whose sight it
// shares, 0 when it sees by itself.
type Viewer struct {
	ID    state.CharacterID
	At    state.Vec
	Sight int32
	Group state.GroupID
}

// Owner is whose sight the viewer sees by: its group, or itself.
func (v Viewer) Owner() state.SightOwner {
	if v.Group != 0 {
		return state.SightOwnerOfGroup(v.Group)
	}
	return state.SightOwnerOfCharacter(v.ID)
}

// viewerValue is what the grid keeps with a character: how far it sees and its group.
type viewerValue struct {
	sight int32
	group state.GroupID
}

// Viewers is where the characters of a zonelayer are, to find the ones that see a position without
// looking at all of them. Each is filed at the position of its body, so the area asked for is grown
// by the farthest that any of them sees. It is kept with the characters and never written. The
// state of a zonelayer and the delivery of its events each hold one.
type Viewers struct {
	// at files each character at the position of its body, with how far it sees
	at spatialgrid.Points[state.CharacterID, viewerValue]
	// counts is how many characters see each distance, and least and most the nearest and the
	// farthest of them
	counts      map[int32]int32
	least, most int32
}

// NewViewers makes an empty index.
func NewViewers() (Viewers, error) {
	at, err := spatialgrid.NewPoints[state.CharacterID, viewerValue](GridCellUnits)
	if err != nil {
		return Viewers{}, err
	}
	return Viewers{at: at, counts: map[int32]int32{}}, nil
}

// Set puts a character at a position, seeing `sight` units, and sharing the sight of the group (0:
// none): one that is in the index is moved.
func (v *Viewers) Set(id state.CharacterID, at state.Vec, sight int32, group state.GroupID) {
	previous, known := v.at.Get(id)
	if known && previous.Value.sight != sight {
		v.uncount(previous.Value.sight)
	}
	if !known || previous.Value.sight != sight {
		v.counts[sight]++
		if len(v.counts) == 1 {
			v.least, v.most = sight, sight
		} else {
			v.least, v.most = min(v.least, sight), max(v.most, sight)
		}
	}
	v.at.Set(id, at.X, at.Y, viewerValue{sight: sight, group: group})
}

// Remove takes a character out of the index.
func (v *Viewers) Remove(id state.CharacterID) {
	if previous, known := v.at.Get(id); known {
		v.uncount(previous.Value.sight)
		v.at.Remove(id)
	}
}

// Get is the character with where it is and how far it sees, when it is in the index.
func (v *Viewers) Get(id state.CharacterID) (Viewer, bool) {
	point, ok := v.at.Get(id)
	if !ok {
		return Viewer{}, false
	}
	return viewerOf(point), true
}

// Seeing gives the characters whose own sight reaches the position. A cell of the grid that holds
// characters that all see it, whatever their sight, is given as it is, and one that none sees is
// left out, without a look at each character.
func (v *Viewers) Seeing(at state.Vec) iter.Seq[Viewer] {
	return func(yield func(Viewer) bool) {
		area := gridBox(state.Rect{Min: at, Max: at}.Grown(v.most))
		for cell, list := range v.at.Cells(area) {
			rect := rectOf(cell)
			if !SeesSome(at, v.most, rect) {
				continue
			}
			whole := SeesWhole(at, v.least, rect)
			for _, point := range list {
				viewer := viewerOf(point)
				if (whole || Sees(viewer.At, viewer.Sight, at)) && !yield(viewer) {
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
			if sameSight(rect, from, v.least, v.most, to, v.least, v.most) {
				continue
			}
			for _, point := range list {
				if !yield(viewerOf(point)) {
					return
				}
			}
		}
	}
}

func viewerOf(point spatialgrid.Point[state.CharacterID, viewerValue]) Viewer {
	return Viewer{
		ID: point.Key, At: state.Vec{X: point.X, Y: point.Y}, Sight: point.Value.sight,
		Group: point.Value.group,
	}
}

func rectOf(b spatialgrid.Box) state.Rect {
	return state.Rect{Min: state.Vec{X: b.MinX, Y: b.MinY}, Max: state.Vec{X: b.MaxX, Y: b.MaxY}}
}

// Clone returns an index that shares nothing with this one.
func (v *Viewers) Clone() Viewers {
	return Viewers{
		at: v.at.Clone(), counts: maps.Clone(v.counts), least: v.least, most: v.most,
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
