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

// Point is a key with the position it was put at, and a value that goes with it.
type Point[K cmp.Ordered, V any] struct {
	Key   K
	X, Y  int32
	Value V
}

// Points is an index of points on a plane by the cells of a grid: each point is in the one cell
// that holds it, so a query gives each point once, with no look up of its key, and moving a point
// inside its cell changes one entry. It is for what has a position and no size, such as a viewer,
// whose reach is asked for by growing the area by the reach. It is not safe for concurrent use:
// what another goroutine reads is a Clone. The order of what a query gives is a function of the
// points alone: by cell, by row and then by column, and in a cell by key.
type Points[K cmp.Ordered, V any] struct {
	shift    uint
	cellKeys []uint64
	cellList [][]Point[K, V]
	entries  []Point[K, V] // by key, the position of each key
}

// NewPoints makes an empty index of cells that are `cellSize` units wide and high, a power of two.
func NewPoints[K cmp.Ordered, V any](cellSize int32) (Points[K, V], error) {
	if cellSize < 1 || cellSize > maxCellSize || cellSize&(cellSize-1) != 0 {
		return Points[K, V]{}, fmt.Errorf("%w: %d", ErrCellSize, cellSize)
	}
	shift := uint(0)
	for int32(1)<<shift < cellSize {
		shift++
	}
	return Points[K, V]{shift: shift}, nil
}

// Len is how many points are in the index.
func (p *Points[K, V]) Len() int { return len(p.entries) }

// Get is the point of a key, when it is in the index.
func (p *Points[K, V]) Get(key K) (Point[K, V], bool) {
	i, ok := p.find(key)
	if !ok {
		return Point[K, V]{}, false
	}
	return p.entries[i], true
}

// Set puts a key at a position with a value: a key that is in the index is moved, and has the value
// again.
func (p *Points[K, V]) Set(key K, x, y int32, value V) {
	next := Point[K, V]{Key: key, X: x, Y: y, Value: value}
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
		at, _ := slices.BinarySearchFunc(p.cellList[c], key, comparePoint[K, V])
		p.cellList[c][at] = next
		return
	}
	p.unfile(old)
	p.file(next)
}

// Remove takes a key out of the index, and reports whether it was there.
func (p *Points[K, V]) Remove(key K) bool {
	i, ok := p.find(key)
	if !ok {
		return false
	}
	p.unfile(p.entries[i])
	p.entries = slices.Delete(p.entries, i, i+1)
	return true
}

// Cells gives each cell that holds points and that the area touches, by row and then by column: the
// rectangle of positions of the cell, both corners included, and all its points, by key, whether or
// not they are in the area, so a caller takes the whole cell, or none of it, or looks at each
// point. The points are not to be changed or kept, and the index must not change while they are
// read.
func (p *Points[K, V]) Cells(area Box) iter.Seq2[Box, []Point[K, V]] {
	return func(yield func(Box, []Point[K, V]) bool) {
		walkCells(p.cellKeys, p.shift, area, func(i int) bool {
			return yield(cellBox(p.cellKeys[i], p.shift), p.cellList[i])
		})
	}
}

// Clone returns an index that shares nothing with this one.
func (p *Points[K, V]) Clone() Points[K, V] {
	total := 0
	for _, list := range p.cellList {
		total += len(list)
	}
	pool := make([]Point[K, V], 0, total)
	lists := make([][]Point[K, V], len(p.cellList))
	for i, list := range p.cellList {
		start := len(pool)
		pool = append(pool, list...)
		lists[i] = pool[start:len(pool):len(pool)]
	}
	return Points[K, V]{
		shift: p.shift, cellKeys: slices.Clone(p.cellKeys), cellList: lists,
		entries: slices.Clone(p.entries),
	}
}

func (p *Points[K, V]) find(key K) (int, bool) {
	return slices.BinarySearchFunc(p.entries, key, comparePoint[K, V])
}

func (p *Points[K, V]) firstCellAtLeast(packed uint64) int {
	return firstCellAtLeast(p.cellKeys, packed)
}

func (p *Points[K, V]) file(point Point[K, V]) {
	packed := packCell(point.X>>p.shift, point.Y>>p.shift)
	i := p.firstCellAtLeast(packed)
	if i == len(p.cellKeys) || p.cellKeys[i] != packed {
		p.cellKeys = slices.Insert(p.cellKeys, i, packed)
		p.cellList = slices.Insert(p.cellList, i, nil)
	}
	at, _ := slices.BinarySearchFunc(p.cellList[i], point.Key, comparePoint[K, V])
	p.cellList[i] = slices.Insert(p.cellList[i], at, point)
}

func (p *Points[K, V]) unfile(point Point[K, V]) {
	i := p.firstCellAtLeast(packCell(point.X>>p.shift, point.Y>>p.shift))
	at, found := slices.BinarySearchFunc(p.cellList[i], point.Key, comparePoint[K, V])
	if !found {
		return
	}
	p.cellList[i] = slices.Delete(p.cellList[i], at, at+1)
	if len(p.cellList[i]) == 0 {
		p.cellKeys = slices.Delete(p.cellKeys, i, i+1)
		p.cellList = slices.Delete(p.cellList, i, i+1)
	}
}

func comparePoint[K cmp.Ordered, V any](point Point[K, V], key K) int {
	return cmp.Compare(point.Key, key)
}

// walkCells calls visit with the position in cellKeys of each cell that holds something and that
// the area touches, by row and then by column, until it returns false.
func walkCells(cellKeys []uint64, shift uint, area Box, visit func(i int) bool) {
	if area.MinX > area.MaxX || area.MinY > area.MaxY {
		return
	}
	qx0, qy0 := area.MinX>>shift, area.MinY>>shift
	qx1, qy1 := area.MaxX>>shift, area.MaxY>>shift
	if int64(qy1)-int64(qy0)+1 <= int64(len(cellKeys)) {
		for y := qy0; y <= qy1; y++ {
			last := packCell(qx1, y)
			for i := firstCellAtLeast(cellKeys, packCell(qx0, y)); i < len(cellKeys) &&
				cellKeys[i] <= last; i++ {
				if !visit(i) {
					return
				}
			}
		}
		return
	}
	last := packCell(qx1, qy1)
	for i := firstCellAtLeast(cellKeys, packCell(qx0, qy0)); i < len(cellKeys) &&
		cellKeys[i] <= last; i++ {
		if x, _ := unpackCell(cellKeys[i]); x < qx0 || x > qx1 {
			continue
		}
		if !visit(i) {
			return
		}
	}
}

// firstCellAtLeast is the position in cellKeys of the first cell whose number is packed or more.
func firstCellAtLeast(cellKeys []uint64, packed uint64) int {
	return sort.Search(len(cellKeys), func(i int) bool { return cellKeys[i] >= packed })
}

// cellBox is the rectangle of positions of the cell of the number, both corners included.
func cellBox(packed uint64, shift uint) Box {
	x, y := unpackCell(packed)
	return Box{MinX: x << shift, MinY: y << shift, MaxX: (x+1)<<shift - 1, MaxY: (y+1)<<shift - 1}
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
