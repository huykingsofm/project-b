package action

import (
	"maps"
	"slices"
	"strconv"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

// itemKind is what the game knows of a kind of item: the name that the configuration calls it by
// (`item.<name>.*`, `monster.rabbit.loot.<name>.*`), its group (which chooses what it does, R0),
// for equipment the slot it is worn in (equipment_slot.go), for an item that teaches a skill the
// name of the skill (skill_table.go), and for an item that is used what it does (item_use.go).
type itemKind struct {
	name          string
	group         state.ItemGroup
	equipmentSlot int
	skillName     string
	use           *itemUse
	// pillLevel is the level of a breakthrough pill: the major realm that it is made for
	pillLevel uint8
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
		DragonFlightItemID: skillKind(dragonFlightSkillName, state.ActiveSkillItemGroup),
		MagicFocusItemID:   skillKind(magicFocusSkillName, state.PassiveSkillItemGroup),
		HealingPillItemID: {
			name: "healing_pill", group: state.UsableItemGroup, use: healItemUse,
		},
		RabbitFurItemID:                {name: "rabbit_fur", group: state.MaterialItemGroup},
		QiRefiningPillItemID:           pillKind("qi_refining_pill", 1),
		FoundationPillItemID:           pillKind("foundation_pill", 2),
		GoldenCorePillItemID:           pillKind("golden_core_pill", 3),
		NascentSoulPillItemID:          pillKind("nascent_soul_pill", 4),
		SpiritTransformationPillItemID: pillKind("spirit_transformation_pill", 5),
	}
	itemIDsByName = itemIDsByNameOf(itemKindsByID)
)

// stackLimitByItemGroup is how many items of a kind of the group one slot holds: one of an item
// that is worn or that teaches a skill, and what the configuration says of the others
// (`item.<name>.stack_limit`).
var stackLimitByItemGroup = map[state.ItemGroup]func(
	name string, configuration config.ReadOnlySnapshot,
) uint32{
	state.EquipmentItemGroup:        oneItemInAStack,
	state.ActiveSkillItemGroup:      oneItemInAStack,
	state.PassiveSkillItemGroup:     oneItemInAStack,
	state.UsableItemGroup:           configuredItemStackLimit,
	state.MaterialItemGroup:         configuredItemStackLimit,
	state.BreakthroughPillItemGroup: configuredItemStackLimit,
}

// ItemIDByName returns the kind of item that the configuration calls by the name, and false for a
// name that is no item.
func ItemIDByName(name string) (state.ItemID, bool) {
	itemID, known := itemIDsByName[name]
	return itemID, known
}

// ItemNames returns the names of the kinds of item, sorted.
func ItemNames() []string { return slices.Sorted(maps.Keys(itemIDsByName)) }

// ItemKinds returns what a client is told of every kind of item, by the order of its number.
func ItemKinds() []state.ItemKind {
	kinds := make([]state.ItemKind, 0, len(itemKindsByID))
	for _, itemID := range slices.Sorted(maps.Keys(itemKindsByID)) {
		kind := itemKindsByID[itemID]
		skillID, _ := SkillIDByName(kind.skillName)
		kinds = append(kinds, state.ItemKind{
			ItemID: itemID, Group: kind.group, EquipmentSlot: kind.equipmentSlot, SkillID: skillID,
			PillLevel: kind.pillLevel,
		})
	}
	return kinds
}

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
	return itemKind{name: name, group: state.EquipmentItemGroup, equipmentSlot: slot}
}

// pillKind is a kind of breakthrough pill, made for a breakthrough that reaches the major realm
// of the level.
func pillKind(name string, level uint8) itemKind {
	return itemKind{name: name, group: state.BreakthroughPillItemGroup, pillLevel: level}
}

// skillKind is a kind of item of the group that teaches the skill of its own name.
func skillKind(name string, group state.ItemGroup) itemKind {
	return itemKind{name: name, group: group, skillName: name}
}

func oneItemInAStack(string, config.ReadOnlySnapshot) uint32 { return 1 }

func configuredItemStackLimit(name string, configuration config.ReadOnlySnapshot) uint32 {
	return config.Lazy(configuration, "item."+name+".stack_limit", parseItemNumber, 1)
}

// weaponAttackRangeUnits is what the weapon that the character wears adds to the reach of its
// normal attack (`item.<name>.attack_range_units`), 0 when it wears none.
func weaponAttackRangeUnits(
	configuration config.ReadOnlySnapshot, character zonelayerstate.Character,
) int32 {
	weapon := character.WeaponItemID()
	if weapon == 0 {
		return 0
	}
	return int32(configuredWeaponAttackRangeUnits(itemKindsByID[weapon].name, configuration))
}

// configuredWeaponAttackRangeUnits is what the configuration says a weapon of the name adds to the
// reach of a normal attack, 0 when it says nothing.
func configuredWeaponAttackRangeUnits(name string, configuration config.ReadOnlySnapshot) uint32 {
	return config.Lazy(configuration, "item."+name+".attack_range_units", parseItemNumber, 0)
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
