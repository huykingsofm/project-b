package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

// raiseCharacterProgress gives a character of the zonelayer spiritual qi (in units) and
// experience, takes the steps of its ladder and the levels of its table that they pay for, adds the
// stats of the steps it reached to its stats, and tells it, and whoever sees it when its major
// realm changed. A species with no ladder takes no qi, and one with no levels takes no experience.
// A character in a realm below the one its species holds qi from (Character.HoldsNoQi) takes no qi.
func raiseCharacterProgress(
	zoneLayerState *zonelayerstate.State, characterID state.CharacterID,
	spiritualQi, experience uint32, configuration config.ReadOnlySnapshot,
) {
	character, found := zoneLayerState.CharacterByID(characterID)
	definition, defined := characterDefinitionsBySpecies[character.Species()]
	if !found || !defined {
		return
	}
	ladder := definition.cultivation.ladder.Get(configuration)
	levels := definition.cultivation.levels.Get(configuration)
	progress := character.Progress()
	var added state.CharacterStats
	if len(ladder) > 0 && !character.HoldsNoQi() {
		kind := state.ClimbKind(definition.cultivation.climbsBy.Get(configuration))
		progress.SpiritualQi = addCapped(progress.SpiritualQi, spiritualQi)
		progress, added = climbRulesByKind[kind](ladder, progress)
	}
	if len(levels.ExperienceToGoUp) > 0 {
		progress.Experience = addCapped(progress.Experience, experience)
		progress = levels.rise(progress)
	}
	if progress == character.Progress() {
		return
	}
	zoneLayerState.SetCharacterProgress(characterID, progress)
	if progress.Level > character.Progress().Level {
		zoneLayerState.ShowCharacterEffect(characterID, state.EffectLevelUp)
	}
	if added != (state.CharacterStats{}) {
		zoneLayerState.SetCharacterStats(characterID, character.Stats().Plus(added))
	}
}
