package state

import (
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// TownsfolkSpec is a townsfolk that every zonelayer of a zone has from when it is made: the word
// of its role, which is its name, its look, and its way, at whose first point it stands.
type TownsfolkSpec struct {
	Name   string
	LookID LookID
	Way    Way
}

// Clone returns a townsfolk that shares no point of its way with this one.
func (spec TownsfolkSpec) Clone() TownsfolkSpec {
	spec.Way = spec.Way.Clone()
	return spec
}

// EncodeTownsfolkSpecs writes a list of townsfolk: how many, then each.
func EncodeTownsfolkSpecs(writer *binary.Writer, specs []TownsfolkSpec) {
	writer.Uvarint(uint64(len(specs)))
	for _, spec := range specs {
		writer.String(spec.Name)
		writer.Uvarint(uint64(spec.LookID))
		spec.Way.Encode(writer)
	}
}

// DecodeTownsfolkSpecs reads what EncodeTownsfolkSpecs wrote, of the data version given.
func DecodeTownsfolkSpecs(reader *binary.Reader, version codec.Version) ([]TownsfolkSpec, error) {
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
	specs := make([]TownsfolkSpec, 0, count)
	for range count {
		spec := TownsfolkSpec{Name: reader.String(), LookID: reader.Uint[LookID]()}
		way, err := DecodeWay(reader, version)
		if err != nil {
			return nil, err
		}
		spec.Way = way
		specs = append(specs, spec)
	}
	return specs, reader.Err()
}

// CloneTownsfolkSpecs returns a list that shares nothing with the one given.
func CloneTownsfolkSpecs(specs []TownsfolkSpec) []TownsfolkSpec {
	if specs == nil {
		return nil
	}
	clone := make([]TownsfolkSpec, len(specs))
	for index, spec := range specs {
		clone[index] = spec.Clone()
	}
	return clone
}
