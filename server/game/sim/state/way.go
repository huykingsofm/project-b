package state

import (
	"slices"

	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// Way is the way that a townsfolk walks, again and again: its points, in units, from the first to
// the last and back. Next is the point that it walks to next, and Backward says that it goes
// toward the first point. A way of one point (or none) stands the character where it is, facing
// Facing.
type Way struct {
	Points   []Vec
	Next     uint32
	Backward bool
	Facing   Facing
}

// DecodeWay reads what Encode wrote, of the data version given.
func DecodeWay(reader *binary.Reader, version codec.Version) (Way, error) {
	points, err := DecodeVecs(reader, version)
	if err != nil {
		return Way{}, err
	}
	if len(points) == 0 {
		points = nil // a way that was written with no point comes back as it was made
	}
	way := Way{
		Points: points, Next: reader.Uint[uint32](), Backward: reader.Bool(),
		Facing: Facing(reader.Uint8()),
	}
	return way, reader.Err()
}

// Walks says whether the way has two points or more, so that the character walks it.
func (way Way) Walks() bool { return len(way.Points) >= 2 }

// Advanced is the way with the point after the next one as the next: at an end it turns back.
func (way Way) Advanced() Way {
	last := uint32(len(way.Points) - 1)
	switch {
	case !way.Walks():
		return way
	case way.Backward && way.Next == 0, !way.Backward && way.Next == last:
		way.Backward = !way.Backward
	}
	if way.Backward {
		way.Next--
	} else {
		way.Next++
	}
	return way
}

// Clone returns a way that shares no points with this one.
func (way Way) Clone() Way {
	way.Points = slices.Clone(way.Points)
	return way
}

// Encode writes the way.
func (way Way) Encode(writer *binary.Writer) {
	EncodeVecs(writer, way.Points)
	writer.Uvarint(uint64(way.Next))
	writer.Bool(way.Backward)
	writer.Uint8(uint8(way.Facing))
}
