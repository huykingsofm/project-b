package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// EntityDied says an entity has no health left.
type EntityDied struct {
	EntityID   state.EntityID
	At         state.Vec        // where the entity was
	Footprint  state.Footprint  // what the entity covers
	Visibility state.Visibility // who is told of the entity
}

func (EntityDied) ID() ID { return EntityDiedID }

// Audience is whoever can see the entity where it died.
func (event EntityDied) Audience() state.Audience {
	return state.AudienceSeenBy(event.Visibility, event.Footprint...)
}
