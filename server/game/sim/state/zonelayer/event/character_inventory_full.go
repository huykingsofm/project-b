package event

import "github.com/huykingsofm/project-b/server/game/sim/state"

// CharacterInventoryFull says the character picked up items that its inventory had no room for
// (all of them, or the rest of a stack), and they lie on the ground again. Only the character is
// told.
type CharacterInventoryFull struct {
	CharacterID state.CharacterID
}

func (CharacterInventoryFull) ID() ID { return CharacterInventoryFullID }

// Audience is the character.
func (event CharacterInventoryFull) Audience() state.Audience {
	return state.AudienceCharacters(event.CharacterID)
}
