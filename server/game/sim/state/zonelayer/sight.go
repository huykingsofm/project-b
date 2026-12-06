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

// SeesFootprint reports whether a viewer at a position that sees `sight` units sees an entity of
// the footprint: some position of one of its rectangles is within its sight, so the sight is a
// circle and the entity is seen as soon as a part of it is (state.FootprintOf).
func SeesFootprint(at state.Vec, sight int32, footprint []state.Rect) bool {
	for _, area := range footprint {
		if SeesSome(at, sight, area) {
			return true
		}
	}
	return false
}

// SeesEntity is SeesFootprint of the footprint of the entity (state.FootprintOf), without making
// it for an entity whose footprint is its bounding box: what a move of a viewer asks of every
// entity that it may see.
func SeesEntity(at state.Vec, sight int32, entity state.Entity) bool {
	if footprinted, ok := entity.(state.Footprinted); ok {
		return SeesFootprint(at, sight, footprinted.Footprint())
	}
	return SeesSome(at, sight, entity.BoundingBox())
}

// SeesWhole reports whether a viewer at a position that sees `sight` units sees every position of
// the box: the farthest corner of the box is within its sight.
func SeesWhole(at state.Vec, sight int32, box state.Rect) bool {
	reach := int64(sight)
	deltaX := max(int64(at.X)-int64(box.Min.X), int64(box.Max.X)-int64(at.X))
	deltaY := max(int64(at.Y)-int64(box.Min.Y), int64(box.Max.Y)-int64(at.Y))
	return deltaX*deltaX+deltaY*deltaY <= reach*reach
}

// SeesSome reports whether a viewer at a position that sees `sight` units sees some position of
// the box: the nearest position of the box is within its sight.
func SeesSome(at state.Vec, sight int32, box state.Rect) bool {
	reach := int64(sight)
	return box.DistanceSquaredFrom(at) <= reach*reach
}

// AreasCovering is the smallest rectangle that holds all the areas, grown by `by` units, and false
// when there is no area.
func AreasCovering(areas []state.Rect, by int32) (state.Rect, bool) {
	if len(areas) == 0 {
		return state.Rect{}, false
	}
	covering := areas[0]
	for _, area := range areas[1:] {
		covering.Min.X = min(covering.Min.X, area.Min.X)
		covering.Min.Y = min(covering.Min.Y, area.Min.Y)
		covering.Max.X = max(covering.Max.X, area.Max.X)
		covering.Max.Y = max(covering.Max.Y, area.Max.Y)
	}
	return covering.Grown(by), true
}

// everyPositionSeesSome reports whether a viewer anywhere in the box that sees `sight` units sees a
// part of one of the areas: one area is that near to every position of the box.
func everyPositionSeesSome(box state.Rect, sight int32, areas []state.Rect) bool {
	reach := int64(sight) * int64(sight)
	for _, area := range areas {
		gapX := max(int64(area.Min.X)-int64(box.Min.X), int64(box.Max.X)-int64(area.Max.X), 0)
		gapY := max(int64(area.Min.Y)-int64(box.Min.Y), int64(box.Max.Y)-int64(area.Max.Y), 0)
		if gapX*gapX+gapY*gapY <= reach {
			return true
		}
	}
	return false
}

// noPositionSeesAny reports whether no viewer in the box that sees `sight` units sees a part of
// any of the areas.
func noPositionSeesAny(box state.Rect, sight int32, areas []state.Rect) bool {
	reach := int64(sight) * int64(sight)
	for _, area := range areas {
		gapX := max(int64(area.Min.X)-int64(box.Max.X), int64(box.Min.X)-int64(area.Max.X), 0)
		gapY := max(int64(area.Min.Y)-int64(box.Max.Y), int64(box.Min.Y)-int64(area.Max.Y), 0)
		if gapX*gapX+gapY*gapY <= reach {
			return false
		}
	}
	return true
}

// sameSight reports whether the positions of the box are all on one side of the circle at `before`
// that sees at least `fromLeast` units (and at most `fromMost`) and all on one side of the circle
// at `after` (`toLeast` and `toMost`): all inside both, or all outside both. Whoever stands in the
// box then has nothing to be told of what it sees when the viewer goes from one circle to the
// other.
func sameSight(
	box state.Rect, before state.Vec, fromLeast, fromMost int32,
	after state.Vec, toLeast, toMost int32,
) bool {
	return SeesWhole(before, fromLeast, box) && SeesWhole(after, toLeast, box) ||
		!SeesSome(before, fromMost, box) && !SeesSome(after, toMost, box)
}
