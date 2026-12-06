package zonelayer

import (
	"iter"
	"maps"
	"slices"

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
func (viewer Viewer) Owner() state.SightOwner {
	if viewer.Group != 0 {
		return state.SightOwnerOfGroup(viewer.Group)
	}
	return state.SightOwnerOfCharacter(viewer.ID)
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
func (viewers *Viewers) Set(id state.CharacterID, at state.Vec, sight int32, group state.GroupID) {
	previous, known := viewers.at.Get(id)
	if known && previous.Value.sight != sight {
		viewers.uncount(previous.Value.sight)
	}
	if !known || previous.Value.sight != sight {
		viewers.counts[sight]++
		if len(viewers.counts) == 1 {
			viewers.least, viewers.most = sight, sight
		} else {
			viewers.least, viewers.most = min(viewers.least, sight), max(viewers.most, sight)
		}
	}
	viewers.at.Set(id, at.X, at.Y, viewerValue{sight: sight, group: group})
}

// Remove takes a character out of the index.
func (viewers *Viewers) Remove(id state.CharacterID) {
	if previous, known := viewers.at.Get(id); known {
		viewers.uncount(previous.Value.sight)
		viewers.at.Remove(id)
	}
}

// Get is the character with where it is and how far it sees, when it is in the index.
func (viewers *Viewers) Get(id state.CharacterID) (Viewer, bool) {
	point, ok := viewers.at.Get(id)
	if !ok {
		return Viewer{}, false
	}
	return viewerOf(point), true
}

// Seeing gives the characters whose own sight reaches a part of one of the areas (an entity of
// that footprint), each once. A cell of the grid that holds characters that all see an area,
// whatever their sight, is given as it is, and one that none sees is left out, without a look at
// each character.
func (viewers *Viewers) Seeing(areas ...state.Rect) iter.Seq[Viewer] {
	return func(yield func(Viewer) bool) {
		covering, found := AreasCovering(areas, viewers.most)
		if !found {
			return
		}
		for cell, list := range viewers.at.Cells(gridBox(covering)) {
			rect := rectOf(cell)
			if noPositionSeesAny(rect, viewers.most, areas) {
				continue
			}
			whole := everyPositionSeesSome(rect, viewers.least, areas)
			for _, point := range list {
				viewer := viewerOf(point)
				if (whole || SeesFootprint(viewer.At, viewer.Sight, areas)) && !yield(viewer) {
					return
				}
			}
		}
	}
}

// Crossing gives the characters for whom seeing an entity of the footprint `to` may not be what
// seeing it of the footprint `from` was: the ones in the cells that do not see a part of both
// wholly, and do not see both not at all. The sight of each chooses among them (SeesFootprint).
func (viewers *Viewers) Crossing(from, to []state.Rect) iter.Seq[Viewer] {
	return func(yield func(Viewer) bool) {
		covering, found := AreasCovering(append(slices.Clone(from), to...), viewers.most)
		if !found {
			return
		}
		for cell, list := range viewers.at.Cells(gridBox(covering)) {
			rect := rectOf(cell)
			if everyPositionSeesSome(rect, viewers.least, from) &&
				everyPositionSeesSome(rect, viewers.least, to) ||
				noPositionSeesAny(rect, viewers.most, from) &&
					noPositionSeesAny(rect, viewers.most, to) {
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
func (viewers *Viewers) Clone() Viewers {
	return Viewers{
		at: viewers.at.Clone(), counts: maps.Clone(
			viewers.counts,
		), least: viewers.least, most: viewers.most,
	}
}

// uncount takes a character of that sight out of the count, and finds the nearest and the farthest
// again when it was the last of either.
func (viewers *Viewers) uncount(sight int32) {
	if viewers.counts[sight]--; viewers.counts[sight] > 0 {
		return
	}
	delete(viewers.counts, sight)
	if sight > viewers.least && sight < viewers.most {
		return
	}
	viewers.least, viewers.most = 0, 0
	first := true
	for other := range viewers.counts {
		if first {
			viewers.least, viewers.most, first = other, other, false
			continue
		}
		viewers.least, viewers.most = min(viewers.least, other), max(viewers.most, other)
	}
}
