package action

import (
	"encoding/json"
	"fmt"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/logging"
)

// What a character is when it is made, in the configuration of the world, for each species. The
// person that a player gets when it joins is sample content (R2): the values of the character of
// a test world, which the game of cultivation replaces with its own. The rabbit is the first
// monster.
//
// Each species has its stats (health, attack, defense) and the names of the skills that it owns
// when it is made (`skills`, of package skill). The numbers of each skill for the species are
// read by the skill from `<species>.skill.<name>.<number>` and are not declared (config.Lazy).
// The speed is in units a second, and the world file is refused when it does not come to whole
// units in the tick of a zone. The ranges of the auto mode of a monster are in units, from the
// place where it is made (the patrol range and the activity range) or from where it is (the
// chase range), the reaction in ticks of the zone, and the time that its corpse lies in
// milliseconds.
var (
	worldPlayerJoinMaxHealth = config.NewVar[int](
		"world.join.max_health", config.Range(1, 1_000_000),
	)
	worldPlayerJoinAttack  = config.NewVar[int]("world.join.attack", config.Range(0, 1_000_000))
	worldPlayerJoinDefense = config.NewVar[int]("world.join.defense", config.Range(0, 1_000_000))
	worldPlayerJoinSkills  = config.NewVar[[]string]("world.join.skills")
	// worldPlayerJoinSpeed is in units a second: 200 is about three tiles (64 units) a second. It
	// is the speed that a character begins with. Each zone works out how far that is in a tick of
	// its own; the clients are told the speed of each character in units a tick.
	worldPlayerJoinSpeed = config.NewVar[int](
		"world.join.speed_per_second", config.Range(1, 32000),
	)
	// worldPlayerJoinRadius is how far the body reaches from its middle, in units: the radius of
	// the art.
	worldPlayerJoinRadius = config.NewVar[int]("world.join.radius", config.Range(0, 32000))
	// worldPlayerJoinSight is how far the character sees, in units, when it is made: a screen of
	// the client before it is zoomed, about 1,000 units from its middle to the edge. What lies
	// farther is not told to the client, which limits how far it zooms out by it.
	worldPlayerJoinSight = config.NewVar[int](
		"world.join.sight_units", config.Range(0, int(zonelayerstate.MaxSightUnits)),
	)

	// the auto mode of a person: the ranges are in units, from the place where the mode is turned
	// on (the activity range) or from where the character is (the chase range), and the reaction
	// is in ticks of the zonelayer; a person never walks about, so it has no patrol range
	worldPlayerJoinAutoActivityRange = config.NewVar[int](
		"world.join.auto.activity_range", config.Range(0, 32000),
	)
	worldPlayerJoinAutoEngageRange = config.NewVar[int](
		"world.join.auto.engage_range", config.Range(0, 32000),
	)
	worldPlayerJoinAutoChaseRange = config.NewVar[int](
		"world.join.auto.chase_range", config.Range(0, 32000),
	)
	worldPlayerJoinAutoReactionTicks = config.NewVar[int](
		"world.join.auto.reaction_ticks", config.Range(1, 100_000),
	)

	monsterRabbitMaxHealth = config.NewVar[int](
		"monster.rabbit.max_health", config.Range(1, 1_000_000),
	)
	monsterRabbitAttack  = config.NewVar[int]("monster.rabbit.attack", config.Range(0, 1_000_000))
	monsterRabbitDefense = config.NewVar[int]("monster.rabbit.defense", config.Range(0, 1_000_000))
	monsterRabbitSkills  = config.NewVar[[]string]("monster.rabbit.skills")
	monsterRabbitSpeed   = config.NewVar[int](
		"monster.rabbit.speed_per_second", config.Range(1, 32000),
	)
	monsterRabbitRadius = config.NewVar[int]("monster.rabbit.radius", config.Range(0, 32000))
	// monsterRabbitSight is how far a rabbit sees, in units: it goes after nothing beyond it
	monsterRabbitSight = config.NewVar[int](
		"monster.rabbit.sight_units", config.Range(0, int(zonelayerstate.MaxSightUnits)),
	)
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
	// monsterRabbitVisibility is who is told of a rabbit: `sight` for the ones whose sight reaches
	// it, `all` for everyone who watches the zonelayer, wherever they are
	monsterRabbitVisibility = config.NewVar[state.Visibility](
		"monster.rabbit.visibility", config.Parse(parseVisibility),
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

// characterDefinitionsBySpecies is what the configuration says of each species: a new species is a
// new entry, and nothing that reads the table changes (R0).
var characterDefinitionsBySpecies = map[state.Species]characterDefinition{
	state.SpeciesPerson: {
		templateOf:   personTemplateOf,
		skillNames:   worldPlayerJoinSkills,
		skillsPrefix: "world.join",
	},
	state.SpeciesRabbit: {
		templateOf:      rabbitTemplateOf,
		spawnerLimitsOf: rabbitSpawnerLimitsOf,
		skillNames:      monsterRabbitSkills,
		skillsPrefix:    "monster.rabbit",
	},
}

// characterTemplateOf is what a character of the species is made from, by the configuration, in a
// zone whose tick is tickMs milliseconds long. It says false for a species that has no definition.
func characterTemplateOf(
	species state.Species, configuration config.ReadOnlySnapshot, tickMs uint32,
) (state.CharacterTemplate, bool) {
	definition, defined := characterDefinitionsBySpecies[species]
	if !defined {
		return state.CharacterTemplate{}, false
	}
	template := definition.templateOf(configuration, tickMs)
	template.Skills = definition.startingSkillsOf(configuration)
	return template, true
}

// monsterSpawnerSpecOf is the spawner that a place becomes by the configuration, in a zone whose
// tick is tickMs milliseconds long: how many monsters of the species it keeps alive, and how many
// ticks pass between one that appears and the next. It says false for a species that has none.
func monsterSpawnerSpecOf(
	place state.SpawnerPlace, configuration config.ReadOnlySnapshot, tickMs uint32,
) (state.SpawnerSpec, bool) {
	definition, defined := characterDefinitionsBySpecies[place.Species]
	if !defined || definition.spawnerLimitsOf == nil {
		return state.SpawnerSpec{}, false
	}
	maxAlive, refillEveryTicks := definition.spawnerLimitsOf(configuration, tickMs)
	return state.SpawnerSpec{
		SpawnerPlace: place, MaxAlive: maxAlive, RefillEveryTicks: refillEveryTicks,
	}, true
}

func personTemplateOf(configuration config.ReadOnlySnapshot, _ uint32) state.CharacterTemplate {
	return state.CharacterTemplate{
		Species: state.SpeciesPerson,
		Stats: state.CharacterStats{
			MaxHealth: int32(worldPlayerJoinMaxHealth.Get(configuration)),
			Attack:    int32(worldPlayerJoinAttack.Get(configuration)),
			Defense:   int32(worldPlayerJoinDefense.Get(configuration)),
		},
		SpeedPerSecond: int32(worldPlayerJoinSpeed.Get(configuration)),
		Radius:         int32(worldPlayerJoinRadius.Get(configuration)),
		Sight:          int32(worldPlayerJoinSight.Get(configuration)),
		Auto: state.AutoMode{
			ActivityRange: int32(worldPlayerJoinAutoActivityRange.Get(configuration)),
			EngageRange:   int32(worldPlayerJoinAutoEngageRange.Get(configuration)),
			ChaseRange:    int32(worldPlayerJoinAutoChaseRange.Get(configuration)),
			ReactionTicks: uint32(worldPlayerJoinAutoReactionTicks.Get(configuration)),
		},
	}
}

func rabbitTemplateOf(
	configuration config.ReadOnlySnapshot, tickMs uint32,
) state.CharacterTemplate {
	return state.CharacterTemplate{
		Species: state.SpeciesRabbit, Name: monsterRabbitName,
		Stats: state.CharacterStats{
			MaxHealth: int32(monsterRabbitMaxHealth.Get(configuration)),
			Attack:    int32(monsterRabbitAttack.Get(configuration)),
			Defense:   int32(monsterRabbitDefense.Get(configuration)),
		},
		SpeedPerSecond: int32(monsterRabbitSpeed.Get(configuration)),
		Radius:         int32(monsterRabbitRadius.Get(configuration)),
		Sight:          int32(monsterRabbitSight.Get(configuration)),
		Visibility:     monsterRabbitVisibility.Get(configuration),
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

// characterDefinition is how the configuration makes the characters of one species.
type characterDefinition struct {
	templateOf func(
		configuration config.ReadOnlySnapshot, tickMs uint32,
	) state.CharacterTemplate
	// spawnerLimitsOf is nil for a species that no spawner makes
	spawnerLimitsOf func(configuration config.ReadOnlySnapshot, tickMs uint32) (int32, uint64)
	// skillNames is the names of the skills that the species owns when it is made, and
	// skillsPrefix the start of the names in the configuration that give their numbers
	skillNames   config.Var[[]string]
	skillsPrefix string
}

// startingSkillsOf is the skills that a character of the species owns when it is made, in the
// order that the configuration names them, with the numbers that the configuration gives them. A
// name that is no skill is left out and logged, and so is a second skill of a kind.
func (definition characterDefinition) startingSkillsOf(
	configuration config.ReadOnlySnapshot,
) state.Skills {
	var skills state.Skills
	for _, name := range definition.skillNames.Get(configuration) {
		made, known := NewSkill(name, definition.skillsPrefix, configuration)
		if !known {
			logging.Warn("action: the configuration names a skill that is none, it is left out",
				"species", definition.skillsPrefix, "skill", name)
			continue
		}
		if _, owned := skills.ByID(made.ID()); !owned {
			skills = append(skills, made)
		}
	}
	return skills
}

// parseVisibility reads the text of a visibility in the configuration, a word between quotes.
func parseVisibility(text string) (state.Visibility, error) {
	var word string
	if err := json.Unmarshal([]byte(text), &word); err != nil {
		return 0, fmt.Errorf("%q is not a word between quotes: %w", text, err)
	}
	return state.ParseVisibility(word)
}
