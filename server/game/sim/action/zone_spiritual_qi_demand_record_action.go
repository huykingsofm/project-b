package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneSpiritualQiDemandRecordAction is what a zonelayer tells its zone every period: the units of
// spiritual qi that its absorbers could take in the period. The zone keeps the last one of each
// zonelayer until it shares (ZoneSpiritualQiShareAction).
type ZoneSpiritualQiDemandRecordAction struct {
	ZoneLayerID sim.StateID
	Units       uint64
}

// decodeZoneSpiritualQiDemandRecordAction reads what Encode wrote.
func decodeZoneSpiritualQiDemandRecordAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneSpiritualQiDemandRecordAction, error) {
	action := ZoneSpiritualQiDemandRecordAction{
		ZoneLayerID: reader.Uint[sim.StateID](), Units: reader.Uvarint(),
	}
	return action, reader.Err()
}

func (action ZoneSpiritualQiDemandRecordAction) ID() sim.ActionID {
	return ZoneSpiritualQiDemandRecordActionID
}

func (action ZoneSpiritualQiDemandRecordAction) Priority() int16 { return PriorityResolve }

func (action ZoneSpiritualQiDemandRecordAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (action ZoneSpiritualQiDemandRecordAction) Clone() sim.Action[*zonestate.State] {
	return action
}

// Apply keeps the demand.
func (action ZoneSpiritualQiDemandRecordAction) Apply(
	_ *sim.Context, zoneState *zonestate.State, _ *sim.ActionRegistry[*zonestate.State],
	_ *sim.Plan[*zonestate.State],
) {
	zoneState.RecordSpiritualQiDemand(action.ZoneLayerID, action.Units)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneSpiritualQiDemandRecordAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.ZoneLayerID))
	writer.Uvarint(action.Units)
}
