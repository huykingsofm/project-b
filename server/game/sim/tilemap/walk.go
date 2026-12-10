package tilemap

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// Walk is a body going through a list of points, one tick at a time, the last of which is where it
// ends. A tick takes the body as far as its speed goes along the line from where it began the
// stretch to the next point (PointAlong, so the rounding of each step does not bend the line); at a
// point, what is left of the speed goes on along the next stretch in the same tick, so a body
// covers the same distance in a tick whatever the points are. A step that a corner is in the way of
// slides along it (Go), and the walk goes on from where the body is, with no catching up; a step
// that cannot go at all ends the walk.
//
// A Walk is a value that holds a list of points, which no method changes: Clone copies the list.
type Walk struct {
	points []state.Vec // the points to go through, the last one is where the walk ends
	next   uint32      // the index of the point that the body is going to

	// the stretch to the point: where the body began it, and how far it has gone along it
	began    state.Vec
	traveled int32
	begun    bool
}

// NewWalk is a walk through the points, which it keeps as they are: no step of a walk changes them.
func NewWalk(points []state.Vec) Walk {
	return Walk{points: points}
}

// DecodeWalk reads what Encode wrote, of the data version given.
func DecodeWalk(reader *binary.Reader, version codec.Version) (Walk, error) {
	w := Walk{
		next:     reader.Uint[uint32](),
		began:    state.DecodeVec(reader, version),
		traveled: reader.Int[int32](),
		begun:    reader.Bool(),
	}
	points, err := state.DecodeVecs(reader, version)
	w.points = points
	if err != nil {
		return w, err
	}
	return w, reader.Err()
}

// Points are the points that the walk goes through, as a list that is the caller's.
func (walk Walk) Points() []state.Vec { return append([]state.Vec(nil), walk.points...) }

// Clone returns a walk that shares its points with nothing.
func (walk Walk) Clone() Walk {
	walk.points = append([]state.Vec(nil), walk.points...)
	return walk
}

// Encode writes the fields of the walk.
func (walk Walk) Encode(out *binary.Writer) {
	out.Uvarint(uint64(walk.next))
	walk.began.Encode(out)
	out.Varint(int64(walk.traveled))
	out.Bool(walk.begun)
	state.EncodeVecs(out, walk.points)
}

// Done reports whether no point is left to go to: the body was at the last one, or a step was
// blocked.
func (walk Walk) Done() bool { return int(walk.next) >= len(walk.points) }

// stepWalk is StepWalk.
func stepWalk(
	tileMap *TileMap, walk Walk, at state.Vec, speed, radius int32,
) (Walk, []state.Vec, state.Facing) {
	next, path, facing, _ := stepWalkWithBudget(tileMap, walk, at, min(speed, CellSize-1), radius)
	return next, path, facing
}

// stepWalkWithBudget is StepWalk for a tick that has `budget` units to go, which is the speed of
// the body unless the tick is the one that a walk began in the middle of, and it returns how much
// of the budget was not used: what goes on along the next stretch when the walk ended on its last
// point.
func stepWalkWithBudget(
	tileMap *TileMap, walk Walk, at state.Vec, budget, radius int32,
) (Walk, []state.Vec, state.Facing, int32) {
	var path []state.Vec
	var facing state.Facing
	left := budget
	for left > 0 {
		for !walk.Done() && at == walk.points[walk.next] {
			walk.next++
			walk.begun = false
		}
		if walk.Done() {
			break
		}
		target := walk.points[walk.next]
		if !walk.begun {
			walk.began, walk.traveled, walk.begun = at, 0, true
		}
		length := stretchLength(walk.began, target)
		reach := walk.traveled + left
		step, used := PointAlong(walk.began, target, reach), left
		if length <= int64(reach) {
			step, used = target, int32(max(length-int64(walk.traveled), 0))
		}
		arrived, moved := tileMap.Go(at, step, radius)
		if !moved {
			walk.next = uint32(len(walk.points))
			break
		}
		facing, _ = state.FacingOf(walk.began, target)
		at = arrived
		path = append(path, at)
		if at != target {
			if at == step {
				walk.traveled = reach
			} else {
				// a step that slid went less than the speed: the stretch begins again from where
				// the body is, so that it does not catch up with steps beyond its speed
				walk.begun = false
			}
			break
		}
		walk.next++
		walk.begun = false
		left -= used
	}
	return walk, path, facing, left
}
