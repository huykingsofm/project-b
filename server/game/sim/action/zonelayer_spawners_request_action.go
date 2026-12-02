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

func (a ZoneLayerSpawnersRequestAction) ID() sim.ActionID {
	return ZoneLayerSpawnersRequestActionID
}

func (a ZoneLayerSpawnersRequestAction) Priority() int16 { return PriorityResolve }

func (a ZoneLayerSpawnersRequestAction) Actor() any { return nil }

// Clone returns the action itself: it holds nothing.
func (a ZoneLayerSpawnersRequestAction) Clone() sim.Action[*zonelayerstate.State] { return a }

// Apply sends the request to the zone, until it is delivered.
func (a ZoneLayerSpawnersRequestAction) Apply(
	c *sim.Context, s *zonelayerstate.State, r *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	r.Send(s.ZoneID(), onfail.Retry{}, ZoneSpawnersSendAction{ZoneLayerID: c.Self})
}

// Encode writes nothing: the action has no fields.
func (a ZoneLayerSpawnersRequestAction) Encode(_ *binary.Writer) {}
