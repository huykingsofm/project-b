package spatialgrid_test

import (
	"errors"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/shared/spatialgrid"
)

func newPoints(t testing.TB) spatialgrid.Points[uint32, struct{}] {
	t.Helper()
	p, err := spatialgrid.NewPoints[uint32, struct{}](256)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// pointKeys is the keys of the points inside the area, found through the cells that it touches.
func pointKeys(points *spatialgrid.Points[uint32, struct{}], area spatialgrid.Box) []uint32 {
	var keys []uint32
	for _, list := range points.Cells(area) {
		for _, point := range list {
			if point.X >= area.MinX && point.X <= area.MaxX && point.Y >= area.MinY &&
				point.Y <= area.MaxY {
				keys = append(keys, point.Key)
			}
		}
	}
	slices.Sort(keys)
	return keys
}

func TestPointsFindWhatIsInAnAreaAfterAnyMoveAndRemoveLikeAScanDoes(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	p := newPoints(t)
	at := map[uint32][2]int32{}
	for range 4000 {
		key := uint32(r.IntN(60))
		switch r.IntN(4) {
		case 0:
			p.Remove(key)
			delete(at, key)
		default:
			x, y := r.Int32N(3000)-500, r.Int32N(3000)-500
			if old, ok := at[key]; ok && r.IntN(2) == 0 { // a short step, often inside a cell
				x, y = old[0]+r.Int32N(40)-20, old[1]+r.Int32N(40)-20
			}
			p.Set(key, x, y, struct{}{})
			at[key] = [2]int32{x, y}
		}
		x0, y0 := r.Int32N(3000)-500, r.Int32N(3000)-500
		area := spatialgrid.Box{
			MinX: x0, MinY: y0, MaxX: x0 + r.Int32N(900), MaxY: y0 + r.Int32N(900),
		}
		var want []uint32
		for key, pos := range at {
			inside := pos[0] >= area.MinX && pos[0] <= area.MaxX
			if inside && pos[1] >= area.MinY && pos[1] <= area.MaxY {
				want = append(want, key)
			}
		}
		slices.Sort(want)
		if got := pointKeys(&p, area); !slices.Equal(got, want) {
			t.Fatalf("area %+v: got %v, want %v", area, got, want)
		}
	}
	if p.Len() != len(at) {
		t.Fatalf("Len = %d, want %d", p.Len(), len(at))
	}
}

func TestAClonedPointsIsNotChangedByTheOneItCameFrom(t *testing.T) {
	p := newPoints(t)
	p.Set(1, 10, 10, struct{}{})
	p.Set(2, 900, 900, struct{}{})
	c := p.Clone()
	p.Set(1, 5000, 5000, struct{}{})
	p.Remove(2)
	all := spatialgrid.Box{MinX: -1 << 20, MinY: -1 << 20, MaxX: 1 << 20, MaxY: 1 << 20}
	if got := pointKeys(&c, all); !slices.Equal(got, []uint32{1, 2}) {
		t.Fatalf("the clone holds %v, want [1 2]", got)
	}
	for _, list := range c.Cells(all) {
		for _, point := range list {
			if point.Key == 1 && (point.X != 10 || point.Y != 10) {
				t.Fatalf("the clone holds the key 1 at %d,%d", point.X, point.Y)
			}
		}
	}
}

func TestACellSizeThatIsNotAPowerOfTwoIsAnError(t *testing.T) {
	for _, size := range []int32{0, -4, 3, 100, 1<<30 + 1} {
		_, err := spatialgrid.NewPoints[uint32, struct{}](size)
		if !errors.Is(err, spatialgrid.ErrCellSize) {
			t.Errorf("NewPoints(%d) = %v, want ErrCellSize", size, err)
		}
	}
	for _, size := range []int32{1, 2, 256, 1 << 30} {
		if _, err := spatialgrid.NewPoints[uint32, struct{}](size); err != nil {
			t.Errorf("NewPoints(%d) = %v", size, err)
		}
	}
}

func TestCellsGiveEveryPointOfTheCellsTheAreaTouchesAndTheirBoxesHoldThem(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 8))
	p := newPoints(t)
	for key := range uint32(80) {
		p.Set(key, r.Int32N(3000)-500, r.Int32N(3000)-500, struct{}{})
	}
	for range 200 {
		x0, y0 := r.Int32N(3000)-500, r.Int32N(3000)-500
		area := spatialgrid.Box{
			MinX: x0, MinY: y0, MaxX: x0 + r.Int32N(900), MaxY: y0 + r.Int32N(900),
		}
		var inside []uint32
		for cell, list := range p.Cells(area) {
			if cell.MaxX-cell.MinX != 255 || cell.MaxY-cell.MinY != 255 {
				t.Fatalf("the box of a cell is %+v, want 256 by 256 positions", cell)
			}
			for _, point := range list {
				if point.X < cell.MinX || point.X > cell.MaxX || point.Y < cell.MinY ||
					point.Y > cell.MaxY {
					t.Fatalf("the point %+v is not in the box %+v of its cell", point, cell)
				}
				if point.X >= area.MinX && point.X <= area.MaxX && point.Y >= area.MinY &&
					point.Y <= area.MaxY {
					inside = append(inside, point.Key)
				}
			}
		}
		slices.Sort(inside)
		if want := pointKeys(&p, area); !slices.Equal(inside, want) {
			t.Fatalf("the points of the cells that are in %+v: %v, want %v", area, inside, want)
		}
	}
}
