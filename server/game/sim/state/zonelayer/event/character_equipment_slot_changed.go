package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// CharacterEquipmentSlotChanged says a slot of the equipment of a character now holds this: the
// whole of the slot, so it says the same when it is told twice. An empty slot has the IDs 0. Only
// the character is told.
type CharacterEquipmentSlotChanged struct {
	CharacterID     state.CharacterID
	SlotIndex       uint32
	InventoryItemID state.InventoryItemID
	ItemID          state.ItemID
}

func (CharacterEquipmentSlotChanged) ID() ID { return CharacterEquipmentSlotChangedID }

// Audience is the character.
func (event CharacterEquipmentSlotChanged) Audience() state.Audience {
	return state.AudienceCharacters(event.CharacterID)
}
