package state_test

import (
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
)

func TestAWayIsWalkedToTheLastPointAndBackAgainAndAgain(t *testing.T) {
	way := state.Way{Points: []state.Vec{{X: 0}, {X: 10}, {X: 20}}}
	var nexts []uint32
	for range 7 {
		way = way.Advanced()
		nexts = append(nexts, way.Next)
	}
	want := []uint32{1, 2, 1, 0, 1, 2, 1}
	for i := range want {
		if nexts[i] != want[i] {
			t.Fatalf("the way goes to the points %v, want %v", nexts, want)
		}
	}
}

func TestAWayOfOnePointStandsTheCharacterWhereItIs(t *testing.T) {
	way := state.Way{Points: []state.Vec{{X: 5, Y: 5}}, Facing: 4}
	if way.Walks() || way.Advanced().Next != 0 {
		t.Fatalf("a way of one point walks to %d", way.Advanced().Next)
	}
}

func TestACloneOfAWaySharesNoPoints(t *testing.T) {
	way := state.Way{Points: []state.Vec{{X: 1}, {X: 2}}}
	clone := way.Clone()
	clone.Points[0] = state.Vec{X: 9}
	if way.Points[0] != (state.Vec{X: 1}) {
		t.Fatal("a change to the clone changed the way")
	}
}
