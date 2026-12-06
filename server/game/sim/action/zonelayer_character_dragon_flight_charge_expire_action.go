package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterDragonFlightChargeExpireAction is the end of the time that a charge of dragon
// flight may be held: the trigger sets it for that tick with the number of the charge
// (DragonFlightChargeActivity), and it breaks the charge, which leaves a part of the cooldown. It
// does nothing when the charge with the number no longer runs: it was cast, or broken before.
type ZoneLayerCharacterDragonFlightChargeExpireAction struct {
	CharacterID    state.CharacterID
	ActivityNumber uint64
}

// decodeZoneLayerCharacterDragonFlightChargeExpireAction reads what Encode wrote.
func decodeZoneLayerCharacterDragonFlightChargeExpireAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterDragonFlightChargeExpireAction, error) {
	action := ZoneLayerCharacterDragonFlightChargeExpireAction{
		CharacterID: reader.Uint[state.CharacterID](), ActivityNumber: reader.Uvarint(),
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterDragonFlightChargeExpireAction) ID() sim.ActionID {
	return ZoneLayerCharacterDragonFlightChargeExpireActionID
}

func (action ZoneLayerCharacterDragonFlightChargeExpireAction) Priority() int16 {
	return PriorityIntent
}

// Actor is nil: the time of the charge runs out by itself.
func (action ZoneLayerCharacterDragonFlightChargeExpireAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (
	action ZoneLayerCharacterDragonFlightChargeExpireAction,
) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply breaks the charge, or does nothing.
func (action ZoneLayerCharacterDragonFlightChargeExpireAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	breakCharacterActivity(
		context, registry.Config(), zoneLayerState, action.CharacterID, action.ActivityNumber,
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterDragonFlightChargeExpireAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	writer.Uvarint(action.ActivityNumber)
}
