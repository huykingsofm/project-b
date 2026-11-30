package state

// CellRef is a cell of the grid that a zonelayer files its entities in, as the numbers of the
// column and the row: not a position in units. The grid and the size of its cells are the
// zonelayer's; the cell is also what a viewer is told about, so the delivery names the channels of
// a zonelayer by it.
type CellRef struct{ X, Y int32 }

// Pack makes one number of the cell, which a tag and the key of a channel hold.
func (c CellRef) Pack() uint64 { return uint64(uint32(c.X))<<32 | uint64(uint32(c.Y)) }

// UnpackCellRef reads what Pack wrote.
func UnpackCellRef(packed uint64) CellRef {
	return CellRef{X: int32(uint32(packed >> 32)), Y: int32(uint32(packed))}
}
