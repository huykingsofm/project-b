package action

import "github.com/huykingsofm/project-b/platform/config"

// What a rabbit is, in the configuration of the world: the first monster, sample content (R2). Its
// variables are those of a form of a monster (`monster.rabbit.*`, monsterFormVars), and it has the
// names of the items that it may drop when it dies, the chance and the count of each being
// `monster.rabbit.loot.<item>.chance_basis_points` and `.count`; the spawner is the one of the
// species.
var (
	monsterRabbitVars = newMonsterFormVars("monster.rabbit")
	monsterRabbitLoot = config.NewVar[[]string]("monster.rabbit.loot")

	monsterRabbitSpawnerMaxAlive = config.NewVar[int](
		"monster.rabbit.spawner.max_alive", config.Range(1, 100_000),
	)
	monsterRabbitSpawnerRefillEveryMilliseconds = config.NewVar[int](
		"monster.rabbit.spawner.refill_every_milliseconds", config.Range(1, 3_600_000),
	)
)

func monsterRabbitSpawnerLimitsOf(
	configuration config.ReadOnlySnapshot, tickMs uint32,
) (int32, uint64) {
	refillEvery := monsterRabbitSpawnerRefillEveryMilliseconds.Get(configuration)
	refillEveryTicks := uint64(refillEvery) / uint64(max(tickMs, 1))
	return int32(monsterRabbitSpawnerMaxAlive.Get(configuration)), refillEveryTicks
}
