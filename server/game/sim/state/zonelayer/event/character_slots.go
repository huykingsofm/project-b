package event

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// CharacterSkillSlotChanged says a slot of the skills of a character now holds this: the whole of
// the slot, so it says the same when it is told twice. An empty slot has the ID 0 and no skill.
// Only the character is told.
type CharacterSkillSlotChanged struct {
	CharacterID     state.CharacterID
	SlotIndex       uint32
	InventoryItemID state.InventoryItemID
	Skill           state.Skill
}

func (CharacterSkillSlotChanged) ID() ID { return CharacterSkillSlotChangedID }

// Audience is the character.
func (event CharacterSkillSlotChanged) Audience() state.Audience {
	return state.AudienceCharacters(event.CharacterID)
}

// CharacterUsableItemSlotChanged says a slot of the items that a character uses now names this
// kind of item, 0 for none. Only the character is told.
type CharacterUsableItemSlotChanged struct {
	CharacterID state.CharacterID
	SlotIndex   uint32
	ItemID      state.ItemID
}

func (CharacterUsableItemSlotChanged) ID() ID { return CharacterUsableItemSlotChangedID }

// Audience is the character.
func (event CharacterUsableItemSlotChanged) Audience() state.Audience {
	return state.AudienceCharacters(event.CharacterID)
}

// CharacterSkillCooldownStarted says a skill of a character was used and cannot be used again for
// the milliseconds, however it was cast (by the player, by the auto mode). Only the character is
// told.
type CharacterSkillCooldownStarted struct {
	CharacterID  state.CharacterID
	SkillID      state.SkillID
	Milliseconds uint64
}

func (CharacterSkillCooldownStarted) ID() ID { return CharacterSkillCooldownStartedID }

// Audience is the character.
func (event CharacterSkillCooldownStarted) Audience() state.Audience {
	return state.AudienceCharacters(event.CharacterID)
}

// CharacterItemCooldownStarted says a character used an item of a kind and cannot use one again
// for the milliseconds. Only the character is told.
type CharacterItemCooldownStarted struct {
	CharacterID  state.CharacterID
	ItemID       state.ItemID
	Milliseconds uint64
}

func (CharacterItemCooldownStarted) ID() ID { return CharacterItemCooldownStartedID }

// Audience is the character.
func (event CharacterItemCooldownStarted) Audience() state.Audience {
	return state.AudienceCharacters(event.CharacterID)
}
