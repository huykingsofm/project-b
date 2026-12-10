package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// CharacterStatChanged says one stat of a character went from Before to After, because a modifier
// came or went, the form changed or its stats were set. Stat is the bit of the one stat (the
// visibility is not a number and is told by CharacterPublicChanged). It is made for each stat that
// is not the same, and only the character is told: the stats that the others may know are told by
// CharacterPublicChanged and CharacterGroupChanged.
type CharacterStatChanged struct {
	CharacterID state.CharacterID
	Stat        state.StatSet
	Before      int32
	After       int32
}

func (CharacterStatChanged) ID() ID { return CharacterStatChangedID }

// Audience is the character.
func (event CharacterStatChanged) Audience() state.Audience {
	return state.AudienceCharacters(event.CharacterID)
}
