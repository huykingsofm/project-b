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
func (o *Occupancy) Clone() *Occupancy {
	if o == nil {
		return nil
	}
	return &Occupancy{cols: o.cols, rows: o.rows, counts: append([]uint8(nil), o.counts...)}
}

// Size is the size of the map that the occupancy is of, in cells.
func (o *Occupancy) Size() (cols, rows int32) { return o.cols, o.rows }

// Blocked reports whether a thing stands on the cell and blocks it. It is false for a cell that is
// not on the map, and for no occupancy at all.
func (o *Occupancy) Blocked(c Cell) bool {
	if o == nil || c.X < 0 || c.Y < 0 || c.X >= o.cols || c.Y >= o.rows {
		return false
	}
	return o.counts[int(c.Y)*int(o.cols)+int(c.X)] > 0
}

// Add puts one more thing on each of the cells, and takes one away with a negative by. A cell that
// is not on the map is left out.
func (o *Occupancy) Add(cells func(yield func(Cell) bool), by int) {
	cells(func(c Cell) bool {
		if c.X < 0 || c.Y < 0 || c.X >= o.cols || c.Y >= o.rows {
			return true
		}
		i := int(c.Y)*int(o.cols) + int(c.X)
		o.counts[i] = uint8(int(o.counts[i]) + by)
		return true
	})
}
