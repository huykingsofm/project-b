package tilemap_test

import (
	"errors"
	"math"
	"reflect"
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap/tilemaptest"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// tile is the width of a tile in units; the map keeps it private, so a test that wants to name a
// place by its tile says it here.
const tile = 64

func TestFreeTilesAreInsideTheMapAndNotWalls(t *testing.T) {
	m := tilemaptest.New(t, 4, 3, tilemap.Tile{X: 1, Y: 1}, []tilemap.Tile{{X: 2, Y: 1}})
	for _, c := range []struct {
		at   state.Vec
		want bool
	}{
		{state.Vec{X: 100, Y: 100}, true},
		{state.Vec{X: 3*tile + tile/2, Y: 2*tile + tile/2}, true},
		{state.Vec{X: 2*tile + tile/2, Y: tile + tile/2}, false}, // a wall
		{state.Vec{X: 2*tile - 1, Y: tile + tile/2}, true},       // the last unit before the wall
		{state.Vec{X: 2 * tile, Y: tile + tile/2}, false},        // the first unit of the wall
		{state.Vec{X: -1, Y: 100}, false},                        // just outside, to the left
		{state.Vec{X: 4*tile + 10, Y: 100}, false},
		{state.Vec{X: 100, Y: 3*tile + 10}, false},
	} {
		if got := m.Free(c.at); got != c.want {
			t.Errorf("Free(%+v) = %v, want %v", c.at, got, c.want)
		}
	}
}

func TestATileIsTileSizeUnitsAndAnAreaOfTilesIsInUnitsBothEndsIncluded(t *testing.T) {
	if tilemap.TileSize != 64 {
		t.Fatal("the size of a tile changed: the client holds it too")
	}
	middle := state.Vec{X: tile + tile/2, Y: 2*tile + tile/2}
	if got := (tilemap.Tile{X: 1, Y: 2}).Center(); got != middle {
		t.Fatalf("Center = %+v, want %+v", got, middle)
	}
	got := tilemap.AreaOf(tilemap.Tile{X: 3, Y: 0}, tilemap.Tile{X: 3, Y: 2})
	want := state.Rect{
		Min: state.Vec{X: 3 * tile, Y: 0}, Max: state.Vec{X: 4*tile - 1, Y: 3*tile - 1},
	}
	if got != want {
		t.Fatalf("AreaOf = %+v, want %+v", got, want)
	}
}

func TestAMapHoldsAnAreaThatIsNotEmptyAndInsideIt(t *testing.T) {
	m := tilemaptest.New(t, 4, 3, tilemap.Tile{}, nil)
	for name, c := range map[string]struct {
		area state.Rect
		want bool
	}{
		"the whole map": {tilemap.AreaOf(tilemap.Tile{}, tilemap.Tile{X: 3, Y: 2}), true},
		"one unit": {
			state.Rect{Min: state.Vec{X: 5, Y: 5}, Max: state.Vec{X: 5, Y: 5}}, true,
		},
		"past the east":  {tilemap.AreaOf(tilemap.Tile{X: 3}, tilemap.Tile{X: 4}), false},
		"past the south": {tilemap.AreaOf(tilemap.Tile{Y: 2}, tilemap.Tile{X: 1, Y: 3}), false},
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

func TestTheSpawnIsTheMiddleOfItsTile(t *testing.T) {
	m := tilemaptest.New(t, 4, 3, tilemap.Tile{X: 1, Y: 2}, nil)
	if m.SpawnPosition() != (state.Vec{X: tile + tile/2, Y: 2*tile + tile/2}) {
		t.Fatalf("Spawn = %+v, want the middle of tile (1,2)", m.SpawnPosition())
	}
}

func TestTilesAtNegativePositionsAreOutsideTheMap(t *testing.T) {
	m := tilemaptest.New(t, 4, 3, tilemap.Tile{}, nil)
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
			return tilemap.New(0, 3, tilemap.Tile{}, nil)
		},
		"wall outside": func() (*tilemap.TileMap, error) {
			return tilemap.New(4, 3, tilemap.Tile{}, []tilemap.Tile{{X: 4, Y: 0}})
		},
		"spawn outside": func() (*tilemap.TileMap, error) {
			return tilemap.New(4, 3, tilemap.Tile{X: 9, Y: 9}, nil)
		},
		"spawn in a wall": func() (*tilemap.TileMap, error) {
			return tilemap.New(4, 3, tilemap.Tile{X: 1, Y: 1}, []tilemap.Tile{{X: 1, Y: 1}})
		},
		"too many tiles": func() (*tilemap.TileMap, error) {
			return tilemap.New(4097, 4096, tilemap.Tile{}, nil)
		},
		"side too long": func() (*tilemap.TileMap, error) {
			return tilemap.New(1<<20+1, 1, tilemap.Tile{}, nil)
		},
		"sides overflow": func() (*tilemap.TileMap, error) {
			return tilemap.New(1<<31-1, 1<<31-1, tilemap.Tile{}, nil)
		},
	} {
		m, err := make()
		if m != nil || !errors.Is(err, tilemap.ErrInvalid) {
			t.Errorf("%s: got map %v and error %v, want no map and ErrInvalid", name, m, err)
		}
	}
}

func TestTheLargestMapsAreAccepted(t *testing.T) {
	for _, size := range [][2]int32{{4096, 4096}, {1 << 20, 16}} {
		if m, err := tilemap.New(size[0], size[1], tilemap.Tile{}, nil); m == nil ||
			err != nil {
			t.Errorf("%d by %d: got %v, %v", size[0], size[1], m, err)
		}
	}
}

// tileOfUnits is the tile a position is in, for the assertions of the tests.
func tileOfUnits(v state.Vec) tilemap.Tile { return tilemap.Tile{X: v.X / tile, Y: v.Y / tile} }

func TestABodyDoesNotFitWhereItsEdgeTouchesAWallOrTheEdgeOfTheMap(t *testing.T) {
	m := tilemaptest.New(t, 4, 3, tilemap.Tile{X: 1, Y: 1}, []tilemap.Tile{{X: 2, Y: 1}})
	for name, c := range map[string]struct {
		at     state.Vec
		radius int32
		want   bool
	}{
		"point in the middle":      {state.Vec{X: tile + tile/2, Y: tile + tile/2}, 0, true},
		"body that fits the tile":  {state.Vec{X: tile + tile/2, Y: tile + tile/2}, 31, true},
		"body touching the wall":   {state.Vec{X: tile + tile/2, Y: tile + tile/2}, 32, false},
		"body over the map's edge": {state.Vec{X: 10, Y: tile + tile/2}, 20, false},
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
	m := tilemaptest.New(
		t, 4, 3, tilemap.Tile{X: 1, Y: 1}, []tilemap.Tile{{X: 2, Y: 0}, {X: 0, Y: 2}},
	)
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
	for _, v := range []state.Vec{{X: 2*tile + 5, Y: 5}, {X: 5, Y: 2*tile + 5}} {
		if clone.Free(v) || m.Free(v) {
			t.Fatalf("the wall at %+v is free", v)
		}
	}
}

func TestAMapOfCellsRefusesWhatIsNotWellFormed(t *testing.T) {
	outside := []tilemap.Cell{{X: 16, Y: 0}}
	_, err := tilemap.NewWithCells(4, 3, tilemap.Tile{}, outside)
	if !errors.Is(err, tilemap.ErrInvalid) {
		t.Fatalf("a wall cell outside the map: %v", err)
	}
	onSpawn := []tilemap.Cell{{X: 6, Y: 6}}
	_, err = tilemap.NewWithCells(4, 3, tilemap.Tile{X: 1, Y: 1}, onSpawn)
	if !errors.Is(err, tilemap.ErrInvalid) {
		t.Fatalf("a spawn on a wall cell: %v", err)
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
	m := tilemaptest.New(t, 10, 5, tilemap.Tile{X: 1, Y: 2}, []tilemap.Tile{{X: 4, Y: 2}})
	// the wall starts at x = 256; the edge of a body of radius 12 is on the last free unit, 255,
	// when its middle is at 243
	y := int32(2*tile + tile/2)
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
	m := tilemaptest.New(t, 10, 5, tilemap.Tile{X: 0, Y: 0},
		[]tilemap.Tile{{X: 4, Y: 2}, {X: 3, Y: 3}})
	at := state.Vec{X: 4*tile - 2, Y: 3*tile - 2}
	if m.CanGo(at, state.Vec{X: at.X + 2, Y: at.Y + 2}, 0) {
		t.Fatal("a point went through the corner of two walls")
	}
}

func TestABodyThatDoesNotFitWhereItIsCannotGoAndANegativeRadiusFitsNowhere(t *testing.T) {
	m := tilemaptest.New(t, 10, 5, tilemap.Tile{X: 1, Y: 2}, []tilemap.Tile{{X: 4, Y: 2}})
	inside := state.Vec{X: 4*tile + 10, Y: 2*tile + 10}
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
	m := tilemaptest.New(b, 100, 100, tilemap.Tile{X: 1, Y: 1}, nil)
	at, to := state.Vec{X: 3200, Y: 3200}, state.Vec{X: 3203, Y: 3200}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.CanGo(at, to, 12)
	}
}

func TestAWallTileIsAWholeTileOfCellsAndAMapOfCellsCanHaveASmallerWall(t *testing.T) {
	byTile := tilemaptest.New(t, 4, 3, tilemap.Tile{X: 0, Y: 0}, []tilemap.Tile{{X: 2, Y: 1}})
	if byTile.WidthCells() != 16 || byTile.HeightCells() != 12 {
		t.Fatalf("the map is %d by %d cells, want 16 by 12",
			byTile.WidthCells(), byTile.HeightCells())
	}
	// one cell of 16 units, in the middle of the tile (1,1), is a wall
	wall := []tilemap.Cell{{X: 5, Y: 5}}
	byCell, err := tilemap.NewWithCells(4, 3, tilemap.Tile{X: 0, Y: 0}, wall)
	if err != nil {
		t.Fatal(err)
	}
	if byCell.Free(state.Vec{X: 5*16 + 8, Y: 5*16 + 8}) {
		t.Fatal("the cell that is a wall can be stood on")
	}
	left, right := state.Vec{X: 4*16 + 8, Y: 5*16 + 8}, state.Vec{X: 6*16 + 8, Y: 5*16 + 8}
	if !byCell.Free(left) || !byCell.Free(right) {
		t.Fatal("a cell beside the wall cell cannot be stood on")
	}
	// a point goes up to the cell, 16 units, and not the tile
	at := state.Vec{X: 5*16 - 3, Y: 5*16 + 8}
	if byCell.CanGo(at, state.Vec{X: at.X + 3, Y: at.Y}, 0) {
		t.Fatal("a point went into the wall cell")
	}
}

func TestABodyThatGrazesACornerSlidesAlongItAndOneThatCannotGoStays(t *testing.T) {
	m := tilemaptest.New(t, 10, 5, tilemap.Tile{X: 1, Y: 2}, []tilemap.Tile{{X: 4, Y: 2}})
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
	m := tilemaptest.New(t, 10, 5, tilemap.Tile{X: 1, Y: 2}, nil)
	got, _ := m.Go(state.Vec{X: 100, Y: 100}, state.Vec{X: 400, Y: 100}, 12)
	if got != (state.Vec{X: 100 + tilemap.CellSize - 1, Y: 100}) {
		t.Fatalf("Go = %+v, want a step of a cell less one unit", got)
	}
}
