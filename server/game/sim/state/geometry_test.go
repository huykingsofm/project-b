package state_test

import (
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
)

func TestTheFacingOfAMoveIsOneOfSixteenAndWorkedOutWithIntegersOnly(t *testing.T) {
	origin := state.Vec{X: 1000, Y: 1000}
	for _, testCase := range []struct {
		to   state.Vec
		want state.Facing
	}{
		{state.Vec{X: 1100, Y: 1000}, 0}, // east
		{state.Vec{X: 1100, Y: 1041}, 1}, // 22.3 degrees
		{state.Vec{X: 1100, Y: 1100}, 2}, // south east
		{state.Vec{X: 1041, Y: 1100}, 3}, // 67.7 degrees
		{state.Vec{X: 1000, Y: 1100}, 4}, // south
		{state.Vec{X: 959, Y: 1100}, 5},  // 112.3 degrees
		{state.Vec{X: 900, Y: 1100}, 6},  // south west
		{state.Vec{X: 900, Y: 1041}, 7},  // 157.7 degrees
		{state.Vec{X: 900, Y: 1000}, 8},  // west
		{state.Vec{X: 900, Y: 959}, 9},   // 202.3 degrees
		{state.Vec{X: 900, Y: 900}, 10},  // north west
		{state.Vec{X: 959, Y: 900}, 11},  // 247.7 degrees
		{state.Vec{X: 1000, Y: 900}, 12}, // north
		{state.Vec{X: 1041, Y: 900}, 13}, // 292.3 degrees
		{state.Vec{X: 1100, Y: 900}, 14}, // north east
		{state.Vec{X: 1100, Y: 959}, 15}, // 337.7 degrees
		{state.Vec{X: 1100, Y: 1019}, 0}, // 10.8 degrees, short of the cut at 11.25
		{state.Vec{X: 1100, Y: 1021}, 1}, // 11.9 degrees, past it
		{state.Vec{X: 1003, Y: 1000}, 0}, // a step of 3 units
		{state.Vec{X: 1003, Y: 1003}, 2},
	} {
		got, ok := state.FacingOf(origin, testCase.to)
		if !ok || got != testCase.want {
			t.Errorf(
				"FacingOf(%+v, %+v) = %d, %v, want %d", origin, testCase.to, got, ok, testCase.want,
			)
		}
	}
	if _, ok := state.FacingOf(origin, origin); ok {
		t.Fatal("a body that did not move has a facing")
	}
}

func TestTheDistanceFromAPointToARectangleIsZeroInsideAndSquaredOutside(t *testing.T) {
	rect := state.Rect{Min: state.Vec{X: 10, Y: 10}, Max: state.Vec{X: 20, Y: 20}}
	for _, testCase := range []struct {
		from state.Vec
		want int64
	}{
		{state.Vec{X: 15, Y: 15}, 0},
		{state.Vec{X: 20, Y: 20}, 0},
		{state.Vec{X: 25, Y: 15}, 25},
		{state.Vec{X: 5, Y: 15}, 25},
		{state.Vec{X: 23, Y: 24}, 25},
		{state.Vec{X: 7, Y: 6}, 25},
	} {
		if got := rect.DistanceSquaredFrom(testCase.from); got != testCase.want {
			t.Errorf("DistanceSquaredFrom(%+v) = %d, want %d", testCase.from, got, testCase.want)
		}
	}
}
