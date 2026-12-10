package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterDeadBodyHideAction takes the body of a person that died off the ground when its
// corpse time has gone by (playerCorpseSeconds): the death sets it. Until the person comes back its
// character still sees from where it fell, and so does its group. It does nothing for a character
// that is not in the zonelayer or that lives.
type ZoneLayerCharacterDeadBodyHideAction struct {
	CharacterID state.CharacterID
}

// decodeZoneLayerCharacterDeadBodyHideAction reads what Encode wrote.
func decodeZoneLayerCharacterDeadBodyHideAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterDeadBodyHideAction, error) {
	action := ZoneLayerCharacterDeadBodyHideAction{CharacterID: reader.Uint[state.CharacterID]()}
	return action, reader.Err()
}

func (action ZoneLayerCharacterDeadBodyHideAction) ID() sim.ActionID {
	return ZoneLayerCharacterDeadBodyHideActionID
}

func (action ZoneLayerCharacterDeadBodyHideAction) Priority() int16 { return PriorityResolve }

// Actor is nil: the corpse time runs out by itself.
func (action ZoneLayerCharacterDeadBodyHideAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterDeadBodyHideAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply takes the body off the ground.
func (action ZoneLayerCharacterDeadBodyHideAction) Apply(
	_ *sim.Context, zoneLayerState *zonelayerstate.State,
	_ *sim.ActionRegistry[*zonelayerstate.State], _ *sim.Plan[*zonelayerstate.State],
) {
	zoneLayerState.HideDeadBody(action.CharacterID)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterDeadBodyHideAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
}
