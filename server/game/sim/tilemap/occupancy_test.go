package tilemap_test

import (
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap/tilemaptest"
)

// cellsOf is the iterator of some cells.
func cellsOf(cells ...tilemap.Cell) func(func(tilemap.Cell) bool) {
	return func(yield func(tilemap.Cell) bool) {
		for _, c := range cells {
			if !yield(c) {
				return
			}
		}
	}
}

func TestOccupiedCellsAreWallsForABodyThatWalksWithThemAndNoWallsForOneThatDoesNot(t *testing.T) {
	m := tilemaptest.New(t, 40, 20, state.Vec{X: 96, Y: 160}, nil)
	o := tilemap.NewOccupancy(40, 20)
	o.Add(cellsOf(tilemap.Cell{X: 12, Y: 10}), 1)
	at := state.Vec{X: 12*16 + 8, Y: 10*16 + 8}
	if !m.FreeForBody(at, 4) {
		t.Fatal("the map holds no wall there")
	}
	with := m.WithOccupancy(o)
	if with.FreeForBody(at, 4) || with.Free(at) {
		t.Fatal("a cell that a thing stands on can be stood on")
	}
	if !with.Free(state.Vec{X: 11*16 + 8, Y: 10*16 + 8}) {
		t.Fatal("the cell beside it cannot be stood on")
	}
	if !m.Free(at) {
		t.Fatal("the occupancy changed the map that it was put on")
	}
	if _, moved := with.Go(
		state.Vec{X: 12*16 - 1, Y: at.Y}, state.Vec{X: 12 * 16, Y: at.Y}, 0,
	); moved {
		t.Fatal("a point went into a cell that a thing stands on")
	}
}

func TestACellIsBlockedForAsLongAsOneThingStandsOnIt(t *testing.T) {
	o := tilemap.NewOccupancy(8, 8)
	c := tilemap.Cell{X: 2, Y: 3}
	o.Add(cellsOf(c), 1)
	o.Add(cellsOf(c), 1)
	o.Add(cellsOf(c), -1)
	if !o.Blocked(c) {
		t.Fatal("a cell with one thing left is free")
	}
	o.Add(cellsOf(c), -1)
	if o.Blocked(c) {
		t.Fatal("a cell with nothing on it is blocked")
	}
	o.Add(cellsOf(tilemap.Cell{X: -1, Y: 0}, tilemap.Cell{X: 8, Y: 0}), 1) // outside: left out
	if o.Blocked(tilemap.Cell{X: -1, Y: 0}) || o.Blocked(tilemap.Cell{X: 8, Y: 0}) {
		t.Fatal("a cell outside the map is blocked")
	}
}

func TestACloneOfAnOccupancySharesNothingWithIt(t *testing.T) {
	o := tilemap.NewOccupancy(8, 8)
	c := tilemap.Cell{X: 1, Y: 1}
	o.Add(cellsOf(c), 1)
	clone := o.Clone()
	clone.Add(cellsOf(c), -1)
	if !o.Blocked(c) || clone.Blocked(c) {
		t.Fatal("the clone and the occupancy are not apart")
	}
	var none *tilemap.Occupancy
	if none.Blocked(c) || none.Clone() != nil {
		t.Fatal("no occupancy blocks or clones to something")
	}
}
