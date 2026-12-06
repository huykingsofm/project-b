package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// CharacterStaminaChanged says the stamina of a character is now Stamina, in units. It is made
// only when the whole points that a client shows change, and not in every tick of a run. Whoever
// sees the body is told: the stamina is public.
type CharacterStaminaChanged struct {
	CharacterID state.CharacterID
	EntityID    state.EntityID
	Footprint   state.Footprint  // what the body covers
	Stamina     int32            // how much it has now, in units
	Visibility  state.Visibility // who is told of the body
}

func (CharacterStaminaChanged) ID() ID { return CharacterStaminaChangedID }

// Audience is whoever sees the body where it is.
func (event CharacterStaminaChanged) Audience() state.Audience {
	return state.AudienceSeenBy(event.Visibility, event.Footprint...)
}
