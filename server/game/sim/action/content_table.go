package action

import (
	"cmp"
	"maps"
	"slices"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/text"
)

// The kinds of the things of the content, which their words are keyed by (`<kind>.<name>.name`).
const (
	itemContentKind          = "item"
	skillContentKind         = "skill"
	statContentKind          = "stat"
	equipmentSlotContentKind = "equipment_slot"
	damageContentKind        = "damage_kind"
	realmContentKind         = "realm"
	lookContentKind          = "look"
)

// The units of the quantities of the properties, which a client writes in the language of its
// player.
const (
	countUnit        = "count"
	flatUnit         = "flat"
	basisPointsUnit  = "basis_points"
	millisecondsUnit = "milliseconds"
	unitsUnit        = "units"
	unitsPerSecond   = "units_per_second"
	healthUnit       = "health"
)

// modifierUnitsByKind is the unit of the amount of each kind of modifier (R0).
var modifierUnitsByKind = map[state.ModifierKind]string{
	state.FlatModifierKind: flatUnit, state.BasisPointsModifierKind: basisPointsUnit,
}

// playerConfigPrefix is the prefix of the configuration of a player, whose numbers of a skill are
// the ones a description tells.
const playerConfigPrefix = "player"

// contentKinds are the kinds of the things of the content that the tables of the game hold, each
// with how its things are made from the configuration. A new kind is a row (R0).
var contentKinds = []func(configuration config.ReadOnlySnapshot) []text.ContentThing{
	itemContentThings, skillContentThings, statContentThings, equipmentSlotContentThings,
	damageContentThings, realmContentThings, lookContentThings,
}

// realmNames are the names of the major realms, by their numbers from 0: sample content (R2). A
// realm past the last is shown as the last.
var realmNames = []string{
	"mortal", "qi_refining", "foundation", "golden_core", "nascent_soul", "spirit_transformation",
}

// itemPropertiesByGroup are the properties of a kind of item of each group (R0). The modifiers of
// an item that teaches a passive skill are the skill's.
var itemPropertiesByGroup = map[state.ItemGroup]func(
	kind itemKind, configuration config.ReadOnlySnapshot,
) []text.Property{
	state.EquipmentItemGroup:    equipmentItemProperties,
	state.ActiveSkillItemGroup:  skillItemProperties,
	state.PassiveSkillItemGroup: skillItemProperties,
	state.UsableItemGroup:       usableItemProperties,
	state.MaterialItemGroup: func(kind itemKind, cfg config.ReadOnlySnapshot) []text.Property {
		return []text.Property{stackLimitProperty(kind, cfg)}
	},
}

// skillPropertiesByID are the properties of each kind of skill, from a skill of a player (R0).
var skillPropertiesByID = map[state.SkillID]func(
	skill state.Skill, configuration config.ReadOnlySnapshot,
) []text.Property{
	NormalAttackSkillID: func(skill state.Skill, _ config.ReadOnlySnapshot) []text.Property {
		attack, _ := skill.(NormalAttackSkill)
		return []text.Property{
			shownProperty("range", text.Quantity(int64(attack.rangeUnits), unitsUnit)),
			hiddenProperty("scale", text.Quantity(int64(attack.damageScaleBasisPoints),
				basisPointsUnit)),
			shownProperty("cooldown", text.Quantity(int64(attack.cooldownMilliseconds),
				millisecondsUnit)),
			hiddenProperty("damage",
				text.Thing(damageContentKind, damageKindNames[PhysicalDamage])),
		}
	},
	DragonFlightSkillID: func(skill state.Skill, _ config.ReadOnlySnapshot) []text.Property {
		flight, _ := skill.(DragonFlightSkill)
		return []text.Property{
			shownProperty("range", text.Quantity(int64(flight.rangeUnits), unitsUnit)),
			hiddenProperty("scale", text.Quantity(int64(flight.damageScaleBasisPoints),
				basisPointsUnit)),
			shownProperty("cooldown", text.Quantity(int64(flight.cooldownMilliseconds),
				millisecondsUnit)),
			hiddenProperty("damage", text.Thing(damageContentKind, damageKindNames[MagicDamage])),
			hiddenProperty("speed", text.Quantity(int64(flight.speedPerSecond), unitsPerSecond)),
		}
	},
	// what magic focus does is the modifiers of the item that teaches it
	MagicFocusSkillID: func(_ state.Skill, configuration config.ReadOnlySnapshot) []text.Property {
		return modifierProperties(itemModifiersOf(magicFocusSkillName, configuration))
	},
}

// ContentThings returns every thing of the content that the tables of the game hold (the kinds of
// item, the skills, the stats, the slots of the equipment, the kinds of damage), with the
// properties that the configuration gives them: the numbers of a skill are those of a player.
// The species are the world file's.
func ContentThings(configuration config.ReadOnlySnapshot) []text.ContentThing {
	var things []text.ContentThing
	for _, kind := range contentKinds {
		things = append(things, kind(configuration)...)
	}
	return things
}

func itemContentThings(configuration config.ReadOnlySnapshot) []text.ContentThing {
	things := make([]text.ContentThing, 0, len(itemKindsByID))
	for _, itemID := range slices.Sorted(maps.Keys(itemKindsByID)) {
		kind := itemKindsByID[itemID]
		things = append(things, text.ContentThing{
			Kind: itemContentKind, Number: uint32(itemID), Name: kind.name,
			Properties: itemPropertiesByGroup[kind.group](kind, configuration),
		})
	}
	return things
}

func skillContentThings(configuration config.ReadOnlySnapshot) []text.ContentThing {
	var things []text.ContentThing
	for _, name := range SkillNames() {
		skill, _ := NewSkill(name, playerConfigPrefix, configuration)
		things = append(things, text.ContentThing{
			Kind: skillContentKind, Number: uint32(skill.ID()), Name: name,
			Properties: skillPropertiesByID[skill.ID()](skill, configuration),
		})
	}
	slices.SortFunc(things, byNumber)
	return things
}

func statContentThings(config.ReadOnlySnapshot) []text.ContentThing {
	var things []text.ContentThing
	for name, stat := range statsByName {
		things = append(things, text.ContentThing{
			Kind: statContentKind, Number: uint32(stat), Name: name,
		})
	}
	slices.SortFunc(things, byNumber)
	return things
}

func equipmentSlotContentThings(config.ReadOnlySnapshot) []text.ContentThing {
	things := make([]text.ContentThing, 0, len(equipmentSlotNames))
	for slot, name := range equipmentSlotNames {
		things = append(things, text.ContentThing{
			Kind: equipmentSlotContentKind, Number: uint32(slot), Name: name,
		})
	}
	return things
}

func damageContentThings(config.ReadOnlySnapshot) []text.ContentThing {
	var things []text.ContentThing
	for _, kind := range slices.Sorted(maps.Keys(damageKindNames)) {
		things = append(things, text.ContentThing{
			Kind: damageContentKind, Number: uint32(kind), Name: damageKindNames[kind],
		})
	}
	return things
}

// byNumber orders the things of a kind by their numbers.
func byNumber(a, b text.ContentThing) int { return cmp.Compare(a.Number, b.Number) }

// equipmentItemProperties are the properties of an item that is worn: the modifiers that it gives
// and its slot.
func equipmentItemProperties(kind itemKind, configuration config.ReadOnlySnapshot) []text.Property {
	return append(modifierProperties(itemModifiersOf(kind.name, configuration)),
		shownProperty("slot", text.Thing(equipmentSlotContentKind,
			equipmentSlotNames[kind.equipmentSlot])))
}

// usableItemProperties are the properties of an item that is used: what it does, how long the
// character waits before it uses one again, and how many a stack holds.
func usableItemProperties(kind itemKind, configuration config.ReadOnlySnapshot) []text.Property {
	cooldown := config.Lazy(configuration, "item."+kind.name+".cooldown_milliseconds",
		parseItemNumber, 0)
	return append(kind.use.properties(kind.name, configuration),
		shownProperty("cooldown", text.Quantity(int64(cooldown), millisecondsUnit)),
		stackLimitProperty(kind, configuration))
}

// stackLimitProperty is how many of the item a stack holds, which a description does not show.
func stackLimitProperty(kind itemKind, configuration config.ReadOnlySnapshot) text.Property {
	limit := configuredItemStackLimit(kind.name, configuration)
	return hiddenProperty("stack_limit", text.Quantity(int64(limit), countUnit))
}

func realmContentThings(config.ReadOnlySnapshot) []text.ContentThing {
	things := make([]text.ContentThing, 0, len(realmNames))
	for number, name := range realmNames {
		things = append(things, text.ContentThing{
			Kind: realmContentKind, Number: uint32(number), Name: name,
		})
	}
	return things
}

// lookContentThings are the looks that a player chooses from, numbered from 1 in their order.
func lookContentThings(configuration config.ReadOnlySnapshot) []text.ContentThing {
	looks := playerLooks.Get(configuration)
	things := make([]text.ContentThing, 0, len(looks))
	for index, name := range looks {
		things = append(things, text.ContentThing{
			Kind: lookContentKind, Number: uint32(index + 1), Name: name,
		})
	}
	return things
}

// skillItemProperties are the properties of an item that teaches a skill: the skill.
func skillItemProperties(kind itemKind, _ config.ReadOnlySnapshot) []text.Property {
	return []text.Property{shownProperty("skill", text.Thing(skillContentKind, kind.skillName))}
}

// modifierProperties are the modifiers as properties, each named by its stat and shown.
func modifierProperties(modifiers []state.Modifier) []text.Property {
	properties := make([]text.Property, 0, len(modifiers))
	for _, modifier := range modifiers {
		properties = append(properties, shownProperty(statNameOf(modifier.Stat),
			text.Quantity(int64(modifier.Amount), modifierUnitsByKind[modifier.Kind])))
	}
	return properties
}

// statNameOf is the name of the stat in the configuration.
func statNameOf(stat state.StatSet) string {
	for name, each := range statsByName {
		if each == stat {
			return name
		}
	}
	return ""
}

func shownProperty(name string, value text.Value) text.Property {
	return text.Property{Name: name, Value: value, Shown: true}
}

func hiddenProperty(name string, value text.Value) text.Property {
	return text.Property{Name: name, Value: value}
}
