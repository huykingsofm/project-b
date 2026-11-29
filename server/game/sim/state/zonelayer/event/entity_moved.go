package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// EntityMoved says an entity went from one position to another, and which way it looks now.
type EntityMoved struct {
	EntityID state.EntityID
	From, To state.Vec
	Radius   int32        // of the entity
	Facing   state.Facing // the way it looks now
}

func (EntityMoved) ID() ID { return EntityMovedID }

// Audience is whoever can see any part of the entity on the way it went, from where it was to where
// it is.
func (e EntityMoved) Audience() state.Audience {
	return state.AudienceInSightOf(state.RectCovering(e.From, e.To).Grown(e.Radius))
}
