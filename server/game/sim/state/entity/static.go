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
	// spec is what the entity is made of; its collision is shared by the copies of the entity and
	// never changed in place: a change to the collision is a new slice (R13).
	spec state.StaticSpec
}

// NewStaticEntity makes a static entity from a spec, with the ID that its zonelayer gave it. The
// collision of the spec is kept as it is given and must not be changed afterwards.
func NewStaticEntity(id state.EntityID, spec state.StaticSpec) StaticEntity {
	return StaticEntity{entityID: id, spec: spec}
}

func (e StaticEntity) ID() state.EntityID { return e.entityID }

func (e StaticEntity) KindID() state.KindID { return state.StaticKindID }

// Position is the origin.
func (e StaticEntity) Position() state.Vec { return e.spec.Origin }

// BoundingBox is the rectangle of the entity, both ends included.
func (e StaticEntity) BoundingBox() state.Rect {
	return state.Rect{
		Min: e.spec.Origin,
		Max: state.Vec{
			X: e.spec.Origin.X + int32(e.spec.Width)*tilemap.CellSize - 1,
			Y: e.spec.Origin.Y + int32(e.spec.Height)*tilemap.CellSize - 1,
		},
	}
}

// MovedTo returns the entity with its origin at another position.
func (e StaticEntity) MovedTo(pos state.Vec) state.Entity {
	e.spec.Origin = pos
	return e
}

// Spec is what the entity is made of: its type, its origin, its size, its scale and its collision.
// The collision is not to be changed.
func (e StaticEntity) Spec() state.StaticSpec { return e.spec }

// TypeID is the type of the entity.
func (e StaticEntity) TypeID() state.StaticTypeID { return e.spec.TypeID }

// Visibility is how the entity is seen: the one of its type.
func (e StaticEntity) Visibility() state.Visibility { return e.spec.Visibility }

// Size is the width and the height of the rectangle, in cells.
func (e StaticEntity) Size() (width, height uint16) { return e.spec.Width, e.spec.Height }

// Collision is the cells that the entity blocks, counted from the cell of its origin. It is not
// to be changed.
func (e StaticEntity) Collision() []state.CellOffset { return e.spec.Collision }

// WithCollision returns the entity with another collision, which it keeps as it is given.
func (e StaticEntity) WithCollision(collision []state.CellOffset) StaticEntity {
	e.spec.Collision = collision
	return e
}

// Cells yields the cells that the entity blocks on the map, where it is.
func (e StaticEntity) Cells() iter.Seq[tilemap.Cell] {
	return func(yield func(tilemap.Cell) bool) {
		first := tilemap.CellOf(e.spec.Origin)
		for _, o := range e.spec.Collision {
			if !yield(tilemap.Cell{X: first.X + int32(o.DX), Y: first.Y + int32(o.DY)}) {
				return
			}
		}
	}
}

func (e StaticEntity) Hash(h *sim.Hasher) {
	state.HashEntity(h, e)
	h.U64(uint64(e.spec.TypeID))
	h.U64(uint64(e.spec.Width))
	h.U64(uint64(e.spec.Height))
	h.U64(uint64(e.spec.Scale))
	h.U64(uint64(e.spec.Visibility))
	for _, o := range e.spec.Collision {
		h.U64(uint64(o.DX)<<16 | uint64(o.DY))
	}
}

func (e StaticEntity) Encode(w *binary.Writer) {
	w.Uvarint(uint64(e.entityID))
	e.spec.Encode(w)
}

func decodeStaticEntity(
	r *binary.Reader, version codec.Version, _ state.SkillDecoder,
) (state.Entity, error) {
	id := state.EntityID(r.Uvarint())
	spec, err := state.DecodeStaticSpec(r, version)
	if err != nil {
		return nil, err
	}
	return StaticEntity{entityID: id, spec: spec}, nil
}
