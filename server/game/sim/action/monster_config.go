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
	rabbitSpawnerMaxAlive = config.NewVar[int](
		"monster.rabbit.spawner.max_alive", config.Range(1, 100_000),
	)
	rabbitSpawnerRefillEveryMilliseconds = config.NewVar[int](
		"monster.rabbit.spawner.refill_every_milliseconds", config.Range(1, 3_600_000),
	)
	// monsterRabbitTargetKindsBitmask is the sum of the kinds of target that it goes after
	// (state.AutoTargetKinds): 1 the characters of another group, 2 the monsters, 4 the people
	monsterRabbitTargetKindsBitmask = config.NewVar[int](
		"monster.rabbit.auto.target_kinds_bitmask", config.Range(0, 7),
	)
)

// monsterRabbitName is what a rabbit is called.
const monsterRabbitName = "Thỏ"

// monsterDefinitionsBySpecies is what the configuration says of each species of monster: a new
// species is a new entry, and nothing that reads the table changes (R0).
var monsterDefinitionsBySpecies = map[state.Species]monsterDefinition{
	state.SpeciesRabbit: {templateOf: rabbitTemplateOf, spawnerLimitsOf: rabbitSpawnerLimitsOf},
}

// monsterTemplateOf is what a monster of the species is made from, by the configuration, in a zone
// whose tick is tickMs milliseconds long: it does what it does by itself from the start. It says
// false for a species that has no definition.
func monsterTemplateOf(
	species state.Species, configuration config.ReadOnlySnapshot, tickMs uint32,
) (state.CharacterTemplate, bool) {
	definition, defined := monsterDefinitionsBySpecies[species]
	if !defined {
		return state.CharacterTemplate{}, false
	}
	return definition.templateOf(configuration, tickMs), true
}

// monsterSpawnerSpecOf is the spawner that a place becomes by the configuration, in a zone whose
// tick is tickMs milliseconds long: how many monsters of the species it keeps alive, and how many
// ticks pass between one that appears and the next. It says false for a species that has no
// definition.
func monsterSpawnerSpecOf(
	place state.SpawnerPlace, configuration config.ReadOnlySnapshot, tickMs uint32,
) (state.SpawnerSpec, bool) {
	definition, defined := monsterDefinitionsBySpecies[place.Species]
	if !defined {
		return state.SpawnerSpec{}, false
	}
	maxAlive, refillEveryTicks := definition.spawnerLimitsOf(configuration, tickMs)
	return state.SpawnerSpec{
		SpawnerPlace: place, MaxAlive: maxAlive, RefillEveryTicks: refillEveryTicks,
	}, true
}

func rabbitTemplateOf(
	configuration config.ReadOnlySnapshot, tickMs uint32,
) state.CharacterTemplate {
	return state.CharacterTemplate{
		Species: state.SpeciesRabbit, Name: monsterRabbitName,
		MaxHealth:      int32(monsterRabbitMaxHealth.Get(configuration)),
		SpeedPerSecond: int32(monsterRabbitSpeed.Get(configuration)),
		Radius:         int32(monsterRabbitRadius.Get(configuration)),
		CorpseTicks:    uint32(monsterRabbitCorpseMs.Get(configuration)) / max(tickMs, 1),
		Auto: state.AutoMode{
			Enabled:       true,
			PatrolRange:   int32(monsterRabbitPatrolRange.Get(configuration)),
			ActivityRange: int32(monsterRabbitActivityRange.Get(configuration)),
			EngageRange:   int32(monsterRabbitEngageRange.Get(configuration)),
			ChaseRange:    int32(monsterRabbitChaseRange.Get(configuration)),
			TargetKinds: state.AutoTargetKinds(
				monsterRabbitTargetKindsBitmask.Get(configuration),
			),
			ReactionTicks: uint32(monsterRabbitReaction.Get(configuration)),
		},
	}
}

func rabbitSpawnerLimitsOf(configuration config.ReadOnlySnapshot, tickMs uint32) (int32, uint64) {
	refillEveryMilliseconds := uint64(rabbitSpawnerRefillEveryMilliseconds.Get(configuration))
	refillEveryTicks := refillEveryMilliseconds / uint64(max(tickMs, 1))
	return int32(rabbitSpawnerMaxAlive.Get(configuration)), refillEveryTicks
}

// monsterDefinition is how the configuration makes the monsters and the spawners of one species.
type monsterDefinition struct {
	templateOf func(
		configuration config.ReadOnlySnapshot, tickMs uint32,
	) state.CharacterTemplate
	spawnerLimitsOf func(configuration config.ReadOnlySnapshot, tickMs uint32) (int32, uint64)
}
