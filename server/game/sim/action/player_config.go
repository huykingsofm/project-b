package action

import (
	"errors"
	"slices"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// What a person is when a player joins, in the configuration of the world: the values of the
// character of a test world, sample content (R2) that the game of cultivation replaces with its
// own. The looks that a player chooses from are `player.looks`, at least one, and the zones that a
// new character starts in, by their numbers from 1, `player.start_zones`, at least one. The stats
// are `player.stats.*`, the progress `player.progress.*`, and the number of slots of its inventory
// `player.inventory.slots`; its slots of equipment are those of equipment_slot.go. The auto mode is
// in units, from the place where the mode is turned on (the activity range) or from where the
// character is (the chase range), and the reaction is in ticks of the zonelayer; a person never
// walks about, so it has no patrol range.
var (
	playerStats    = newCharacterStatsVars("player.stats")
	playerProgress = newCharacterProgressVars("player.progress")
	playerSkills   = config.NewVar[[]string]("player.skills")
	playerLooks    = config.NewVar[[]string]("player.looks", config.Check(atLeastOneLook))
	playerStarts   = config.NewVar[[]int]("player.start_zones", config.Check(atLeastOneStart))

	// playerRespawnSeconds is how long a person that died waits to come back at the spawn point
	playerRespawnSeconds = config.NewVar[int]("player.respawn_seconds", config.Range(0, 3600))

	// playerCorpseSeconds is how long the body of a person that died lies where it fell before it
	// is taken off the ground; its sight stays
	playerCorpseSeconds = config.NewVar[int]("player.corpse_seconds", config.Range(0, 3600))

	// playerSayMinIntervalMilliseconds is how long a person waits between two lines that show over
	// its head
	playerSayMinIntervalMilliseconds = config.NewVar[int](
		"player.say.min_interval_milliseconds", config.Range(0, 600_000),
	)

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

// atLeastOneLook refuses a list of the looks that has none: a player could make no character.
func atLeastOneLook(looks []string) error {
	if len(looks) == 0 {
		return errors.New("a player has no look to choose")
	}
	return nil
}

// PlayerLookNames are the names of the looks that a player chooses from, in the order of their
// numbers from 1.
func PlayerLookNames(configuration config.ReadOnlySnapshot) []string {
	return slices.Clone(playerLooks.Get(configuration))
}

// PlayerLookCount is how many looks a player chooses from: the looks are numbered from 1 to it.
func PlayerLookCount(configuration config.ReadOnlySnapshot) int {
	return len(playerLooks.Get(configuration))
}

// atLeastOneStart refuses a list of the zones that a new character starts in that has none: a
// player could make no character.
func atLeastOneStart(zones []int) error {
	if len(zones) == 0 {
		return errors.New("a new character has no zone to start in")
	}
	return nil
}

// PlayerStartZones are the numbers of the zones, counted from 1, that a new character starts in,
// one of which its player chooses.
func PlayerStartZones(configuration config.ReadOnlySnapshot) []int {
	return slices.Clone(playerStarts.Get(configuration))
}

// isPlayerStartZone says whether the zone with the number is one that a new character starts in.
func isPlayerStartZone(zoneNumber int, configuration config.ReadOnlySnapshot) bool {
	return slices.Contains(playerStarts.Get(configuration), zoneNumber)
}

// isPlayerLook says whether the look is one that a player chooses from.
func isPlayerLook(lookID state.LookID, configuration config.ReadOnlySnapshot) bool {
	return lookID >= 1 && int(lookID) <= PlayerLookCount(configuration)
}

func playerTemplateOf(configuration config.ReadOnlySnapshot, _ uint32) state.CharacterTemplate {
	return state.CharacterTemplate{
		Species:             state.SpeciesPerson,
		Stats:               playerStats.statsOf(configuration),
		Progress:            playerProgress.progressOf(configuration),
		InventorySlotCount:  uint32(playerInventorySlots.Get(configuration)),
		EquipmentSlotCount:  uint32(len(equipmentSlotNames)),
		WeaponEquipmentSlot: weaponEquipmentSlot,
		SkillSlotCount:      playerSkillSlotCount,
		UsableItemSlotCount: playerUsableItemSlotCount,
		Auto: state.AutoMode{
			ActivityRange: int32(playerAutoActivityRange.Get(configuration)),
			EngageRange:   int32(playerAutoEngageRange.Get(configuration)),
			ChaseRange:    int32(playerAutoChaseRange.Get(configuration)),
			ReactionTicks: uint32(playerAutoReactionTicks.Get(configuration)),
		},
	}
}
