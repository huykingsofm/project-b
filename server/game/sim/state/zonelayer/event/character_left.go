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
	Visibility  state.Visibility // who was told of the body
	// SeenBy is the owners of a sight that reached the body, worked out before its character was
	// gone: a group that saw the body only by that character is in it, though it no longer sees
	// the place
	SeenBy state.SightOwners
	// LeftTheWorld is true when the character is out of the world, and false when it is on its way
	// to another zonelayer, where it will enter.
	LeftTheWorld bool
}

func (CharacterLeft) ID() ID { return CharacterLeftID }

// Audience is everyone for a body that all see, and the owners that saw it for the rest.
func (event CharacterLeft) Audience() state.Audience {
	if event.Visibility == state.VisibleToAll {
		return state.AudienceEveryone()
	}
	return state.AudienceSightOwners(event.SeenBy...)
}
