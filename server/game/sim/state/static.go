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
func (staticSpec StaticSpec) Clone() StaticSpec {
	staticSpec.Collision = append([]CellOffset(nil), staticSpec.Collision...)
	return staticSpec
}

// Encode writes the spec.
func (staticSpec StaticSpec) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(staticSpec.TypeID))
	staticSpec.Origin.Encode(writer)
	writer.Uvarint(uint64(staticSpec.Width))
	writer.Uvarint(uint64(staticSpec.Height))
	writer.Uvarint(uint64(staticSpec.Scale))
	writer.Uvarint(uint64(staticSpec.Visibility))
	writer.Uvarint(uint64(len(staticSpec.Collision)))
	for _, offset := range staticSpec.Collision {
		writer.Uvarint(uint64(offset.DX))
		writer.Uvarint(uint64(offset.DY))
	}
}

// DecodeStaticSpec reads what StaticSpec.Encode wrote.
func DecodeStaticSpec(reader *binary.Reader, version codec.Version) (StaticSpec, error) {
	staticSpec := StaticSpec{
		TypeID: StaticTypeID(reader.Uvarint()), Origin: DecodeVec(reader, version),
		Width: uint16(
			reader.Uvarint(),
		), Height: uint16(reader.Uvarint()), Scale: uint16(reader.Uvarint()),
		Visibility: Visibility(reader.Uvarint()),
	}
	count := reader.Uvarint()
	if err := reader.Err(); err != nil {
		return StaticSpec{}, err
	}
	if count > uint64(reader.Left()) {
		return StaticSpec{}, binary.ErrShort
	}
	if count > 0 {
		staticSpec.Collision = make([]CellOffset, 0, count)
	}
	for range count {
		staticSpec.Collision = append(staticSpec.Collision, CellOffset{
			DX: uint16(reader.Uvarint()), DY: uint16(reader.Uvarint()),
		})
	}
	return staticSpec, reader.Err()
}

// EncodeStaticSpecs writes how many specs there are and then each.
func EncodeStaticSpecs(writer *binary.Writer, specs []StaticSpec) {
	writer.Uvarint(uint64(len(specs)))
	for _, spec := range specs {
		spec.Encode(writer)
	}
}

// DecodeStaticSpecs reads what EncodeStaticSpecs wrote.
func DecodeStaticSpecs(reader *binary.Reader, version codec.Version) ([]StaticSpec, error) {
	count := reader.Uvarint()
	if err := reader.Err(); err != nil {
		return nil, err
	}
	if count > uint64(reader.Left()) {
		return nil, binary.ErrShort
	}
	if count == 0 {
		return nil, nil
	}
	specs := make([]StaticSpec, 0, count)
	for range count {
		staticSpec, err := DecodeStaticSpec(reader, version)
		if err != nil {
			return nil, err
		}
		specs = append(specs, staticSpec)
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
