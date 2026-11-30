// Package tilemaptest makes maps for tests.
package tilemaptest

import (
	"testing"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
)

// New is tilemap.New that fails the test when the map is not well formed.
func New(
	t testing.TB,
	cols,
	rows int32,
	spawn state.Vec,
	walls []tilemap.Cell,
) *tilemap.TileMap {
	t.Helper()
	m, err := tilemap.New(cols, rows, spawn, walls)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// Block is the cells of a block of walls that starts at the cell (x, y) and is w cells wide and h
// cells high.
func Block(x, y, w, h int32) []tilemap.Cell {
	cells := make([]tilemap.Cell, 0, w*h)
	for cy := y; cy < y+h; cy++ {
		for cx := x; cx < x+w; cx++ {
			cells = append(cells, tilemap.Cell{X: cx, Y: cy})
		}
	}
	return cells
}

// Join is the cells of several blocks of walls together.
func Join(blocks ...[]tilemap.Cell) []tilemap.Cell {
	var cells []tilemap.Cell
	for _, block := range blocks {
		cells = append(cells, block...)
	}
	return cells
}

// Offsets is the collision of a static entity that blocks every cell of its rectangle of w by h
// cells.
func Offsets(w, h uint16) []state.CellOffset {
	offsets := make([]state.CellOffset, 0, int(w)*int(h))
	for dy := range h {
		for dx := range w {
			offsets = append(offsets, state.CellOffset{DX: dx, DY: dy})
		}
	}
	return offsets
}
