package worldfile

import (
	"fmt"

	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
)

// The shapes of the footprint of a type of static entity.
const (
	shapeRect    = "rect"
	shapeEllipse = "ellipse"
	// shapeNone is a rectangle that blocks nothing: a thing that is walked through, or over
	shapeNone = "none"
)

// footprintCells works out the cells that a shape of width by depth units, at the scale (in
// thousandths) and with its top left corner at the origin, blocks: the rectangle takes every cell
// that it touches, and the ellipse every cell that it touches too, which is the cell whose nearest
// point to the middle of the ellipse is in it. It returns the size, in cells, of the rectangle of
// the cells that it starts at, and the cells that are blocked counted from that one. It uses
// integers only, so the same file makes the same world on every machine.
func footprintCells(
	shape string, width, depth, scale int32, origin state.Vec,
) (cellsWide, cellsHigh uint16, offsets []state.CellOffset, err error) {
	w := max(1, roundDiv(int64(width)*int64(scale), 1000))
	d := max(1, roundDiv(int64(depth)*int64(scale), 1000))
	cell := int64(tilemap.CellSize)
	ox, oy := int64(origin.X), int64(origin.Y)
	first := tilemap.CellOf(origin)
	last := tilemap.CellOf(state.Vec{X: int32(ox + w - 1), Y: int32(oy + d - 1)})
	wide, high := int64(last.X-first.X)+1, int64(last.Y-first.Y)+1
	if wide > 0xffff || high > 0xffff {
		return 0, 0, nil, fmt.Errorf("a footprint of %d by %d cells is too big", wide, high)
	}
	for cy := first.Y; cy <= last.Y; cy++ {
		for cx := first.X; cx <= last.X; cx++ {
			if shape == shapeNone {
				continue
			}
			if shape == shapeEllipse && !ellipseTouches(ox, oy, w, d, int64(cx), int64(cy), cell) {
				continue
			}
			offsets = append(offsets, state.CellOffset{
				DX: uint16(cx - first.X), DY: uint16(cy - first.Y),
			})
		}
	}
	return uint16(wide), uint16(high), offsets, nil
}

// ellipseTouches says whether the cell (cx, cy) touches the ellipse of w by d units whose
// rectangle starts at (ox, oy): whether the point of the cell that is nearest to the middle of the
// ellipse is in it. The coordinates are doubled, so that the middle is a whole number.
func ellipseTouches(ox, oy, w, d, cx, cy, cell int64) bool {
	px, py := 2*ox+w, 2*oy+d
	nx := min(max(px, 2*cx*cell), 2*(cx+1)*cell)
	ny := min(max(py, 2*cy*cell), 2*(cy+1)*cell)
	dx, dy := nx-px, ny-py
	return dx*dx*d*d+dy*dy*w*w <= w*w*d*d
}

// roundDiv divides and rounds to the nearest whole number, halves up, for a positive divisor.
func roundDiv(a, b int64) int64 { return (a + b/2) / b }
