package zonelayer

import (
	"github.com/huykingsofm/project-b/server/game/sim/state"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer/event"
)

// speedPerSecondOf is how many units a second the character goes now: its walk speed, and the run
// speed bonus too while it runs (each with its modifiers).
func (zoneLayerState *State) speedPerSecondOf(character Character) int32 {
	stats := zoneLayerState.statsOf(character)
	if character.gait == state.GaitRun {
		return stats.WalkSpeedPerSecond + stats.RunSpeedBonusPerSecond
	}
	return stats.WalkSpeedPerSecond
}

// SetCharacterGait sets how a character goes, and tells whoever sees it when that changed. A
// character that has stamina (MaxStamina above 0) and walks starts to run only with at least
// startStaminaUnits of it. It reports whether the character goes in the gait after the call, and
// false when it is not in the zonelayer or may not run.
func (zoneLayerState *State) SetCharacterGait(
	characterID state.CharacterID, gait state.Gait, startStaminaUnits int32,
) bool {
	character := zoneLayerState.characters.Ptr(characterID)
	bodyID, hasBody := zoneLayerState.bodies.GetByV1(characterID)
	if character == nil || !hasBody {
		return false
	}
	if character.gait == gait {
		return true
	}
	if gait == state.GaitRun && zoneLayerState.statsOf(*character).MaxStamina > 0 &&
		character.stamina < startStaminaUnits {
		return false
	}
	character.gait = gait
	body, _ := zoneLayerState.entities.Get(bodyID)
	zoneLayerState.events.Add(event.CharacterGaitChanged{
		CharacterID: characterID, EntityID: bodyID, Footprint: state.FootprintOf(body),
		Gait: gait, Visibility: state.VisibilityOf(body),
	})
	return true
}

// SpendCharacterRunStamina takes the units that a tick of running costs from the stamina of a
// character, and makes it walk when it has none left. A character with no stamina (MaxStamina 0)
// pays nothing.
func (zoneLayerState *State) SpendCharacterRunStamina(characterID state.CharacterID, units int32) {
	character := zoneLayerState.characters.Ptr(characterID)
	if character == nil || zoneLayerState.statsOf(*character).MaxStamina <= 0 {
		return
	}
	zoneLayerState.changeStamina(characterID, character, max(character.stamina-units, 0))
	if character.stamina == 0 {
		zoneLayerState.SetCharacterGait(characterID, state.GaitWalk, 0)
	}
}

// RegenAllStamina gives every character that walks and has not all its stamina some, up to its
// most.
func (zoneLayerState *State) RegenAllStamina(units int32) {
	for _, characterID := range zoneLayerState.characters.Keys() {
		character := zoneLayerState.characters.Ptr(characterID)
		most := zoneLayerState.statsOf(*character).MaxStamina
		if character.gait == state.GaitWalk && character.stamina < most {
			zoneLayerState.changeStamina(characterID, character, min(character.stamina+units, most))
		}
	}
}

// changeStamina sets the stamina of a character, and tells whoever sees it when the whole points
// that a client shows are not the same.
func (zoneLayerState *State) changeStamina(
	characterID state.CharacterID, character *Character, stamina int32,
) {
	before := character.stamina
	character.stamina = stamina
	bodyID, hasBody := zoneLayerState.bodies.GetByV1(characterID)
	if !hasBody || wholePointsOf(before) == wholePointsOf(stamina) {
		return
	}
	body, _ := zoneLayerState.entities.Get(bodyID)
	zoneLayerState.events.Add(event.CharacterStaminaChanged{
		CharacterID: characterID, EntityID: bodyID, Footprint: state.FootprintOf(body),
		Stamina: stamina, Visibility: state.VisibilityOf(body),
	})
}

// wholePointsOf is how many whole points the units are, rounded up, as a client shows them.
func wholePointsOf(units int32) int32 {
	return (units + state.PointUnits - 1) / state.PointUnits
}
