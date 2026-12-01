package zonelayer_test

import (
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
)

// viewerOwner is the sight of the character 1, which is in no group.
var viewerOwner = state.SightOwnerOfCharacter(1)

func TestSightReachesTheCircleAroundTheViewerAndNothingFarther(t *testing.T) {
	at := state.Vec{X: 1000, Y: 1000}
	cases := []struct {
		name   string
		target state.Vec
		want   bool
	}{
		{"on the viewer", state.Vec{X: 1000, Y: 1000}, true},
		{"at the edge", state.Vec{X: 1500, Y: 1000}, true},
		{"a unit outside", state.Vec{X: 1501, Y: 1000}, false},
		{"far", state.Vec{X: 5000, Y: 5000}, false},
		{"in the corner of the square, outside the circle", state.Vec{X: 1400, Y: 1400}, false},
		{"on the diagonal, inside the circle", state.Vec{X: 1350, Y: 1350}, true},
	}
	for _, c := range cases {
		if got := zonelayer.Sees(at, 500, c.target); got != c.want {
			t.Errorf("%s: Sees = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestABodyThatWalksIntoSightIsToldToTheViewerThatSeesItAndOutOfItToo(t *testing.T) {
	st := newState()
	viewer := st.AddCharacterEntity(
		newCharacter(1, "viewer", 10, 1000, 0), state.Vec{X: 1000, Y: 1000},
	)
	other := st.AddCharacterEntity(
		newCharacter(2, "other", 10, 1000, 0), state.Vec{X: 3000, Y: 1000},
	)
	_ = viewer
	st.SetCharacterSight(1, 500)
	st.TakeEvents()

	st.MoveEntityAlong(other, []state.Vec{{X: 1100, Y: 1000}}, 0)
	var entered []event.EntityEnteredSight
	for _, e := range st.TakeEvents() {
		if got, ok := e.(event.EntityEnteredSight); ok {
			entered = append(entered, got)
		}
	}
	if len(entered) != 1 || entered[0].Entity.ID != other ||
		len(entered[0].Owners) != 1 || entered[0].Owners[0] != viewerOwner {
		t.Fatalf("the events of the walk into sight: %+v", entered)
	}

	st.MoveEntityAlong(other, []state.Vec{{X: 3000, Y: 1000}}, 0)
	var left []event.EntityLeftSight
	for _, e := range st.TakeEvents() {
		if got, ok := e.(event.EntityLeftSight); ok {
			left = append(left, got)
		}
	}
	if len(left) != 1 || left[0].EntityID != other || left[0].Owners[0] != viewerOwner {
		t.Fatalf("the events of the walk out of sight: %+v", left)
	}
}

func TestAViewerThatWalksIsToldOfWhatItReachesAndNoLongerReaches(t *testing.T) {
	st := newState()
	viewer := st.AddCharacterEntity(
		newCharacter(1, "viewer", 10, 1000, 0), state.Vec{X: 1000, Y: 1000},
	)
	other := st.AddCharacterEntity(
		newCharacter(2, "other", 10, 1000, 0), state.Vec{X: 3000, Y: 1000},
	)
	st.SetCharacterSight(1, 1000)
	st.TakeEvents()
	sight := int32(1000)

	st.MoveEntityAlong(viewer, []state.Vec{{X: 2500, Y: 1000}}, 0)
	var enteredIDs []state.EntityID
	for _, e := range st.TakeEvents() {
		if got, ok := e.(event.EntityEnteredSight); ok && got.Owners[0] == viewerOwner {
			enteredIDs = append(enteredIDs, got.Entity.ID)
		}
	}
	if len(enteredIDs) != 1 || enteredIDs[0] != other {
		t.Fatalf("the viewer %d units from the other was told of %v", sight, enteredIDs)
	}

	st.SetCharacterSight(1, 100)
	var leftIDs []state.EntityID
	for _, e := range st.TakeEvents() {
		if got, ok := e.(event.EntityLeftSight); ok && got.Owners[0] == viewerOwner {
			leftIDs = append(leftIDs, got.EntityID)
		}
	}
	if len(leftIDs) != 1 || leftIDs[0] != other {
		t.Fatalf("the viewer whose sight shrank was told that it lost %v", leftIDs)
	}
}

func TestSightOfAWholeBoxAndOfSomeOfItAreTheFarthestAndTheNearestCorner(t *testing.T) {
	at := state.Vec{X: 0, Y: 0}
	box := state.Rect{Min: state.Vec{X: 300, Y: 0}, Max: state.Vec{X: 355, Y: 55}}
	// the nearest position is (300, 0), 300 away; the farthest is (355, 55), about 359.2 away
	cases := []struct {
		sight       int32
		some, whole bool
	}{{299, false, false}, {300, true, false}, {359, true, false}, {360, true, true}}
	for _, c := range cases {
		if got := zonelayer.SeesSome(at, c.sight, box); got != c.some {
			t.Errorf("sight %d: SeesSome = %v, want %v", c.sight, got, c.some)
		}
		if got := zonelayer.SeesWhole(at, c.sight, box); got != c.whole {
			t.Errorf("sight %d: SeesWhole = %v, want %v", c.sight, got, c.whole)
		}
	}
}
