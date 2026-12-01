package event

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// CharacterEntered says a character got a body in the zonelayer, which is of the zone it names. It
// carries all that anyone who sees the body is told of it, since it is how they come to know it.
type CharacterEntered struct {
	EntityID    state.EntityID
	CharacterID state.CharacterID
	ZoneID      sim.StateID
	Name        string
	Pos         state.Vec
	Radius      int32 // of the body
	Health      int32 // of the body
	MaxHealth   int32 // of the body
	Facing      state.Facing
	Speed       int32            // how far the character goes in a tick, in units
	Sight       int32            // how far the character sees, in units
	Visibility  state.Visibility // who is told of the body
}

func (CharacterEntered) ID() ID { return CharacterEnteredID }

// Audience is whoever can see any part of the body where it appeared.
func (e CharacterEntered) Audience() state.Audience {
	return state.AudienceSeenBy(e.Visibility, state.RectCovering(e.Pos, e.Pos).Grown(e.Radius))
}
