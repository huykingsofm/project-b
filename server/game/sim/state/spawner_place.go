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
func DecodeSpawnerPlace(reader *binary.Reader, version codec.Version) (SpawnerPlace, error) {
	place := SpawnerPlace{
		Species: Species(
			reader.Uint[uint8](),
		), Center: DecodeVec(reader, version), Radius: reader.Int[int32](),
	}
	return place, reader.Err()
}

// Encode writes the place.
func (spawnerPlace SpawnerPlace) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(spawnerPlace.Species))
	spawnerPlace.Center.Encode(writer)
	writer.Varint(int64(spawnerPlace.Radius))
}
