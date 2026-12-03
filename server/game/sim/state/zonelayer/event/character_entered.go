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
	Attack      int32
	Defense     int32
	Facing      state.Facing
	Speed       int32            // how far the character goes in a tick, in units
	Sight       int32            // how far the character sees, in units
	Group       state.Group      // the group that the character is in, with ID 0 when it is in none
	Species     state.Species    // what the character is
	Skills      state.Skills     // the skills that the character owns
	Visibility  state.Visibility // who is told of the body
}

func (CharacterEntered) ID() ID { return CharacterEnteredID }

// Audience is whoever can see the body where it appeared.
func (event CharacterEntered) Audience() state.Audience {
	return state.AudienceSeenBy(event.Visibility, event.Pos)
}
