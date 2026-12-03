package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// CharacterSightChanged says how far a character sees, in units, is now this. It is for the
// character: what it sees is what its sight reaches, and its client limits how far it zooms out
// by it.
type CharacterSightChanged struct {
	CharacterID state.CharacterID
	Sight       int32
}

func (CharacterSightChanged) ID() ID { return CharacterSightChangedID }

// Audience is the character.
func (event CharacterSightChanged) Audience() state.Audience {
	return state.AudienceCharacters(event.CharacterID)
}
