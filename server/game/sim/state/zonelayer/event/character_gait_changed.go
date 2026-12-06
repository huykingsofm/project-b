package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// CharacterGaitChanged says a character now walks or runs. Whoever sees the body is told.
type CharacterGaitChanged struct {
	CharacterID state.CharacterID
	EntityID    state.EntityID
	Footprint   state.Footprint  // what the body covers
	Gait        state.Gait       // how it goes now
	Visibility  state.Visibility // who is told of the body
}

func (CharacterGaitChanged) ID() ID { return CharacterGaitChangedID }

// Audience is whoever sees the body where it is.
func (event CharacterGaitChanged) Audience() state.Audience {
	return state.AudienceSeenBy(event.Visibility, event.Footprint...)
}
