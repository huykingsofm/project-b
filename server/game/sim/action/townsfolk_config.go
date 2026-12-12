package action

import (
	"slices"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// What a townsfolk is, in the configuration of the world: the looks that the townsfolk of the world
// file are drawn with, `townsfolk.looks`, numbered from 1 in their order; how fast it walks and
// how wide its body is, in units; who is told of it, `townsfolk.visibility`; how often, in ticks
// of the zonelayer, it looks whether it came to the next point of its way; and how long it waits
// at a point, a time picked by chance between the least and the most, in milliseconds. Sample
// content (R2) that the game replaces.
var (
	townsfolkLooks = config.NewVar[[]string]("townsfolk.looks")

	townsfolkWalkSpeedPerSecond = config.NewVar[int](
		"townsfolk.walk_speed_per_second", config.Range(1, maxStatValue),
	)
	townsfolkRadius     = config.NewVar[int]("townsfolk.radius", config.Range(0, 1000))
	townsfolkVisibility = config.NewVar[state.Visibility](
		"townsfolk.visibility", config.Parse(parseVisibility),
	)
	townsfolkReactionTicks = config.NewVar[int](
		"townsfolk.reaction_ticks", config.Range(1, 100_000),
	)
	townsfolkPauseMinMilliseconds = config.NewVar[int](
		"townsfolk.pause_min_milliseconds", config.Range(0, 600_000),
	)
	townsfolkPauseMaxMilliseconds = config.NewVar[int](
		"townsfolk.pause_max_milliseconds", config.Range(0, 600_000),
	)
)

// townsfolkHealth is the health of a townsfolk: it takes no damage, and has some so that it lives.
const townsfolkHealth = 1

// TownsfolkLookNames are the names of the looks of the townsfolk, in the order of their numbers
// from 1.
func TownsfolkLookNames(configuration config.ReadOnlySnapshot) []string {
	return slices.Clone(townsfolkLooks.Get(configuration))
}

// TownsfolkTemplateOf is what a townsfolk is made from: the word of its role as its name, the look
// with the number, and its way.
func TownsfolkTemplateOf(
	configuration config.ReadOnlySnapshot, name string, lookID state.LookID, way state.Way,
) state.CharacterTemplate {
	return state.CharacterTemplate{
		Species: state.SpeciesTownsfolk, Name: name, LookID: lookID, Way: way.Clone(),
		Stats: state.CharacterStats{
			MaxHealth:          townsfolkHealth,
			WalkSpeedPerSecond: int32(townsfolkWalkSpeedPerSecond.Get(configuration)),
			Radius:             int32(townsfolkRadius.Get(configuration)),
			Visibility:         townsfolkVisibility.Get(configuration),
		},
	}
}
