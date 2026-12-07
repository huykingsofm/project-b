package action

import (
	"encoding/json"
	"fmt"

	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/state"
)

// itemModifierConfig is one modifier of a kind of item in the configuration
// (`item.<name>.modifiers`): the name of a stat, as in `player.stats.<stat>`, an amount, and a
// kind, `flat` (the default) or `basis_points` (a share, 10,000 the whole).
type itemModifierConfig struct {
	Stat   string `json:"stat"`
	Amount int32  `json:"amount"`
	Kind   string `json:"kind"`
}

// statsByName is each stat that a modifier changes, by its name in the configuration.
var statsByName = map[string]state.StatSet{
	"max_health":                   state.StatMaxHealth,
	"max_energy":                   state.StatMaxEnergy,
	"physical_attack":              state.StatPhysicalAttack,
	"magic_attack":                 state.StatMagicAttack,
	"physical_defense":             state.StatPhysicalDefense,
	"magic_defense":                state.StatMagicDefense,
	"critical_rate_basis_points":   state.StatCriticalRateBasisPoints,
	"critical_damage_basis_points": state.StatCriticalDamageBasisPoints,
	"accuracy":                     state.StatAccuracy,
	"dodge":                        state.StatDodge,
	"walk_speed_per_second":        state.StatWalkSpeedPerSecond,
	"run_speed_bonus_per_second":   state.StatRunSpeedBonusPerSecond,
	"max_stamina":                  state.StatMaxStamina,
	"sight_units":                  state.StatSightUnits,
	"radius":                       state.StatRadius,
	"enlightenment":                state.StatEnlightenment,
	"luck":                         state.StatLuck,
}

// modifierKindsByName is each kind of modifier by its name in the configuration; no name is flat.
var modifierKindsByName = map[string]state.ModifierKind{
	"":             state.FlatModifierKind,
	"flat":         state.FlatModifierKind,
	"basis_points": state.BasisPointsModifierKind,
}

// itemModifiersOf is the modifiers that the configuration gives the kind of item of the name, told
// to the character alone and never ending: none, with a warning, when it gives none or what it
// gives is not valid.
func itemModifiersOf(name string, configuration config.ReadOnlySnapshot) []state.Modifier {
	return config.Lazy(configuration, "item."+name+".modifiers", parseItemModifiers, nil)
}

// parseItemModifiers reads the modifiers of an item: a list of {stat, amount, kind}.
func parseItemModifiers(text string) ([]state.Modifier, error) {
	var configs []itemModifierConfig
	if err := json.Unmarshal([]byte(text), &configs); err != nil {
		return nil, err
	}
	modifiers := make([]state.Modifier, 0, len(configs))
	for _, given := range configs {
		stat, isStat := statsByName[given.Stat]
		if !isStat {
			return nil, fmt.Errorf("%q is no stat that a modifier changes", given.Stat)
		}
		kind, isKind := modifierKindsByName[given.Kind]
		if !isKind {
			return nil, fmt.Errorf("%q is no kind of modifier", given.Kind)
		}
		modifiers = append(modifiers, state.Modifier{
			Stat: stat, Amount: given.Amount, Kind: kind, Audience: state.OwnModifierAudience,
		})
	}
	return modifiers, nil
}
