package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// EntityMoved says an entity went from a position through the positions of a path, the last of
// which is where it is, in one tick, and which way it looks now. A path of one position is a
// straight step; one of more is a step that went round a point of its way.
type EntityMoved struct {
	EntityID   state.EntityID
	From       state.Vec
	Path       state.Path
	Radius     int32            // of the entity
	Facing     state.Facing     // the way it looks now
	Visibility state.Visibility // who is told of the entity
}

func (EntityMoved) ID() ID { return EntityMovedID }

// Audience is whoever can see any part of the entity on the way it went, from where it was to where
// it is.
func (e EntityMoved) Audience() state.Audience {
	low, high := e.From, e.From
	for _, at := range e.Path {
		low = state.Vec{X: min(low.X, at.X), Y: min(low.Y, at.Y)}
		high = state.Vec{X: max(high.X, at.X), Y: max(high.Y, at.Y)}
	}
	return state.AudienceSeenBy(e.Visibility, state.RectCovering(low, high).Grown(e.Radius))
}
