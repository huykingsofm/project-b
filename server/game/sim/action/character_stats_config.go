package action

import (
	"encoding/json"
	"fmt"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// maxStatValue is the largest number that the configuration gives a stat.
const maxStatValue = 100_000_000

// characterStatsVars are the variables of the configuration that say the stats of the characters of
// one species: `<prefix>.<stat>`, each a whole number from 0 to maxStatValue, but the visibility,
// which is a word between quotes: `sight` for the ones whose sight reaches the body, `all` for
// everyone who watches the zonelayer, wherever they are. The speed is in units a second (each zone
// works out how far that is in a tick of its own, rounded), the sight and the radius in units, the
// rate and the damage of a critical hit in basis points.
type characterStatsVars struct {
	maxHealth                 config.Var[int]
	maxEnergy                 config.Var[int]
	physicalAttack            config.Var[int]
	magicAttack               config.Var[int]
	physicalDefense           config.Var[int]
	magicDefense              config.Var[int]
	criticalRateBasisPoints   config.Var[int]
	criticalDamageBasisPoints config.Var[int]
	accuracy                  config.Var[int]
	dodge                     config.Var[int]
	walkSpeedPerSecond        config.Var[int]
	runSpeedBonusPerSecond    config.Var[int]
	maxStamina                config.Var[int]
	sightUnits                config.Var[int]
	radius                    config.Var[int]
	enlightenment             config.Var[int]
	luck                      config.Var[int]
	visibility                config.Var[state.Visibility]
}

// newCharacterStatsVars declares the variables of the stats of a species, whose names begin with
// the prefix (`player.stats`, `monster.rabbit.stats`).
func newCharacterStatsVars(prefix string) characterStatsVars {
	number := func(name string) config.Var[int] {
		return config.NewVar[int](prefix+"."+name, config.Range(0, maxStatValue))
	}
	return characterStatsVars{
		maxHealth:                 number("max_health"),
		maxEnergy:                 number("max_energy"),
		physicalAttack:            number("physical_attack"),
		magicAttack:               number("magic_attack"),
		physicalDefense:           number("physical_defense"),
		magicDefense:              number("magic_defense"),
		criticalRateBasisPoints:   number("critical_rate_basis_points"),
		criticalDamageBasisPoints: number("critical_damage_basis_points"),
		accuracy:                  number("accuracy"),
		dodge:                     number("dodge"),
		walkSpeedPerSecond:        number("walk_speed_per_second"),
		runSpeedBonusPerSecond:    number("run_speed_bonus_per_second"),
		maxStamina:                number("max_stamina"),
		sightUnits:                number("sight_units"),
		radius:                    number("radius"),
		enlightenment:             number("enlightenment"),
		luck:                      number("luck"),
		visibility: config.NewVar[state.Visibility](
			prefix+".visibility", config.Parse(parseVisibility),
		),
	}
}

// statsOf is the stats that the configuration gives.
func (vars characterStatsVars) statsOf(configuration config.ReadOnlySnapshot) state.CharacterStats {
	return state.CharacterStats{
		MaxHealth:                 int32(vars.maxHealth.Get(configuration)),
		MaxEnergy:                 int32(vars.maxEnergy.Get(configuration)),
		PhysicalAttack:            int32(vars.physicalAttack.Get(configuration)),
		MagicAttack:               int32(vars.magicAttack.Get(configuration)),
		PhysicalDefense:           int32(vars.physicalDefense.Get(configuration)),
		MagicDefense:              int32(vars.magicDefense.Get(configuration)),
		CriticalRateBasisPoints:   int32(vars.criticalRateBasisPoints.Get(configuration)),
		CriticalDamageBasisPoints: int32(vars.criticalDamageBasisPoints.Get(configuration)),
		Accuracy:                  int32(vars.accuracy.Get(configuration)),
		Dodge:                     int32(vars.dodge.Get(configuration)),
		WalkSpeedPerSecond:        int32(vars.walkSpeedPerSecond.Get(configuration)),
		RunSpeedBonusPerSecond:    int32(vars.runSpeedBonusPerSecond.Get(configuration)),
		MaxStamina:                int32(vars.maxStamina.Get(configuration)),
		SightUnits:                int32(vars.sightUnits.Get(configuration)),
		Radius:                    int32(vars.radius.Get(configuration)),
		Enlightenment:             int32(vars.enlightenment.Get(configuration)),
		Luck:                      int32(vars.luck.Get(configuration)),
		Visibility:                vars.visibility.Get(configuration),
	}
}

// parseVisibility reads the text of a visibility in the configuration, a word between quotes.
func parseVisibility(text string) (state.Visibility, error) {
	var word string
	if err := json.Unmarshal([]byte(text), &word); err != nil {
		return 0, fmt.Errorf("%q is not a word between quotes: %w", text, err)
	}
	return state.ParseVisibility(word)
}

// characterProgressVars are the variables of the configuration that say how far the characters of
// one species have come when they are made: `<prefix>.<name>`, each a whole number in the range of
// what it is.
type characterProgressVars struct {
	spiritualQi config.Var[int]
	majorRealm  config.Var[int]
	minorRealm  config.Var[int]
	experience  config.Var[int]
	level       config.Var[int]
}

// The largest realm, major or minor, and the largest spiritual qi and experience, which are numbers
// of 32 bits.
const (
	maxRealm          = 100
	maxProgressNumber = 4_294_967_295
)

// newCharacterProgressVars declares the variables of the progress of a species, whose names begin
// with the prefix (`player.progress`, `monster.rabbit.progress`).
func newCharacterProgressVars(prefix string) characterProgressVars {
	return characterProgressVars{
		spiritualQi: config.NewVar[int](
			prefix+".spiritual_qi", config.Range(0, maxProgressNumber),
		),
		majorRealm: config.NewVar[int](prefix+".major_realm", config.Range(0, maxRealm)),
		minorRealm: config.NewVar[int](prefix+".minor_realm", config.Range(0, maxRealm)),
		experience: config.NewVar[int](prefix+".experience", config.Range(0, maxProgressNumber)),
		level:      config.NewVar[int](prefix+".level", config.Range(0, maxStatValue)),
	}
}

// progressOf is the progress that the configuration gives.
func (vars characterProgressVars) progressOf(
	configuration config.ReadOnlySnapshot,
) state.CharacterProgress {
	return state.CharacterProgress{
		SpiritualQi: uint32(vars.spiritualQi.Get(configuration)),
		MajorRealm:  uint8(vars.majorRealm.Get(configuration)),
		MinorRealm:  uint8(vars.minorRealm.Get(configuration)),
		Experience:  uint32(vars.experience.Get(configuration)),
		Level:       uint32(vars.level.Get(configuration)),
	}
}
