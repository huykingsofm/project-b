package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/entity"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

// autoPickupGroupsByItemGroup is the choice of the auto that picks up each group of item: the two
// groups of skill are one choice, the skill books. A new group of item is a new entry (R0).
var autoPickupGroupsByItemGroup = map[state.ItemGroup]state.AutoPickupGroups{
	state.EquipmentItemGroup:        state.PickupEquipment,
	state.ActiveSkillItemGroup:      state.PickupSkillBooks,
	state.PassiveSkillItemGroup:     state.PickupSkillBooks,
	state.UsableItemGroup:           state.PickupUsable,
	state.MaterialItemGroup:         state.PickupMaterial,
	state.BreakthroughPillItemGroup: state.PickupMaterial,
}

// autoWantsItem says whether a character in auto mode picks up the item: its group is chosen, the
// inventory has room for one of the kind, and, for a skill book that the mode skips when the
// character has it, the character does not hold one or has not learned the skill it teaches.
func autoWantsItem(
	configuration config.ReadOnlySnapshot, character zonelayerstate.Character,
	item entity.ItemEntity,
) bool {
	kind, known := itemKindsByID[item.ItemID()]
	auto := character.Auto()
	if !known || auto.PickupGroups&autoPickupGroupsByItemGroup[kind.group] == 0 {
		return false
	}
	stackLimit, _ := itemStackLimitOf(item.ItemID(), configuration)
	inventory := character.Inventory()
	if inventory.RoomFor(item.ItemID(), stackLimit) == 0 {
		return false
	}
	isSkillBook := autoPickupGroupsByItemGroup[kind.group] == state.PickupSkillBooks
	if auto.SkipOwnedSkillBooks && isSkillBook {
		skillID, _ := SkillIDByName(kind.skillName)
		_, learned := character.Skills().ByID(skillID)
		return inventory.CountOf(item.ItemID()) == 0 && !learned
	}
	return true
}
