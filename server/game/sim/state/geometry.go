package state

import (
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
	"slices"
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
	dx, dy := int64(to.X)-int64(from.X), int64(to.Y)-int64(from.Y)
	if dx == 0 && dy == 0 {
		return 0, false
	}
	ax, ay := max(dx, -dx), max(dy, -dy)
	sector := 0
	for _, tangent := range facingTangents {
		if ay*1_000_000 >= ax*tangent {
			sector++
		}
	}
	index := sector
	switch {
	case dx < 0 && dy >= 0:
		index = facingsInTurn/2 - sector
	case dx < 0 && dy < 0:
		index = facingsInTurn/2 + sector
	case dx >= 0 && dy < 0:
		index = (facingsInTurn - sector) % facingsInTurn
	}
	return Facing(index), true
}

// DecodeVecs reads what EncodeVecs wrote, of the data version given. It returns an error, and no
// vectors, when the count is more than the bytes that are left could hold.
func DecodeVecs(r *binary.Reader, version codec.Version) ([]Vec, error) {
	n := r.Uvarint()
	if err := r.Err(); err != nil {
		return nil, err
	}
	if n > uint64(r.Left())/2 { // a vector is at least two bytes
		return nil, binary.ErrShort
	}
	vecs := make([]Vec, 0, n)
	for range n {
		vecs = append(vecs, DecodeVec(r, version))
	}
	return vecs, r.Err()
}

// EncodeVecs writes a list of vectors: how many, then each.
func EncodeVecs(w *binary.Writer, vecs []Vec) {
	w.Uvarint(uint64(len(vecs)))
	for _, v := range vecs {
		v.Encode(w)
	}
}

// Path is the positions that a body goes through, in order, the last of which is where it ends.
type Path []Vec

// Clone returns a path that shares nothing with this one.
func (p Path) Clone() Path { return slices.Clone(p) }

// Rect is a rectangle of units, both ends included.
type Rect struct{ Min, Max Vec }

// RectCovering returns the smallest rectangle that holds both positions.
func RectCovering(a, b Vec) Rect {
	return Rect{
		Min: Vec{X: min(a.X, b.X), Y: min(a.Y, b.Y)}, Max: Vec{X: max(a.X, b.X), Y: max(a.Y, b.Y)},
	}
}

// Grown returns the rectangle with n more units on every side.
func (r Rect) Grown(n int32) Rect {
	return Rect{Min: Vec{X: r.Min.X - n, Y: r.Min.Y - n}, Max: Vec{X: r.Max.X + n, Y: r.Max.Y + n}}
}

// Intersects reports whether the rectangles share at least one position.
func (r Rect) Intersects(o Rect) bool {
	return r.Min.X <= o.Max.X && o.Min.X <= r.Max.X && r.Min.Y <= o.Max.Y && o.Min.Y <= r.Max.Y
}

// Contains reports whether the position is inside the rectangle.
func (r Rect) Contains(v Vec) bool {
	return v.X >= r.Min.X && v.X <= r.Max.X && v.Y >= r.Min.Y && v.Y <= r.Max.Y
}

// DistanceSquaredFrom is the square of the distance from the position to the nearest unit of the
// rectangle, 0 when the position is inside it. Squares of integers are compared, so no root is
// taken.
func (r Rect) DistanceSquaredFrom(v Vec) int64 {
	dx := max(int64(r.Min.X)-int64(v.X), 0, int64(v.X)-int64(r.Max.X))
	dy := max(int64(r.Min.Y)-int64(v.Y), 0, int64(v.Y)-int64(r.Max.Y))
	return dx*dx + dy*dy
}

// Vec is a position or a distance, in units. Every position, radius and distance of the simulation
// is in units; only the map knows how it is cut into tiles (package tilemap).
type Vec struct{ X, Y int32 }

// DecodeVec reads what Vec.Encode wrote, of the data version given. A reader that has failed gives
// the zero vector.
func DecodeVec(r *binary.Reader, version codec.Version) Vec {
	return Vec{X: r.Int[int32](), Y: r.Int[int32]()}
}

// Add returns the sum of the two vectors.
func (v Vec) Add(o Vec) Vec { return Vec{v.X + o.X, v.Y + o.Y} }

// Encode writes a vector: its two coordinates.
func (v Vec) Encode(w *binary.Writer) {
	w.Varint(int64(v.X))
	w.Varint(int64(v.Y))
}
