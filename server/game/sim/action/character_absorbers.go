package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

// absorber is a character that absorbs spiritual qi, and how much it can: its enlightenment.
type absorber struct {
	characterID   state.CharacterID
	enlightenment int32
}

// absorbersOf are the characters of the zonelayer that absorb spiritual qi now, by the rule of
// their species (absorptionRulesByKind), in the order of their IDs.
func absorbersOf(
	zoneLayerState *zonelayerstate.State, configuration config.ReadOnlySnapshot, tick uint64,
) []absorber {
	var absorbers []absorber
	for _, characterID := range zoneLayerState.CharacterIDs() {
		character, found := zoneLayerState.CharacterByID(characterID)
		definition, defined := characterDefinitionsBySpecies[character.Species()]
		if !found || !defined || character.HoldsNoQi() {
			continue
		}
		kind := state.AbsorbWhenKind(definition.cultivation.absorbsWhen.Get(configuration))
		if !absorptionRulesByKind[kind](zoneLayerState, characterID) {
			continue
		}
		enlightenment := character.FinalStats(tick).Enlightenment
		if enlightenment > 0 {
			absorbers = append(absorbers, absorber{characterID, enlightenment})
		}
	}
	return absorbers
}
