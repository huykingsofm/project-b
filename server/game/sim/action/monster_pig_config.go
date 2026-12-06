package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// What a pig is, in the configuration of the world: a monster that never fights and runs from
// whoever hits it, sample content (R2). It is a piglet at first, and a student pig after the
// piglet was hit `monster.pig.piglet.transform.hits_taken` times. Each form has its variables
// (`monster.pig.piglet.*`, `monster.pig.student.*`, monsterFormVars); the spawner is the one of
// the species. A pig owns no skill and goes after no one, and it leaves no corpse and no loot.
var (
	monsterPigletVars  = newMonsterFormVars("monster.pig.piglet")
	monsterStudentVars = newMonsterFormVars("monster.pig.student")

	monsterPigletHitsTakenToTransform = config.NewVar[int](
		"monster.pig.piglet.transform.hits_taken", config.Range(1, 1_000_000),
	)

	monsterPigSpawnerMaxAlive = config.NewVar[int](
		"monster.pig.spawner.max_alive", config.Range(1, 100_000),
	)
	monsterPigSpawnerRefillEveryMilliseconds = config.NewVar[int](
		"monster.pig.spawner.refill_every_milliseconds", config.Range(1, 3_600_000),
	)
)

const (
	// pigletFormID is the form that a pig is made in, and studentFormID the one it takes.
	pigletFormID state.FormID = iota
	studentFormID
)

// monsterPigForms are the forms of a pig, by their numbers.
var monsterPigForms = []formDefinition{
	pigletFormID: {
		templateOf:   monsterPigletVars.templateOfSpecies(state.SpeciesPig),
		skillNames:   monsterPigletVars.skills,
		configPrefix: "monster.pig.piglet",
		transitions: []formTransition{{
			kind: hitsTakenFormTrigger,
			limitOf: func(configuration config.ReadOnlySnapshot) int32 {
				return int32(monsterPigletHitsTakenToTransform.Get(configuration))
			},
			to: studentFormID,
		}},
	},
	studentFormID: {
		templateOf:   monsterStudentVars.templateOfSpecies(state.SpeciesPig),
		skillNames:   monsterStudentVars.skills,
		configPrefix: "monster.pig.student",
	},
}

func monsterPigSpawnerLimitsOf(
	configuration config.ReadOnlySnapshot, tickMs uint32,
) (int32, uint64) {
	refillEvery := monsterPigSpawnerRefillEveryMilliseconds.Get(configuration)
	refillEveryTicks := uint64(refillEvery) / uint64(max(tickMs, 1))
	return int32(monsterPigSpawnerMaxAlive.Get(configuration)), refillEveryTicks
}
