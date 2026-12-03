package testkit

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/config/configtest"
)

// gameValues is the value of every variable of the game, as a test world has them.
var gameValues = map[string]string{
	"world.cell_unit":                                              "16",
	"terrain.road.speed_delta_per_second":                          "20",
	"world.join.attack":                                            "1",
	"world.join.defense":                                           "0",
	"world.join.skills":                                            `["normal_attack"]`,
	"world.join.skill.normal_attack.range_units":                   "64",
	"world.join.skill.normal_attack.damage_scale_basis_points":     "10000",
	"world.join.skill.normal_attack.cooldown_milliseconds":         "16000",
	"world.join.max_health":                                        "100",
	"world.join.speed_per_second":                                  "3",
	"world.join.radius":                                            "12",
	"world.join.sight_units":                                       "1024",
	"world.join.auto.activity_range":                               "1024",
	"world.join.auto.engage_range":                                 "512",
	"world.join.auto.chase_range":                                  "768",
	"world.join.auto.reaction_ticks":                               "10",
	"world.inventory.slots":                                        "20",
	"world.inventory.stack_limit":                                  "99",
	"zonelayer.pickup.radius":                                      "128",
	"monster.rabbit.attack":                                        "6",
	"monster.rabbit.defense":                                       "0",
	"monster.rabbit.skills":                                        `["normal_attack"]`,
	"monster.rabbit.skill.normal_attack.range_units":               "48",
	"monster.rabbit.skill.normal_attack.damage_scale_basis_points": "8000",
	"monster.rabbit.skill.normal_attack.cooldown_milliseconds":     "16000",
	"monster.rabbit.max_health":                                    "10",
	"monster.rabbit.speed_per_second":                              "120",
	"monster.rabbit.radius":                                        "16",
	"monster.rabbit.sight_units":                                   "512",
	"monster.rabbit.visibility":                                    `"sight"`,
	"monster.rabbit.corpse_ms":                                     "5000",
	"monster.rabbit.auto.patrol_range":                             "192",
	"monster.rabbit.auto.activity_range":                           "512",
	"monster.rabbit.auto.engage_range":                             "256",
	"monster.rabbit.auto.chase_range":                              "384",
	"monster.rabbit.auto.reaction_ticks":                           "20",
	"monster.rabbit.auto.target_kinds_bitmask":                     "5",
	"monster.rabbit.spawner.max_alive":                             "3",
	"monster.rabbit.spawner.refill_every_milliseconds":             "250",
}

// ConfigDocument is the configuration of a test world: the values of the platform and of the game.
func ConfigDocument() map[string]string { return configtest.Document(gameValues) }

// ConfigDocumentWith is ConfigDocument with the values of the overrides on top.
func ConfigDocumentWith(overrides map[string]string) map[string]string {
	return configtest.Document(gameValues, overrides)
}

// ConfigSnapshot is the configuration of a test world, as a snapshot.
func ConfigSnapshot(t testing.TB) *config.Snapshot {
	t.Helper()
	return configtest.Snapshot(t, gameValues)
}

// ConfigSnapshotWith is ConfigSnapshot with the values of the overrides on top.
func ConfigSnapshotWith(t testing.TB, overrides map[string]string) *config.Snapshot {
	t.Helper()
	return configtest.Snapshot(t, gameValues, overrides)
}

// ConfigStoreWith is ConfigStore with the values of the overrides on top.
func ConfigStoreWith(t testing.TB, overrides map[string]string) *config.Store {
	t.Helper()
	return configtest.Store(t, gameValues, overrides)
}

// ConfigStore is a store that holds the configuration of a test world.
func ConfigStore(t testing.TB) *config.Store {
	t.Helper()
	return configtest.Store(t, gameValues)
}
