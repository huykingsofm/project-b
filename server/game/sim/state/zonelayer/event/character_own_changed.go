package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// CharacterOwnChanged says what a character knows of itself is now this: all of its stats and its
// progress. Only the character is told.
type CharacterOwnChanged struct {
	CharacterID state.CharacterID
	Stats       state.CharacterStats
	Progress    state.CharacterProgress
}

func (CharacterOwnChanged) ID() ID { return CharacterOwnChangedID }

// Audience is the character.
func (event CharacterOwnChanged) Audience() state.Audience {
	return state.AudienceCharacters(event.CharacterID)
}
