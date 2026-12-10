package zonelayer

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// ZoneLayerView is what a viewer is told of a zonelayer: the entities in it, and which of them is
// its own body when it holds a character that is there. It is a value that shares nothing with the
// state it was made from.
type ZoneLayerView struct {
	ZoneID            sim.StateID
	ViewerCharacterID state.CharacterID // 0 when the viewer holds no character in the zonelayer
	ViewerEntityID    state.EntityID
	// ViewerSight is how far the character of the viewer sees, in units; 0 when the viewer holds
	// no character in the zonelayer.
	ViewerSight int32
	Entities    []state.EntityView
	// OwnStats and OwnProgress are all that the character of the viewer knows of itself, which the
	// entity of its body does not say: it holds only the public stats. GroupMembers are the others
	// of its group in the zonelayer, wherever they are.
	OwnStats     state.CharacterStats
	OwnProgress  state.CharacterProgress
	GroupMembers []GroupMemberView
	// OwnInventory is the slots of the inventory of the character of the viewer, in order, the
	// empty ones included.
	OwnInventory []InventorySlot
	// OwnEquipment is the slots of its equipment in order, the empty ones included, and
	// OwnModifiers its modifiers.
	OwnEquipment []InventorySlot
	OwnModifiers []ModifierView
	// OwnSkillSlots is the slots of its skills in order, the empty ones included;
	// OwnUsableItemSlots the kinds of item that the slots of the items that it uses name, 0 for
	// none; OwnItemCooldowns the kinds of item that it cannot use yet, and OwnSkillCooldowns the
	// skills that it owns that it cannot use yet
	OwnSkillSlots      []SkillSlotView
	OwnUsableItemSlots []state.ItemID
	OwnItemCooldowns   []ItemCooldownView
	OwnSkillCooldowns  []SkillCooldownView
	// OwnBreakthroughMillisecondsLeft is how long it cannot try a breakthrough yet
	OwnBreakthroughMillisecondsLeft uint64
}

// GroupMemberView is what a character knows of another of its group: the stats that the group
// shares (the others are 0) and its progress.
type GroupMemberView struct {
	CharacterID state.CharacterID
	Stats       state.CharacterStats
	Progress    state.CharacterProgress
}

// ModifierView is what the character of a viewer is told of one of its modifiers: the modifier,
// and how many milliseconds are left before it ends, 0 for never. A client is told a time in real
// time, never as a tick of the zonelayer.
type ModifierView struct {
	Modifier         state.Modifier
	MillisecondsLeft uint64
}
