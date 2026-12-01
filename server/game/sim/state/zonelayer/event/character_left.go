package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// CharacterLeft says the body of a character is gone from the zonelayer. It names the entity, which
// a client needs to take the body off its screen, and the character, which whoever follows where
// the characters are needs.
type CharacterLeft struct {
	EntityID    state.EntityID
	CharacterID state.CharacterID
	At          state.Vec        // where the body was
	Radius      int32            // of the body
	Visibility  state.Visibility // who was told of the body
	// LeftTheWorld is true when the character is out of the world, and false when it is on its way
	// to another zonelayer, where it will enter.
	LeftTheWorld bool
}

func (CharacterLeft) ID() ID { return CharacterLeftID }

// Audience is whoever could see any part of the body where it was.
func (e CharacterLeft) Audience() state.Audience {
	return state.AudienceSeenBy(e.Visibility, state.RectCovering(e.At, e.At).Grown(e.Radius))
}
