package zonelayer

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// SkillSlot is a slot of the skills of a character: the kind of skill that it holds and the stack
// of the inventory that taught it, so that taking the stack back (UnlearnCharacterSkill) finds the
// slot wherever the skill was moved. The skill itself, with its cooldown, is in the skills of the
// character (R12). An empty slot holds the IDs 0.
type SkillSlot struct {
	inventoryItemID state.InventoryItemID
	skillID         state.SkillID
}

// InventoryItemID is the stack that taught the skill of the slot, 0 for an empty slot.
func (slot SkillSlot) InventoryItemID() state.InventoryItemID { return slot.inventoryItemID }

// SkillID is the kind of skill that the slot holds, 0 for an empty slot.
func (slot SkillSlot) SkillID() state.SkillID { return slot.skillID }

// IsEmpty reports whether the slot holds no skill.
func (slot SkillSlot) IsEmpty() bool { return slot.skillID == 0 }

func decodeSkillSlot(reader *binary.Reader) SkillSlot {
	return SkillSlot{
		inventoryItemID: reader.Uint[state.InventoryItemID](),
		skillID:         reader.Uint[state.SkillID](),
	}
}

func (slot SkillSlot) encode(writer *binary.Writer) {
	writer.Uvarint(uint64(slot.inventoryItemID))
	writer.Uvarint(uint64(slot.skillID))
}

func (slot SkillSlot) hash(hasher *sim.Hasher) {
	hasher.U64(uint64(slot.inventoryItemID))
	hasher.U64(uint64(slot.skillID))
}

// SkillSlotView is what the character of a viewer is told of a slot of its skills: the stack that
// taught the skill and the skill, nil for an empty slot.
type SkillSlotView struct {
	InventoryItemID state.InventoryItemID
	Skill           state.Skill
}

// ItemCooldown is when a kind of item that is used can be used again: the tick of the zonelayer,
// or outside one the milliseconds left (Character.Leave and Arrive).
type ItemCooldown struct {
	itemID      state.ItemID
	readyAtTick uint64
}

func decodeItemCooldown(reader *binary.Reader) ItemCooldown {
	return ItemCooldown{itemID: reader.Uint[state.ItemID](), readyAtTick: reader.Uvarint()}
}

func (cooldown ItemCooldown) encode(writer *binary.Writer) {
	writer.Uvarint(uint64(cooldown.itemID))
	writer.Uvarint(cooldown.readyAtTick)
}

func (cooldown ItemCooldown) hash(hasher *sim.Hasher) {
	hasher.U64(uint64(cooldown.itemID))
	hasher.U64(cooldown.readyAtTick)
}

// ItemCooldownView is what the character of a viewer is told of a kind of item that it cannot use
// yet: how many milliseconds are left.
type ItemCooldownView struct {
	ItemID           state.ItemID
	MillisecondsLeft uint64
}

// SkillCooldownView is what the character of a viewer is told of a skill that it owns and cannot
// use yet: how many milliseconds are left.
type SkillCooldownView struct {
	SkillID          state.SkillID
	MillisecondsLeft uint64
}
