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

func (staticEntity StaticEntity) ID() state.EntityID { return staticEntity.entityID }

func (staticEntity StaticEntity) KindID() state.KindID { return state.StaticKindID }

// Position is the origin.
func (staticEntity StaticEntity) Position() state.Vec { return staticEntity.spec.Origin }

// BoundingBox is the rectangle of the entity, both ends included.
func (staticEntity StaticEntity) BoundingBox() state.Rect {
	return state.Rect{
		Min: staticEntity.spec.Origin,
		Max: state.Vec{
			X: staticEntity.spec.Origin.X + int32(staticEntity.spec.Width)*tilemap.CellSize - 1,
			Y: staticEntity.spec.Origin.Y + int32(staticEntity.spec.Height)*tilemap.CellSize - 1,
		},
	}
}

// MovedTo returns the entity with its origin at another position.
func (staticEntity StaticEntity) MovedTo(pos state.Vec) state.Entity {
	staticEntity.spec.Origin = pos
	return staticEntity
}

// Spec is what the entity is made of: its type, its origin, its size, its scale and its collision.
// The collision is not to be changed.
func (staticEntity StaticEntity) Spec() state.StaticSpec { return staticEntity.spec }

// TypeID is the type of the entity.
func (staticEntity StaticEntity) TypeID() state.StaticTypeID { return staticEntity.spec.TypeID }

// Visibility is how the entity is seen: the one of its type.
func (
	staticEntity StaticEntity,
) Visibility() state.Visibility {
	return staticEntity.spec.Visibility
}

// Size is the width and the height of the rectangle, in cells.
func (staticEntity StaticEntity) Size() (width, height uint16) {
	return staticEntity.spec.Width, staticEntity.spec.Height
}

// Collision is the cells that the entity blocks, counted from the cell of its origin. It is not
// to be changed.
func (
	staticEntity StaticEntity,
) Collision() []state.CellOffset {
	return staticEntity.spec.Collision
}

// WithCollision returns the entity with another collision, which it keeps as it is given.
func (staticEntity StaticEntity) WithCollision(collision []state.CellOffset) StaticEntity {
	staticEntity.spec.Collision = collision
	return staticEntity
}

// Cells yields the cells that the entity blocks on the map, where it is.
func (staticEntity StaticEntity) Cells() iter.Seq[tilemap.Cell] {
	return func(yield func(tilemap.Cell) bool) {
		first := tilemap.CellOf(staticEntity.spec.Origin)
		for _, offset := range staticEntity.spec.Collision {
			if !yield(tilemap.Cell{X: first.X + int32(offset.DX), Y: first.Y + int32(offset.DY)}) {
				return
			}
		}
	}
}

func (staticEntity StaticEntity) Hash(hasher *sim.Hasher) {
	state.HashEntity(hasher, staticEntity)
	hasher.U64(uint64(staticEntity.spec.TypeID))
	hasher.U64(uint64(staticEntity.spec.Width))
	hasher.U64(uint64(staticEntity.spec.Height))
	hasher.U64(uint64(staticEntity.spec.Scale))
	hasher.U64(uint64(staticEntity.spec.Visibility))
	for _, offset := range staticEntity.spec.Collision {
		hasher.U64(uint64(offset.DX)<<16 | uint64(offset.DY))
	}
}

func (staticEntity StaticEntity) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(staticEntity.entityID))
	staticEntity.spec.Encode(writer)
}

func decodeStaticEntity(
	reader *binary.Reader, version codec.Version, _ state.SkillEntityDetailDecoder,
) (state.Entity, error) {
	id := state.EntityID(reader.Uvarint())
	spec, err := state.DecodeStaticSpec(reader, version)
	if err != nil {
		return nil, err
	}
	return StaticEntity{entityID: id, spec: spec}, nil
}
