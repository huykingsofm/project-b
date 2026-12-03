package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneExitAddAction puts an exit in the zone: the area (in units) that leads to the zone ToZoneID,
// where a character comes out at Arrival. It is the message that the world sends the zone
// (WorldZoneExitAddAction).
type ZoneExitAddAction struct {
	Area     state.Rect
	ToZoneID sim.StateID
	Arrival  state.Vec
}

// decodeZoneExitAddAction reads what Encode wrote.
func decodeZoneExitAddAction(
	reader *binary.Reader, version codec.Version,
) (ZoneExitAddAction, error) {
	action := ZoneExitAddAction{}
	action.Area.Min = state.DecodeVec(reader, version)
	action.Area.Max = state.DecodeVec(reader, version)
	action.ToZoneID = reader.Uint[sim.StateID]()
	action.Arrival = state.DecodeVec(reader, version)
	return action, reader.Err()
}

func (action ZoneExitAddAction) ID() sim.ActionID { return ZoneExitAddActionID }

func (action ZoneExitAddAction) Priority() int16 { return PriorityResolve }

func (action ZoneExitAddAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (action ZoneExitAddAction) Clone() sim.Action[*zonestate.State] { return action }

// Apply adds the exit; an area that is not in the map of the zone adds none.
func (action ZoneExitAddAction) Apply(
	_ *sim.Context, zoneState *zonestate.State, _ *sim.ActionRegistry[*zonestate.State],
	_ *sim.Plan[*zonestate.State],
) {
	zoneState.AddExit(action.Area, action.ToZoneID, action.Arrival)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneExitAddAction) Encode(writer *binary.Writer) {
	action.Area.Min.Encode(writer)
	action.Area.Max.Encode(writer)
	writer.Uvarint(uint64(action.ToZoneID))
	action.Arrival.Encode(writer)
}
