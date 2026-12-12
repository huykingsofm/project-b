package state

// ItemGroup is what a kind of item is for, which chooses what it does: it is worn, it teaches a
// skill, it is used, or it is only held. Sample content (R2).
type ItemGroup uint8

const (
	EquipmentItemGroup ItemGroup = iota + 1
	ActiveSkillItemGroup
	PassiveSkillItemGroup
	UsableItemGroup
	MaterialItemGroup
	BreakthroughPillItemGroup
)

// ItemKind is what a client is told of a kind of item, so that it offers only what the kind can
// do: its group, the slot of the equipment that it is worn in (for equipment) and the skill that it
// teaches (for an item of a skill, 0 otherwise), and the level of a breakthrough pill (0 for any
// other item).
type ItemKind struct {
	ItemID        ItemID
	Group         ItemGroup
	EquipmentSlot int
	SkillID       SkillID
	PillLevel     uint8
}
