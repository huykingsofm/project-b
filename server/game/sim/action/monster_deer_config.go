package action

import "github.com/huykingsofm/project-b/platform/config"

// What a deer is, in the configuration of the world: a monster that goes after a person and butts
// it, sample content (R2). Its variables are those of a form of a monster (`monster.deer.*`,
// monsterFormVars), and it has the names of the items that it may drop when it dies, the chance
// and the count of each being `monster.deer.loot.<item>.chance_basis_points` and `.count`; the
// spawner is the one of the species.
var (
	monsterDeerVars = newMonsterFormVars("monster.deer")
	monsterDeerLoot = config.NewVar[[]string]("monster.deer.loot")

	monsterDeerSpawnerMaxAlive = config.NewVar[int](
		"monster.deer.spawner.max_alive", config.Range(1, 100_000),
	)
	monsterDeerSpawnerRefillEveryMilliseconds = config.NewVar[int](
		"monster.deer.spawner.refill_every_milliseconds", config.Range(1, 3_600_000),
	)
)

func monsterDeerSpawnerLimitsOf(
	configuration config.ReadOnlySnapshot, tickMs uint32,
) (int32, uint64) {
	refillEvery := monsterDeerSpawnerRefillEveryMilliseconds.Get(configuration)
	refillEveryTicks := uint64(refillEvery) / uint64(max(tickMs, 1))
	return int32(monsterDeerSpawnerMaxAlive.Get(configuration)), refillEveryTicks
}
