package tilemap_test

import (
	"errors"
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap/tilemaptest"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// block is the width of a block of 4 cells in units, which the tests use to name a place.
const block = 4 * tilemap.CellSize

func TestFreeCellsAreInsideTheMapAndNotWalls(t *testing.T) {
	m := tilemaptest.New(t, 16, 12, state.Vec{X: 96, Y: 96}, tilemaptest.Block(8, 4, 4, 4))
	for _, c := range []struct {
		at   state.Vec
		want bool
	}{
		{state.Vec{X: 100, Y: 100}, true},
		{state.Vec{X: 3*block + block/2, Y: 2*block + block/2}, true},
		{state.Vec{X: 2*block + block/2, Y: block + block/2}, false}, // a wall
		{state.Vec{X: 2*block - 1, Y: block + block/2}, true},        // the last unit free
		{state.Vec{X: 2 * block, Y: block + block/2}, false},         // the first unit of the wall
		{state.Vec{X: -1, Y: 100}, false},                            // just outside, to the left
		{state.Vec{X: 4*block + 10, Y: 100}, false},
		{state.Vec{X: 100, Y: 3*block + 10}, false},
	} {
		if got := m.Free(c.at); got != c.want {
			t.Errorf("Free(%+v) = %v, want %v", c.at, got, c.want)
		}
	}
}

func TestAnAreaOfCellsIsInUnitsBothEndsIncluded(t *testing.T) {
	if tilemap.CellSize != 16 {
		t.Fatal("the size of a cell changed: the client holds it too")
	}
	got := tilemap.AreaOf(tilemap.Cell{X: 12, Y: 0}, tilemap.Cell{X: 15, Y: 11})
	want := state.Rect{
		Min: state.Vec{X: 3 * block, Y: 0}, Max: state.Vec{X: 4*block - 1, Y: 3*block - 1},
	}
	if got != want {
		t.Fatalf("AreaOf = %+v, want %+v", got, want)
	}
}

// area is the area of the cells from (x0, y0) to (x1, y1), both included.
func area(x0, y0, x1, y1 int32) state.Rect {
	return tilemap.AreaOf(tilemap.Cell{X: x0, Y: y0}, tilemap.Cell{X: x1, Y: y1})
}

func TestAMapHoldsAnAreaThatIsNotEmptyAndInsideIt(t *testing.T) {
	m := tilemaptest.New(t, 16, 12, state.Vec{X: 32, Y: 32}, nil)
	for name, c := range map[string]struct {
		area state.Rect
		want bool
	}{
		"the whole map": {area(0, 0, 15, 11), true},
		"one unit": {
			state.Rect{Min: state.Vec{X: 5, Y: 5}, Max: state.Vec{X: 5, Y: 5}}, true,
		},
		"past the east":  {area(12, 0, 19, 3), false},
		"past the south": {area(0, 8, 7, 15), false},
		"before the map": {state.Rect{Min: state.Vec{X: -1}, Max: state.Vec{X: 9, Y: 9}}, false},
		"reversed": {
			state.Rect{Min: state.Vec{X: 9, Y: 9}, Max: state.Vec{X: 5, Y: 5}}, false,
		},
	} {
		if got := m.Holds(c.area); got != c.want {
			t.Errorf("%s: Holds = %v, want %v", name, got, c.want)
		}
	}
}

func TestTheSpawnIsWhereTheMapSaysAndNeverAWall(t *testing.T) {
	m := tilemaptest.New(t, 16, 12, state.Vec{X: 96, Y: 160}, nil)
	if m.SpawnPosition() != (state.Vec{X: 96, Y: 160}) {
		t.Fatalf("Spawn = %+v, want (96, 160)", m.SpawnPosition())
	}
}

func TestPositionsAtNegativeValuesAreOutsideTheMap(t *testing.T) {
	m := tilemaptest.New(t, 16, 12, state.Vec{X: 32, Y: 32}, nil)
	for _, v := range []state.Vec{
		{X: -1, Y: 0}, {X: 0, Y: -1}, {X: -1000, Y: -1000}, {X: -1001, Y: 500},
	} {
		if m.Free(v) {
			t.Errorf("Free(%+v) = true, want false", v)
		}
	}
}

func TestAMapThatIsNotWellFormedIsRefused(t *testing.T) {
	for name, make := range map[string]func() (*tilemap.TileMap, error){
		"no size": func() (*tilemap.TileMap, error) {
			return tilemap.New(0, 12, state.Vec{X: 32, Y: 32}, nil)
		},
		"wall outside": func() (*tilemap.TileMap, error) {
			return tilemap.New(16, 12, state.Vec{X: 32, Y: 32}, tilemaptest.Block(16, 0, 4, 4))
		},
		"spawn outside": func() (*tilemap.TileMap, error) {
			return tilemap.New(16, 12, state.Vec{X: 608, Y: 608}, nil)
		},
		"spawn in a wall": func() (*tilemap.TileMap, error) {
			return tilemap.New(16, 12, state.Vec{X: 96, Y: 96}, tilemaptest.Block(4, 4, 4, 4))
		},
		"too many cells": func() (*tilemap.TileMap, error) {
			return tilemap.New(16385, 16384, state.Vec{X: 32, Y: 32}, nil)
		},
		"side too long": func() (*tilemap.TileMap, error) {
			return tilemap.New(1<<22+1, 1, state.Vec{X: 32, Y: 32}, nil)
		},
		"sides overflow": func() (*tilemap.TileMap, error) {
			return tilemap.New(1<<31-1, 1<<31-1, state.Vec{X: 32, Y: 32}, nil)
		},
	} {
		m, err := make()
		if m != nil || !errors.Is(err, tilemap.ErrInvalid) {
			t.Errorf("%s: got map %v and error %v, want no map and ErrInvalid", name, m, err)
		}
	}
}

func TestTheLargestMapsAreAccepted(t *testing.T) {
	for _, size := range [][2]int32{{16384, 16384}, {1 << 22, 16}} {
		if m, err := tilemap.New(size[0], size[1], state.Vec{X: 32, Y: 32}, nil); m == nil ||
			err != nil {
			t.Errorf("%d by %d: got %v, %v", size[0], size[1], m, err)
		}
	}
}

func TestABodyDoesNotFitWhereItsEdgeTouchesAWallOrTheEdgeOfTheMap(t *testing.T) {
	m := tilemaptest.New(t, 16, 12, state.Vec{X: 96, Y: 96}, tilemaptest.Block(8, 4, 4, 4))
	for name, c := range map[string]struct {
		at     state.Vec
		radius int32
		want   bool
	}{
		"point in the middle":      {state.Vec{X: block + block/2, Y: block + block/2}, 0, true},
		"body that fits the block": {state.Vec{X: block + block/2, Y: block + block/2}, 31, true},
		"body touching the wall":   {state.Vec{X: block + block/2, Y: block + block/2}, 32, false},
		"body over the map's edge": {state.Vec{X: 10, Y: block + block/2}, 20, false},
		"body at the map's corner": {state.Vec{X: 20, Y: 20}, 20, true},
	} {
		if got := m.FreeForBody(c.at, c.radius); got != c.want {
			t.Errorf("%s: FreeForBody = %v, want %v", name, got, c.want)
		}
	}
}

// BenchmarkReachLargeMap moves from many places of a map of 4096 by 4096 tiles, so that the tiles
// looked at are not the same ones in the cache each time.
// reachByEveryUnit is the answer by the plain way: one unit at a time, as long as the body fits.
func TestAMapComesBackAsItWasWrittenAndACloneSharesNothingWithIt(t *testing.T) {
	walls := tilemaptest.Join(tilemaptest.Block(8, 0, 4, 4), tilemaptest.Block(0, 8, 4, 4))
	m := tilemaptest.New(t, 16, 12, state.Vec{X: 96, Y: 96}, walls)
	var w binary.Writer
	m.Encode(&w)
	r := binary.NewReader(w.B)
	got, err := tilemap.Decode(r, 1)
	if err != nil || r.Left() != 0 || !reflect.DeepEqual(got, m) {
		t.Fatalf("came back as %+v, error %v, %d bytes left", got, err, r.Left())
	}
	for n := range w.B { // every proper prefix
		if _, err := tilemap.Decode(binary.NewReader(w.B[:n]), 1); err == nil {
			t.Fatalf("%d of %d bytes were read", n, len(w.B))
		}
	}
	clone := m.Clone()
	if !reflect.DeepEqual(clone, m) || clone == m {
		t.Fatal("the clone is not a copy that says the same")
	}
	for _, v := range []state.Vec{{X: 2*block + 5, Y: 5}, {X: 5, Y: 2*block + 5}} {
		if clone.Free(v) || m.Free(v) {
			t.Fatalf("the wall at %+v is free", v)
		}
	}
}

func TestAPointAlongALineIsTheNearestWholePositionAndEndsOnThePoint(t *testing.T) {
	from := state.Vec{X: 100, Y: 100}
	got := tilemap.PointAlong(from, state.Vec{X: 200, Y: 100}, 3)
	if got != (state.Vec{X: 103, Y: 100}) {
		t.Fatalf("PointAlong = %+v, want 3 units east", got)
	}
	got = tilemap.PointAlong(from, state.Vec{X: 102, Y: 101}, 3)
	if got != (state.Vec{X: 102, Y: 101}) {
		t.Fatalf("PointAlong = %+v, want the point itself", got)
	}
	// the line goes 3 east for 2 south: 3 units along it is (2.5, 1.7), whole units (3, 2)
	got = tilemap.PointAlong(from, state.Vec{X: 400, Y: 300}, 3)
	if got != (state.Vec{X: 103, Y: 102}) {
		t.Fatalf("PointAlong = %+v, want (103, 102)", got)
	}
}

func TestMeasuredFromTheStartOfALineTheStepsStayOnItWhatEverItsAngle(t *testing.T) {
	from := state.Vec{X: 100, Y: 100}
	for _, to := range []state.Vec{
		{X: 600, Y: 192}, {X: 513, Y: 245}, {X: 140, Y: 620}, {X: 700, Y: 130}, {X: 90, Y: 700},
	} {
		dx, dy := float64(to.X-from.X), float64(to.Y-from.Y)
		length := math.Hypot(dx, dy)
		for traveled := int32(3); float64(traveled) < length; traveled += 3 {
			at := tilemap.PointAlong(from, to, traveled)
			// the distance of the position from the line is at most half a unit on each axis
			off := math.Abs(dy*float64(at.X-from.X)-dx*float64(at.Y-from.Y)) / length
			if off > 0.75 {
				t.Fatalf("towards %+v at %d units the position %+v is %.2f units off the line",
					to, traveled, at, off)
			}
		}
	}
}

func TestABodyCanGoOnlyWhereItsEdgeTouchesNoWall(t *testing.T) {
	m := tilemaptest.New(t, 40, 20, state.Vec{X: 96, Y: 160}, tilemaptest.Block(16, 8, 4, 4))
	// the wall starts at x = 256; the edge of a body of radius 12 is on the last free unit, 255,
	// when its middle is at 243
	y := int32(2*block + block/2)
	if !m.CanGo(state.Vec{X: 240, Y: y}, state.Vec{X: 243, Y: y}, 12) {
		t.Fatal("a body could not go to where its edge is on the last free unit")
	}
	if m.CanGo(state.Vec{X: 243, Y: y}, state.Vec{X: 244, Y: y}, 12) {
		t.Fatal("a body whose edge is by a wall went into it")
	}
	if !m.CanGo(state.Vec{X: 243, Y: y}, state.Vec{X: 246, Y: y}, 0) {
		t.Fatal("a point stopped 12 units before the wall")
	}
}

func TestABodyCannotSlipBetweenTwoWallsThatTouchAtACorner(t *testing.T) {
	m := tilemaptest.New(t, 40, 20, state.Vec{X: 32, Y: 32},
		tilemaptest.Join(tilemaptest.Block(16, 8, 4, 4), tilemaptest.Block(12, 12, 4, 4)))
	at := state.Vec{X: 4*block - 2, Y: 3*block - 2}
	if m.CanGo(at, state.Vec{X: at.X + 2, Y: at.Y + 2}, 0) {
		t.Fatal("a point went through the corner of two walls")
	}
}

func TestABodyThatDoesNotFitWhereItIsCannotGoAndANegativeRadiusFitsNowhere(t *testing.T) {
	m := tilemaptest.New(t, 40, 20, state.Vec{X: 96, Y: 160}, tilemaptest.Block(16, 8, 4, 4))
	inside := state.Vec{X: 4*block + 10, Y: 2*block + 10}
	if m.CanGo(inside, state.Vec{X: inside.X + 1, Y: inside.Y}, 0) {
		t.Fatal("a point in a wall went on")
	}
	if m.FreeForBody(state.Vec{X: 100, Y: 100}, -1) {
		t.Fatal("a body of a negative radius fits")
	}
	if m.FreeForBody(state.Vec{X: math.MaxInt32, Y: 100}, math.MaxInt32) {
		t.Fatal("a huge body fits")
	}
}

func BenchmarkCanGo(b *testing.B) {
	m := tilemaptest.New(b, 400, 400, state.Vec{X: 96, Y: 96}, nil)
	at, to := state.Vec{X: 3200, Y: 3200}, state.Vec{X: 3203, Y: 3200}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.CanGo(at, to, 12)
	}
}

func TestAWallCanBeASingleCell(t *testing.T) {
	// one cell of 16 units is a wall
	wall := []tilemap.Cell{{X: 5, Y: 5}}
	m := tilemaptest.New(t, 16, 12, state.Vec{X: 32, Y: 32}, wall)
	if m.WidthCells() != 16 || m.HeightCells() != 12 {
		t.Fatalf("the map is %d by %d cells, want 16 by 12", m.WidthCells(), m.HeightCells())
	}
	if m.Free(state.Vec{X: 5*16 + 8, Y: 5*16 + 8}) {
		t.Fatal("the cell that is a wall can be stood on")
	}
	left, right := state.Vec{X: 4*16 + 8, Y: 5*16 + 8}, state.Vec{X: 6*16 + 8, Y: 5*16 + 8}
	if !m.Free(left) || !m.Free(right) {
		t.Fatal("a cell beside the wall cell cannot be stood on")
	}
	// a point goes up to the cell
	at := state.Vec{X: 5*16 - 3, Y: 5*16 + 8}
	if m.CanGo(at, state.Vec{X: at.X + 3, Y: at.Y}, 0) {
		t.Fatal("a point went into the wall cell")
	}
}

func TestAMapThatIsNotWellFormedIsRefusedWhateverTheCellsSay(t *testing.T) {
	_, err := tilemap.New(16, 12, state.Vec{X: 32, Y: 32}, []tilemap.Cell{{X: 16, Y: 0}})
	if !errors.Is(err, tilemap.ErrInvalid) {
		t.Fatalf("a wall cell outside the map: %v", err)
	}
	_, err = tilemap.New(16, 12, state.Vec{X: 96, Y: 96}, []tilemap.Cell{{X: 6, Y: 6}})
	if !errors.Is(err, tilemap.ErrInvalid) {
		t.Fatalf("a spawn on a wall cell: %v", err)
	}
}

func TestABodyThatGrazesACornerSlidesAlongItAndOneThatCannotGoStays(t *testing.T) {
	m := tilemaptest.New(t, 40, 20, state.Vec{X: 96, Y: 160}, tilemaptest.Block(16, 8, 4, 4))
	// below the wall (it spans x 256 to 319, y 128 to 191): the body of radius 12 has its top edge
	// on the wall at y = 204, and goes east and up
	at := state.Vec{X: 250, Y: 204}
	got, moved := m.Go(at, state.Vec{X: 253, Y: 203}, 12)
	if !moved || got != (state.Vec{X: 253, Y: 204}) {
		t.Fatalf("Go = %+v, %v, want to slide east to (253, 204)", got, moved)
	}
	if got, moved = m.Go(at, state.Vec{X: 250, Y: 203}, 12); moved {
		t.Fatalf("a body that cannot slide went to %+v", got)
	}
	free := state.Vec{X: 100, Y: 100}
	step := state.Vec{X: 103, Y: 102}
	if got, moved = m.Go(free, step, 12); !moved || got != step {
		t.Fatalf("a free step went to %+v, %v", got, moved)
	}
}

func TestAStepOfABodyThatWasHeldUpIsNeverLongerThanACell(t *testing.T) {
	m := tilemaptest.New(t, 40, 20, state.Vec{X: 96, Y: 160}, nil)
	got, _ := m.Go(state.Vec{X: 100, Y: 100}, state.Vec{X: 400, Y: 100}, 12)
	if got != (state.Vec{X: 100 + tilemap.CellSize - 1, Y: 100}) {
		t.Fatalf("Go = %+v, want a step of a cell less one unit", got)
	}
}

// ground is a map of 16 by 12 cells with a road on the cells (2, 1) and (3, 1) and a second kind of
// ground on (3, 1) and (5, 5), which is what a kind that adds to the roads looks like.
func ground(t *testing.T) *tilemap.TileMap {
	t.Helper()
	const other = state.TerrainKind(2)
	m, err := tilemap.New(16, 12, state.Vec{X: 96, Y: 96}, tilemaptest.Block(8, 4, 2, 2),
		tilemap.Terrain{Kind: other, Cells: []tilemap.Cell{{X: 3, Y: 1}, {X: 5, Y: 5}}},
		tilemap.Terrain{Kind: state.TerrainRoad, Cells: []tilemap.Cell{{X: 2, Y: 1}, {X: 3, Y: 1}}},
	)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestTheKindsOfGroundOfACellAddUpAndAreFoundByThePositionInUnits(t *testing.T) {
	m := ground(t)
	cell := func(x, y int32) state.Vec {
		return state.Vec{X: x*tilemap.CellSize + 3, Y: y*tilemap.CellSize + 3}
	}
	for _, c := range []struct {
		at         state.Vec
		road, also bool
	}{
		{cell(2, 1), true, false},
		{cell(3, 1), true, true},
		{cell(5, 5), false, true},
		{cell(4, 1), false, false},
		// the last unit of (2, 1), the first beyond it, and outside the map
		{state.Vec{X: 3*tilemap.CellSize - 1, Y: tilemap.CellSize}, true, false},
		{state.Vec{X: 4 * tilemap.CellSize, Y: tilemap.CellSize}, false, false},
		{state.Vec{X: -1, Y: tilemap.CellSize}, false, false},
		{state.Vec{X: 16 * tilemap.CellSize, Y: tilemap.CellSize}, false, false},
	} {
		got := m.TerrainAt(c.at)
		if got.Has(state.TerrainRoad) != c.road || got.Has(2) != c.also {
			t.Errorf("TerrainAt(%+v) = %b, want road %v, other %v", c.at, got, c.road, c.also)
		}
	}
	if got := m.TerrainKinds(); !reflect.DeepEqual(got, []state.TerrainKind{1, 2}) {
		t.Fatalf("the kinds are %v, want them in the order of their numbers", got)
	}
}

func TestTheCellsOfAKindOfGroundAreTold(t *testing.T) {
	m := ground(t)
	bits := m.TerrainBits(state.TerrainRoad)
	if len(bits) != (16*12+7)/8 {
		t.Fatalf("%d bytes, want %d", len(bits), (16*12+7)/8)
	}
	// the cells (2, 1) and (3, 1) are the bits 18 and 19
	want := make([]byte, len(bits))
	want[2] = 1<<2 | 1<<3
	if !slices.Equal(bits, want) {
		t.Fatalf("the road is %08b, want %08b", bits, want)
	}
	if m.TerrainBits(4) != nil {
		t.Fatal("a kind that the map has no cell of has bits")
	}
}

func TestAMapWithGroundComesBackAsItWasWrittenAndACloneSharesNothingWithIt(t *testing.T) {
	m := ground(t)
	var w binary.Writer
	m.Encode(&w)
	r := binary.NewReader(w.B)
	got, err := tilemap.Decode(r, 1)
	if err != nil || r.Left() != 0 || !reflect.DeepEqual(got, m) {
		t.Fatalf("came back as %+v, error %v, %d bytes left", got, err, r.Left())
	}
	for n := range w.B {
		if _, err := tilemap.Decode(binary.NewReader(w.B[:n]), 1); err == nil {
			t.Fatalf("%d of %d bytes were read", n, len(w.B))
		}
	}
	clone := m.Clone()
	if !reflect.DeepEqual(clone, m) {
		t.Fatal("the clone does not say the same")
	}
	// the bytes of a kind are a copy: changing them does not change the map
	m.TerrainBits(state.TerrainRoad)[2] = 0
	onRoad := state.Vec{X: 2*tilemap.CellSize + 1, Y: tilemap.CellSize + 1}
	if !m.TerrainAt(onRoad).Has(state.TerrainRoad) ||
		!clone.TerrainAt(onRoad).Has(state.TerrainRoad) {
		t.Fatal("the bits of a kind are the map's own")
	}
}

func TestAMapWithGroundThatIsNotWellFormedIsRefused(t *testing.T) {
	spawn := state.Vec{X: 96, Y: 96}
	for name, ground := range map[string][]tilemap.Terrain{
		"kind 0":         {{Kind: 0}},
		"a kind too big": {{Kind: state.MaxTerrainKind + 1}},
		"a kind twice":   {{Kind: 1}, {Kind: 1}},
		"a cell outside": {{Kind: 1, Cells: []tilemap.Cell{{X: 16, Y: 0}}}},
		"a cell below 0": {{Kind: 1, Cells: []tilemap.Cell{{X: 0, Y: -1}}}},
	} {
		_, err := tilemap.New(16, 12, spawn, nil, ground...)
		if !errors.Is(err, tilemap.ErrInvalid) {
			t.Errorf("%s: error %v, want ErrInvalid", name, err)
		}
	}
}

// BenchmarkTerrainAt looks up the ground at a position of a map of 400 by 400 cells that is a road
// in the middle of it, and not at the edges: the lookup that each step of a character makes.
func BenchmarkTerrainAt(b *testing.B) {
	road := tilemap.Terrain{Kind: state.TerrainRoad, Cells: tilemaptest.Block(100, 100, 200, 200)}
	m, err := tilemap.New(400, 400, state.Vec{X: 96, Y: 96}, nil, road)
	if err != nil {
		b.Fatal(err)
	}
	at := state.Vec{X: 3200, Y: 3200}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.TerrainAt(at)
	}
}
