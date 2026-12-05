package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// CharacterInventorySlotChanged says a slot of the inventory of a character now holds this: the
// whole of the slot, so it says the same when it is told twice. An empty slot has a count of 0.
// Only the character is told.
type CharacterInventorySlotChanged struct {
	CharacterID     state.CharacterID
	SlotIndex       uint32
	InventoryItemID state.InventoryItemID
	ItemID          state.ItemID
	Count           uint32
}

func (CharacterInventorySlotChanged) ID() ID { return CharacterInventorySlotChangedID }

// Audience is the character.
func (event CharacterInventorySlotChanged) Audience() state.Audience {
	return state.AudienceCharacters(event.CharacterID)
}
