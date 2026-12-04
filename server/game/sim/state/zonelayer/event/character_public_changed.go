package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// CharacterPublicChanged says what everyone who sees a character knows of it is now this: the stats
// that are public (state.PublicStats, the others are 0), its energy and its look (what it wears
// that everyone is told of, Character.Look). Whoever sees the body is
// told. Visibility is the one of the two, before and after, that more of the others see, so that a
// body that is now seen by all, or that was, is told to everyone.
type CharacterPublicChanged struct {
	CharacterID state.CharacterID
	EntityID    state.EntityID
	At          state.Vec
	Stats       state.CharacterStats
	Energy      int32
	Look        state.Look
	Visibility  state.Visibility
}

func (CharacterPublicChanged) ID() ID { return CharacterPublicChangedID }

// Audience is whoever sees the body where it is.
func (event CharacterPublicChanged) Audience() state.Audience {
	return state.AudienceSeenBy(event.Visibility, event.At)
}
