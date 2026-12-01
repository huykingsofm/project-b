package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// StaticEntityAppeared says a static entity now stands on the map: what it is made of, and where.
type StaticEntityAppeared struct {
	EntityID state.EntityID
	Spec     state.StaticSpec
}

func (StaticEntityAppeared) ID() ID { return StaticEntityAppearedID }

// Audience is whoever can see any part of the rectangle of the entity.
func (e StaticEntityAppeared) Audience() state.Audience {
	return state.AudienceSeenBy(e.Spec.Visibility, boxOf(e.Spec))
}

// StaticEntityChanged says the cells that a static entity blocks are now these.
type StaticEntityChanged struct {
	EntityID state.EntityID
	Spec     state.StaticSpec
}

func (StaticEntityChanged) ID() ID { return StaticEntityChangedID }

// Audience is whoever can see any part of the rectangle of the entity.
func (e StaticEntityChanged) Audience() state.Audience {
	return state.AudienceSeenBy(e.Spec.Visibility, boxOf(e.Spec))
}

// StaticEntityRemoved says a static entity is no longer on the map.
type StaticEntityRemoved struct {
	EntityID state.EntityID
	Box      state.Rect // where it stood
	// Visibility is the one that the entity had
	Visibility state.Visibility
}

func (StaticEntityRemoved) ID() ID { return StaticEntityRemovedID }

// Audience is whoever could see any part of the place where it stood.
func (e StaticEntityRemoved) Audience() state.Audience {
	return state.AudienceSeenBy(e.Visibility, e.Box)
}

// boxOf is the rectangle of a static entity, in units.
func boxOf(spec state.StaticSpec) state.Rect {
	const cell = 16 // the size of a cell of the map, which this package does not import
	return state.Rect{
		Min: spec.Origin,
		Max: state.Vec{
			X: spec.Origin.X + int32(spec.Width)*cell - 1,
			Y: spec.Origin.Y + int32(spec.Height)*cell - 1,
		},
	}
}
