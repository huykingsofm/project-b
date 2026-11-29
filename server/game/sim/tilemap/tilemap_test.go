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

func TestAStepGoesTowardAPointAndEndsOnItWhenItIsThatNear(t *testing.T) {
	m := tilemaptest.New(t, 10, 5, tilemap.Tile{X: 1, Y: 2}, nil)
	from := state.Vec{X: 100, Y: 100}
	got, moved := m.Step(from, state.Vec{X: 200, Y: 100}, 3, 12)
	if !moved || got != (state.Vec{X: 103, Y: 100}) {
		t.Fatalf("Step = %+v, %v, want 3 units east", got, moved)
	}
	got, moved = m.Step(from, state.Vec{X: 102, Y: 101}, 3, 12)
	if !moved || got != (state.Vec{X: 102, Y: 101}) {
		t.Fatalf("Step = %+v, %v, want the point itself", got, moved)
	}
	if _, moved = m.Step(from, from, 3, 12); moved {
		t.Fatal("a step to where the body is moved")
	}
}

func TestAStepIsNeverLongerThanTheDistanceAlongTheLine(t *testing.T) {
	m := tilemaptest.New(t, 10, 5, tilemap.Tile{X: 1, Y: 2}, nil)
	from := state.Vec{X: 100, Y: 100}
	got, _ := m.Step(from, state.Vec{X: 400, Y: 300}, 3, 12)
	// the line goes 3 east for 2 south: 3 units along it is (2.5, 1.7), whole units (3, 2)
	if got != (state.Vec{X: 103, Y: 102}) {
		t.Fatalf("Step = %+v, want (103, 102)", got)
	}
}

func TestAStepDoesNotTouchAWallAndABodyStopsWhereItsEdgeMeetsIt(t *testing.T) {
	m := tilemaptest.New(t, 10, 5, tilemap.Tile{X: 1, Y: 2}, []tilemap.Tile{{X: 4, Y: 2}})
	// the wall starts at x = 256; the edge of a body of radius 12 is on the last free unit, 255,
	// when its middle is at 243
	at := state.Vec{X: 240, Y: 2*tile + tile/2}
	if got, moved := m.Step(at, state.Vec{X: 600, Y: at.Y}, 3, 12); !moved || got.X != 243 {
		t.Fatalf("Step = %+v, %v, want to go 3 units to 243", got, moved)
	}
	at.X = 243
	if _, moved := m.Step(at, state.Vec{X: 600, Y: at.Y}, 3, 12); moved {
		t.Fatal("a body whose edge is by a wall went into it")
	}
	if _, moved := m.Step(at, state.Vec{X: 600, Y: at.Y}, 3, 0); !moved {
		t.Fatal("a point stopped 12 units before the wall")
	}
}

func TestAStepDoesNotSlipBetweenTwoWallsThatTouchAtACorner(t *testing.T) {
	m := tilemaptest.New(t, 10, 5, tilemap.Tile{X: 0, Y: 0},
		[]tilemap.Tile{{X: 4, Y: 2}, {X: 3, Y: 3}})
	at := state.Vec{X: 4*tile - 2, Y: 3*tile - 2}
	if _, moved := m.Step(at, state.Vec{X: 5 * tile, Y: 4 * tile}, 3, 0); moved {
		t.Fatal("a point went through the corner of two walls")
	}
}

func TestAPositionThatCannotBeStoodOnDoesNotMoveAndANegativeRadiusFitsNowhere(t *testing.T) {
	m := tilemaptest.New(t, 10, 5, tilemap.Tile{X: 1, Y: 2}, []tilemap.Tile{{X: 4, Y: 2}})
	inside := state.Vec{X: 4*tile + 10, Y: 2*tile + 10}
	if _, moved := m.Step(inside, state.Vec{X: 600, Y: inside.Y}, 3, 0); moved {
		t.Fatal("a point in a wall moved")
	}
	if m.FreeForBody(state.Vec{X: 100, Y: 100}, -1) {
		t.Fatal("a body of a negative radius fits")
	}
	if m.FreeForBody(state.Vec{X: math.MaxInt32, Y: 100}, math.MaxInt32) {
		t.Fatal("a huge body fits")
	}
}

func TestAStepOfALongDistanceIsOneStepLessThanACell(t *testing.T) {
	m := tilemaptest.New(t, 10, 5, tilemap.Tile{X: 1, Y: 2}, nil)
	got, _ := m.Step(state.Vec{X: 100, Y: 100}, state.Vec{X: 600, Y: 100}, 5000, 12)
	if got != (state.Vec{X: 100 + tilemap.CellSize - 1, Y: 100}) {
		t.Fatalf("Step = %+v, want a step of a cell less one unit", got)
	}
}

func BenchmarkStep(b *testing.B) {
	m := tilemaptest.New(b, 100, 100, tilemap.Tile{X: 1, Y: 1}, nil)
	at, to := state.Vec{X: 3200, Y: 3200}, state.Vec{X: 6000, Y: 3200}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Step(at, to, 3, 12)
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
	at, toward := state.Vec{X: 5*16 - 3, Y: 5*16 + 8}, state.Vec{X: 200, Y: 5*16 + 8}
	if got, moved := byCell.Step(at, toward, 3, 0); moved {
		t.Fatalf("a point went into the wall cell: %+v", got)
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
