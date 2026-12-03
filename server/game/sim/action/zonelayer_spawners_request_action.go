package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerSpawnersRequestAction asks the zone of the zonelayer for the spawners that it has
// (ZoneSpawnersSendAction). It is set when the zonelayer is made, for its first tick: only the
// zonelayer knows its own ID by then (Context.Self).
type ZoneLayerSpawnersRequestAction struct{}

// decodeZoneLayerSpawnersRequestAction reads what Encode wrote: nothing.
func decodeZoneLayerSpawnersRequestAction(
	_ *binary.Reader, _ codec.Version,
) (ZoneLayerSpawnersRequestAction, error) {
	return ZoneLayerSpawnersRequestAction{}, nil
}

func (action ZoneLayerSpawnersRequestAction) ID() sim.ActionID {
	return ZoneLayerSpawnersRequestActionID
}

func (action ZoneLayerSpawnersRequestAction) Priority() int16 { return PriorityResolve }

func (action ZoneLayerSpawnersRequestAction) Actor() any { return nil }

// Clone returns the action itself: it holds nothing.
func (
	action ZoneLayerSpawnersRequestAction,
) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply sends the request to the zone, until it is delivered.
func (action ZoneLayerSpawnersRequestAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	registry.Send(
		zoneLayerState.ZoneID(), onfail.Retry{}, ZoneSpawnersSendAction{ZoneLayerID: context.Self},
	)
}

// Encode writes nothing: the action has no fields.
func (action ZoneLayerSpawnersRequestAction) Encode(_ *binary.Writer) {}
