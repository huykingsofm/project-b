package testkit

import (
	"testing"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/config/configtest"
)

// gameValues is the value of every variable of the game, as a test world has them.
var gameValues = map[string]string{
	"world.tile_unit":                        "64",
	"world.cell_unit":                        "16",
	"world.join.max_health":                  "100",
	"world.join.speed":                       "3",
	"world.join.radius":                      "12",
	"world.inventory.slots":                  "20",
	"world.inventory.stack_limit":            "99",
	"zonelayer.normal_attack.cooldown_ticks": "16",
	"zonelayer.normal_attack.range":          "64",
	"zonelayer.pickup.radius":                "128",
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

// ConfigStore is a store that holds the configuration of a test world.
func ConfigStore(t testing.TB) *config.Store {
	t.Helper()
	return configtest.Store(t, gameValues)
}
