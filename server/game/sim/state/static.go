package state

import (
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// CellOffset is a cell of the collision of a static entity, counted from the cell that its origin
// is in: dx cells to the east and dy cells to the south.
type CellOffset struct{ DX, DY uint16 }

// StaticSpec is a static entity that a zone puts on its map when a zonelayer is made: its type,
// where its origin is, its size in cells and the cells that it blocks. The collision is shared by
// every copy and never changed in place.
type StaticSpec struct {
	TypeID StaticTypeID
	Origin Vec
	Width  uint16
	Height uint16
	// Scale is how big the picture of the entity is drawn, in thousandths of its size: 1000 is its
	// size. It does not change what the entity blocks.
	Scale     uint16
	Collision []CellOffset
	// Visibility says who is told of the entity. The world file gives it from the type of the
	// entity (seen by all, unless the type says otherwise).
	Visibility Visibility
}

// Clone returns a copy of the spec that shares no collision with it.
func (s StaticSpec) Clone() StaticSpec {
	s.Collision = append([]CellOffset(nil), s.Collision...)
	return s
}

// Encode writes the spec.
func (s StaticSpec) Encode(w *binary.Writer) {
	w.Uvarint(uint64(s.TypeID))
	s.Origin.Encode(w)
	w.Uvarint(uint64(s.Width))
	w.Uvarint(uint64(s.Height))
	w.Uvarint(uint64(s.Scale))
	w.Uvarint(uint64(s.Visibility))
	w.Uvarint(uint64(len(s.Collision)))
	for _, o := range s.Collision {
		w.Uvarint(uint64(o.DX))
		w.Uvarint(uint64(o.DY))
	}
}

// DecodeStaticSpec reads what StaticSpec.Encode wrote.
func DecodeStaticSpec(r *binary.Reader, version codec.Version) (StaticSpec, error) {
	s := StaticSpec{
		TypeID: StaticTypeID(r.Uvarint()), Origin: DecodeVec(r, version),
		Width: uint16(r.Uvarint()), Height: uint16(r.Uvarint()), Scale: uint16(r.Uvarint()),
		Visibility: Visibility(r.Uvarint()),
	}
	n := r.Uvarint()
	if err := r.Err(); err != nil {
		return StaticSpec{}, err
	}
	if n > uint64(r.Left()) {
		return StaticSpec{}, binary.ErrShort
	}
	if n > 0 {
		s.Collision = make([]CellOffset, 0, n)
	}
	for range n {
		s.Collision = append(s.Collision, CellOffset{
			DX: uint16(r.Uvarint()), DY: uint16(r.Uvarint()),
		})
	}
	return s, r.Err()
}

// EncodeStaticSpecs writes how many specs there are and then each.
func EncodeStaticSpecs(w *binary.Writer, specs []StaticSpec) {
	w.Uvarint(uint64(len(specs)))
	for _, s := range specs {
		s.Encode(w)
	}
}

// DecodeStaticSpecs reads what EncodeStaticSpecs wrote.
func DecodeStaticSpecs(r *binary.Reader, version codec.Version) ([]StaticSpec, error) {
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
	specs := make([]StaticSpec, 0, n)
	for range n {
		s, err := DecodeStaticSpec(r, version)
		if err != nil {
			return nil, err
		}
		specs = append(specs, s)
	}
	return specs, nil
}

// CloneStaticSpecs returns a copy of the list of specs: the collision of each is shared, since it
// is never changed in place.
func CloneStaticSpecs(specs []StaticSpec) []StaticSpec {
	if specs == nil {
		return nil
	}
	return append([]StaticSpec(nil), specs...)
}
