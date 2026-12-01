// Package spatialgrid is an index of boxes on a plane by the cells of a grid, to find the ones that
// are in an area without looking at all of them. A box is filed under every cell it touches, so a
// box of any size is found, and the cells that nothing touches take no room.
//
// It is a library of its own that happens to be written here: it knows boxes and numbers, and
// nothing of what they stand for. Nothing in it reads a clock or a random number, and nothing in
// it is a Go map, so the order of what a query returns is the same for the same boxes, however
// they came to be there.
package spatialgrid

import (
	"cmp"
	"errors"
	"fmt"
	"iter"
	"slices"
	"sort"
)

// maxCellSize is the largest cell: a cell is a power of two, and a position is an int32.
const maxCellSize int32 = 1 << 30

// MaxCellsPerBox is how many cells one box may touch: a box that is larger than this (a
// mistake, for a box of an entity on a map) is refused, since filing it would cost more than it
// saves.
const MaxCellsPerBox = 1 << 12

var (
	// ErrCellSize is wrapped by the error of New when the size of a cell is not a power of two.
	ErrCellSize = errors.New("spatialgrid: the size of a cell is not a power of two")
	// ErrBox is wrapped by the error of Set when a box has its corners the wrong way round, or
	// touches more than MaxCellsPerBox cells.
	ErrBox = errors.New("spatialgrid: the box is not one that can be filed")
)

// Box is a rectangle of positions, both corners included: a box with the same corner twice holds
// that one position.
type Box struct{ MinX, MinY, MaxX, MaxY int32 }

// Intersects reports whether the boxes share at least one position.
func (b Box) Intersects(o Box) bool {
	return b.MinX <= o.MaxX && o.MinX <= b.MaxX && b.MinY <= o.MaxY && o.MinY <= b.MaxY
}

// Grid is an index of boxes, each with a key, by the cells of a grid of squares of a power of two
// of units. The zero Grid is not ready: make one with New. A Grid is not safe for concurrent use:
// the goroutine of the engine that owns it is the only one that touches it, and what another reads
// is a Clone of it.
//
// It is made of three arrays, all in an order that is a function of the boxes alone: the cells
// that hold something, by row and then by column; for each of them the keys that touch it, by key;
// and every box, by key, with the cells it was filed under.
type Grid[K cmp.Ordered] struct {
	shift    uint
	cellKeys []uint64
	cellList [][]K
	entries  []entry[K]
}

// entry is a box that is in the grid, and the cells that it was filed under, both corners included.
type entry[K cmp.Ordered] struct {
	key            K
	box            Box
	x0, y0, x1, y1 int32
}

// New makes an empty grid of cells that are `cellSize` units wide and high. It returns an error
// when that is not a power of two (at most 2^30), so that finding the cell of a position is a
// shift.
func New[K cmp.Ordered](cellSize int32) (Grid[K], error) {
	if cellSize < 1 || cellSize > maxCellSize || cellSize&(cellSize-1) != 0 {
		return Grid[K]{}, fmt.Errorf("%w: %d", ErrCellSize, cellSize)
	}
	shift := uint(0)
	for int32(1)<<shift < cellSize {
		shift++
	}
	return Grid[K]{shift: shift}, nil
}

// CellSize is how many units a cell is wide and high.
func (g *Grid[K]) CellSize() int32 { return 1 << g.shift }

// Len is how many boxes are in the grid.
func (g *Grid[K]) Len() int { return len(g.entries) }

// Cells is how many cells hold at least one box.
func (g *Grid[K]) Cells() int { return len(g.cellKeys) }

// Box returns the box of a key, and whether the key is in the grid.
func (g *Grid[K]) Box(key K) (Box, bool) {
	i, ok := g.find(key)
	if !ok {
		return Box{}, false
	}
	return g.entries[i].box, true
}

// Set puts a box under a key: a key that is in the grid has its box changed, and the cells it is
// filed under follow it only when it touches other cells. It returns an error, and changes nothing,
// when the box has its corners the wrong way round or touches more than MaxCellsPerBox cells.
func (g *Grid[K]) Set(key K, box Box) error {
	next := entry[K]{
		key: key, box: box,
		x0: box.MinX >> g.shift, y0: box.MinY >> g.shift,
		x1: box.MaxX >> g.shift, y1: box.MaxY >> g.shift,
	}
	if box.MinX > box.MaxX || box.MinY > box.MaxY {
		return fmt.Errorf("%w: the corners of %+v are the wrong way round", ErrBox, box)
	}
	if int64(next.x1-next.x0+1)*int64(next.y1-next.y0+1) > MaxCellsPerBox {
		return fmt.Errorf("%w: %+v touches more than %d cells", ErrBox, box, MaxCellsPerBox)
	}
	i, ok := g.find(key)
	if !ok {
		g.entries = slices.Insert(g.entries, i, next)
		g.file(next)
		return nil
	}
	old := g.entries[i]
	g.entries[i] = next
	if old.x0 != next.x0 || old.y0 != next.y0 || old.x1 != next.x1 || old.y1 != next.y1 {
		g.unfile(old)
		g.file(next)
	}
	return nil
}

// Remove takes a key out of the grid, and reports whether it was there.
func (g *Grid[K]) Remove(key K) bool {
	i, ok := g.find(key)
	if !ok {
		return false
	}
	g.unfile(g.entries[i])
	g.entries = slices.Delete(g.entries, i, i+1)
	return true
}

// Within returns the keys of the boxes that share a position with the area, once each, in the order
// of their cells (by row, then by column: the first cell of the box that the area touches) and, in
// a cell, by key. The state must not change while the keys are read.
func (g *Grid[K]) Within(area Box) iter.Seq[K] {
	return func(yield func(K) bool) {
		if area.MinX > area.MaxX || area.MinY > area.MaxY {
			return
		}
		qx0, qy0 := area.MinX>>g.shift, area.MinY>>g.shift
		qx1, qy1 := area.MaxX>>g.shift, area.MaxY>>g.shift
		if int64(qy1)-int64(qy0)+1 <= int64(len(g.cellKeys)) {
			// few rows: look for each row where its cells begin
			for y := qy0; y <= qy1; y++ {
				last := packCell(qx1, y)
				for i := g.firstCellAtLeast(packCell(qx0, y)); i < len(g.cellKeys) &&
					g.cellKeys[i] <= last; i++ {
					if !g.yieldCell(i, area, qx0, qy0, yield) {
						return
					}
				}
			}
			return
		}
		// more rows than cells that hold anything: walk the cells that do, and keep the ones in
		// the columns
		last := packCell(qx1, qy1)
		for i := g.firstCellAtLeast(packCell(qx0, qy0)); i < len(g.cellKeys) &&
			g.cellKeys[i] <= last; i++ {
			if x, _ := unpackCell(g.cellKeys[i]); x < qx0 || x > qx1 {
				continue
			}
			if !g.yieldCell(i, area, qx0, qy0, yield) {
				return
			}
		}
	}
}

// Clone returns a grid that shares nothing with this one.
func (g *Grid[K]) Clone() Grid[K] {
	total := 0
	for _, list := range g.cellList {
		total += len(list)
	}
	pool := make([]K, 0, total)
	lists := make([][]K, len(g.cellList))
	for i, list := range g.cellList {
		start := len(pool)
		pool = append(pool, list...)
		// the capacity is cut at the end of the list, so that a key added to a list later does not
		// write over the list that follows it in the pool
		lists[i] = pool[start:len(pool):len(pool)]
	}
	return Grid[K]{
		shift: g.shift, cellKeys: slices.Clone(g.cellKeys), cellList: lists,
		entries: slices.Clone(g.entries),
	}
}

// yieldCell gives the keys of a cell that are to be given for the area, and reports whether to go
// on. A box that touches several cells of the area is given in the first of them: the one at the
// larger of the first cell of the box and the first cell of the area, in each direction.
func (g *Grid[K]) yieldCell(i int, area Box, qx0, qy0 int32, yield func(K) bool) bool {
	cx, cy := unpackCell(g.cellKeys[i])
	for _, key := range g.cellList[i] {
		j, _ := g.find(key)
		e := g.entries[j]
		if cx == max(e.x0, qx0) && cy == max(e.y0, qy0) && e.box.Intersects(area) && !yield(key) {
			return false
		}
	}
	return true
}

// find returns where the key is, or where it would be, in the boxes.
func (g *Grid[K]) find(key K) (int, bool) {
	return slices.BinarySearchFunc(g.entries, key, func(e entry[K], k K) int {
		return cmp.Compare(e.key, k)
	})
}

// firstCellAtLeast returns the position of the first cell that holds something at the number given
// or after it.
func (g *Grid[K]) firstCellAtLeast(packed uint64) int {
	return sort.Search(len(g.cellKeys), func(i int) bool { return g.cellKeys[i] >= packed })
}

// file puts the key of an entry under each cell that it touches.
func (g *Grid[K]) file(e entry[K]) {
	for y := e.y0; y <= e.y1; y++ {
		for x := e.x0; x <= e.x1; x++ {
			packed := packCell(x, y)
			i := g.firstCellAtLeast(packed)
			if i == len(g.cellKeys) || g.cellKeys[i] != packed {
				g.cellKeys = slices.Insert(g.cellKeys, i, packed)
				g.cellList = slices.Insert(g.cellList, i, nil)
			}
			at, _ := slices.BinarySearch(g.cellList[i], e.key)
			g.cellList[i] = slices.Insert(g.cellList[i], at, e.key)
		}
	}
}

// unfile takes the key of an entry out of each cell that it was filed under, and the cells that are
// left empty with it.
func (g *Grid[K]) unfile(e entry[K]) {
	for y := e.y0; y <= e.y1; y++ {
		for x := e.x0; x <= e.x1; x++ {
			i := g.firstCellAtLeast(packCell(x, y))
			at, found := slices.BinarySearch(g.cellList[i], e.key)
			if !found {
				continue
			}
			g.cellList[i] = slices.Delete(g.cellList[i], at, at+1)
			if len(g.cellList[i]) == 0 {
				g.cellKeys = slices.Delete(g.cellKeys, i, i+1)
				g.cellList = slices.Delete(g.cellList, i, i+1)
			}
		}
	}
}

// packCell makes the number of a cell: the numbers of two cells are in the order of the cells, by
// row and then by column, whatever their sign (the sign bit of each is turned over).
func packCell(x, y int32) uint64 {
	return uint64(uint32(y)^1<<31)<<32 | uint64(uint32(x)^1<<31)
}

// unpackCell reads what packCell made.
func unpackCell(packed uint64) (x, y int32) {
	return int32(uint32(packed) ^ 1<<31), int32(uint32(packed>>32) ^ 1<<31)
}
