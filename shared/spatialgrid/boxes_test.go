package spatialgrid_test

import (
	"errors"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/huykingsofm/project-b/shared/spatialgrid"
)

func newBoxes(t testing.TB) spatialgrid.Boxes[uint32] {
	t.Helper()
	b, err := spatialgrid.NewBoxes[uint32](256)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// boxKeys is the keys of which a box touches the area, each once, found through the cells that
// the area touches.
func boxKeys(boxes *spatialgrid.Boxes[uint32], area spatialgrid.Box) []uint32 {
	var keys []uint32
	for _, list := range boxes.Cells(area) {
		for _, entry := range list {
			if entry.Box.MinX <= area.MaxX && entry.Box.MaxX >= area.MinX &&
				entry.Box.MinY <= area.MaxY && entry.Box.MaxY >= area.MinY {
				keys = append(keys, entry.Key)
			}
		}
	}
	slices.Sort(keys)
	return slices.Compact(keys)
}

func TestBoxesFindWhatTouchesAnAreaAfterAnySetAndRemoveLikeAScanDoes(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	b := newBoxes(t)
	held := map[uint32][]spatialgrid.Box{}
	randomBox := func() spatialgrid.Box {
		minX, minY := r.Int32N(4000)-2000, r.Int32N(4000)-2000
		return spatialgrid.Box{
			MinX: minX, MinY: minY, MaxX: minX + r.Int32N(700), MaxY: minY + r.Int32N(700),
		}
	}
	for round := range 3000 {
		key := uint32(r.IntN(80))
		switch r.IntN(4) {
		case 0:
			b.Remove(key)
			delete(held, key)
		case 1:
			// a small move, which mostly keeps the cells of each box
			nudge := r.Int32N(7) - 3
			boxes := slices.Clone(held[key])
			for index := range boxes {
				boxes[index].MinX += nudge
				boxes[index].MaxX += nudge
			}
			b.Set(key, boxes)
			if len(boxes) > 0 {
				held[key] = boxes
			}
		default:
			boxes := []spatialgrid.Box{randomBox()}
			if r.IntN(2) == 0 {
				boxes = append(boxes, randomBox())
			}
			b.Set(key, boxes)
			held[key] = boxes
		}
		area := randomBox()
		var want []uint32
		for key, boxes := range held {
			for _, box := range boxes {
				if box.MinX <= area.MaxX && box.MaxX >= area.MinX && box.MinY <= area.MaxY &&
					box.MaxY >= area.MinY {
					want = append(want, key)
					break
				}
			}
		}
		slices.Sort(want)
		if got := boxKeys(&b, area); !slices.Equal(got, want) {
			t.Fatalf("round %d: the keys that touch %+v are %v, want %v", round, area, got, want)
		}
		if b.Len() != len(held) {
			t.Fatalf("round %d: %d keys, want %d", round, b.Len(), len(held))
		}
	}
}

func TestBoxesKeepACopyGiveItBackAndCloneSharesNothing(t *testing.T) {
	b := newBoxes(t)
	boxes := []spatialgrid.Box{{MinX: 0, MinY: 0, MaxX: 10, MaxY: 10}}
	b.Set(1, boxes)
	boxes[0].MaxX = 9_999

	got, held := b.Get(1)
	if !held || got[0].MaxX != 10 {
		t.Fatalf("the boxes of 1 are %+v, %v: want the ones that were set", got, held)
	}
	clone := b.Clone()
	b.Set(1, []spatialgrid.Box{{MinX: 5_000, MinY: 5_000, MaxX: 5_010, MaxY: 5_010}})
	far := spatialgrid.Box{MinX: 4_000, MinY: 4_000, MaxX: 6_000, MaxY: 6_000}
	if len(boxKeys(&clone, far)) != 0 || len(boxKeys(&clone, got[0])) != 1 {
		t.Fatal("a change of the index changed its clone")
	}
	b.Set(1, nil)
	if _, held := b.Get(1); held || b.Len() != 0 || b.Remove(1) {
		t.Fatal("a key given no box is still held")
	}
}

func TestBoxesOfACellComeInTheOrderOfTheirKeys(t *testing.T) {
	b := newBoxes(t)
	inside := spatialgrid.Box{MinX: 1, MinY: 1, MaxX: 2, MaxY: 2}
	for _, key := range []uint32{5, 2, 9, 1} {
		b.Set(key, []spatialgrid.Box{inside})
	}
	for _, list := range b.Cells(inside) {
		keys := make([]uint32, 0, len(list))
		for _, entry := range list {
			keys = append(keys, entry.Key)
		}
		if !slices.Equal(keys, []uint32{1, 2, 5, 9}) {
			t.Fatalf("the keys of the cell are %v, want them in order", keys)
		}
	}
}

func TestBoxesRefuseACellSizeThatIsNoPowerOfTwo(t *testing.T) {
	if _, err := spatialgrid.NewBoxes[uint32](100); !errors.Is(err, spatialgrid.ErrCellSize) {
		t.Fatalf("a cell of 100 units: %v, want ErrCellSize", err)
	}
}
