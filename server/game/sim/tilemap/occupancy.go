package tilemap

// Occupancy counts, for each cell of a map, the things that stand on it and block it besides the
// walls: the static entities of a zonelayer. It is a value of the zonelayer, which changes it as
// they come, go and move; a body walks on the map with it (TileMap.WithOccupancy).
type Occupancy struct {
	cols, rows int32
	counts     []uint8
}

// NewOccupancy makes the occupancy of a map of cols by rows cells, with nothing on it.
func NewOccupancy(cols, rows int32) *Occupancy {
	return &Occupancy{cols: cols, rows: rows, counts: make([]uint8, int(cols)*int(rows))}
}

// Clone returns a copy that shares nothing with the occupancy.
func (occupancy *Occupancy) Clone() *Occupancy {
	if occupancy == nil {
		return nil
	}
	return &Occupancy{cols: occupancy.cols, rows: occupancy.rows,
		counts: append([]uint8(nil), occupancy.counts...)}
}

// Size is the size of the map that the occupancy is of, in cells.
func (occupancy *Occupancy) Size() (cols, rows int32) { return occupancy.cols, occupancy.rows }

// Blocked reports whether a thing stands on the cell and blocks it. It is false for a cell that is
// not on the map, and for no occupancy at all.
func (occupancy *Occupancy) Blocked(cell Cell) bool {
	if occupancy == nil || cell.X < 0 || cell.Y < 0 || cell.X >= occupancy.cols ||
		cell.Y >= occupancy.rows {
		return false
	}
	return occupancy.counts[int(cell.Y)*int(occupancy.cols)+int(cell.X)] > 0
}

// Add puts one more thing on each of the cells, and takes one away with a negative by. A cell that
// is not on the map is left out.
func (occupancy *Occupancy) Add(cells func(yield func(Cell) bool), by int) {
	cells(func(c Cell) bool {
		if c.X < 0 || c.Y < 0 || c.X >= occupancy.cols || c.Y >= occupancy.rows {
			return true
		}
		i := int(c.Y)*int(occupancy.cols) + int(c.X)
		occupancy.counts[i] = uint8(int(occupancy.counts[i]) + by)
		return true
	})
}
