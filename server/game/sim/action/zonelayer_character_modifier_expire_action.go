package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterModifierExpireAction ends a modifier of a character at its tick: the zonelayer
// that gives the modifier, or that the character enters with it, sets it for that tick
// (ZoneLayerCharacterEnterAction). It runs before the actions that read the stats, and does nothing
// when the character is not there, has no such modifier, or the modifier ends later (it left and
// came back).
type ZoneLayerCharacterModifierExpireAction struct {
	CharacterID state.CharacterID
	ModifierID  state.ModifierID
}

// decodeZoneLayerCharacterModifierExpireAction reads what Encode wrote.
func decodeZoneLayerCharacterModifierExpireAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterModifierExpireAction, error) {
	action := ZoneLayerCharacterModifierExpireAction{
		CharacterID: reader.Uint[state.CharacterID](),
		ModifierID:  reader.Uint[state.ModifierID](),
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterModifierExpireAction) ID() sim.ActionID {
	return ZoneLayerCharacterModifierExpireActionID
}

func (action ZoneLayerCharacterModifierExpireAction) Priority() int16 { return PrioritySystem }

func (action ZoneLayerCharacterModifierExpireAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterModifierExpireAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply removes the modifier when it has ended.
func (action ZoneLayerCharacterModifierExpireAction) Apply(
	_ *sim.Context, zoneLayerState *zonelayerstate.State,
	_ *sim.ActionRegistry[*zonelayerstate.State], _ *sim.Plan[*zonelayerstate.State],
) {
	zoneLayerState.ExpireCharacterModifier(action.CharacterID, action.ModifierID)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterModifierExpireAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	writer.Uvarint(uint64(action.ModifierID))
}
