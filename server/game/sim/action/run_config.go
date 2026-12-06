package action

import "github.com/huykingsofm/project-b/platform/config"

var (
	// runStartStaminaUnits is the stamina, in units, that a character that walks needs to start to
	// run; one that runs goes on with less.
	runStartStaminaUnits = config.NewVar[int](
		"character.run.start_stamina_units", config.Range(0, 100_000_000),
	)
	// runStaminaUnitsPerTick is the stamina, in units, that a tick of a run costs.
	runStaminaUnitsPerTick = config.NewVar[int](
		"character.run.stamina_units_per_tick", config.Range(0, 100_000_000),
	)
)
