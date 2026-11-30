package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// StaticEntityAppeared says a static entity now stands on the map: its type, where its origin is,
// its size in cells and the cells that it blocks.
type StaticEntityAppeared struct {
	EntityID  state.EntityID
	TypeID    state.StaticTypeID
	Origin    state.Vec
	Width     uint16
	Height    uint16
	Collision []state.CellOffset
}

func (StaticEntityAppeared) ID() ID { return StaticEntityAppearedID }

// Audience is whoever can see any part of the rectangle of the entity.
func (e StaticEntityAppeared) Audience() state.Audience {
	return state.AudienceInSightOf(boxOf(e.Origin, e.Width, e.Height))
}

// StaticEntityChanged says the cells that a static entity blocks are now these.
type StaticEntityChanged struct {
	EntityID  state.EntityID
	Origin    state.Vec
	Width     uint16
	Height    uint16
	Collision []state.CellOffset
}

func (StaticEntityChanged) ID() ID { return StaticEntityChangedID }

// Audience is whoever can see any part of the rectangle of the entity.
func (e StaticEntityChanged) Audience() state.Audience {
	return state.AudienceInSightOf(boxOf(e.Origin, e.Width, e.Height))
}

// StaticEntityRemoved says a static entity is no longer on the map.
type StaticEntityRemoved struct {
	EntityID state.EntityID
	Box      state.Rect // where it stood
}

func (StaticEntityRemoved) ID() ID { return StaticEntityRemovedID }

// Audience is whoever could see any part of the place where it stood.
func (e StaticEntityRemoved) Audience() state.Audience { return state.AudienceInSightOf(e.Box) }

// boxOf is the rectangle of cells, in units, at an origin.
func boxOf(origin state.Vec, width, height uint16) state.Rect {
	const cell = 16 // the size of a cell of the map, which this package does not import
	return state.Rect{
		Min: origin,
		Max: state.Vec{
			X: origin.X + int32(width)*cell - 1, Y: origin.Y + int32(height)*cell - 1,
		},
	}
}
