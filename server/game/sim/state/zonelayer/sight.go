package zonelayer

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// MaxSightUnits is the farthest that a character sees, in units: wider than a map of 6,400 units
// from any position of it.
const MaxSightUnits int32 = 8192

// SightSquare is the square that holds the circle of the sight of a viewer at a position: what the
// grid is asked for, to find what may be seen, before Sees chooses.
func SightSquare(at state.Vec, sight int32) state.Rect {
	return state.Rect{Min: at, Max: at}.Grown(sight)
}

// Sees reports whether a viewer at a position that sees `sight` units sees something at a position:
// that position is within the sight of the viewer, so the sight is a circle, and only the centre
// of what is seen counts, however large it is.
func Sees(at state.Vec, sight int32, target state.Vec) bool {
	reach := int64(sight)
	dx, dy := int64(target.X)-int64(at.X), int64(target.Y)-int64(at.Y)
	return dx*dx+dy*dy <= reach*reach
}

// SeesWhole reports whether a viewer at a position that sees `sight` units sees every position of
// the box: the farthest corner of the box is within its sight.
func SeesWhole(at state.Vec, sight int32, box state.Rect) bool {
	reach := int64(sight)
	dx := max(int64(at.X)-int64(box.Min.X), int64(box.Max.X)-int64(at.X))
	dy := max(int64(at.Y)-int64(box.Min.Y), int64(box.Max.Y)-int64(at.Y))
	return dx*dx+dy*dy <= reach*reach
}

// SeesSome reports whether a viewer at a position that sees `sight` units sees some position of
// the box: the nearest position of the box is within its sight.
func SeesSome(at state.Vec, sight int32, box state.Rect) bool {
	reach := int64(sight)
	return box.DistanceSquaredFrom(at) <= reach*reach
}
