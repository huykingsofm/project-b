package action

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

// absorptionRulesByKind says, by the kind of the rule that a species has, whether a character of
// it absorbs the spiritual qi of its zone now. A new kind is a new entry (R0).
var absorptionRulesByKind = map[state.AbsorbWhenKind]func(
	zoneLayerState *zonelayerstate.State, characterID state.CharacterID,
) bool{
	state.AbsorbNever:  func(*zonelayerstate.State, state.CharacterID) bool { return false },
	state.AbsorbAlways: func(*zonelayerstate.State, state.CharacterID) bool { return true },
	state.AbsorbInSeclusion: func(
		zoneLayerState *zonelayerstate.State, characterID state.CharacterID,
	) bool {
		_, secluded := characterActivityTagged(zoneLayerState, characterID, ActivityTagSeclusion)
		return secluded
	},
}
