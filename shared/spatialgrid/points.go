// Package spatialgrid is an index of points on a plane by the cells of a grid, to find the ones
// that are in an area without looking at all of them. A point is in the one cell that holds it,
// however large the thing it stands for is, and the cells that nothing is in take no room.
//
// It is a library of its own that happens to be written here: it knows points and keys, and
// nothing of what they stand for. Nothing in it reads a clock or a random number, and nothing in
// it is a Go map, so the order of what a query returns is the same for the same points, however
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

// ErrCellSize is wrapped by the error of NewPoints when the size of a cell is not a power of two.
var ErrCellSize = errors.New("spatialgrid: the size of a cell is not a power of two")

// Box is a rectangle of positions, both corners included: a box with the same corner twice holds
// that one position.
type Box struct{ MinX, MinY, MaxX, MaxY int32 }

// Point is a key with the position it was put at.
type Point[K cmp.Ordered] struct {
	Key  K
	X, Y int32
}

// Points is an index of points on a plane by the cells of a grid: each point is in the one cell
// that holds it, so a query gives each point once, with no look up of its key, and moving a point
// inside its cell changes one entry. It is for what has a position and no size, such as a viewer,
// whose reach is asked for by growing the area by the reach. It is not safe for concurrent use:
// what another goroutine reads is a Clone. The order of what a query gives is a function of the
// points alone: by cell, by row and then by column, and in a cell by key.
type Points[K cmp.Ordered] struct {
	shift    uint
	cellKeys []uint64
	cellList [][]Point[K]
	entries  []Point[K] // by key, the position of each key
}

// NewPoints makes an empty index of cells that are `cellSize` units wide and high, a power of two.
func NewPoints[K cmp.Ordered](cellSize int32) (Points[K], error) {
	if cellSize < 1 || cellSize > maxCellSize || cellSize&(cellSize-1) != 0 {
		return Points[K]{}, fmt.Errorf("%w: %d", ErrCellSize, cellSize)
	}
	shift := uint(0)
	for int32(1)<<shift < cellSize {
		shift++
	}
	return Points[K]{shift: shift}, nil
}

// Len is how many points are in the index.
func (p *Points[K]) Len() int { return len(p.entries) }

// Set puts a key at a position: a key that is in the index is moved.
func (p *Points[K]) Set(key K, x, y int32) {
	next := Point[K]{Key: key, X: x, Y: y}
	i, ok := p.find(key)
	if !ok {
		p.entries = slices.Insert(p.entries, i, next)
		p.file(next)
		return
	}
	old := p.entries[i]
	p.entries[i] = next
	if old.X>>p.shift == x>>p.shift && old.Y>>p.shift == y>>p.shift {
		c := p.firstCellAtLeast(packCell(x>>p.shift, y>>p.shift))
		at, _ := slices.BinarySearchFunc(p.cellList[c], key, comparePoint[K])
		p.cellList[c][at] = next
		return
	}
	p.unfile(old)
	p.file(next)
}

// Remove takes a key out of the index, and reports whether it was there.
func (p *Points[K]) Remove(key K) bool {
	i, ok := p.find(key)
	if !ok {
		return false
	}
	p.unfile(p.entries[i])
	p.entries = slices.Delete(p.entries, i, i+1)
	return true
}

// Within gives the points inside the area, both corners included, by cell and in a cell by key. The
// index must not change while the points are read.
func (p *Points[K]) Within(area Box) iter.Seq[Point[K]] {
	return func(yield func(Point[K]) bool) {
		p.walk(area, func(i int) bool { return p.yieldCell(i, area, yield) })
	}
}

// Cells gives each cell that holds points and that the area touches, by row and then by column: the
// rectangle of positions of the cell, both corners included, and all its points, by key, whether or
// not they are in the area. A caller that knows that the whole cell is wanted, or none of it, does
// not look at each point. The points are not to be changed or kept, and the index must not change
// while they are read.
func (p *Points[K]) Cells(area Box) iter.Seq2[Box, []Point[K]] {
	return func(yield func(Box, []Point[K]) bool) {
		p.walk(area, func(i int) bool {
			x, y := unpackCell(p.cellKeys[i])
			cell := Box{
				MinX: x << p.shift, MinY: y << p.shift,
				MaxX: (x+1)<<p.shift - 1, MaxY: (y+1)<<p.shift - 1,
			}
			return yield(cell, p.cellList[i])
		})
	}
}

// walk calls visit with the position of each cell that holds something and that the area touches,
// by row and then by column, until it returns false.
func (p *Points[K]) walk(area Box, visit func(i int) bool) {
	if area.MinX > area.MaxX || area.MinY > area.MaxY {
		return
	}
	qx0, qy0 := area.MinX>>p.shift, area.MinY>>p.shift
	qx1, qy1 := area.MaxX>>p.shift, area.MaxY>>p.shift
	if int64(qy1)-int64(qy0)+1 <= int64(len(p.cellKeys)) {
		for y := qy0; y <= qy1; y++ {
			last := packCell(qx1, y)
			for i := p.firstCellAtLeast(packCell(qx0, y)); i < len(p.cellKeys) &&
				p.cellKeys[i] <= last; i++ {
				if !visit(i) {
					return
				}
			}
		}
		return
	}
	last := packCell(qx1, qy1)
	for i := p.firstCellAtLeast(packCell(qx0, qy0)); i < len(p.cellKeys) &&
		p.cellKeys[i] <= last; i++ {
		if x, _ := unpackCell(p.cellKeys[i]); x < qx0 || x > qx1 {
			continue
		}
		if !visit(i) {
			return
		}
	}
}

// Clone returns an index that shares nothing with this one.
func (p *Points[K]) Clone() Points[K] {
	total := 0
	for _, list := range p.cellList {
		total += len(list)
	}
	pool := make([]Point[K], 0, total)
	lists := make([][]Point[K], len(p.cellList))
	for i, list := range p.cellList {
		start := len(pool)
		pool = append(pool, list...)
		lists[i] = pool[start:len(pool):len(pool)]
	}
	return Points[K]{
		shift: p.shift, cellKeys: slices.Clone(p.cellKeys), cellList: lists,
		entries: slices.Clone(p.entries),
	}
}

func (p *Points[K]) yieldCell(i int, area Box, yield func(Point[K]) bool) bool {
	for _, point := range p.cellList[i] {
		if point.X >= area.MinX && point.X <= area.MaxX && point.Y >= area.MinY &&
			point.Y <= area.MaxY && !yield(point) {
			return false
		}
	}
	return true
}

func (p *Points[K]) find(key K) (int, bool) {
	return slices.BinarySearchFunc(p.entries, key, comparePoint[K])
}

func (p *Points[K]) firstCellAtLeast(packed uint64) int {
	return sort.Search(len(p.cellKeys), func(i int) bool { return p.cellKeys[i] >= packed })
}

func (p *Points[K]) file(point Point[K]) {
	packed := packCell(point.X>>p.shift, point.Y>>p.shift)
	i := p.firstCellAtLeast(packed)
	if i == len(p.cellKeys) || p.cellKeys[i] != packed {
		p.cellKeys = slices.Insert(p.cellKeys, i, packed)
		p.cellList = slices.Insert(p.cellList, i, nil)
	}
	at, _ := slices.BinarySearchFunc(p.cellList[i], point.Key, comparePoint[K])
	p.cellList[i] = slices.Insert(p.cellList[i], at, point)
}

func (p *Points[K]) unfile(point Point[K]) {
	i := p.firstCellAtLeast(packCell(point.X>>p.shift, point.Y>>p.shift))
	at, found := slices.BinarySearchFunc(p.cellList[i], point.Key, comparePoint[K])
	if !found {
		return
	}
	p.cellList[i] = slices.Delete(p.cellList[i], at, at+1)
	if len(p.cellList[i]) == 0 {
		p.cellKeys = slices.Delete(p.cellKeys, i, i+1)
		p.cellList = slices.Delete(p.cellList, i, i+1)
	}
}

func comparePoint[K cmp.Ordered](point Point[K], key K) int { return cmp.Compare(point.Key, key) }

// packCell makes the number of a cell: the numbers of two cells are in the order of the cells, by
// row and then by column, whatever their sign (the sign bit of each is turned over).
func packCell(x, y int32) uint64 {
	return uint64(uint32(y)^1<<31)<<32 | uint64(uint32(x)^1<<31)
}

// unpackCell reads what packCell made.
func unpackCell(packed uint64) (x, y int32) {
	return int32(uint32(packed) ^ 1<<31), int32(uint32(packed>>32) ^ 1<<31)
}
