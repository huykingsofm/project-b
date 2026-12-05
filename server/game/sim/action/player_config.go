package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// What a person is when a player joins, in the configuration of the world: the values of the
// character of a test world, sample content (R2) that the game of cultivation replaces with its
// own. The stats are `player.stats.*`, the progress `player.progress.*`, and the number of slots of
// its inventory `player.inventory.slots`; its slots of equipment are those of equipment_slot.go.
// The auto mode is in units, from the place where the mode is turned on (the activity range) or
// from where the character is (the chase range), and the reaction is in ticks of the zonelayer; a
// person never walks about, so it has no patrol range.
var (
	playerStats    = newCharacterStatsVars("player.stats")
	playerProgress = newCharacterProgressVars("player.progress")
	playerSkills   = config.NewVar[[]string]("player.skills")

	playerInventorySlots = config.NewVar[int]("player.inventory.slots", config.Range(0, 1000))

	playerAutoActivityRange = config.NewVar[int](
		"player.auto.activity_range", config.Range(0, 32000),
	)
	playerAutoEngageRange = config.NewVar[int](
		"player.auto.engage_range", config.Range(0, 32000),
	)
	playerAutoChaseRange = config.NewVar[int](
		"player.auto.chase_range", config.Range(0, 32000),
	)
	playerAutoReactionTicks = config.NewVar[int](
		"player.auto.reaction_ticks", config.Range(1, 100_000),
	)
)

// A person has a slot of skills for each of the keys Q to Y, and a slot of the items that it uses
// for each of the keys 1 to 6.
const (
	playerSkillSlotCount      = 6
	playerUsableItemSlotCount = 6
)

func playerTemplateOf(configuration config.ReadOnlySnapshot, _ uint32) state.CharacterTemplate {
	return state.CharacterTemplate{
		Species:                  state.SpeciesPerson,
		Stats:                    playerStats.statsOf(configuration),
		Progress:                 playerProgress.progressOf(configuration),
		InventorySlotCount:       uint32(playerInventorySlots.Get(configuration)),
		EquipmentSlotCount:       equipmentSlotCount,
		PublicEquipmentSlotCount: publicEquipmentSlotCount,
		SkillSlotCount:           playerSkillSlotCount,
		UsableItemSlotCount:      playerUsableItemSlotCount,
		Auto: state.AutoMode{
			ActivityRange: int32(playerAutoActivityRange.Get(configuration)),
			EngageRange:   int32(playerAutoEngageRange.Get(configuration)),
			ChaseRange:    int32(playerAutoChaseRange.Get(configuration)),
			ReactionTicks: uint32(playerAutoReactionTicks.Get(configuration)),
		},
	}
}
