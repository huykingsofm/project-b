package spatialgrid

import (
	"cmp"
	"fmt"
	"iter"
	"slices"
)

// BoxEntry is a box of a key, filed in a cell that the box touches.
type BoxEntry[K cmp.Ordered] struct {
	Key K
	Box Box
}

// Boxes is an index of keys, each with the boxes that it covers, by the cells of a grid: each box
// is filed in every cell that it touches, so a thing of any size and any shape is found from any
// cell that a part of it is in. It is for what is seen by its whole shape, which a few boxes cover.
// It is not safe for concurrent use: what another goroutine reads is a Clone. The order of what a
// query gives is a function of the boxes alone: by cell, by row and then by column, and in a cell
// by key and then by the order of the boxes of the key.
type Boxes[K cmp.Ordered] struct {
	shift    uint
	cellKeys []uint64
	cellList [][]BoxEntry[K]
	entries  []boxesOfKey[K] // by key, the boxes of each key
}

// NewBoxes makes an empty index of cells that are `cellSize` units wide and high, a power of two.
func NewBoxes[K cmp.Ordered](cellSize int32) (Boxes[K], error) {
	if cellSize < 1 || cellSize > maxCellSize || cellSize&(cellSize-1) != 0 {
		return Boxes[K]{}, fmt.Errorf("%w: %d", ErrCellSize, cellSize)
	}
	shift := uint(0)
	for int32(1)<<shift < cellSize {
		shift++
	}
	return Boxes[K]{shift: shift}, nil
}

// Len is how many keys are in the index.
func (b *Boxes[K]) Len() int { return len(b.entries) }

// Get is the boxes of a key, when it is in the index. They are not to be changed.
func (b *Boxes[K]) Get(key K) ([]Box, bool) {
	i, ok := b.find(key)
	if !ok {
		return nil, false
	}
	return b.entries[i].boxes, true
}

// Set gives a key the boxes, in place of the ones it had: a key with no box is taken out. The index
// keeps a copy of the boxes.
func (b *Boxes[K]) Set(key K, boxes []Box) {
	if b.moveWithinCells(key, boxes) {
		return
	}
	b.Remove(key)
	if len(boxes) == 0 {
		return
	}
	kept := slices.Clone(boxes)
	i, _ := b.find(key)
	b.entries = slices.Insert(b.entries, i, boxesOfKey[K]{key: key, boxes: kept})
	for _, box := range kept {
		b.file(key, box)
	}
}

// moveWithinCells gives a key that is in the index the boxes in place of the ones it had, when each
// new box touches the cells that the box it replaces touched: what a small move is, and which
// changes the boxes where they are filed and nothing else. It reports false, and changes nothing,
// when the boxes do not keep their cells.
func (b *Boxes[K]) moveWithinCells(key K, boxes []Box) bool {
	i, ok := b.find(key)
	if !ok || len(boxes) != len(b.entries[i].boxes) {
		return false
	}
	kept := b.entries[i].boxes
	for index, box := range boxes {
		if b.cellsOf(box) != b.cellsOf(kept[index]) {
			return false
		}
	}
	for index, box := range boxes {
		if box != kept[index] {
			b.refile(key, kept[index], box)
			kept[index] = box
		}
	}
	return true
}

// cellsOf is the range of cells that the box touches, as a box of cell numbers.
func (b *Boxes[K]) cellsOf(box Box) Box {
	return Box{
		MinX: box.MinX >> b.shift, MinY: box.MinY >> b.shift,
		MaxX: box.MaxX >> b.shift, MaxY: box.MaxY >> b.shift,
	}
}

// refile puts the box `to` of the key where its box `from` is filed, in every cell that both touch.
func (b *Boxes[K]) refile(key K, from, to Box) {
	for y := from.MinY >> b.shift; y <= from.MaxY>>b.shift; y++ {
		for x := from.MinX >> b.shift; x <= from.MaxX>>b.shift; x++ {
			i := b.firstCellAtLeast(packCell(x, y))
			at := slices.IndexFunc(b.cellList[i], func(entry BoxEntry[K]) bool {
				return entry.Key == key && entry.Box == from
			})
			b.cellList[i][at].Box = to
		}
	}
}

// Remove takes a key out of the index, and reports whether it was there.
func (b *Boxes[K]) Remove(key K) bool {
	i, ok := b.find(key)
	if !ok {
		return false
	}
	for _, box := range b.entries[i].boxes {
		b.unfile(key, box)
	}
	b.entries = slices.Delete(b.entries, i, i+1)
	return true
}

// Cells gives each cell that holds boxes and that the area touches, by row and then by column: the
// rectangle of positions of the cell, both corners included, and all the boxes filed in it, by key,
// whether or not they are in the area. A key whose boxes touch several cells is given in each, so a
// caller that wants each key once keeps the ones it took. The entries are not to be changed or
// kept, and the index must not change while they are read.
func (b *Boxes[K]) Cells(area Box) iter.Seq2[Box, []BoxEntry[K]] {
	return func(yield func(Box, []BoxEntry[K]) bool) {
		walkCells(b.cellKeys, b.shift, area, func(i int) bool {
			return yield(cellBox(b.cellKeys[i], b.shift), b.cellList[i])
		})
	}
}

// Clone returns an index that shares nothing with this one.
func (b *Boxes[K]) Clone() Boxes[K] {
	lists := make([][]BoxEntry[K], len(b.cellList))
	for i, list := range b.cellList {
		lists[i] = slices.Clone(list)
	}
	entries := make([]boxesOfKey[K], len(b.entries))
	for i, entry := range b.entries {
		entries[i] = entry.Clone()
	}
	return Boxes[K]{
		shift: b.shift, cellKeys: slices.Clone(b.cellKeys), cellList: lists, entries: entries,
	}
}

func (b *Boxes[K]) find(key K) (int, bool) {
	return slices.BinarySearchFunc(b.entries, key, func(entry boxesOfKey[K], key K) int {
		return cmp.Compare(entry.key, key)
	})
}

func (b *Boxes[K]) firstCellAtLeast(packed uint64) int {
	return firstCellAtLeast(b.cellKeys, packed)
}

// file puts the box of the key in every cell that it touches, after the boxes of keys before it.
func (b *Boxes[K]) file(key K, box Box) {
	for y := box.MinY >> b.shift; y <= box.MaxY>>b.shift; y++ {
		for x := box.MinX >> b.shift; x <= box.MaxX>>b.shift; x++ {
			packed := packCell(x, y)
			i := b.firstCellAtLeast(packed)
			if i == len(b.cellKeys) || b.cellKeys[i] != packed {
				b.cellKeys = slices.Insert(b.cellKeys, i, packed)
				b.cellList = slices.Insert(b.cellList, i, nil)
			}
			list := b.cellList[i]
			at := len(list)
			for at > 0 && list[at-1].Key > key {
				at--
			}
			b.cellList[i] = slices.Insert(list, at, BoxEntry[K]{Key: key, Box: box})
		}
	}
}

// unfile takes the box of the key out of every cell that it touches.
func (b *Boxes[K]) unfile(key K, box Box) {
	for y := box.MinY >> b.shift; y <= box.MaxY>>b.shift; y++ {
		for x := box.MinX >> b.shift; x <= box.MaxX>>b.shift; x++ {
			i := b.firstCellAtLeast(packCell(x, y))
			if i == len(b.cellKeys) || b.cellKeys[i] != packCell(x, y) {
				continue
			}
			at := slices.IndexFunc(b.cellList[i], func(entry BoxEntry[K]) bool {
				return entry.Key == key && entry.Box == box
			})
			if at < 0 {
				continue
			}
			b.cellList[i] = slices.Delete(b.cellList[i], at, at+1)
			if len(b.cellList[i]) == 0 {
				b.cellKeys = slices.Delete(b.cellKeys, i, i+1)
				b.cellList = slices.Delete(b.cellList, i, i+1)
			}
		}
	}
}

// boxesOfKey is a key and the boxes it covers.
type boxesOfKey[K cmp.Ordered] struct {
	key   K
	boxes []Box
}

// Clone returns a copy that shares nothing with the entry.
func (entry boxesOfKey[K]) Clone() boxesOfKey[K] {
	return boxesOfKey[K]{key: entry.key, boxes: slices.Clone(entry.boxes)}
}
