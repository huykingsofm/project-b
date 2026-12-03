package action

import (
	"slices"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	worldstate "github.com/huykingsofm/project-b/server/game/sim/state/world"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// WorldZoneExitAddAction joins a zone to another: an exit in the zone FromZoneID, on the area (in
// units) that leads to the zone ToZoneID, where a character comes out at Arrival. The world knows
// the zones, so it is the one that joins them: it asks for the exit only when it lists both. To
// join two zones both ways it is given twice.
type WorldZoneExitAddAction struct {
	FromZoneID sim.StateID
	Area       state.Rect
	ToZoneID   sim.StateID
	Arrival    state.Vec
}

// decodeWorldZoneExitAddAction reads what Encode wrote.
func decodeWorldZoneExitAddAction(
	reader *binary.Reader, version codec.Version,
) (WorldZoneExitAddAction, error) {
	action := WorldZoneExitAddAction{FromZoneID: reader.Uint[sim.StateID]()}
	action.Area.Min = state.DecodeVec(reader, version)
	action.Area.Max = state.DecodeVec(reader, version)
	action.ToZoneID = reader.Uint[sim.StateID]()
	action.Arrival = state.DecodeVec(reader, version)
	return action, reader.Err()
}

func (action WorldZoneExitAddAction) ID() sim.ActionID { return WorldZoneExitAddActionID }

func (action WorldZoneExitAddAction) Priority() int16 { return PriorityResolve }

func (action WorldZoneExitAddAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (action WorldZoneExitAddAction) Clone() sim.Action[*worldstate.State] { return action }

// Apply sends the exit to the zone it stands in.
func (action WorldZoneExitAddAction) Apply(
	_ *sim.Context, worldState *worldstate.State, registry *sim.ActionRegistry[*worldstate.State],
	_ *sim.Plan[*worldstate.State],
) {
	zones := worldState.ZoneIDs()
	if !slices.Contains(zones, action.FromZoneID) || !slices.Contains(zones, action.ToZoneID) {
		return
	}
	registry.Send(
		action.FromZoneID, onfail.Drop{},
		ZoneExitAddAction{Area: action.Area, ToZoneID: action.ToZoneID, Arrival: action.Arrival},
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action WorldZoneExitAddAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.FromZoneID))
	action.Area.Min.Encode(writer)
	action.Area.Max.Encode(writer)
	writer.Uvarint(uint64(action.ToZoneID))
	action.Arrival.Encode(writer)
}
