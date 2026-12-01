package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// What a rabbit is, in the configuration of the world: the first monster. The speed is in units a
// second, and the world file is refused when it does not come to whole units in the tick of a zone
// that has a spawner of rabbits. The ranges are in units, from the place where the rabbit is made
// (the patrol range and the activity range) or from where it is (the chase range), the reaction in
// ticks of the zone, and the time that its corpse lies in milliseconds.
var (
	monsterRabbitMaxHealth = config.NewVar[int](
		"monster.rabbit.max_health", config.Range(1, 1_000_000),
	)
	monsterRabbitSpeed = config.NewVar[int](
		"monster.rabbit.speed_per_second", config.Range(1, 32000),
	)
	monsterRabbitRadius   = config.NewVar[int]("monster.rabbit.radius", config.Range(0, 32000))
	monsterRabbitCorpseMs = config.NewVar[int](
		"monster.rabbit.corpse_ms", config.Range(0, 600_000),
	)
	monsterRabbitPatrolRange = config.NewVar[int](
		"monster.rabbit.auto.patrol_range", config.Range(0, 32000),
	)
	monsterRabbitActivityRange = config.NewVar[int](
		"monster.rabbit.auto.activity_range", config.Range(0, 32000),
	)
	monsterRabbitEngageRange = config.NewVar[int](
		"monster.rabbit.auto.engage_range", config.Range(0, 32000),
	)
	monsterRabbitChaseRange = config.NewVar[int](
		"monster.rabbit.auto.chase_range", config.Range(0, 32000),
	)
	monsterRabbitReaction = config.NewVar[int](
		"monster.rabbit.auto.reaction_ticks", config.Range(1, 100_000),
	)
	// monsterRabbitTargets is the sum of the targets that it goes after (state.AutoTargets): 1 the
	// characters of another group, 2 the monsters, 4 the people
	monsterRabbitTargets = config.NewVar[int]("monster.rabbit.auto.targets", config.Range(0, 7))
)

// monsterRabbitName is what a rabbit is called.
const monsterRabbitName = "Thỏ"

// MonsterRabbitSpeedPerSecond is the speed of a rabbit in the configuration, in units a second, for
// whoever checks that it comes to whole units in the tick of a zone.
func MonsterRabbitSpeedPerSecond(cfg config.ReadOnlySnapshot) int {
	return monsterRabbitSpeed.Get(cfg)
}

// monsterTemplateOf is what a monster of the species is made from, by the configuration, in a zone
// whose tick is tickMs milliseconds long: it does what it does by itself from the start.
func monsterTemplateOf(
	species state.Species, cfg config.ReadOnlySnapshot, tickMs uint32,
) (state.CharacterTemplate, bool) {
	if species != state.SpeciesRabbit {
		return state.CharacterTemplate{}, false
	}
	return state.CharacterTemplate{
		Species: species, Name: monsterRabbitName,
		MaxHealth:      int32(monsterRabbitMaxHealth.Get(cfg)),
		SpeedPerSecond: int32(monsterRabbitSpeed.Get(cfg)),
		Radius:         int32(monsterRabbitRadius.Get(cfg)),
		CorpseTicks:    uint32(monsterRabbitCorpseMs.Get(cfg)) / max(tickMs, 1),
		Auto: state.AutoMode{
			Enabled:       true,
			PatrolRange:   int32(monsterRabbitPatrolRange.Get(cfg)),
			ActivityRange: int32(monsterRabbitActivityRange.Get(cfg)),
			EngageRange:   int32(monsterRabbitEngageRange.Get(cfg)),
			ChaseRange:    int32(monsterRabbitChaseRange.Get(cfg)),
			Targets:       state.AutoTargets(monsterRabbitTargets.Get(cfg)),
			ReactionTicks: uint32(monsterRabbitReaction.Get(cfg)),
		},
	}, true
}
