package testkit

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/config/configtest"
)

// the modifiers of the sword, of the boots and of the magic focus of a test world
const (
	testSwordModifiers = `[{"stat": "physical_attack", "amount": 10}]`
	testBootsModifiers = `[{"stat": "speed_per_second", "amount": 500, "kind": "basis_points"}]`
	testFocusModifiers = `[{"stat": "magic_attack", "amount": 10}]`
)

// gameValues is the value of every variable of the game, as a test world has them.
var gameValues = map[string]string{
	"world.cell_unit":                                              "16",
	"terrain.road.speed_delta_per_second":                          "20",
	"player.stats.physical_attack":                                 "1",
	"player.stats.physical_defense":                                "0",
	"player.looks":                                                 `["look_1","look_2"]`,
	"player.skills":                                                `["normal_attack"]`,
	"player.skill.normal_attack.range_units":                       "64",
	"player.skill.normal_attack.damage_scale_basis_points":         "10000",
	"player.skill.normal_attack.cooldown_milliseconds":             "16000",
	"player.skill.dragon_flight.range_units":                       "443",
	"player.skill.dragon_flight.start_units":                       "42",
	"player.skill.dragon_flight.radius_units":                      "42",
	"player.skill.dragon_flight.speed_per_second":                  "406",
	"player.skill.dragon_flight.damage_scale_basis_points":         "15000",
	"player.skill.dragon_flight.cooldown_milliseconds":             "3000",
	"player.progress.spiritual_qi":                                 "0",
	"player.progress.major_realm":                                  "0",
	"player.progress.minor_realm":                                  "0",
	"player.progress.experience":                                   "0",
	"player.progress.level":                                        "0",
	"player.stats.max_energy":                                      "0",
	"player.stats.max_health":                                      "100",
	"player.stats.magic_attack":                                    "0",
	"player.stats.magic_defense":                                   "0",
	"player.stats.critical_rate_basis_points":                      "0",
	"player.stats.critical_damage_basis_points":                    "10000",
	"player.stats.accuracy":                                        "0",
	"player.stats.dodge":                                           "0",
	"player.stats.enlightenment":                                   "0",
	"player.stats.luck":                                            "0",
	"player.stats.visibility":                                      `"sight"`,
	"player.stats.speed_per_second":                                "3",
	"player.stats.radius":                                          "12",
	"player.stats.sight_units":                                     "1024",
	"player.auto.activity_range":                                   "1024",
	"player.auto.engage_range":                                     "512",
	"player.auto.chase_range":                                      "768",
	"player.auto.reaction_ticks":                                   "10",
	"player.inventory.slots":                                       "20",
	"hidden.tick_milliseconds":                                     "1000",
	"zonelayer.pickup.radius":                                      "128",
	"zonelayer.item.expiry_milliseconds":                           "60000",
	"zonelayer.loot.spread_units":                                  "24",
	"monster.rabbit.loot":                                          "[]",
	"item.healing_pill.stack_limit":                                "20",
	"item.rabbit_fur.stack_limit":                                  "99",
	"item.sword.modifiers":                                         testSwordModifiers,
	"item.boots.modifiers":                                         testBootsModifiers,
	"item.magic_focus.modifiers":                                   testFocusModifiers,
	"item.healing_pill.heal":                                       "50",
	"item.healing_pill.cooldown_milliseconds":                      "5000",
	"monster.rabbit.stats.physical_attack":                         "6",
	"monster.rabbit.stats.physical_defense":                        "0",
	"monster.rabbit.skills":                                        `["normal_attack"]`,
	"monster.rabbit.skill.normal_attack.range_units":               "48",
	"monster.rabbit.skill.normal_attack.damage_scale_basis_points": "8000",
	"monster.rabbit.skill.normal_attack.cooldown_milliseconds":     "16000",
	"monster.rabbit.progress.spiritual_qi":                         "0",
	"monster.rabbit.progress.major_realm":                          "0",
	"monster.rabbit.progress.minor_realm":                          "0",
	"monster.rabbit.progress.experience":                           "0",
	"monster.rabbit.progress.level":                                "0",
	"monster.rabbit.stats.max_energy":                              "0",
	"monster.rabbit.stats.max_health":                              "10",
	"monster.rabbit.stats.magic_attack":                            "0",
	"monster.rabbit.stats.magic_defense":                           "0",
	"monster.rabbit.stats.critical_rate_basis_points":              "0",
	"monster.rabbit.stats.critical_damage_basis_points":            "10000",
	"monster.rabbit.stats.accuracy":                                "0",
	"monster.rabbit.stats.dodge":                                   "0",
	"monster.rabbit.stats.enlightenment":                           "0",
	"monster.rabbit.stats.luck":                                    "0",
	"monster.rabbit.stats.speed_per_second":                        "120",
	"monster.rabbit.stats.radius":                                  "16",
	"monster.rabbit.stats.sight_units":                             "512",
	"monster.rabbit.stats.visibility":                              `"sight"`,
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
