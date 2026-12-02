package state

import (
	"slices"

	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// SpawnerPlace is where monsters of a species appear, as a map says it: a circle of units round a
// center. How many of them live at once and how often a missing one appears are not here, since a
// map holds places and no configuration (R7). A value (R13).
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

// SpawnerPlaces is a list of places, which is a value that can be cloned: a command holds one.
type SpawnerPlaces []SpawnerPlace

// DecodeSpawnerPlaces reads what SpawnerPlaces.Encode wrote.
func DecodeSpawnerPlaces(r *binary.Reader, version codec.Version) (SpawnerPlaces, error) {
	count := r.Uvarint()
	if err := r.Err(); err != nil {
		return nil, err
	}
	if count > uint64(r.Left()) {
		return nil, binary.ErrShort
	}
	if count == 0 {
		return nil, nil
	}
	places := make(SpawnerPlaces, 0, count)
	for range count {
		place, err := DecodeSpawnerPlace(r, version)
		if err != nil {
			return nil, err
		}
		places = append(places, place)
	}
	return places, nil
}

// Clone returns a list that shares nothing with this one.
func (p SpawnerPlaces) Clone() SpawnerPlaces { return slices.Clone(p) }

// Encode writes the list of places.
func (p SpawnerPlaces) Encode(w *binary.Writer) {
	w.Uvarint(uint64(len(p)))
	for _, place := range p {
		place.Encode(w)
	}
}
