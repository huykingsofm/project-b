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
func DecodeWalk(r *binary.Reader, version codec.Version) (Walk, error) {
	w := Walk{
		next:     r.Uint[uint32](),
		began:    state.DecodeVec(r, version),
		traveled: r.Int[int32](),
		begun:    r.Bool(),
	}
	points, err := state.DecodeVecs(r, version)
	w.points = points
	if err != nil {
		return w, err
	}
	return w, r.Err()
}

// Points are the points that the walk goes through, as a list that is the caller's.
func (w Walk) Points() []state.Vec { return append([]state.Vec(nil), w.points...) }

// Clone returns a walk that shares its points with nothing.
func (w Walk) Clone() Walk {
	w.points = append([]state.Vec(nil), w.points...)
	return w
}

// Encode writes the fields of the walk.
func (w Walk) Encode(out *binary.Writer) {
	out.Uvarint(uint64(w.next))
	w.began.Encode(out)
	out.Varint(int64(w.traveled))
	out.Bool(w.begun)
	state.EncodeVecs(out, w.points)
}

// Done reports whether no point is left to go to: the body was at the last one, or a step was
// blocked.
func (w Walk) Done() bool { return int(w.next) >= len(w.points) }

// StepWalk is one tick of a walk, for a body of the radius at a position that goes `speed` units a
// tick (never as far as a cell, which is what the rule of the walls needs). It returns the walk
// after the tick and the positions that the body went through in it, a position for each point
// that it reached and the one it is at the end, with the facing of the stretch it ended on. It
// returns no position when the body went nowhere.
func (m *TileMap) StepWalk(
	w Walk, at state.Vec, speed, radius int32,
) (Walk, []state.Vec, state.Facing) {
	next, path, facing, _ := m.stepWalkWithBudget(w, at, min(speed, CellSize-1), radius)
	return next, path, facing
}

// stepWalkWithBudget is StepWalk for a tick that has `budget` units to go, which is the speed of
// the body unless the tick is the one that a walk began in the middle of, and it returns how much
// of the budget was not used: what goes on along the next stretch when the walk ended on its last
// point.
func (m *TileMap) stepWalkWithBudget(
	w Walk, at state.Vec, budget, radius int32,
) (Walk, []state.Vec, state.Facing, int32) {
	var path []state.Vec
	var facing state.Facing
	left := budget
	for left > 0 {
		for !w.Done() && at == w.points[w.next] {
			w.next++
			w.begun = false
		}
		if w.Done() {
			break
		}
		target := w.points[w.next]
		if !w.begun {
			w.began, w.traveled, w.begun = at, 0, true
		}
		length := stretchLength(w.began, target)
		reach := w.traveled + left
		step, used := PointAlong(w.began, target, reach), left
		if length <= int64(reach) {
			step, used = target, int32(max(length-int64(w.traveled), 0))
		}
		arrived, moved := m.Go(at, step, radius)
		if !moved {
			w.next = uint32(len(w.points))
			break
		}
		facing, _ = state.FacingOf(w.began, target)
		at = arrived
		path = append(path, at)
		if at != target {
			if at == step {
				w.traveled = reach
			} else {
				// a step that slid went less than the speed: the stretch begins again from where
				// the body is, so that it does not catch up with steps beyond its speed
				w.begun = false
			}
			break
		}
		w.next++
		w.begun = false
		left -= used
	}
	return w, path, facing, left
}
