package state

import (
	"slices"

	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// SpawnerSpec is what the world gives a zonelayer to make a spawner from: a place where monsters of
// a species appear, how many of them at most, and how often one appears when there are fewer. What
// the monster is (its health, its speed, what it does by itself) is in the configuration, which the
// world reads when it makes the spawner. A value (R13).
type SpawnerSpec struct {
	Species Species
	// Center and Radius are the area where a monster appears: a circle, in units
	Center Vec
	Radius int32
	// Max is how many monsters of the spawner live at once, and EveryTicks how often a missing one
	// appears
	Max        int32
	EveryTicks uint64
}

// DecodeSpawnerSpec reads what Encode wrote.
func DecodeSpawnerSpec(r *binary.Reader, version codec.Version) (SpawnerSpec, error) {
	s := SpawnerSpec{
		Species: Species(r.Uint[uint8]()), Center: DecodeVec(r, version), Radius: r.Int[int32](),
		Max: r.Int[int32](), EveryTicks: r.Uvarint(),
	}
	return s, r.Err()
}

// Encode writes the spec.
func (s SpawnerSpec) Encode(w *binary.Writer) {
	w.Uvarint(uint64(s.Species))
	s.Center.Encode(w)
	w.Varint(int64(s.Radius))
	w.Varint(int64(s.Max))
	w.Uvarint(s.EveryTicks)
}

// SpawnerSpecs is a list of specs, which is a value that can be cloned: a command holds one.
type SpawnerSpecs []SpawnerSpec

// Clone returns a list that shares nothing with this one.
func (s SpawnerSpecs) Clone() SpawnerSpecs { return slices.Clone(s) }

// DecodeSpawnerSpecs reads what EncodeSpawnerSpecs wrote.
func DecodeSpawnerSpecs(r *binary.Reader, version codec.Version) (SpawnerSpecs, error) {
	n := r.Uvarint()
	if err := r.Err(); err != nil {
		return nil, err
	}
	if n > uint64(r.Left()) {
		return nil, binary.ErrShort
	}
	if n == 0 {
		return nil, nil
	}
	specs := make(SpawnerSpecs, 0, n)
	for range n {
		spec, err := DecodeSpawnerSpec(r, version)
		if err != nil {
			return nil, err
		}
		specs = append(specs, spec)
	}
	return specs, nil
}

// EncodeSpawnerSpecs writes a list of specs.
func EncodeSpawnerSpecs(w *binary.Writer, specs SpawnerSpecs) {
	w.Uvarint(uint64(len(specs)))
	for _, spec := range specs {
		spec.Encode(w)
	}
}
