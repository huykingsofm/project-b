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
func DecodeSpawnerSpec(r *binary.Reader, version codec.Version) (SpawnerSpec, error) {
	place, err := DecodeSpawnerPlace(r, version)
	if err != nil {
		return SpawnerSpec{}, err
	}
	spec := SpawnerSpec{
		SpawnerPlace: place, MaxAlive: r.Int[int32](), RefillEveryTicks: r.Uvarint(),
	}
	return spec, r.Err()
}

// Encode writes the spec.
func (s SpawnerSpec) Encode(w *binary.Writer) {
	s.SpawnerPlace.Encode(w)
	w.Varint(int64(s.MaxAlive))
	w.Uvarint(s.RefillEveryTicks)
}
