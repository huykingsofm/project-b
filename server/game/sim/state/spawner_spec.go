package state

import (
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// SpawnerSpec is what the world gives a zonelayer to make a spawner from: the place where monsters
// of a species appear, which a map says, how many of them live at once at most, and how many ticks
// pass between one that appears and the next when there are fewer, which the configuration says.
// What the monster is (its health, its speed, what it does by itself) is in the configuration too.
// A value (R13).
type SpawnerSpec struct {
	SpawnerPlace
	MaxAlive         int32
	RefillEveryTicks uint64
}

// DecodeSpawnerSpec reads what Encode wrote.
func DecodeSpawnerSpec(reader *binary.Reader, version codec.Version) (SpawnerSpec, error) {
	place, err := DecodeSpawnerPlace(reader, version)
	if err != nil {
		return SpawnerSpec{}, err
	}
	spec := SpawnerSpec{
		SpawnerPlace: place, MaxAlive: reader.Int[int32](), RefillEveryTicks: reader.Uvarint(),
	}
	return spec, reader.Err()
}

// Encode writes the spec.
func (spawnerSpec SpawnerSpec) Encode(writer *binary.Writer) {
	spawnerSpec.SpawnerPlace.Encode(writer)
	writer.Varint(int64(spawnerSpec.MaxAlive))
	writer.Uvarint(spawnerSpec.RefillEveryTicks)
}
