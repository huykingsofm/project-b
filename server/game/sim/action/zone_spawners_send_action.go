package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/platform/sim/onfail"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneSpawnersSendAction sends a zonelayer the spawners that the zone has
// (ZoneLayerSpawnerAddAction) once the zone lists it, which is when the cluster has answered the
// request for it: a spawner that the zone gets from then on is sent to the zonelayer as it comes
// (ZoneSpawnerAddAction), so every pair of a zonelayer and a spawner is told at least once, and a
// zonelayer takes one once.
type ZoneSpawnersSendAction struct {
	ZoneLayerID sim.StateID
}

// decodeZoneSpawnersSendAction reads what Encode wrote.
func decodeZoneSpawnersSendAction(
	reader *binary.Reader, version codec.Version,
) (ZoneSpawnersSendAction, error) {
	action := ZoneSpawnersSendAction{ZoneLayerID: reader.Uint[sim.StateID]()}
	return action, reader.Err()
}

func (action ZoneSpawnersSendAction) ID() sim.ActionID { return ZoneSpawnersSendActionID }

func (action ZoneSpawnersSendAction) Priority() int16 { return PriorityResolve }

func (action ZoneSpawnersSendAction) Actor() any { return nil }

// Clone returns the action itself: it holds only values.
func (action ZoneSpawnersSendAction) Clone() sim.Action[*zonestate.State] { return action }

// Apply sends the spawners, or waits for the next tick when the zone does not list the zonelayer
// yet.
func (action ZoneSpawnersSendAction) Apply(
	_ *sim.Context, zoneState *zonestate.State, registry *sim.ActionRegistry[*zonestate.State],
	_ *sim.Plan[*zonestate.State],
) {
	if !zoneState.HasZoneLayer(action.ZoneLayerID) {
		registry.ToSelf(action)
		return
	}
	for spawner := range zoneState.SpawnerEntities() {
		registry.Send(
			action.ZoneLayerID, onfail.Retry{}, ZoneLayerSpawnerAddAction{Spawner: spawner},
		)
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneSpawnersSendAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.ZoneLayerID))
}
