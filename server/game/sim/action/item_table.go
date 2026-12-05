package action

import (
	"maps"
	"slices"
	"strconv"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// itemGroup is what a kind of item is for, which chooses what it does (R0): it is worn, it teaches
// a skill, it is used, or it is only held.
type itemGroup uint8

const (
	equipmentItemGroup itemGroup = iota + 1
	activeSkillItemGroup
	passiveSkillItemGroup
	usableItemGroup
	materialItemGroup
)

// itemKind is what the game knows of a kind of item: the name that the configuration calls it by
// (`item.<name>.*`, `monster.rabbit.loot.<name>.*`), its group, for equipment the slot it is worn
// in (equipment_slot.go), for an item that teaches a skill the name of the skill (skill_table.go),
// and for an item that is used what it does (item_use.go).
type itemKind struct {
	name          string
	group         itemGroup
	equipmentSlot int
	skillName     string
	use           itemUse
}

// itemKindsByID is every kind of item, by its number, and itemIDsByName the same by its name. A new
// kind is a new entry (R0), with a number of its own (item_id.go).
var (
	itemKindsByID = map[state.ItemID]itemKind{
		SwordItemID:        equipmentKind("sword", weaponEquipmentSlot),
		RobeItemID:         equipmentKind("robe", outfitEquipmentSlot),
		HatItemID:          equipmentKind("hat", hatEquipmentSlot),
		CapeItemID:         equipmentKind("cape", capeEquipmentSlot),
		NecklaceItemID:     equipmentKind("necklace", necklaceEquipmentSlot),
		BracersItemID:      equipmentKind("bracers", bracersEquipmentSlot),
		BootsItemID:        equipmentKind("boots", bootsEquipmentSlot),
		BeltItemID:         equipmentKind("belt", beltEquipmentSlot),
		DragonFlightItemID: skillKind("dragon_flight", activeSkillItemGroup),
		MagicFocusItemID:   skillKind(magicFocusSkillName, passiveSkillItemGroup),
		HealingPillItemID:  {name: "healing_pill", group: usableItemGroup, use: healCharacter},
		RabbitFurItemID:    {name: "rabbit_fur", group: materialItemGroup},
	}
	itemIDsByName = itemIDsByNameOf(itemKindsByID)
)

// stackLimitByItemGroup is how many items of a kind of the group one slot holds: one of an item
// that is worn or that teaches a skill, and what the configuration says of the others
// (`item.<name>.stack_limit`).
var stackLimitByItemGroup = map[itemGroup]func(
	name string, configuration config.ReadOnlySnapshot,
) uint32{
	equipmentItemGroup:    oneItemInAStack,
	activeSkillItemGroup:  oneItemInAStack,
	passiveSkillItemGroup: oneItemInAStack,
	usableItemGroup:       configuredItemStackLimit,
	materialItemGroup:     configuredItemStackLimit,
}

// ItemIDByName returns the kind of item that the configuration calls by the name, and false for a
// name that is no item.
func ItemIDByName(name string) (state.ItemID, bool) {
	itemID, known := itemIDsByName[name]
	return itemID, known
}

// ItemNames returns the names of the kinds of item, sorted.
func ItemNames() []string { return slices.Sorted(maps.Keys(itemIDsByName)) }

// itemStackLimitOf is how many items of the kind one slot of an inventory holds, and false for a
// number that is no item.
func itemStackLimitOf(itemID state.ItemID, configuration config.ReadOnlySnapshot) (uint32, bool) {
	kind, known := itemKindsByID[itemID]
	if !known {
		return 0, false
	}
	return stackLimitByItemGroup[kind.group](kind.name, configuration), true
}

// equipmentKind is a kind of equipment, worn in the slot.
func equipmentKind(name string, slot int) itemKind {
	return itemKind{name: name, group: equipmentItemGroup, equipmentSlot: slot}
}

// skillKind is a kind of item of the group that teaches the skill of its own name.
func skillKind(name string, group itemGroup) itemKind {
	return itemKind{name: name, group: group, skillName: name}
}

func oneItemInAStack(string, config.ReadOnlySnapshot) uint32 { return 1 }

func configuredItemStackLimit(name string, configuration config.ReadOnlySnapshot) uint32 {
	return config.Lazy(configuration, "item."+name+".stack_limit", parseItemNumber, 1)
}

func itemIDsByNameOf(kinds map[state.ItemID]itemKind) map[string]state.ItemID {
	byName := make(map[string]state.ItemID, len(kinds))
	for itemID, kind := range kinds {
		byName[kind.name] = itemID
	}
	return byName
}

// parseItemNumber reads a number of an item from the configuration: a count, a limit, a chance.
func parseItemNumber(text string) (uint32, error) {
	number, err := strconv.ParseUint(text, 10, 32)
	return uint32(number), err
}
