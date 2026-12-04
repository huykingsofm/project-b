package action

import (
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
// (`item.<name>.*`, `monster.rabbit.loot.<name>.*`) and its group.
type itemKind struct {
	name  string
	group itemGroup
}

// itemKindsByID is every kind of item, by its number, and itemIDsByName the same by its name. A new
// kind is a new entry (R0), with a number of its own (item_id.go).
var (
	itemKindsByID = map[state.ItemID]itemKind{
		SwordItemID:        {name: "sword", group: equipmentItemGroup},
		RobeItemID:         {name: "robe", group: equipmentItemGroup},
		HatItemID:          {name: "hat", group: equipmentItemGroup},
		CapeItemID:         {name: "cape", group: equipmentItemGroup},
		NecklaceItemID:     {name: "necklace", group: equipmentItemGroup},
		BracersItemID:      {name: "bracers", group: equipmentItemGroup},
		BootsItemID:        {name: "boots", group: equipmentItemGroup},
		BeltItemID:         {name: "belt", group: equipmentItemGroup},
		DragonFlightItemID: {name: "dragon_flight", group: activeSkillItemGroup},
		MagicFocusItemID:   {name: "magic_focus", group: passiveSkillItemGroup},
		HealingPillItemID:  {name: "healing_pill", group: usableItemGroup},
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

// itemStackLimitOf is how many items of the kind one slot of an inventory holds, and false for a
// number that is no item.
func itemStackLimitOf(itemID state.ItemID, configuration config.ReadOnlySnapshot) (uint32, bool) {
	kind, known := itemKindsByID[itemID]
	if !known {
		return 0, false
	}
	return stackLimitByItemGroup[kind.group](kind.name, configuration), true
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
