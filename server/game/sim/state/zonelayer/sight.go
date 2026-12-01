package zonelayer

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// MaxSightUnits is the farthest that a character sees, in units: the cells of a subscription are as
// many as the square of the sight, so a sight that is not bounded would be a connection that holds
// millions of channels. 8,192 units is 32 cells each way, wider than a map of 6,400 units from any
// cell of it.
const MaxSightUnits int32 = 8192

// sightAnchorDistance is how many cells a viewer goes from the cell its subscription is centred on
// before the subscription is centred on the cell that it is in.
const sightAnchorDistance int32 = 2

// gridShift is the number of bits that a position is shifted by to find its cell of the grid.
const gridShift = 8

// CellOf is the cell of the grid that a position is in.
func CellOf(v state.Vec) state.CellRef {
	return state.CellRef{X: v.X >> gridShift, Y: v.Y >> gridShift}
}

// CellArea is the rectangle of positions of a cell of the grid, both corners included.
func CellArea(c state.CellRef) state.Rect {
	x, y := c.X<<gridShift, c.Y<<gridShift
	return state.Rect{
		Min: state.Vec{X: x, Y: y},
		Max: state.Vec{X: x + GridCellUnits - 1, Y: y + GridCellUnits - 1},
	}
}

// CellsOfArea is the cells of the grid that the area touches, by row and then by column.
func CellsOfArea(area state.Rect) []state.CellRef {
	low, high := CellOf(area.Min), CellOf(area.Max)
	cells := make([]state.CellRef, 0, int(high.X-low.X+1)*int(high.Y-low.Y+1))
	for y := low.Y; y <= high.Y; y++ {
		for x := low.X; x <= high.X; x++ {
			cells = append(cells, state.CellRef{X: x, Y: y})
		}
	}
	return cells
}

// SightRadiusInCells is how many cells from the cell that a subscription is centred on it reaches,
// for a viewer that sees `sight` units: the cells that its sight reaches from where it is, which is
// at most the distance that the subscription is kept from the viewer, plus one more.
func SightRadiusInCells(sight int32) int32 {
	reached := (min(max(sight, 0), MaxSightUnits) + GridCellUnits - 1) / GridCellUnits
	return reached + sightAnchorDistance - 1
}

// SightArea is the rectangle of the cells that a viewer that sees `sight` units subscribes to when
// the subscription is centred on the cell: all the cells within SightRadiusInCells of it.
func SightArea(anchor state.CellRef, sight int32) state.Rect {
	k := SightRadiusInCells(sight)
	return state.Rect{
		Min: CellArea(state.CellRef{X: anchor.X - k, Y: anchor.Y - k}).Min,
		Max: CellArea(state.CellRef{X: anchor.X + k, Y: anchor.Y + k}).Max,
	}
}

// NextSightAnchor is the cell that the subscription of a viewer in the cell `at` is centred on,
// when it was centred on `anchor`: the same until the viewer is two cells or more from it, and then
// the cell the viewer is in.
func NextSightAnchor(anchor, at state.CellRef) state.CellRef {
	if abs32(at.X-anchor.X) >= sightAnchorDistance || abs32(at.Y-anchor.Y) >= sightAnchorDistance {
		return at
	}
	return anchor
}

func abs32(n int32) int32 { return max(n, -n) }
