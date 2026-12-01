package spatialgrid_test

import (
	"errors"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/shared/spatialgrid"
)

func newGrid(t testing.TB, cellSize int32) spatialgrid.Grid[uint32] {
	t.Helper()
	g, err := spatialgrid.New[uint32](cellSize)
	if err != nil {
		t.Fatalf("New(%d): %v", cellSize, err)
	}
	return g
}

func keysIn(g *spatialgrid.Grid[uint32], area spatialgrid.Box) []uint32 {
	var keys []uint32
	for key := range g.Within(area) {
		keys = append(keys, key)
	}
	return keys
}

// scan is what Within must give, as a set: the keys whose box shares a position with the area.
func scan(boxes map[uint32]spatialgrid.Box, area spatialgrid.Box) []uint32 {
	var keys []uint32
	for key, box := range boxes {
		if box.Intersects(area) {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	return keys
}

func box(minX, minY, maxX, maxY int32) spatialgrid.Box {
	return spatialgrid.Box{MinX: minX, MinY: minY, MaxX: maxX, MaxY: maxY}
}

func randomBox(r *rand.Rand, span int32) spatialgrid.Box {
	x, y := r.Int32N(2*span)-span, r.Int32N(2*span)-span
	return box(x, y, x+r.Int32N(200), y+r.Int32N(200))
}

func TestNewTakesOnlyAPowerOfTwoForTheSizeOfACell(t *testing.T) {
	for _, size := range []int32{0, -4, 3, 100, 1<<30 + 1} {
		if _, err := spatialgrid.New[uint32](size); !errors.Is(err, spatialgrid.ErrCellSize) {
			t.Errorf("New(%d) = %v, want ErrCellSize", size, err)
		}
	}
	for _, size := range []int32{1, 2, 256, 1 << 30} {
		g, err := spatialgrid.New[uint32](size)
		if err != nil || g.CellSize() != size {
			t.Errorf("New(%d) = %d, %v", size, g.CellSize(), err)
		}
	}
}

func TestWithinFindsTheBoxesThatShareAPositionWithTheAreaAndNoOthers(t *testing.T) {
	g := newGrid(t, 64)
	for key, box := range map[uint32]spatialgrid.Box{
		1: {MinX: 10, MinY: 10, MaxX: 20, MaxY: 20},
		2: {MinX: 60, MinY: 60, MaxX: 70, MaxY: 70}, // across the corner of four cells
		3: {MinX: 200, MinY: 200, MaxX: 210, MaxY: 210},
		4: {MinX: -30, MinY: -30, MaxX: -1, MaxY: -1}, // negative positions
	} {
		if err := g.Set(key, box); err != nil {
			t.Fatalf("Set(%d): %v", key, err)
		}
	}
	for _, c := range []struct {
		name string
		area spatialgrid.Box
		want []uint32
	}{
		{"the cell of the first", box(0, 0, 63, 63), []uint32{1, 2}},
		{"a box in a cell but not in the area", box(30, 30, 40, 40), nil},
		{"one position of a corner", box(70, 70, 70, 70), []uint32{2}},
		{"the negative side", box(-64, -64, -1, -1), []uint32{4}},
		{"everything", box(-1<<31, -1<<31, 1<<31-1, 1<<31-1), []uint32{4, 1, 2, 3}},
		{"an area the wrong way round", box(5, 0, 0, 5), nil},
	} {
		if got := keysIn(&g, c.area); !slices.Equal(got, c.want) {
			t.Errorf("%s: Within = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestABoxThatTouchesSeveralCellsIsGivenOnceInTheFirstCellOfTheArea(t *testing.T) {
	g := newGrid(t, 16)
	if err := g.Set(7, box(0, 0, 100, 100)); err != nil {
		t.Fatal(err)
	}
	if err := g.Set(3, box(40, 0, 41, 1)); err != nil {
		t.Fatal(err)
	}
	if got := keysIn(&g, box(20, 20, 90, 90)); !slices.Equal(got, []uint32{7}) {
		t.Errorf("Within = %v, want the big box once", got)
	}
	// the cell (2, 0) holds both: by key
	if got := keysIn(&g, box(40, 0, 41, 1)); !slices.Equal(got, []uint32{3, 7}) {
		t.Errorf("Within = %v, want [3 7]", got)
	}
	if g.Cells() != 49 {
		t.Errorf("Cells = %d, want 49 (7 by 7)", g.Cells())
	}
}

func TestSetMovesAKeyAndTheCellsItLeavesAreFree(t *testing.T) {
	g := newGrid(t, 64)
	if err := g.Set(1, box(0, 0, 10, 10)); err != nil {
		t.Fatal(err)
	}
	if err := g.Set(1, box(5, 5, 15, 15)); err != nil {
		t.Fatal(err)
	}
	if g.Len() != 1 || g.Cells() != 1 {
		t.Fatalf("Len = %d, Cells = %d after a move inside a cell", g.Len(), g.Cells())
	}
	if box, ok := g.Box(1); !ok || box.MinX != 5 {
		t.Errorf("Box = %+v, %v", box, ok)
	}
	if err := g.Set(1, box(1000, 1000, 1010, 1010)); err != nil {
		t.Fatal(err)
	}
	if g.Cells() != 1 || len(keysIn(&g, box(0, 0, 63, 63))) != 0 {
		t.Errorf("the old cell was not given up: Cells = %d", g.Cells())
	}
	if !g.Remove(1) || g.Remove(1) || g.Len() != 0 || g.Cells() != 0 {
		t.Errorf("Remove: Len = %d, Cells = %d", g.Len(), g.Cells())
	}
}

func TestSetRefusesABoxThatCannotBeFiledAndChangesNothing(t *testing.T) {
	g := newGrid(t, 16)
	if err := g.Set(1, box(10, 0, 0, 5)); !errors.Is(err, spatialgrid.ErrBox) {
		t.Errorf("a box the wrong way round: %v", err)
	}
	if err := g.Set(1, box(0, 0, 1<<20, 1<<20)); !errors.Is(err, spatialgrid.ErrBox) {
		t.Errorf("a box of too many cells: %v", err)
	}
	if g.Len() != 0 || g.Cells() != 0 {
		t.Errorf("a refused box left Len = %d, Cells = %d", g.Len(), g.Cells())
	}
}

func TestWithinGivesWhatAScanDoesAfterManyChanges(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 8))
	g := newGrid(t, 64)
	boxes := map[uint32]spatialgrid.Box{}
	for step := range 4000 {
		key := uint32(r.IntN(120))
		switch r.IntN(3) {
		case 0, 1:
			box := randomBox(r, 1500)
			if err := g.Set(key, box); err != nil {
				t.Fatal(err)
			}
			boxes[key] = box
		default:
			if g.Remove(key) != (func() bool { _, ok := boxes[key]; return ok })() {
				t.Fatalf("step %d: Remove(%d) disagrees with the model", step, key)
			}
			delete(boxes, key)
		}
		area := randomBox(r, 1800)
		if got := keysIn(&g, area); !slices.Equal(sorted(got), scan(boxes, area)) {
			t.Fatalf("step %d: Within(%+v) = %v, want %v", step, area, got, scan(boxes, area))
		}
	}
	if g.Len() != len(boxes) {
		t.Errorf("Len = %d, want %d", g.Len(), len(boxes))
	}
}

func TestTheOrderOfWithinDoesNotDependOnTheOrderTheBoxesCameIn(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 1))
	boxes := map[uint32]spatialgrid.Box{}
	var keys []uint32
	for key := uint32(1); key <= 80; key++ {
		boxes[key] = randomBox(r, 700)
		keys = append(keys, key)
	}
	area := box(-500, -500, 500, 500)
	var first []uint32
	for round := range 5 {
		r.Shuffle(len(keys), func(i, j int) { keys[i], keys[j] = keys[j], keys[i] })
		g := newGrid(t, 64)
		for _, key := range keys {
			if err := g.Set(key, boxes[key]); err != nil {
				t.Fatal(err)
			}
		}
		got := keysIn(&g, area)
		if round == 0 {
			first = got
		} else if !slices.Equal(got, first) {
			t.Fatalf("round %d: Within = %v, want %v", round, got, first)
		}
	}
}

func TestWithinStopsWhenTheCallerStops(t *testing.T) {
	g := newGrid(t, 16)
	for key := uint32(1); key <= 30; key++ {
		if err := g.Set(key, box(int32(key)*20, 0, int32(key)*20+5, 5)); err != nil {
			t.Fatal(err)
		}
	}
	n := 0
	for range g.Within(box(0, 0, 1000, 10)) {
		if n++; n == 3 {
			break
		}
	}
	if n != 3 {
		t.Errorf("read %d keys, want 3", n)
	}
}

func TestACloneSharesNothingWithTheGrid(t *testing.T) {
	g := newGrid(t, 64)
	for key := uint32(1); key <= 20; key++ {
		if err := g.Set(key, box(int32(key)*10, 0, int32(key)*10+80, 80)); err != nil {
			t.Fatal(err)
		}
	}
	everything := box(-1000, -1000, 5000, 5000)
	before := keysIn(&g, everything)
	c := g.Clone()
	for key := uint32(1); key <= 20; key += 2 {
		g.Remove(key)
	}
	if err := g.Set(99, box(0, 0, 5, 5)); err != nil {
		t.Fatal(err)
	}
	if got := keysIn(&c, everything); !slices.Equal(got, before) {
		t.Errorf("the clone changed with the grid: %v, want %v", got, before)
	}
	// and the other way round: a key added to the clone does not write over a list that follows it
	if err := c.Set(98, box(65, 0, 66, 1)); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(keysIn(&g, everything), 98) {
		t.Error("a key of the clone is in the grid")
	}
	if got := keysIn(&c, box(0, 0, 5000, 100)); len(got) != len(before)+1 {
		t.Errorf("the clone holds %v after a Set", got)
	}
}

func sorted(keys []uint32) []uint32 {
	out := slices.Clone(keys)
	slices.Sort(out)
	return out
}
