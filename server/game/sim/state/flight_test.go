package state_test

import (
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
)

func TestAPointAlongALineIsRoundedToTheNearestUnitWithAHalfUp(t *testing.T) {
	origin := state.Vec{X: 100, Y: 100}
	for _, test := range []struct {
		toward   state.Vec
		distance int32
		want     state.Vec
	}{
		{state.Vec{X: 200, Y: 100}, 42, state.Vec{X: 142, Y: 100}},
		{state.Vec{X: 100, Y: 0}, 10, state.Vec{X: 100, Y: 90}},
		// 3, 4, 5: 7 units are 4.2 and 5.6
		{state.Vec{X: 103, Y: 104}, 7, state.Vec{X: 104, Y: 106}},
		// 1, 1: 1 unit is 0.707 on each axis, rounded to 1; -0.707 to -1
		{state.Vec{X: 101, Y: 99}, 1, state.Vec{X: 101, Y: 99}},
		// a distance past the point goes on along the line
		{state.Vec{X: 110, Y: 100}, 50, state.Vec{X: 150, Y: 100}},
		// the point itself: no direction, so the origin
		{origin, 30, origin},
	} {
		if got := state.PointAlong(origin, test.toward, test.distance); got != test.want {
			t.Fatalf("%d toward %v is %v, want %v", test.distance, test.toward, got, test.want)
		}
	}
}
