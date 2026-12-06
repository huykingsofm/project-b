package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// What a rabbit is, in the configuration of the world: the first monster, sample content (R2). The
// stats are `monster.rabbit.stats.*`, and the time that its corpse lies is in milliseconds. The
// ranges of its auto mode are in units, from the place where it is made (the patrol range and the
// activity range) or from where it is (the chase range), and the reaction is in ticks of the zone.
var (
	monsterRabbitStats    = newCharacterStatsVars("monster.rabbit.stats")
	monsterRabbitProgress = newCharacterProgressVars("monster.rabbit.progress")
	monsterRabbitSkills   = config.NewVar[[]string]("monster.rabbit.skills")
	// monsterRabbitLoot is the names of the items that a rabbit may drop when it dies; the chance
	// and the count of each are `monster.rabbit.loot.<item>.chance_basis_points` and `.count`
	monsterRabbitLoot = config.NewVar[[]string]("monster.rabbit.loot")

	monsterRabbitCorpseMilliseconds = config.NewVar[int](
		"monster.rabbit.corpse_ms", config.Range(0, 600_000),
	)
	monsterRabbitPatrolRange = config.NewVar[int](
		"monster.rabbit.auto.patrol_range", config.Range(0, 32000),
	)
	monsterRabbitPatrolMovePercent = config.NewVar[int](
		"monster.rabbit.auto.patrol_move_percent", config.Range(0, 100),
	)
	monsterRabbitPatrolMaxDistance = config.NewVar[int](
		"monster.rabbit.auto.patrol_max_distance", config.Range(0, 32000),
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
	monsterRabbitReactionTicks = config.NewVar[int](
		"monster.rabbit.auto.reaction_ticks", config.Range(1, 100_000),
	)
	// monsterRabbitTargetKindsBitmask is the sum of the kinds of target that it goes after
	// (state.AutoTargetKinds): 1 the characters of another group, 2 the monsters, 4 the people
	monsterRabbitTargetKindsBitmask = config.NewVar[int](
		"monster.rabbit.auto.target_kinds_bitmask", config.Range(0, 7),
	)
	monsterRabbitSpawnerMaxAlive = config.NewVar[int](
		"monster.rabbit.spawner.max_alive", config.Range(1, 100_000),
	)
	monsterRabbitSpawnerRefillEveryMilliseconds = config.NewVar[int](
		"monster.rabbit.spawner.refill_every_milliseconds", config.Range(1, 3_600_000),
	)
)

func monsterRabbitTemplateOf(
	configuration config.ReadOnlySnapshot, tickMs uint32,
) state.CharacterTemplate {
	return state.CharacterTemplate{
		Species:     state.SpeciesRabbit,
		Stats:       monsterRabbitStats.statsOf(configuration),
		Progress:    monsterRabbitProgress.progressOf(configuration),
		CorpseTicks: uint32(monsterRabbitCorpseMilliseconds.Get(configuration)) / max(tickMs, 1),
		Auto: state.AutoMode{
			Enabled:           true,
			PatrolRange:       int32(monsterRabbitPatrolRange.Get(configuration)),
			PatrolMovePercent: int32(monsterRabbitPatrolMovePercent.Get(configuration)),
			PatrolMaxDistance: int32(monsterRabbitPatrolMaxDistance.Get(configuration)),
			ActivityRange:     int32(monsterRabbitActivityRange.Get(configuration)),
			EngageRange:       int32(monsterRabbitEngageRange.Get(configuration)),
			ChaseRange:        int32(monsterRabbitChaseRange.Get(configuration)),
			TargetKinds: state.AutoTargetKinds(
				monsterRabbitTargetKindsBitmask.Get(configuration),
			),
			ReactionTicks: uint32(monsterRabbitReactionTicks.Get(configuration)),
		},
	}
}

func monsterRabbitSpawnerLimitsOf(
	configuration config.ReadOnlySnapshot, tickMs uint32,
) (int32, uint64) {
	refillEvery := monsterRabbitSpawnerRefillEveryMilliseconds.Get(configuration)
	refillEveryTicks := uint64(refillEvery) / uint64(max(tickMs, 1))
	return int32(monsterRabbitSpawnerMaxAlive.Get(configuration)), refillEveryTicks
}
