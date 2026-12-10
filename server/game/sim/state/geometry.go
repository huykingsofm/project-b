package state

import (
	"math"
	"slices"

	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// Facing is where a body looks: one of sixteen directions, 22.5 degrees apart. 0 is east, and the
// numbers go round clockwise on the screen (the y axis goes down), so 4 is south, 8 west and 12
// north.
type Facing uint8

// FacingSouth is the facing of a body that has not moved or attacked yet.
const FacingSouth Facing = 4

// facingsInTurn is how many facings make a whole turn: a count, not a facing.
const facingsInTurn = 16

// facingTangents are the tangents, times a million, of the angles that cut the first quarter of a
// turn into its four sectors: 11.25, 33.75, 56.25 and 78.75 degrees.
var facingTangents = [...]int64{198912, 668179, 1496606, 5027339}

// FacingOf is the facing of a body that goes from one position to another, and false when they are
// the same position. It uses integers only, so the server and the client give the same facing.
func FacingOf(from, to Vec) (Facing, bool) {
	deltaX, deltaY := int64(to.X)-int64(from.X), int64(to.Y)-int64(from.Y)
	if deltaX == 0 && deltaY == 0 {
		return 0, false
	}
	absoluteX, absoluteY := max(deltaX, -deltaX), max(deltaY, -deltaY)
	sector := 0
	for _, tangent := range facingTangents {
		if absoluteY*1_000_000 >= absoluteX*tangent {
			sector++
		}
	}
	index := sector
	switch {
	case deltaX < 0 && deltaY >= 0:
		index = facingsInTurn/2 - sector
	case deltaX < 0 && deltaY < 0:
		index = facingsInTurn/2 + sector
	case deltaX >= 0 && deltaY < 0:
		index = (facingsInTurn - sector) % facingsInTurn
	}
	return Facing(index), true
}

// DecodeVecs reads what EncodeVecs wrote, of the data version given. It returns an error, and no
// vectors, when the count is more than the bytes that are left could hold.
func DecodeVecs(reader *binary.Reader, version codec.Version) ([]Vec, error) {
	count := reader.Uvarint()
	if err := reader.Err(); err != nil {
		return nil, err
	}
	if count > uint64(reader.Left())/2 { // a vector is at least two bytes
		return nil, binary.ErrShort
	}
	vecs := make([]Vec, 0, count)
	for range count {
		vecs = append(vecs, DecodeVec(reader, version))
	}
	return vecs, reader.Err()
}

// EncodeVecs writes a list of vectors: how many, then each.
func EncodeVecs(writer *binary.Writer, vecs []Vec) {
	writer.Uvarint(uint64(len(vecs)))
	for _, vector := range vecs {
		vector.Encode(writer)
	}
}

// Path is the positions that a body goes through, in order, the last of which is where it ends.
type Path []Vec

// Clone returns a path that shares nothing with this one.
func (path Path) Clone() Path { return slices.Clone(path) }

// Rect is a rectangle of units, both ends included.
type Rect struct{ Min, Max Vec }

// RectCovering returns the smallest rectangle that holds both positions.
func RectCovering(first, vec Vec) Rect {
	return Rect{
		Min: Vec{
			X: min(first.X, vec.X), Y: min(first.Y, vec.Y),
		}, Max: Vec{X: max(first.X, vec.X), Y: max(first.Y, vec.Y)},
	}
}

// Grown returns the rectangle with n more units on every side.
func (rect Rect) Grown(amount int32) Rect {
	return Rect{
		Min: Vec{X: rect.Min.X - amount, Y: rect.Min.Y - amount},
		Max: Vec{X: rect.Max.X + amount, Y: rect.Max.Y + amount},
	}
}

// Intersects reports whether the rectangles share at least one position.
func (rect Rect) Intersects(other Rect) bool {
	return rect.Min.X <= other.Max.X && other.Min.X <= rect.Max.X && rect.Min.Y <= other.Max.Y &&
		other.Min.Y <= rect.Max.Y
}

// Contains reports whether the position is inside the rectangle.
func (rect Rect) Contains(vector Vec) bool {
	return vector.X >= rect.Min.X && vector.X <= rect.Max.X && vector.Y >= rect.Min.Y &&
		vector.Y <= rect.Max.Y
}

// DistanceSquaredFrom is the square of the distance from the position to the nearest unit of the
// rectangle, 0 when the position is inside it. Squares of integers are compared, so no root is
// taken.
func (rect Rect) DistanceSquaredFrom(vector Vec) int64 {
	deltaX := max(int64(rect.Min.X)-int64(vector.X), 0, int64(vector.X)-int64(rect.Max.X))
	deltaY := max(int64(rect.Min.Y)-int64(vector.Y), 0, int64(vector.Y)-int64(rect.Max.Y))
	return deltaX*deltaX + deltaY*deltaY
}

// Vec is a position or a distance, in units. Every position, radius and distance of the simulation
// is in units; only the map knows how it is cut into tiles (package tilemap).
type Vec struct{ X, Y int32 }

// DecodeVec reads what Vec.Encode wrote, of the data version given. A reader that has failed gives
// the zero vector.
func DecodeVec(reader *binary.Reader, version codec.Version) Vec {
	return Vec{X: reader.Int[int32](), Y: reader.Int[int32]()}
}

// Add returns the sum of the two vectors.
func (vector Vec) Add(other Vec) Vec { return Vec{vector.X + other.X, vector.Y + other.Y} }

// Encode writes a vector: its two coordinates.
func (vector Vec) Encode(writer *binary.Writer) {
	writer.Varint(int64(vector.X))
	writer.Varint(int64(vector.Y))
}

// PointAlong is the position `distance` units from `from` on the line toward `toward`, each
// coordinate rounded to the nearest unit with a half rounded up. It takes one square root and
// otherwise adds, multiplies and divides, which every machine and the client do the same way (R9).
// It is `from` when the two positions are the same, since such a line has no direction.
func PointAlong(from, toward Vec, distance int32) Vec {
	deltaX, deltaY := float64(toward.X)-float64(from.X), float64(toward.Y)-float64(from.Y)
	// each product is converted before the sum, so no machine fuses them (R9)
	length := math.Sqrt(float64(deltaX*deltaX) + float64(deltaY*deltaY))
	if length == 0 {
		return from
	}
	return Vec{
		X: from.X + int32(math.Floor(deltaX*float64(distance)/length+0.5)),
		Y: from.Y + int32(math.Floor(deltaY*float64(distance)/length+0.5)),
	}
}
