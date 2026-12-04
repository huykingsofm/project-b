package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/logging"
)

// What a character is when it is made, in the configuration of the world, for each species
// (player_config.go, monster_rabbit_config.go).
// Each species has its stats (`<species>.stats.*`), the names of the skills that it owns when it
// is made (`skills`, of package skill), its auto mode, and the items that a monster may drop
// (`loot`). The numbers of each skill for the species are read by the skill from
// `<species>.skill.<name>.<number>`, and those of each item of the loot from
// `<species>.loot.<item>.<number>`; they are not declared (config.Lazy).

// characterDefinitionsBySpecies is what the configuration says of each species: a new species is a
// new entry, and nothing that reads the table changes (R0).
var characterDefinitionsBySpecies = map[state.Species]characterDefinition{
	state.SpeciesPerson: {
		templateOf:   playerTemplateOf,
		skillNames:   playerSkills,
		configPrefix: "player",
	},
	state.SpeciesRabbit: {
		templateOf:      monsterRabbitTemplateOf,
		spawnerLimitsOf: monsterRabbitSpawnerLimitsOf,
		skillNames:      monsterRabbitSkills,
		lootItemNames:   &monsterRabbitLoot,
		configPrefix:    "monster.rabbit",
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

// characterDefinition is how the configuration makes the characters of one species.
type characterDefinition struct {
	templateOf func(
		configuration config.ReadOnlySnapshot, tickMs uint32,
	) state.CharacterTemplate
	// spawnerLimitsOf is nil for a species that no spawner makes
	spawnerLimitsOf func(configuration config.ReadOnlySnapshot, tickMs uint32) (int32, uint64)
	// skillNames is the names of the skills that the species owns when it is made, lootItemNames
	// the names of the items that it may drop when it dies (nil: none), and configPrefix the start
	// of the names in the configuration that give the numbers of both
	skillNames    config.Var[[]string]
	lootItemNames *config.Var[[]string]
	configPrefix  string
}

// startingSkillsOf is the skills that a character of the species owns when it is made, in the
// order that the configuration names them, with the numbers that the configuration gives them. A
// name that is no skill is left out and logged, and so is a second skill of a kind.
func (definition characterDefinition) startingSkillsOf(
	configuration config.ReadOnlySnapshot,
) state.Skills {
	var skills state.Skills
	for _, name := range definition.skillNames.Get(configuration) {
		made, known := NewSkill(name, definition.configPrefix, configuration)
		if !known {
			logging.Warn("action: the configuration names a skill that is none, it is left out",
				"species", definition.configPrefix, "skill", name)
			continue
		}
		if _, owned := skills.ByID(made.ID()); !owned {
			skills = append(skills, made)
		}
	}
	return skills
}
