package event

import (
	"slices"

	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// EntityMoved says an entity went from a position through the positions of a path, the last of
// which is where it is, in one tick, and which way it looks now. A path of one position is a
// straight step; one of more is a step that went round a point of its way.
type EntityMoved struct {
	EntityID state.EntityID
	From     state.Vec
	Path     state.Path
	Facing   state.Facing // the way it looks now
	// FromFootprint is what the entity covered where it was, and Footprint what it covers now
	FromFootprint, Footprint state.Footprint
	Visibility               state.Visibility // who is told of the entity
}

func (EntityMoved) ID() ID { return EntityMovedID }

// Audience is whoever sees a part of the entity where it was or where it is.
func (event EntityMoved) Audience() state.Audience {
	return state.AudienceSeenBy(
		event.Visibility, append(slices.Clone(event.FromFootprint), event.Footprint...)...,
	)
}
