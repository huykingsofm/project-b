package state

import (
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// SpawnerPlace is where monsters of a species appear, as the world file says it: a circle of units
// round a center in a zone. How many of them live at once and how often a missing one appears are
// not here, since a file of places holds no configuration (R7). A value (R13).
type SpawnerPlace struct {
	Species Species
	Center  Vec
	Radius  int32
}

// DecodeSpawnerPlace reads what Encode wrote.
func DecodeSpawnerPlace(r *binary.Reader, version codec.Version) (SpawnerPlace, error) {
	place := SpawnerPlace{
		Species: Species(r.Uint[uint8]()), Center: DecodeVec(r, version), Radius: r.Int[int32](),
	}
	return place, r.Err()
}

// Encode writes the place.
func (p SpawnerPlace) Encode(w *binary.Writer) {
	w.Uvarint(uint64(p.Species))
	p.Center.Encode(w)
	w.Varint(int64(p.Radius))
}
