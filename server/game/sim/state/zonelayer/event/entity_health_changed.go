package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// EntityHealthChanged says the health of an entity changed by Change (negative for damage), by the
// skill whose hit it was (0 for a change that no skill made, a heal).
type EntityHealthChanged struct {
	EntityID   state.EntityID
	Change     int32
	Health     int32
	SkillID    state.SkillID
	Regen      bool             // the health that it heals by itself as time goes
	Footprint  state.Footprint  // what the entity covers
	Visibility state.Visibility // who is told of the entity
}

func (EntityHealthChanged) ID() ID { return EntityHealthChangedID }

// Audience is whoever can see the entity.
func (event EntityHealthChanged) Audience() state.Audience {
	return state.AudienceSeenBy(event.Visibility, event.Footprint...)
}
