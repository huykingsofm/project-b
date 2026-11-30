package entity

import (
	"iter"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// StaticEntity is a thing that stands on the ground of a zonelayer and has a shape: a tree, a rock,
// a house, a gate. It is a rectangle of Width by Height cells whose top left corner is its origin,
// and the cells of the rectangle that a body cannot enter are its collision: any shape, a gate
// with a gap in it too. It does nothing by itself yet; what a skill does to it, or what moves it,
// is for later, and only changes its origin and its collision.
type StaticEntity struct {
	entityID state.EntityID
	origin   state.Vec // in units: where the top left corner of the rectangle is put on the map
	typeID   state.StaticTypeID
	width    uint16 // in cells
	height   uint16 // in cells
	// collision is shared by the copies of the entity and never changed in place: a change to the
	// collision is a new slice (R13).
	collision []state.CellOffset
}

// NewStaticEntity makes a static entity of a type, with its origin on the map. The collision is
// kept as it is given and must not be changed afterwards.
func NewStaticEntity(
	id state.EntityID, typeID state.StaticTypeID, origin state.Vec,
	width, height uint16, collision []state.CellOffset,
) StaticEntity {
	return StaticEntity{
		entityID: id, typeID: typeID, origin: origin, width: width, height: height,
		collision: collision,
	}
}

func (e StaticEntity) ID() state.EntityID { return e.entityID }

func (e StaticEntity) KindID() state.KindID { return state.StaticKindID }

// Position is the origin.
func (e StaticEntity) Position() state.Vec { return e.origin }

// BoundingBox is the rectangle of the entity, both ends included.
func (e StaticEntity) BoundingBox() state.Rect {
	return state.Rect{
		Min: e.origin,
		Max: state.Vec{
			X: e.origin.X + int32(e.width)*tilemap.CellSize - 1,
			Y: e.origin.Y + int32(e.height)*tilemap.CellSize - 1,
		},
	}
}

// MovedTo returns the entity with its origin at another position.
func (e StaticEntity) MovedTo(pos state.Vec) state.Entity {
	e.origin = pos
	return e
}

// TypeID is the type of the entity.
func (e StaticEntity) TypeID() state.StaticTypeID { return e.typeID }

// Size is the width and the height of the rectangle, in cells.
func (e StaticEntity) Size() (width, height uint16) { return e.width, e.height }

// Collision is the cells that the entity blocks, counted from the cell of its origin. It is not
// to be changed.
func (e StaticEntity) Collision() []state.CellOffset { return e.collision }

// WithCollision returns the entity with another collision, which it keeps as it is given.
func (e StaticEntity) WithCollision(collision []state.CellOffset) StaticEntity {
	e.collision = collision
	return e
}

// Cells yields the cells that the entity blocks on the map, where it is.
func (e StaticEntity) Cells() iter.Seq[tilemap.Cell] {
	return func(yield func(tilemap.Cell) bool) {
		first := tilemap.CellOf(e.origin)
		for _, o := range e.collision {
			if !yield(tilemap.Cell{X: first.X + int32(o.DX), Y: first.Y + int32(o.DY)}) {
				return
			}
		}
	}
}

func (e StaticEntity) Hash(h *sim.Hasher) {
	state.HashEntity(h, e)
	h.U64(uint64(e.typeID))
	h.U64(uint64(e.width))
	h.U64(uint64(e.height))
	for _, o := range e.collision {
		h.U64(uint64(o.DX)<<16 | uint64(o.DY))
	}
}

func (e StaticEntity) Encode(w *binary.Writer) {
	w.Uvarint(uint64(e.entityID))
	w.Uvarint(uint64(e.typeID))
	e.origin.Encode(w)
	w.Uvarint(uint64(e.width))
	w.Uvarint(uint64(e.height))
	w.Uvarint(uint64(len(e.collision)))
	for _, o := range e.collision {
		w.Uvarint(uint64(o.DX))
		w.Uvarint(uint64(o.DY))
	}
}

func decodeStaticEntity(r *binary.Reader, version codec.Version) (state.Entity, error) {
	e := StaticEntity{
		entityID: state.EntityID(r.Uvarint()),
		typeID:   state.StaticTypeID(r.Uvarint()),
		origin:   state.DecodeVec(r, version),
		width:    uint16(r.Uvarint()),
		height:   uint16(r.Uvarint()),
	}
	n := r.Uvarint()
	if err := r.Err(); err != nil {
		return nil, err
	}
	if n > uint64(r.Left()) {
		return nil, binary.ErrShort
	}
	e.collision = make([]state.CellOffset, 0, n)
	for range n {
		dx, dy := uint16(r.Uvarint()), uint16(r.Uvarint())
		e.collision = append(e.collision, state.CellOffset{DX: dx, DY: dy})
	}
	return e, r.Err()
}
