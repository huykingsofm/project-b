package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/shared/logging"
)

// What a character is when it is made, in the configuration of the world, for each form of each
// species (player_config.go, monster_rabbit_config.go, monster_pig_config.go,
// monster_deer_config.go).
// Each form has its stats (`<form>.stats.*`), the names of the skills that it owns when it is made
// (`skills`), its auto mode, and the items that a monster may drop (`loot`). The numbers of a skill
// are the same for every species (`skills.<name>.<number>`, skill_table.go); those of each item of
// the loot are read from `<form>.loot.<item>.<number>`, not declared (config.Lazy).

// characterDefinitionsBySpecies is what the configuration says of each species: a new species is a
// new entry, and nothing that reads the table changes (R0). A species has one form or more, the
// first of which (form 0) is the one that is made.
var characterDefinitionsBySpecies = map[state.Species]characterDefinition{
	state.SpeciesPerson: {
		cultivation: newSpeciesCultivationVars("cultivation.person", true),
		forms: []formDefinition{{
			templateOf:   playerTemplateOf,
			skillNames:   playerSkills,
			configPrefix: "player",
		}},
	},
	state.SpeciesRabbit: {
		cultivation:     newSpeciesCultivationVars("cultivation.rabbit", false),
		spawnerLimitsOf: monsterRabbitSpawnerLimitsOf,
		forms: []formDefinition{{
			templateOf:    monsterRabbitVars.templateOfSpecies(state.SpeciesRabbit),
			skillNames:    monsterRabbitVars.skills,
			lootItemNames: &monsterRabbitLoot,
			configPrefix:  "monster.rabbit",
		}},
	},
	state.SpeciesPig: {
		cultivation:     newSpeciesCultivationVars("cultivation.pig", false),
		spawnerLimitsOf: monsterPigSpawnerLimitsOf,
		forms:           monsterPigForms,
	},
	state.SpeciesDeer: {
		cultivation:     newSpeciesCultivationVars("cultivation.deer", false),
		spawnerLimitsOf: monsterDeerSpawnerLimitsOf,
		forms: []formDefinition{{
			templateOf:    monsterDeerVars.templateOfSpecies(state.SpeciesDeer),
			skillNames:    monsterDeerVars.skills,
			lootItemNames: &monsterDeerLoot,
			configPrefix:  "monster.deer",
		}},
	},
}

// characterTemplateOf is what a character of the form of the species is made from, by the
// configuration, in a zone whose tick is tickMs milliseconds long. It says false for a species
// that has no definition, and for a form that the species has not.
func characterTemplateOf(
	species state.Species, form state.FormID, configuration config.ReadOnlySnapshot, tickMs uint32,
) (state.CharacterTemplate, bool) {
	definition, defined := formDefinitionOf(species, form)
	if !defined {
		return state.CharacterTemplate{}, false
	}
	template := definition.templateOf(configuration, tickMs)
	template.Form = form
	template.Skills = definition.startingSkillsOf(configuration)
	template.QiFromMajorRealm = uint32(
		characterDefinitionsBySpecies[species].cultivation.qiFromMajorRealm.Get(configuration),
	)
	return template, true
}

// formDefinitionOf is the definition of the form of the species, and false for a species or a form
// that has none.
func formDefinitionOf(species state.Species, form state.FormID) (formDefinition, bool) {
	definition, defined := characterDefinitionsBySpecies[species]
	if !defined || int(form) >= len(definition.forms) {
		return formDefinition{}, false
	}
	return definition.forms[form], true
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

// characterDefinition is how the configuration makes the characters of one species: how they
// cultivate, and its forms, by their numbers.
type characterDefinition struct {
	cultivation speciesCultivationVars
	// spawnerLimitsOf is nil for a species that no spawner makes
	spawnerLimitsOf func(configuration config.ReadOnlySnapshot, tickMs uint32) (int32, uint64)
	forms           []formDefinition
}

// formDefinition is how the configuration makes a character in one form of its species, and when
// it leaves the form for another.
type formDefinition struct {
	templateOf func(
		configuration config.ReadOnlySnapshot, tickMs uint32,
	) state.CharacterTemplate
	// transitions are the ways out of the form, tried in order (formTriggersByKind)
	transitions []formTransition
	// skillNames is the names of the skills that the species owns when it is made, lootItemNames
	// the names of the items that it may drop when it dies (nil: none), and configPrefix the start
	// of the names in the configuration of the form (the chances of its loot); the numbers of a
	// skill are the skill's, whoever owns it (skillNumber)
	skillNames    config.Var[[]string]
	lootItemNames *config.Var[[]string]
	configPrefix  string
}

// startingSkillsOf is the skills that a character of the species owns when it is made, in the
// order that the configuration names them. A name that is no skill is left out and logged, and so
// is a second skill of a kind.
func (definition formDefinition) startingSkillsOf(
	configuration config.ReadOnlySnapshot,
) state.Skills {
	var skills state.Skills
	for _, name := range definition.skillNames.Get(configuration) {
		made, known := NewSkill(name)
		if !known {
			logging.Warn("action: the configuration names a skill that is none, it is left out",
				"species", definition.configPrefix, "skill", name)
			continue
		}
		if _, owned := skills.ByID(made.ID); !owned {
			skills = append(skills, made)
		}
	}
	return skills
}
