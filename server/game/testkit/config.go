package testkit

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/config/configtest"
)

// the modifiers of the sword, of the boots and of the magic focus of a test world
const (
	testSwordModifiers = `[{"stat": "physical_attack", "amount": 1000}]`
	testBootsModifiers = `[{"stat": "walk_speed_per_second", "amount": 500, ` +
		`"kind": "basis_points"}]`
	testFocusModifiers = `[{"stat": "magic_attack", "amount": 1000}]`
)

// gameValues is the value of every variable of the game, as a test world has them.
var gameValues = map[string]string{
	"world.cell_unit":                                "16",
	"terrain.road.speed_delta_per_second":            "20",
	"player.stats.physical_attack":                   "100",
	"player.stats.physical_defense":                  "0",
	"player.looks":                                   `["look_1","look_2"]`,
	"player.start_zones":                             `[1,2]`,
	"townsfolk.looks":                                `[]`,
	"townsfolk.walk_speed_per_second":                `60`,
	"townsfolk.radius":                               `16`,
	"townsfolk.visibility":                           `"all"`,
	"townsfolk.reaction_ticks":                       `10`,
	"townsfolk.pause_min_milliseconds":               `1500`,
	"townsfolk.pause_max_milliseconds":               `4000`,
	"player.skills":                                  `["normal_attack"]`,
	"skills.normal_attack.min_range_units":           "64",
	"skills.normal_attack.damage_scale_basis_points": "10000",
	"skills.normal_attack.cooldown_milliseconds":     "16000",
	"skills.dragon_flight.range_units":               "400",
	"skills.dragon_flight.max_range_units":           "665",
	"skills.dragon_flight.charge_milliseconds":       "2000",
	"skills.dragon_flight.hold_milliseconds":         "3000",
	"skills.dragon_flight.broken_cooldown_percent":   "50",
	"skills.dragon_flight.start_units":               "42",
	"skills.dragon_flight.radius_units":              "42",
	"skills.dragon_flight.body_units":                "208",
	"skills.dragon_flight.charge_move_speed_percent": "50",
	"skills.dragon_flight.speed_per_second":          "406",
	"skills.dragon_flight.damage_scale_basis_points": "15000",
	"skills.dragon_flight.cooldown_milliseconds":     "3000",
	"player.progress.spiritual_qi":                   "0",
	"player.progress.major_realm":                    "0",
	"player.progress.minor_realm":                    "0",
	"player.progress.experience":                     "0",
	"player.progress.level":                          "0",
	"zone.spiritual_qi.period_milliseconds":          "1000",
	"potential.groups":                               potentialGroupsText,
	"cultivation.person.absorbs_when":                "2",
	"cultivation.person.climbs_by":                   "1",
	"cultivation.person.qi_from_major_realm":         "1",

	"cultivation.person.breakthrough.enlightenment_basis_points":        "20",
	"cultivation.person.breakthrough.surplus_basis_points":              "2000",
	"cultivation.person.breakthrough.greatest_basis_points":             "9500",
	"cultivation.person.breakthrough.pill_basis_points":                 "1000",
	"cultivation.person.breakthrough.pill_minor_step_loss_basis_points": "100",
	"cultivation.person.breakthrough.pill_higher_level_basis_points":    "1000",
	"cultivation.person.breakthrough.pills_at_most":                     "3",
	"cultivation.person.breakthrough.failure_health_basis_points":       "3000",

	"cultivation.rabbit.absorbs_when":                        "1",
	"cultivation.rabbit.climbs_by":                           "0",
	"cultivation.rabbit.qi_from_major_realm":                 "0",
	"cultivation.pig.absorbs_when":                           "0",
	"cultivation.pig.climbs_by":                              "0",
	"cultivation.pig.qi_from_major_realm":                    "0",
	"cultivation.person.ladder":                              cultivationPersonLadderText,
	"cultivation.person.levels":                              cultivationPersonLevelsText,
	"cultivation.person.experience_when_killed":              `20`,
	"cultivation.rabbit.ladder":                              cultivationRabbitLadderText,
	"cultivation.rabbit.levels":                              cultivationRabbitLevelsText,
	"cultivation.rabbit.experience_when_killed":              `10`,
	"cultivation.deer.absorbs_when":                          "1",
	"cultivation.deer.climbs_by":                             "0",
	"cultivation.deer.qi_from_major_realm":                   "0",
	"cultivation.deer.ladder":                                cultivationDeerLadderText,
	"cultivation.deer.levels":                                cultivationDeerLevelsText,
	"cultivation.deer.experience_when_killed":                `10`,
	"cultivation.pig.ladder":                                 `[]`,
	"cultivation.pig.levels":                                 cultivationPigLevelsText,
	"cultivation.pig.experience_when_killed":                 `0`,
	"player.stats.max_energy":                                "0",
	"zonelayer.regen.health_units":                           "100",
	"zonelayer.regen.stamina_units":                          "1000",
	"character.run.start_stamina_units":                      "1000",
	"character.run.stamina_units_per_tick":                   "10",
	"zonelayer.regen.period_milliseconds":                    "5000",
	"player.stats.max_health":                                "10000",
	"player.stats.magic_attack":                              "0",
	"player.stats.magic_defense":                             "0",
	"player.stats.critical_rate_basis_points":                "0",
	"player.stats.critical_damage_basis_points":              "10000",
	"player.stats.accuracy":                                  "0",
	"player.stats.dodge":                                     "0",
	"player.stats.enlightenment":                             "0",
	"player.stats.luck":                                      "0",
	"player.stats.visibility":                                `"sight"`,
	"player.stats.walk_speed_per_second":                     "3",
	"player.stats.run_speed_bonus_per_second":                "40",
	"player.stats.max_stamina":                               "10000",
	"player.stats.radius":                                    "12",
	"player.stats.sight_units":                               "1024",
	"player.auto.activity_range":                             "1024",
	"player.auto.engage_range":                               "512",
	"player.auto.chase_range":                                "768",
	"player.auto.reaction_ticks":                             "10",
	"player.respawn_seconds":                                 "10",
	"player.corpse_seconds":                                  "5",
	"player.say.min_interval_milliseconds":                   "1500",
	"player.inventory.slots":                                 "20",
	"hidden.tick_milliseconds":                               "1000",
	"zonelayer.pickup.radius":                                "128",
	"zonelayer.item.expiry_milliseconds":                     "60000",
	"zonelayer.loot.spread_units":                            "24",
	"monster.rabbit.loot":                                    "[]",
	"item.healing_pill.stack_limit":                          "20",
	"item.rabbit_fur.stack_limit":                            "99",
	"item.qi_refining_pill.stack_limit":                      "99",
	"item.foundation_pill.stack_limit":                       "99",
	"item.golden_core_pill.stack_limit":                      "99",
	"item.nascent_soul_pill.stack_limit":                     "99",
	"item.spirit_transformation_pill.stack_limit":            "99",
	"item.sword.attack_range_units":                          "16",
	"item.sword.modifiers":                                   testSwordModifiers,
	"item.boots.modifiers":                                   testBootsModifiers,
	"item.magic_focus.modifiers":                             testFocusModifiers,
	"item.healing_pill.heal":                                 "5000",
	"item.healing_pill.cooldown_milliseconds":                "5000",
	"monster.rabbit.stats.physical_attack":                   "600",
	"monster.rabbit.stats.physical_defense":                  "0",
	"monster.rabbit.skills":                                  `["normal_attack"]`,
	"monster.rabbit.progress.spiritual_qi":                   "0",
	"monster.rabbit.progress.major_realm":                    "0",
	"monster.rabbit.progress.minor_realm":                    "0",
	"monster.rabbit.progress.experience":                     "0",
	"monster.rabbit.progress.level":                          "0",
	"monster.rabbit.stats.max_energy":                        "0",
	"monster.rabbit.stats.max_health":                        "1000",
	"monster.rabbit.stats.magic_attack":                      "0",
	"monster.rabbit.stats.magic_defense":                     "0",
	"monster.rabbit.stats.critical_rate_basis_points":        "0",
	"monster.rabbit.stats.critical_damage_basis_points":      "10000",
	"monster.rabbit.stats.accuracy":                          "0",
	"monster.rabbit.stats.dodge":                             "0",
	"monster.rabbit.stats.enlightenment":                     "0",
	"monster.rabbit.stats.luck":                              "0",
	"monster.rabbit.stats.walk_speed_per_second":             "120",
	"monster.rabbit.stats.run_speed_bonus_per_second":        "20",
	"monster.rabbit.stats.max_stamina":                       "0",
	"monster.rabbit.stats.radius":                            "16",
	"monster.rabbit.stats.sight_units":                       "512",
	"monster.rabbit.stats.visibility":                        `"sight"`,
	"monster.rabbit.corpse_ms":                               "5000",
	"monster.rabbit.auto.patrol_range":                       "192",
	"monster.rabbit.auto.patrol_move_percent":                "50",
	"monster.rabbit.auto.patrol_max_distance":                "120",
	"monster.rabbit.auto.activity_range":                     "512",
	"monster.rabbit.auto.engage_range":                       "256",
	"monster.rabbit.auto.chase_range":                        "384",
	"monster.rabbit.auto.reaction_ticks":                     "20",
	"monster.rabbit.auto.target_kinds_bitmask":               "5",
	"monster.rabbit.auto.hit_reaction":                       "0",
	"monster.rabbit.auto.alarm_milliseconds":                 "0",
	"monster.rabbit.auto.run_when":                           "1",
	"monster.rabbit.auto.threat_range":                       "0",
	"monster.rabbit.auto.flee_min_distance":                  "0",
	"monster.rabbit.spawner.max_alive":                       "3",
	"monster.rabbit.spawner.refill_every_milliseconds":       "250",
	"monster.deer.loot":                                      "[]",
	"monster.deer.stats.physical_attack":                     "800",
	"monster.deer.stats.physical_defense":                    "100",
	"monster.deer.skills":                                    `["normal_attack"]`,
	"monster.deer.progress.spiritual_qi":                     "0",
	"monster.deer.progress.major_realm":                      "0",
	"monster.deer.progress.minor_realm":                      "0",
	"monster.deer.progress.experience":                       "0",
	"monster.deer.progress.level":                            "0",
	"monster.deer.stats.max_energy":                          "0",
	"monster.deer.stats.max_health":                          "2000",
	"monster.deer.stats.magic_attack":                        "0",
	"monster.deer.stats.magic_defense":                       "0",
	"monster.deer.stats.critical_rate_basis_points":          "0",
	"monster.deer.stats.critical_damage_basis_points":        "10000",
	"monster.deer.stats.accuracy":                            "0",
	"monster.deer.stats.dodge":                               "0",
	"monster.deer.stats.enlightenment":                       "0",
	"monster.deer.stats.luck":                                "0",
	"monster.deer.stats.walk_speed_per_second":               "150",
	"monster.deer.stats.run_speed_bonus_per_second":          "20",
	"monster.deer.stats.max_stamina":                         "0",
	"monster.deer.stats.radius":                              "24",
	"monster.deer.stats.sight_units":                         "512",
	"monster.deer.stats.visibility":                          `"sight"`,
	"monster.deer.corpse_ms":                                 "5000",
	"monster.deer.auto.patrol_range":                         "192",
	"monster.deer.auto.patrol_move_percent":                  "50",
	"monster.deer.auto.patrol_max_distance":                  "120",
	"monster.deer.auto.activity_range":                       "512",
	"monster.deer.auto.engage_range":                         "256",
	"monster.deer.auto.chase_range":                          "384",
	"monster.deer.auto.reaction_ticks":                       "20",
	"monster.deer.auto.target_kinds_bitmask":                 "5",
	"monster.deer.auto.hit_reaction":                         "0",
	"monster.deer.auto.alarm_milliseconds":                   "0",
	"monster.deer.auto.run_when":                             "1",
	"monster.deer.auto.threat_range":                         "0",
	"monster.deer.auto.flee_min_distance":                    "0",
	"monster.deer.spawner.max_alive":                         "3",
	"monster.deer.spawner.refill_every_milliseconds":         "250",
	"monster.pig.piglet.progress.spiritual_qi":               "0",
	"monster.pig.piglet.progress.major_realm":                "0",
	"monster.pig.piglet.progress.minor_realm":                "0",
	"monster.pig.piglet.progress.experience":                 "0",
	"monster.pig.piglet.progress.level":                      "0",
	"monster.pig.piglet.stats.max_energy":                    "0",
	"monster.pig.piglet.stats.max_health":                    "100000000",
	"monster.pig.piglet.stats.magic_attack":                  "0",
	"monster.pig.piglet.stats.magic_defense":                 "100000000",
	"monster.pig.piglet.stats.critical_rate_basis_points":    "0",
	"monster.pig.piglet.stats.critical_damage_basis_points":  "10000",
	"monster.pig.piglet.stats.accuracy":                      "0",
	"monster.pig.piglet.stats.dodge":                         "0",
	"monster.pig.piglet.stats.enlightenment":                 "0",
	"monster.pig.piglet.stats.luck":                          "0",
	"monster.pig.piglet.stats.physical_attack":               "0",
	"monster.pig.piglet.stats.physical_defense":              "100000000",
	"monster.pig.piglet.stats.walk_speed_per_second":         "90",
	"monster.pig.piglet.stats.run_speed_bonus_per_second":    "100",
	"monster.pig.piglet.stats.max_stamina":                   "0",
	"monster.pig.piglet.stats.radius":                        "24",
	"monster.pig.piglet.stats.sight_units":                   "256",
	"monster.pig.piglet.stats.visibility":                    `"all"`,
	"monster.pig.piglet.skills":                              "[]",
	"monster.pig.piglet.corpse_ms":                           "0",
	"monster.pig.piglet.auto.patrol_range":                   "32000",
	"monster.pig.piglet.auto.patrol_move_percent":            "10",
	"monster.pig.piglet.auto.patrol_max_distance":            "300",
	"monster.pig.piglet.auto.activity_range":                 "32000",
	"monster.pig.piglet.auto.engage_range":                   "0",
	"monster.pig.piglet.auto.chase_range":                    "0",
	"monster.pig.piglet.auto.reaction_ticks":                 "4",
	"monster.pig.piglet.auto.target_kinds_bitmask":           "0",
	"monster.pig.piglet.auto.hit_reaction":                   "1",
	"monster.pig.piglet.auto.alarm_milliseconds":             "3000",
	"monster.pig.piglet.auto.run_when":                       "2",
	"monster.pig.piglet.auto.threat_range":                   "100",
	"monster.pig.piglet.auto.flee_min_distance":              "200",
	"monster.pig.piglet.transform.hits_taken":                "3",
	"monster.pig.student.progress.spiritual_qi":              "0",
	"monster.pig.student.progress.major_realm":               "0",
	"monster.pig.student.progress.minor_realm":               "0",
	"monster.pig.student.progress.experience":                "0",
	"monster.pig.student.progress.level":                     "0",
	"monster.pig.student.stats.max_energy":                   "0",
	"monster.pig.student.stats.max_health":                   "100000000",
	"monster.pig.student.stats.magic_attack":                 "0",
	"monster.pig.student.stats.magic_defense":                "100000000",
	"monster.pig.student.stats.critical_rate_basis_points":   "0",
	"monster.pig.student.stats.critical_damage_basis_points": "10000",
	"monster.pig.student.stats.accuracy":                     "0",
	"monster.pig.student.stats.dodge":                        "0",
	"monster.pig.student.stats.enlightenment":                "0",
	"monster.pig.student.stats.luck":                         "0",
	"monster.pig.student.stats.physical_attack":              "0",
	"monster.pig.student.stats.physical_defense":             "100000000",
	"monster.pig.student.stats.walk_speed_per_second":        "120",
	"monster.pig.student.stats.run_speed_bonus_per_second":   "100",
	"monster.pig.student.stats.max_stamina":                  "0",
	"monster.pig.student.stats.radius":                       "24",
	"monster.pig.student.stats.sight_units":                  "256",
	"monster.pig.student.stats.visibility":                   `"all"`,
	"monster.pig.student.skills":                             "[]",
	"monster.pig.student.corpse_ms":                          "0",
	"monster.pig.student.auto.patrol_range":                  "32000",
	"monster.pig.student.auto.patrol_move_percent":           "10",
	"monster.pig.student.auto.patrol_max_distance":           "300",
	"monster.pig.student.auto.activity_range":                "32000",
	"monster.pig.student.auto.engage_range":                  "0",
	"monster.pig.student.auto.chase_range":                   "0",
	"monster.pig.student.auto.reaction_ticks":                "4",
	"monster.pig.student.auto.target_kinds_bitmask":          "0",
	"monster.pig.student.auto.hit_reaction":                  "1",
	"monster.pig.student.auto.alarm_milliseconds":            "3000",
	"monster.pig.student.auto.run_when":                      "2",
	"monster.pig.student.auto.threat_range":                  "100",
	"monster.pig.student.auto.flee_min_distance":             "200",
	"monster.pig.spawner.max_alive":                          "3",
	"monster.pig.spawner.refill_every_milliseconds":          "250",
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

// potentialGroupsText is the value of `potential.groups`.
const potentialGroupsText = `[{"name":"strength","stats":[{"stat":"max_health","per_point":10},` +
	`{"stat":"physical_attack","per_point":2}]},{"name":"agility",` +
	`"stats":[{"stat":"sight_units","per_point":16}]}]`

// cultivationPersonLadderText is the value of `cultivation.person.ladder`.
const cultivationPersonLadderText = `[{"name":"mortal",` +
	`"entry_stats":{},"steps":[{"name":"","qi_to_go_up":0,` +
	`"qi_when_killed":0,"stats":{},"breakthrough_base_basis_points":5000,` +
	`"breakthrough_cooldown_milliseconds":600000}]},{"name":"qi_refining",` +
	`"entry_stats":{"max_health":1000},"steps":[{"name":"early",` +
	`"qi_to_go_up":2000,"qi_when_killed":500,"stats":{},` +
	`"breakthrough_base_basis_points":7000,"breakthrough_cooldown_milliseconds":600000},` +
	`{"name":"late",` +
	`"qi_to_go_up":0,"qi_when_killed":800,"stats":{"max_health":500}}]}]`

// cultivationPersonLevelsText is the value of `cultivation.person.levels`.
const cultivationPersonLevelsText = `{"experience_to_go_up":[100,200],"points_per_level":5}`

// cultivationRabbitLadderText is the value of `cultivation.rabbit.ladder`.
const cultivationRabbitLadderText = `[{"name":"mortal",` +
	`"entry_stats":{},"steps":[{"name":"","qi_to_go_up":0,` +
	`"qi_when_killed":300,"stats":{}}]}]`

// cultivationDeerLadderText is the value of `cultivation.deer.ladder`.
const cultivationDeerLadderText = `[{"name":"mortal",` +
	`"entry_stats":{},"steps":[{"name":"","qi_to_go_up":0,` +
	`"qi_when_killed":600,"stats":{}}]}]`

// cultivationDeerLevelsText is the value of `cultivation.deer.levels`.
const cultivationDeerLevelsText = `{"experience_to_go_up":[],"points_per_level":0}`

// cultivationRabbitLevelsText is the value of `cultivation.rabbit.levels`.
const cultivationRabbitLevelsText = `{"experience_to_go_up":[],"points_per_level":0}`

// cultivationPigLevelsText is the value of `cultivation.pig.levels`.
const cultivationPigLevelsText = `{"experience_to_go_up":[],"points_per_level":0}`
